package stats

import "context"

// Repository reads ranked items from the user's listens.
type Repository interface {
	// TopTracks returns the user's tracks played in the query's window, ranked by
	// query.OrderBy, counting only listens with media server ids.
	TopTracks(ctx context.Context, userID int64, query Query) ([]Track, error)
}
