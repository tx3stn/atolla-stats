package tokens

import "context"

// Repository stores users and their token hashes.
type Repository interface {
	// StoreToken creates the user if missing and stores the token hash, in one transaction.
	StoreToken(ctx context.Context, username string, deviceName string, hash []byte) error
	// TokenForHash returns the token with that hash and the user it was issued to, or
	// ErrUnknownToken if no token has that hash.
	TokenForHash(ctx context.Context, hash []byte) (Verified, error)
}
