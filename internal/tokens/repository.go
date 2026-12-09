package tokens

import "context"

// Repository stores users and their token hashes.
type Repository interface {
	// StoreToken creates the user if missing and stores the token hash, in one transaction.
	StoreToken(ctx context.Context, username string, deviceName string, hash []byte) error
	// TokenForHash returns the token with that hash and the user it was issued to, or
	// ErrUnknownToken if no token has that hash.
	TokenForHash(ctx context.Context, hash []byte) (Verified, error)
	// ListTokens returns every token, ordered by id.
	ListTokens(ctx context.Context) ([]Token, error)
	// DeleteToken deletes the token, or returns ErrTokenNotFound if no token has that id.
	DeleteToken(ctx context.Context, tokenID int64) error
	// TouchToken sets the token's last used time to now.
	TouchToken(ctx context.Context, tokenID int64) error
}
