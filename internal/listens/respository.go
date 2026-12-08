package listens

import "context"

// Repository stores listens.
type Repository interface {
	// StoreListens stores the records in one transaction, skipping any that duplicate a
	// stored listen.
	StoreListens(ctx context.Context, userID, tokenID int64, records []Record) error
}
