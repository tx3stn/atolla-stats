package store_test

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/listens"
	"github.com/tx3stn/atolla-stats/internal/store"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

type storedToken struct {
	username   string
	deviceName string
	hash       []byte
}

func TestStoreToken(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		tokens []storedToken
	}{
		"StoresTokenWhenUserIsNew": {
			tokens: []storedToken{
				{username: "test-user", deviceName: "test-device", hash: []byte("hash-1")},
			},
		},
		"ReusesUserWhenUserExists": {
			tokens: []storedToken{
				{username: "test-user", deviceName: "test-device", hash: []byte("hash-1")},
				{username: "test-user", deviceName: "Test User's Phone", hash: []byte("hash-2")},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "test.db")

			s, err := store.Open(t.Context(), path)
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			for _, token := range tc.tokens {
				require.NoError(
					t,
					s.StoreToken(t.Context(), token.username, token.deviceName, token.hash),
				)
			}

			assert.Equal(t, tc.tokens, readTokens(t, path))
		})
	}
}

func TestTokenForHash(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		hash          []byte
		expected      tokens.Verified
		expectedError error
	}{
		"ReturnsTokenWhenHashStored": {
			hash:     []byte("hash-1"),
			expected: tokens.Verified{TokenID: 1, UserID: 1, Username: "test-user"},
		},
		"ReturnsErrorWhenHashUnknown": {
			hash:          []byte("hash-2"),
			expectedError: tokens.ErrUnknownToken,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			require.NoError(
				t,
				s.StoreToken(t.Context(), "test-user", "test-device", []byte("hash-1")),
			)

			actual, err := s.TokenForHash(t.Context(), tc.hash)
			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestListTokens(t *testing.T) {
	t.Parallel()

	s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })

	empty, err := s.ListTokens(t.Context())
	require.NoError(t, err)
	assert.Empty(t, empty)

	before := time.Now().Truncate(time.Second)

	require.NoError(t, s.StoreToken(t.Context(), "test-user", "test-device", []byte("hash-1")))
	require.NoError(t, s.StoreToken(t.Context(), "test-user", "other-device", []byte("hash-2")))
	require.NoError(t, s.TouchToken(t.Context(), 1))

	after := time.Now()

	actual, err := s.ListTokens(t.Context())
	require.NoError(t, err)
	require.Len(t, actual, 2)

	assert.Equal(t, int64(1), actual[0].ID)
	assert.Equal(t, "test-user", actual[0].Username)
	assert.Equal(t, "test-device", actual[0].DeviceName)
	assert.WithinRange(t, actual[0].CreatedAt, before, after)
	assert.Equal(t, time.UTC, actual[0].CreatedAt.Location())
	require.NotNil(t, actual[0].LastUsedAt)
	assert.WithinRange(t, *actual[0].LastUsedAt, before, after)

	assert.Equal(t, int64(2), actual[1].ID)
	assert.Equal(t, "other-device", actual[1].DeviceName)
	assert.Nil(t, actual[1].LastUsedAt)
}

func TestTouchToken(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		tokenID         int64
		expectedTouched bool
	}{
		"SetsLastUsedAtWhenTokenStored": {
			tokenID:         1,
			expectedTouched: true,
		},
		"IgnoresUnknownToken": {
			tokenID: 2,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			require.NoError(
				t,
				s.StoreToken(t.Context(), "test-user", "test-device", []byte("hash-1")),
			)
			require.NoError(t, s.TouchToken(t.Context(), tc.tokenID))

			actual, err := s.ListTokens(t.Context())
			require.NoError(t, err)
			require.Len(t, actual, 1)
			assert.Equal(t, tc.expectedTouched, actual[0].LastUsedAt != nil)
		})
	}
}

func TestDeleteToken(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		tokenID               int64
		expectedError         error
		expectedTokenIDs      []int64
		expectedListenTokenID sql.NullInt64
	}{
		"DeletesTokenAndKeepsItsListens": {
			tokenID:          1,
			expectedTokenIDs: []int64{2},
		},
		"ReturnsErrorWhenTokenUnknown": {
			tokenID:               3,
			expectedError:         tokens.ErrTokenNotFound,
			expectedTokenIDs:      []int64{1, 2},
			expectedListenTokenID: sql.NullInt64{Int64: 1, Valid: true},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "test.db")

			s, err := store.Open(t.Context(), path)
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			require.NoError(
				t,
				s.StoreToken(t.Context(), "test-user", "test-device", []byte("hash-1")),
			)
			require.NoError(
				t,
				s.StoreToken(t.Context(), "test-user", "other-device", []byte("hash-2")),
			)
			require.NoError(t, s.StoreListens(t.Context(), 1, 1, []listens.Record{{
				ListenedAt: 1765195200,
				ArtistName: "Test Artist",
				TrackName:  "Test Track",
				DedupeKey:  "name:test artist␟test track",
			}}))

			err = s.DeleteToken(t.Context(), tc.tokenID)
			require.ErrorIs(t, err, tc.expectedError)

			remaining, err := s.ListTokens(t.Context())
			require.NoError(t, err)

			remainingIDs := make([]int64, 0, len(remaining))
			for _, token := range remaining {
				remainingIDs = append(remainingIDs, token.ID)
			}

			assert.Equal(t, tc.expectedTokenIDs, remainingIDs)

			stored := readListens(t, path)
			require.Len(t, stored, 1)
			assert.Equal(t, tc.expectedListenTokenID, stored[0].tokenID)
		})
	}
}

type storedListen struct {
	userID                  int64
	tokenID                 sql.NullInt64
	listenedAt              int64
	artistName              string
	trackName               string
	releaseName             sql.NullString
	durationMs              sql.NullInt64
	durationPlayedMs        sql.NullInt64
	recordingMBID           sql.NullString
	releaseMBID             sql.NullString
	releaseGroupMBID        sql.NullString
	mediaServer             sql.NullString
	mediaServerID           sql.NullString
	mediaServerItemID       sql.NullString
	mediaServerAlbumID      sql.NullString
	mediaServerPlaylistID   sql.NullString
	submissionClient        sql.NullString
	submissionClientVersion sql.NullString
	additionalInfo          sql.NullString
	dedupeKey               string
}

type storedArtist struct {
	listenID int64
	kind     string
	artistID string
}

type storedTag struct {
	listenID int64
	tag      string
}

func TestStoreListens(t *testing.T) {
	t.Parallel()

	const mbid = "0f4b7c2e-1a3d-4e5f-8a9b-0c1d2e3f4a5b"

	full := listens.Record{
		ListenedAt:              1765195200,
		ArtistName:              "Test Artist",
		TrackName:               "Test Track",
		ReleaseName:             "Test Release",
		DurationMs:              215000,
		DurationPlayedMs:        200000,
		RecordingMBID:           mbid,
		ReleaseMBID:             mbid,
		ReleaseGroupMBID:        mbid,
		SubmissionClient:        "atolla",
		SubmissionClientVersion: "1.0.0",
		MediaServer:             "jellyfin",
		MediaServerID:           "test-server",
		MediaServerItemID:       "test-item",
		MediaServerAlbumID:      "test-album",
		MediaServerPlaylistID:   "test-playlist",
		Artists: []listens.Artist{
			{Kind: listens.ArtistKindMediaServer, ID: "test-artist"},
			{Kind: listens.ArtistKindMediaServer, ID: "test-artist"},
			{Kind: listens.ArtistKindMusicBrainz, ID: mbid},
		},
		Tags:           []string{"rock", "rock", "indie"},
		AdditionalInfo: []byte(`{"media_server":"jellyfin","tracknumber":3}`),
		DedupeKey:      "ms:test-server:test-item",
	}
	minimal := listens.Record{
		ListenedAt: 1765195201,
		ArtistName: "Other Artist",
		TrackName:  "Other Track",
		DedupeKey:  "name:other artist␟other track",
	}
	storedFull := storedListen{
		userID:                  1,
		tokenID:                 sql.NullInt64{Int64: 1, Valid: true},
		listenedAt:              1765195200,
		artistName:              "Test Artist",
		trackName:               "Test Track",
		releaseName:             sql.NullString{String: "Test Release", Valid: true},
		durationMs:              sql.NullInt64{Int64: 215000, Valid: true},
		durationPlayedMs:        sql.NullInt64{Int64: 200000, Valid: true},
		recordingMBID:           sql.NullString{String: mbid, Valid: true},
		releaseMBID:             sql.NullString{String: mbid, Valid: true},
		releaseGroupMBID:        sql.NullString{String: mbid, Valid: true},
		mediaServer:             sql.NullString{String: "jellyfin", Valid: true},
		mediaServerID:           sql.NullString{String: "test-server", Valid: true},
		mediaServerItemID:       sql.NullString{String: "test-item", Valid: true},
		mediaServerAlbumID:      sql.NullString{String: "test-album", Valid: true},
		mediaServerPlaylistID:   sql.NullString{String: "test-playlist", Valid: true},
		submissionClient:        sql.NullString{String: "atolla", Valid: true},
		submissionClientVersion: sql.NullString{String: "1.0.0", Valid: true},
		additionalInfo: sql.NullString{
			String: `{"media_server":"jellyfin","tracknumber":3}`,
			Valid:  true,
		},
		dedupeKey: "ms:test-server:test-item",
	}
	storedMinimal := storedListen{
		userID:     1,
		tokenID:    sql.NullInt64{Int64: 1, Valid: true},
		listenedAt: 1765195201,
		artistName: "Other Artist",
		trackName:  "Other Track",
		dedupeKey:  "name:other artist␟other track",
	}
	fullArtists := []storedArtist{
		{listenID: 1, kind: "media_server", artistID: "test-artist"},
		{listenID: 1, kind: "musicbrainz", artistID: mbid},
	}
	fullTags := []storedTag{
		{listenID: 1, tag: "indie"},
		{listenID: 1, tag: "rock"},
	}

	testCases := map[string]struct {
		batches         [][]listens.Record
		expectedListens []storedListen
		expectedArtists []storedArtist
		expectedTags    []storedTag
	}{
		"StoresEveryRecordInBatch": {
			batches:         [][]listens.Record{{full, minimal}},
			expectedListens: []storedListen{storedFull, storedMinimal},
			expectedArtists: fullArtists,
			expectedTags:    fullTags,
		},
		"SkipsRecordAndChildRowsWhenDuplicatedInBatch": {
			batches:         [][]listens.Record{{full, full}},
			expectedListens: []storedListen{storedFull},
			expectedArtists: fullArtists,
			expectedTags:    fullTags,
		},
		"SkipsRecordAndChildRowsWhenAlreadyStored": {
			batches:         [][]listens.Record{{full}, {full, minimal}},
			expectedListens: []storedListen{storedFull, storedMinimal},
			expectedArtists: fullArtists,
			expectedTags:    fullTags,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "test.db")

			s, err := store.Open(t.Context(), path)
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			require.NoError(
				t,
				s.StoreToken(t.Context(), "test-user", "test-device", []byte("hash-1")),
			)

			verified, err := s.TokenForHash(t.Context(), []byte("hash-1"))
			require.NoError(t, err)

			for _, batch := range tc.batches {
				require.NoError(
					t,
					s.StoreListens(t.Context(), verified.UserID, verified.TokenID, batch),
				)
			}

			assert.Equal(t, tc.expectedListens, readListens(t, path))
			assert.Equal(t, tc.expectedArtists, readListenArtists(t, path))
			assert.Equal(t, tc.expectedTags, readListenTags(t, path))
		})
	}
}

func readListens(t *testing.T, path string) []storedListen {
	t.Helper()

	db, err := sql.Open("sqlite3", path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	rows, err := db.QueryContext(t.Context(), `
		SELECT user_id, token_id, listened_at, artist_name, track_name, release_name,
			duration_ms, duration_played_ms, recording_mbid, release_mbid, release_group_mbid,
			media_server, media_server_id, media_server_item_id, media_server_album_id,
			media_server_playlist_id, submission_client, submission_client_version,
			additional_info, dedupe_key
		FROM listens
		ORDER BY id`)
	require.NoError(t, err)
	t.Cleanup(func() { _ = rows.Close() })

	var stored []storedListen

	for rows.Next() {
		var listen storedListen
		require.NoError(t, rows.Scan(
			&listen.userID,
			&listen.tokenID,
			&listen.listenedAt,
			&listen.artistName,
			&listen.trackName,
			&listen.releaseName,
			&listen.durationMs,
			&listen.durationPlayedMs,
			&listen.recordingMBID,
			&listen.releaseMBID,
			&listen.releaseGroupMBID,
			&listen.mediaServer,
			&listen.mediaServerID,
			&listen.mediaServerItemID,
			&listen.mediaServerAlbumID,
			&listen.mediaServerPlaylistID,
			&listen.submissionClient,
			&listen.submissionClientVersion,
			&listen.additionalInfo,
			&listen.dedupeKey,
		))
		stored = append(stored, listen)
	}

	require.NoError(t, rows.Err())

	return stored
}

func readListenArtists(t *testing.T, path string) []storedArtist {
	t.Helper()

	db, err := sql.Open("sqlite3", path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	rows, err := db.QueryContext(t.Context(), `
		SELECT listen_id, kind, artist_id
		FROM listen_artists
		ORDER BY listen_id, kind, artist_id`)
	require.NoError(t, err)
	t.Cleanup(func() { _ = rows.Close() })

	var stored []storedArtist

	for rows.Next() {
		var artist storedArtist
		require.NoError(t, rows.Scan(&artist.listenID, &artist.kind, &artist.artistID))
		stored = append(stored, artist)
	}

	require.NoError(t, rows.Err())

	return stored
}

func readListenTags(t *testing.T, path string) []storedTag {
	t.Helper()

	db, err := sql.Open("sqlite3", path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	rows, err := db.QueryContext(t.Context(), `
		SELECT listen_id, tag
		FROM listen_tags
		ORDER BY listen_id, tag`)
	require.NoError(t, err)
	t.Cleanup(func() { _ = rows.Close() })

	var stored []storedTag

	for rows.Next() {
		var tag storedTag
		require.NoError(t, rows.Scan(&tag.listenID, &tag.tag))
		stored = append(stored, tag)
	}

	require.NoError(t, rows.Err())

	return stored
}

func readTokens(t *testing.T, path string) []storedToken {
	t.Helper()

	db, err := sql.Open("sqlite3", path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	rows, err := db.QueryContext(t.Context(), `
		SELECT u.username, t.device_name, t.hash
		FROM tokens t JOIN users u ON u.id = t.user_id
		ORDER BY t.id`)
	require.NoError(t, err)
	t.Cleanup(func() { _ = rows.Close() })

	var tokens []storedToken

	for rows.Next() {
		var token storedToken
		require.NoError(t, rows.Scan(&token.username, &token.deviceName, &token.hash))
		tokens = append(tokens, token)
	}

	require.NoError(t, rows.Err())

	return tokens
}
