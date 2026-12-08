package store_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/listens"
	"github.com/tx3stn/atolla-stats/internal/store"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

type storedToken struct {
	username   string
	deviceName string
	hash       []byte
}

func TestStoreToken(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		tokens []storedToken
	}{
		"StoresTokenWhenUserIsNew": {
			tokens: []storedToken{
				{username: "test-user", deviceName: "test-device", hash: []byte("hash-1")},
			},
		},
		"ReusesUserWhenUserExists": {
			tokens: []storedToken{
				{username: "test-user", deviceName: "test-device", hash: []byte("hash-1")},
				{username: "test-user", deviceName: "Test User's Phone", hash: []byte("hash-2")},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "test.db")

			s, err := store.Open(t.Context(), path)
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			for _, token := range tc.tokens {
				require.NoError(
					t,
					s.StoreToken(t.Context(), token.username, token.deviceName, token.hash),
				)
			}

			assert.Equal(t, tc.tokens, readTokens(t, path))
		})
	}
}

func TestTokenForHash(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		hash          []byte
		expected      tokens.Verified
		expectedError error
	}{
		"ReturnsTokenWhenHashStored": {
			hash:     []byte("hash-1"),
			expected: tokens.Verified{TokenID: 1, UserID: 1, Username: "test-user"},
		},
		"ReturnsErrorWhenHashUnknown": {
			hash:          []byte("hash-2"),
			expectedError: tokens.ErrUnknownToken,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			require.NoError(
				t,
				s.StoreToken(t.Context(), "test-user", "test-device", []byte("hash-1")),
			)

			actual, err := s.TokenForHash(t.Context(), tc.hash)
			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

type storedListen struct {
	userID         int64
	tokenID        sql.NullInt64
	listenedAt     int64
	artistName     string
	trackName      string
	releaseName    sql.NullString
	additionalInfo sql.NullString
	dedupeKey      string
}

func TestStoreListens(t *testing.T) {
	t.Parallel()

	full := listens.Record{
		ListenedAt:     1765195200,
		ArtistName:     "Test Artist",
		TrackName:      "Test Track",
		ReleaseName:    "Test Release",
		AdditionalInfo: map[string]any{"submission_client": "test-client", "tracknumber": 3.0},
		DedupeKey:      "name:test artist␟test track",
	}
	minimal := listens.Record{
		ListenedAt: 1765195201,
		ArtistName: "Other Artist",
		TrackName:  "Other Track",
		DedupeKey:  "name:other artist␟other track",
	}
	storedFull := storedListen{
		userID:      1,
		tokenID:     sql.NullInt64{Int64: 1, Valid: true},
		listenedAt:  1765195200,
		artistName:  "Test Artist",
		trackName:   "Test Track",
		releaseName: sql.NullString{String: "Test Release", Valid: true},
		additionalInfo: sql.NullString{
			String: `{"submission_client":"test-client","tracknumber":3}`,
			Valid:  true,
		},
		dedupeKey: "name:test artist␟test track",
	}
	storedMinimal := storedListen{
		userID:     1,
		tokenID:    sql.NullInt64{Int64: 1, Valid: true},
		listenedAt: 1765195201,
		artistName: "Other Artist",
		trackName:  "Other Track",
		dedupeKey:  "name:other artist␟other track",
	}

	testCases := map[string]struct {
		batches  [][]listens.Record
		expected []storedListen
	}{
		"StoresEveryRecordInBatch": {
			batches:  [][]listens.Record{{full, minimal}},
			expected: []storedListen{storedFull, storedMinimal},
		},
		"SkipsRecordWhenDuplicatedInBatch": {
			batches:  [][]listens.Record{{full, full}},
			expected: []storedListen{storedFull},
		},
		"SkipsRecordWhenAlreadyStored": {
			batches:  [][]listens.Record{{full}, {full, minimal}},
			expected: []storedListen{storedFull, storedMinimal},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "test.db")

			s, err := store.Open(t.Context(), path)
			require.NoError(t, err)
			t.Cleanup(func() { _ = s.Close() })

			require.NoError(
				t,
				s.StoreToken(t.Context(), "test-user", "test-device", []byte("hash-1")),
			)

			verified, err := s.TokenForHash(t.Context(), []byte("hash-1"))
			require.NoError(t, err)

			for _, batch := range tc.batches {
				require.NoError(
					t,
					s.StoreListens(t.Context(), verified.UserID, verified.TokenID, batch),
				)
			}

			assert.Equal(t, tc.expected, readListens(t, path))
		})
	}
}

func readListens(t *testing.T, path string) []storedListen {
	t.Helper()

	db, err := sql.Open("sqlite3", path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	rows, err := db.QueryContext(t.Context(), `
		SELECT user_id, token_id, listened_at, artist_name, track_name, release_name,
			additional_info, dedupe_key
		FROM listens
		ORDER BY id`)
	require.NoError(t, err)
	t.Cleanup(func() { _ = rows.Close() })

	var stored []storedListen

	for rows.Next() {
		var listen storedListen
		require.NoError(t, rows.Scan(
			&listen.userID,
			&listen.tokenID,
			&listen.listenedAt,
			&listen.artistName,
			&listen.trackName,
			&listen.releaseName,
			&listen.additionalInfo,
			&listen.dedupeKey,
		))
		stored = append(stored, listen)
	}

	require.NoError(t, rows.Err())

	return stored
}

func readTokens(t *testing.T, path string) []storedToken {
	t.Helper()

	db, err := sql.Open("sqlite3", path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	rows, err := db.QueryContext(t.Context(), `
		SELECT u.username, t.device_name, t.hash
		FROM tokens t JOIN users u ON u.id = t.user_id
		ORDER BY t.id`)
	require.NoError(t, err)
	t.Cleanup(func() { _ = rows.Close() })

	var tokens []storedToken

	for rows.Next() {
		var token storedToken
		require.NoError(t, rows.Scan(&token.username, &token.deviceName, &token.hash))
		tokens = append(tokens, token)
	}

	require.NoError(t, rows.Err())

	return tokens
}
