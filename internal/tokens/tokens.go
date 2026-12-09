// Package tokens issues device tokens to users.
package tokens

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const tokenBytes = 32

var (
	usernamePattern   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	deviceNamePattern = regexp.MustCompile(`^[A-Za-z0-9._' -]{1,64}$`)
)

// Issued is a newly issued token and who it was issued to.
type Issued struct {
	Username   string
	DeviceName string
	Token      string
}

// Verified is a stored token and the user it was issued to.
type Verified struct {
	TokenID  int64
	UserID   int64
	Username string
}

// Token is a stored token's details, without the token or its hash. LastUsedAt is nil
// until the token's first use.
type Token struct {
	ID         int64
	Username   string
	DeviceName string
	CreatedAt  time.Time
	LastUsedAt *time.Time
}

// Service issues tokens.
type Service struct {
	repo Repository
}

// NewService returns a Service that stores tokens in repo.
func NewService(repo Repository) Service {
	return Service{repo: repo}
}

// Issue creates a token for the user's device, creating the user if missing. Only the
// token's SHA-256 hash is stored, so the returned token can't be recovered later.
func (s Service) Issue(ctx context.Context, username, deviceName string) (Issued, error) {
	if !usernamePattern.MatchString(username) {
		return Issued{}, ErrInvalidUsername
	}

	username = strings.ToLower(username)

	if !deviceNamePattern.MatchString(deviceName) {
		return Issued{}, ErrInvalidDeviceName
	}

	random := make([]byte, tokenBytes)
	_, _ = rand.Read(random) // never returns an error, see the crypto/rand docs
	token := hex.EncodeToString(random)
	hash := sha256.Sum256([]byte(token))

	if err := s.repo.StoreToken(ctx, username, deviceName, hash[:]); err != nil {
		return Issued{}, fmt.Errorf("storing token: %w", err)
	}

	return Issued{Username: username, DeviceName: deviceName, Token: token}, nil
}

// Verify returns the stored token and the user it was issued to. It returns ErrMissingToken
// for an empty token and ErrUnknownToken for a token that was never issued.
func (s Service) Verify(ctx context.Context, token string) (Verified, error) {
	if token == "" {
		return Verified{}, ErrMissingToken
	}

	hash := sha256.Sum256([]byte(token))

	verified, err := s.repo.TokenForHash(ctx, hash[:])
	if err != nil {
		return Verified{}, fmt.Errorf("looking up token: %w", err)
	}

	return verified, nil
}

// List returns every token, ordered by id.
func (s Service) List(ctx context.Context) ([]Token, error) {
	list, err := s.repo.ListTokens(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing tokens: %w", err)
	}

	return list, nil
}

// Revoke deletes the token. The listens it sent are kept. It returns ErrTokenNotFound if
// no token has that id.
func (s Service) Revoke(ctx context.Context, tokenID int64) error {
	if err := s.repo.DeleteToken(ctx, tokenID); err != nil {
		return fmt.Errorf("deleting token: %w", err)
	}

	return nil
}

// TouchToken records that the token was just used.
func (s Service) TouchToken(ctx context.Context, tokenID int64) error {
	if err := s.repo.TouchToken(ctx, tokenID); err != nil {
		return fmt.Errorf("touching token: %w", err)
	}

	return nil
}
