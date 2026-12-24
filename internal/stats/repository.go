package stats

import "context"

// Repository reads ranked items from the user's listens.
type Repository interface {
	// TopAlbums returns the user's albums played in the query's window, ranked by
	// query.OrderBy, counting only listens with media server and album ids.
	TopAlbums(ctx context.Context, userID int64, query Query) ([]Album, error)
	// TopArtists returns the user's track artists played in the query's window, ranked by
	// query.OrderBy, counting only listens with media server ids.
	TopArtists(ctx context.Context, userID int64, query Query) ([]Artist, error)
	// TopPlaylists returns the user's playlists played in the query's window, ranked by
	// query.OrderBy, counting only listens with media server and playlist ids.
	TopPlaylists(ctx context.Context, userID int64, query Query) ([]Playlist, error)
	// TopTracks returns the user's tracks played in the query's window, ranked by
	// query.OrderBy, counting only listens with media server ids.
	TopTracks(ctx context.Context, userID int64, query Query) ([]Track, error)
}
