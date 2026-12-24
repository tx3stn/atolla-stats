// Package stats ranks a user's most played items from their listens.
package stats

import (
	"context"
	"fmt"
	"time"
)

// OrderBy is what ranks the items.
type OrderBy string

// The rankings: by number of listens, or by played time.
const (
	OrderByListenCount OrderBy = "listenCount"
	OrderByListenedMs  OrderBy = "listenedMs"
)

const maxLimit = 100

// Query is the window of listens to rank, how to rank them and how many items to return.
// From is included and To is excluded.
type Query struct {
	From    time.Time
	To      time.Time
	Limit   int64
	OrderBy OrderBy
}

// Track is a track and how much it was played in the window. AlbumName is nil when the
// track's latest listen had no release name.
type Track struct {
	MediaServerID string
	TrackID       string
	TrackName     string
	ArtistName    string
	AlbumName     *string
	ListenCount   int64
	ListenedMs    int64
}

// Album is an album and how much its tracks were played in the window. AlbumName is nil when
// the album's latest listen had no release name.
type Album struct {
	MediaServerID string
	AlbumID       string
	AlbumName     *string
	ListenCount   int64
	ListenedMs    int64
}

// Artist is a track artist and how much their tracks were played in the window. A listen with
// two artists counts in full for each.
type Artist struct {
	MediaServerID string
	ArtistID      string
	ListenCount   int64
	ListenedMs    int64
}

// Playlist is a playlist and how much was played from it in the window.
type Playlist struct {
	MediaServerID string
	PlaylistID    string
	ListenCount   int64
	ListenedMs    int64
}

// Service ranks listens.
type Service struct {
	repo Repository
}

// NewService returns a Service that reads listens from repo.
func NewService(repo Repository) Service {
	return Service{repo: repo}
}

// TopTracks returns the user's most played tracks in the query's window.
func (s Service) TopTracks(ctx context.Context, userID int64, query Query) ([]Track, error) {
	if err := validate(query); err != nil {
		return nil, err
	}

	tracks, err := s.repo.TopTracks(ctx, userID, query)
	if err != nil {
		return nil, fmt.Errorf("ranking tracks: %w", err)
	}

	return tracks, nil
}

// TopAlbums returns the user's most played albums in the query's window.
func (s Service) TopAlbums(ctx context.Context, userID int64, query Query) ([]Album, error) {
	if err := validate(query); err != nil {
		return nil, err
	}

	albums, err := s.repo.TopAlbums(ctx, userID, query)
	if err != nil {
		return nil, fmt.Errorf("ranking albums: %w", err)
	}

	return albums, nil
}

// TopArtists returns the user's most played track artists in the query's window.
func (s Service) TopArtists(ctx context.Context, userID int64, query Query) ([]Artist, error) {
	if err := validate(query); err != nil {
		return nil, err
	}

	artists, err := s.repo.TopArtists(ctx, userID, query)
	if err != nil {
		return nil, fmt.Errorf("ranking artists: %w", err)
	}

	return artists, nil
}

// TopPlaylists returns the user's most played playlists in the query's window.
func (s Service) TopPlaylists(
	ctx context.Context,
	userID int64,
	query Query,
) ([]Playlist, error) {
	if err := validate(query); err != nil {
		return nil, err
	}

	playlists, err := s.repo.TopPlaylists(ctx, userID, query)
	if err != nil {
		return nil, fmt.Errorf("ranking playlists: %w", err)
	}

	return playlists, nil
}

func validate(query Query) error {
	switch {
	case !query.From.Before(query.To):
		return ErrInvalidRange
	case query.Limit < 1 || query.Limit > maxLimit:
		return ErrInvalidLimit
	case query.OrderBy != OrderByListenCount && query.OrderBy != OrderByListenedMs:
		return ErrInvalidOrderBy
	}

	return nil
}
