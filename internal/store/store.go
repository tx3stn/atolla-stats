// Package store keeps users, tokens and listens in SQLite.
package store

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
	"github.com/pressly/goose/v3"

	"github.com/tx3stn/atolla-stats/internal/listens"
	"github.com/tx3stn/atolla-stats/internal/stats"
	"github.com/tx3stn/atolla-stats/internal/store/statsstore"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Store implements tokens.Repository, listens.Repository and stats.Repository.
type Store struct {
	db      *sql.DB
	queries *statsstore.Queries
}

// Open opens the SQLite database at path, creating it if missing, and applies any pending
// migrations.
func Open(ctx context.Context, path string) (*Store, error) {
	db, err := driver.Open(path, func(c *sqlite3.Conn) error {
		return c.Exec("PRAGMA foreign_keys = ON")
	})
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	if err := migrate(ctx, db); err != nil {
		_ = db.Close()

		return nil, err
	}

	return &Store{db: db, queries: statsstore.New(db)}, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	fsys, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("reading migrations: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, db, fsys)
	if err != nil {
		return fmt.Errorf("creating migration provider: %w", err)
	}

	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("applying migrations: %w", err)
	}

	return nil
}

// Close closes the database.
func (s *Store) Close() error {
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("closing database: %w", err)
	}

	return nil
}

// StoreToken creates the user if missing and stores the token hash, in one transaction.
func (s *Store) StoreToken(ctx context.Context, username, deviceName string, hash []byte) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	queries := s.queries.WithTx(tx)
	now := time.Now().Unix()

	if err := queries.CreateUser(
		ctx,
		statsstore.CreateUserParams{Username: username, CreatedAt: now},
	); err != nil {
		return fmt.Errorf("creating user: %w", err)
	}

	userID, err := queries.GetUserID(ctx, username)
	if err != nil {
		return fmt.Errorf("getting user id: %w", err)
	}

	if err := queries.CreateToken(ctx, statsstore.CreateTokenParams{
		UserID:     userID,
		DeviceName: deviceName,
		Hash:       hash,
		CreatedAt:  now,
	}); err != nil {
		return fmt.Errorf("creating token: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

// TokenForHash returns the token with that hash and the user it was issued to, or
// tokens.ErrUnknownToken if no token has that hash.
func (s *Store) TokenForHash(ctx context.Context, hash []byte) (tokens.Verified, error) {
	row, err := s.queries.GetTokenByHash(ctx, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return tokens.Verified{}, tokens.ErrUnknownToken
	}

	if err != nil {
		return tokens.Verified{}, fmt.Errorf("getting token: %w", err)
	}

	return tokens.Verified{TokenID: row.TokenID, UserID: row.UserID, Username: row.Username}, nil
}

// ListTokens returns every token, ordered by id.
func (s *Store) ListTokens(ctx context.Context) ([]tokens.Token, error) {
	rows, err := s.queries.ListTokens(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing tokens: %w", err)
	}

	list := make([]tokens.Token, 0, len(rows))
	for _, row := range rows {
		token := tokens.Token{
			ID:         row.ID,
			Username:   row.Username,
			DeviceName: row.DeviceName,
			CreatedAt:  time.Unix(row.CreatedAt, 0).UTC(),
		}

		if row.LastUsedAt.Valid {
			token.LastUsedAt = new(time.Unix(row.LastUsedAt.Int64, 0).UTC())
		}

		list = append(list, token)
	}

	return list, nil
}

// DeleteToken deletes the token, or returns tokens.ErrTokenNotFound if no token has that
// id. Its listens are kept, with token_id set to NULL.
func (s *Store) DeleteToken(ctx context.Context, tokenID int64) error {
	deleted, err := s.queries.DeleteToken(ctx, tokenID)
	if err != nil {
		return fmt.Errorf("deleting token: %w", err)
	}

	if deleted == 0 {
		return tokens.ErrTokenNotFound
	}

	return nil
}

// TouchToken sets the token's last used time to now. An id with no token is ignored.
func (s *Store) TouchToken(ctx context.Context, tokenID int64) error {
	if err := s.queries.TouchToken(ctx, statsstore.TouchTokenParams{
		LastUsedAt: nullInt64(time.Now().Unix()),
		ID:         tokenID,
	}); err != nil {
		return fmt.Errorf("touching token: %w", err)
	}

	return nil
}

// StoreListens stores the records in one transaction, skipping any that duplicate a stored
// listen.
func (s *Store) StoreListens(
	ctx context.Context,
	userID, tokenID int64,
	records []listens.Record,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	queries := s.queries.WithTx(tx)
	receivedAt := time.Now().Unix()

	for _, record := range records {
		listenID, err := queries.CreateListen(ctx, statsstore.CreateListenParams{
			UserID:                  userID,
			TokenID:                 sql.NullInt64{Int64: tokenID, Valid: true},
			ListenedAt:              record.ListenedAt,
			ReceivedAt:              receivedAt,
			ArtistName:              record.ArtistName,
			TrackName:               record.TrackName,
			ReleaseName:             nullString(record.ReleaseName),
			DurationMs:              nullInt64(record.DurationMs),
			DurationPlayedMs:        nullInt64(record.DurationPlayedMs),
			RecordingMbid:           nullString(record.RecordingMBID),
			ReleaseMbid:             nullString(record.ReleaseMBID),
			ReleaseGroupMbid:        nullString(record.ReleaseGroupMBID),
			MediaServer:             nullString(record.MediaServer),
			MediaServerID:           nullString(record.MediaServerID),
			MediaServerItemID:       nullString(record.MediaServerItemID),
			MediaServerAlbumID:      nullString(record.MediaServerAlbumID),
			MediaServerPlaylistID:   nullString(record.MediaServerPlaylistID),
			SubmissionClient:        nullString(record.SubmissionClient),
			SubmissionClientVersion: nullString(record.SubmissionClientVersion),
			AdditionalInfo: sql.NullString{
				String: string(record.AdditionalInfo),
				Valid:  record.AdditionalInfo != nil,
			},
			DedupeKey: record.DedupeKey,
		})
		// No row comes back when the listen duplicates a stored one, so it's skipped along
		// with its artists and tags.
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}

		if err != nil {
			return fmt.Errorf("creating listen: %w", err)
		}

		for _, artist := range record.Artists {
			if err := queries.CreateListenArtist(ctx, statsstore.CreateListenArtistParams{
				ListenID: listenID,
				Kind:     string(artist.Kind),
				ArtistID: artist.ID,
			}); err != nil {
				return fmt.Errorf("creating listen artist: %w", err)
			}
		}

		for _, tag := range record.Tags {
			if err := queries.CreateListenTag(ctx, statsstore.CreateListenTagParams{
				ListenID: listenID,
				Tag:      tag,
			}); err != nil {
				return fmt.Errorf("creating listen tag: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

// TopTracks returns the user's tracks played from query.From up to query.To, ranked by
// query.OrderBy. Only listens with media server ids are counted.
//
//nolint:dupl // sqlc generates separate types for each query
func (s *Store) TopTracks(
	ctx context.Context,
	userID int64,
	query stats.Query,
) ([]stats.Track, error) {
	params := statsstore.TopTracksByListenCountParams{
		UserID:   userID,
		FromUnix: query.From.Unix(),
		ToUnix:   query.To.Unix(),
		RowLimit: query.Limit,
	}

	switch query.OrderBy {
	case stats.OrderByListenCount:
		rows, err := s.queries.TopTracksByListenCount(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("ranking tracks by listen count: %w", err)
		}

		tracks := make([]stats.Track, 0, len(rows))
		for _, row := range rows {
			tracks = append(tracks, toTrack(row))
		}

		return tracks, nil
	case stats.OrderByListenedMs:
		rows, err := s.queries.TopTracksByListenedMs(
			ctx,
			statsstore.TopTracksByListenedMsParams(params),
		)
		if err != nil {
			return nil, fmt.Errorf("ranking tracks by listened ms: %w", err)
		}

		tracks := make([]stats.Track, 0, len(rows))
		for _, row := range rows {
			tracks = append(tracks, toTrack(statsstore.TopTracksByListenCountRow(row)))
		}

		return tracks, nil
	}

	return nil, stats.ErrInvalidOrderBy
}

// toTrack converts a row from either tracks query. They select the same columns.
func toTrack(row statsstore.TopTracksByListenCountRow) stats.Track {
	track := stats.Track{
		MediaServerID: row.MediaServerID.String,
		TrackID:       row.MediaServerItemID.String,
		TrackName:     row.TrackName,
		ArtistName:    row.ArtistName,
		ListenCount:   row.ListenCount,
		ListenedMs:    row.ListenedMs,
	}

	if row.ReleaseName.Valid {
		track.AlbumName = new(row.ReleaseName.String)
	}

	return track
}

// TopAlbums returns the user's albums played from query.From up to query.To, ranked by
// query.OrderBy. Only listens with media server and album ids are counted.
//
//nolint:dupl // sqlc generates separate types for each query
func (s *Store) TopAlbums(
	ctx context.Context,
	userID int64,
	query stats.Query,
) ([]stats.Album, error) {
	params := statsstore.TopAlbumsByListenCountParams{
		UserID:   userID,
		FromUnix: query.From.Unix(),
		ToUnix:   query.To.Unix(),
		RowLimit: query.Limit,
	}

	switch query.OrderBy {
	case stats.OrderByListenCount:
		rows, err := s.queries.TopAlbumsByListenCount(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("ranking albums by listen count: %w", err)
		}

		albums := make([]stats.Album, 0, len(rows))
		for _, row := range rows {
			albums = append(albums, toAlbum(row))
		}

		return albums, nil
	case stats.OrderByListenedMs:
		rows, err := s.queries.TopAlbumsByListenedMs(
			ctx,
			statsstore.TopAlbumsByListenedMsParams(params),
		)
		if err != nil {
			return nil, fmt.Errorf("ranking albums by listened ms: %w", err)
		}

		albums := make([]stats.Album, 0, len(rows))
		for _, row := range rows {
			albums = append(albums, toAlbum(statsstore.TopAlbumsByListenCountRow(row)))
		}

		return albums, nil
	}

	return nil, stats.ErrInvalidOrderBy
}

// toAlbum converts a row from either albums query. They select the same columns.
func toAlbum(row statsstore.TopAlbumsByListenCountRow) stats.Album {
	album := stats.Album{
		MediaServerID: row.MediaServerID.String,
		AlbumID:       row.MediaServerAlbumID.String,
		ListenCount:   row.ListenCount,
		ListenedMs:    row.ListenedMs,
	}

	if row.ReleaseName.Valid {
		album.AlbumName = new(row.ReleaseName.String)
	}

	return album
}

// TopArtists returns the user's track artists played from query.From up to query.To, ranked by
// query.OrderBy. Only listens with media server ids are counted, and a listen counts for each
// of its track artists.
//
//nolint:dupl // sqlc generates separate types for each query
func (s *Store) TopArtists(
	ctx context.Context,
	userID int64,
	query stats.Query,
) ([]stats.Artist, error) {
	params := statsstore.TopArtistsByListenCountParams{
		UserID:   userID,
		FromUnix: query.From.Unix(),
		ToUnix:   query.To.Unix(),
		RowLimit: query.Limit,
	}

	switch query.OrderBy {
	case stats.OrderByListenCount:
		rows, err := s.queries.TopArtistsByListenCount(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("ranking artists by listen count: %w", err)
		}

		artists := make([]stats.Artist, 0, len(rows))
		for _, row := range rows {
			artists = append(artists, toArtist(row))
		}

		return artists, nil
	case stats.OrderByListenedMs:
		rows, err := s.queries.TopArtistsByListenedMs(
			ctx,
			statsstore.TopArtistsByListenedMsParams(params),
		)
		if err != nil {
			return nil, fmt.Errorf("ranking artists by listened ms: %w", err)
		}

		artists := make([]stats.Artist, 0, len(rows))
		for _, row := range rows {
			artists = append(artists, toArtist(statsstore.TopArtistsByListenCountRow(row)))
		}

		return artists, nil
	}

	return nil, stats.ErrInvalidOrderBy
}

// toArtist converts a row from either artists query. They select the same columns.
func toArtist(row statsstore.TopArtistsByListenCountRow) stats.Artist {
	return stats.Artist{
		MediaServerID: row.MediaServerID.String,
		ArtistID:      row.ArtistID,
		ListenCount:   row.ListenCount,
		ListenedMs:    row.ListenedMs,
	}
}

// TopPlaylists returns the user's playlists played from query.From up to query.To, ranked by
// query.OrderBy. Only listens with media server and playlist ids are counted.
//
//nolint:dupl // sqlc generates separate types for each query
func (s *Store) TopPlaylists(
	ctx context.Context,
	userID int64,
	query stats.Query,
) ([]stats.Playlist, error) {
	params := statsstore.TopPlaylistsByListenCountParams{
		UserID:   userID,
		FromUnix: query.From.Unix(),
		ToUnix:   query.To.Unix(),
		RowLimit: query.Limit,
	}

	switch query.OrderBy {
	case stats.OrderByListenCount:
		rows, err := s.queries.TopPlaylistsByListenCount(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("ranking playlists by listen count: %w", err)
		}

		playlists := make([]stats.Playlist, 0, len(rows))
		for _, row := range rows {
			playlists = append(playlists, toPlaylist(row))
		}

		return playlists, nil
	case stats.OrderByListenedMs:
		rows, err := s.queries.TopPlaylistsByListenedMs(
			ctx,
			statsstore.TopPlaylistsByListenedMsParams(params),
		)
		if err != nil {
			return nil, fmt.Errorf("ranking playlists by listened ms: %w", err)
		}

		playlists := make([]stats.Playlist, 0, len(rows))
		for _, row := range rows {
			playlists = append(playlists, toPlaylist(statsstore.TopPlaylistsByListenCountRow(row)))
		}

		return playlists, nil
	}

	return nil, stats.ErrInvalidOrderBy
}

// toPlaylist converts a row from either playlists query. They select the same columns.
func toPlaylist(row statsstore.TopPlaylistsByListenCountRow) stats.Playlist {
	return stats.Playlist{
		MediaServerID: row.MediaServerID.String,
		PlaylistID:    row.MediaServerPlaylistID.String,
		ListenCount:   row.ListenCount,
		ListenedMs:    row.ListenedMs,
	}
}

// Listens returns the user's listens from query.From up to query.To in query.OrderBy order.
// Only listens with media server and track ids are returned.
func (s *Store) Listens(
	ctx context.Context,
	userID int64,
	query stats.ListensQuery,
) ([]stats.Listen, error) {
	params := statsstore.ListensNewestFirstParams{
		UserID:   userID,
		FromUnix: query.From.Unix(),
		ToUnix:   query.To.Unix(),
		RowLimit: query.Limit,
	}

	switch query.OrderBy {
	case stats.ListenOrderNewest:
		rows, err := s.queries.ListensNewestFirst(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("listing listens newest first: %w", err)
		}

		return toListens(rows)
	case stats.ListenOrderOldest:
		rows, err := s.queries.ListensOldestFirst(
			ctx,
			statsstore.ListensOldestFirstParams(params),
		)
		if err != nil {
			return nil, fmt.Errorf("listing listens oldest first: %w", err)
		}

		return toListens(rows)
	}

	return nil, stats.ErrInvalidOrderBy
}

// toListens converts the rows of either listens query. They select the same columns.
func toListens[Row statsstore.ListensNewestFirstRow | statsstore.ListensOldestFirstRow](
	rows []Row,
) ([]stats.Listen, error) {
	found := make([]stats.Listen, 0, len(rows))

	for _, each := range rows {
		row := statsstore.ListensNewestFirstRow(each)

		var artistIDs []string
		if err := json.Unmarshal([]byte(row.ArtistIds), &artistIDs); err != nil {
			return nil, fmt.Errorf("reading artist ids: %w", err)
		}

		listen := stats.Listen{
			ListenedAt:    time.Unix(row.ListenedAt, 0).UTC(),
			MediaServerID: row.MediaServerID.String,
			TrackID:       row.MediaServerItemID.String,
			TrackName:     row.TrackName,
			ArtistName:    row.ArtistName,
			ArtistIDs:     artistIDs,
		}

		if row.MediaServerAlbumID.Valid {
			listen.AlbumID = new(row.MediaServerAlbumID.String)
		}

		if row.ReleaseName.Valid {
			listen.AlbumName = new(row.ReleaseName.String)
		}

		if row.MediaServerPlaylistID.Valid {
			listen.PlaylistID = new(row.MediaServerPlaylistID.String)
		}

		if row.DurationPlayedMs.Valid {
			listen.ListenedMs = new(row.DurationPlayedMs.Int64)
		}

		found = append(found, listen)
	}

	return found, nil
}

// nullString stores an empty string, which means the key wasn't sent, as NULL.
func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

// nullInt64 stores a zero, which means the key wasn't sent, as NULL.
func nullInt64(i int64) sql.NullInt64 {
	return sql.NullInt64{Int64: i, Valid: i != 0}
}
