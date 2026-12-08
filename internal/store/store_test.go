package store_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/store"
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
