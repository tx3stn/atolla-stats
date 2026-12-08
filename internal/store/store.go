// Package store keeps users, tokens and listens in SQLite.
package store

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
	"github.com/pressly/goose/v3"

	"github.com/tx3stn/atolla-stats/internal/listens"
	"github.com/tx3stn/atolla-stats/internal/store/sqlite"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Store implements tokens.Repository and listens.Repository.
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

// TokenForHash returns the token with that hash and the user it was issued to, or
// tokens.ErrUnknownToken if no token has that hash.
func (s *Store) TokenForHash(ctx context.Context, hash []byte) (tokens.Verified, error) {
	row, err := s.queries.GetTokenByHash(ctx, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return tokens.Verified{}, tokens.ErrUnknownToken
	}

	if err != nil {
		return tokens.Verified{}, fmt.Errorf("getting token: %w", err)
	}

	return tokens.Verified{TokenID: row.TokenID, UserID: row.UserID, Username: row.Username}, nil
}

// StoreListens stores the records in one transaction, skipping any that duplicate a stored
// listen.
func (s *Store) StoreListens(
	ctx context.Context,
	userID, tokenID int64,
	records []listens.Record,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	queries := s.queries.WithTx(tx)
	receivedAt := time.Now().Unix()

	for _, record := range records {
		var additionalInfo sql.NullString

		if record.AdditionalInfo != nil {
			raw, err := json.Marshal(record.AdditionalInfo, json.Deterministic(true))
			if err != nil {
				return fmt.Errorf("encoding additional_info: %w", err)
			}

			additionalInfo = sql.NullString{String: string(raw), Valid: true}
		}

		if err := queries.CreateListen(ctx, sqlite.CreateListenParams{
			UserID:     userID,
			TokenID:    sql.NullInt64{Int64: tokenID, Valid: true},
			ListenedAt: record.ListenedAt,
			ReceivedAt: receivedAt,
			ArtistName: record.ArtistName,
			TrackName:  record.TrackName,
			ReleaseName: sql.NullString{
				String: record.ReleaseName,
				Valid:  record.ReleaseName != "",
			},
			AdditionalInfo: additionalInfo,
			DedupeKey:      record.DedupeKey,
		}); err != nil {
			return fmt.Errorf("creating listen: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}
