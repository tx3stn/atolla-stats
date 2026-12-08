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

// Repository stores users and their token hashes.
type Repository interface {
	// StoreToken creates the user if missing and stores the token hash, in one transaction.
	StoreToken(ctx context.Context, username string, deviceName string, hash []byte) error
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
