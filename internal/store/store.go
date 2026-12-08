// Package store keeps users and tokens in SQLite.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
	"github.com/pressly/goose/v3"

	"github.com/tx3stn/atolla-stats/internal/store/sqlite"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Store implements tokens.Repository.
type Store struct {
	db      *sql.DB
	queries *sqlite.Queries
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

	return &Store{db: db, queries: sqlite.New(db)}, nil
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
		sqlite.CreateUserParams{Username: username, CreatedAt: now},
	); err != nil {
		return fmt.Errorf("creating user: %w", err)
	}

	userID, err := queries.GetUserID(ctx, username)
	if err != nil {
		return fmt.Errorf("getting user id: %w", err)
	}

	if err := queries.CreateToken(ctx, sqlite.CreateTokenParams{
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

// UsernameForTokenHash returns the username the token hash was issued to, or
// tokens.ErrUnknownToken if no token has that hash.
func (s *Store) UsernameForTokenHash(ctx context.Context, hash []byte) (string, error) {
	username, err := s.queries.GetUsernameByTokenHash(ctx, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", tokens.ErrUnknownToken
	}

	if err != nil {
		return "", fmt.Errorf("getting username: %w", err)
	}

	return username, nil
}
