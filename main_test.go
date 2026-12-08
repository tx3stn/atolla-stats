package main_test

import (
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/api"
	"github.com/tx3stn/atolla-stats/internal/store"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

const adminToken = "0123456789abcdef0123456789abcdef"

func TestEndpoints(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		method              string
		path                string
		auth                string
		body                string
		expectedStatus      int
		expectedContentType string
	}{
		"HealthzReturnsOK": {
			method:              http.MethodGet,
			path:                "/healthz",
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"TokensReturnsCreatedWhenValid": {
			method:              http.MethodPost,
			path:                "/tokens",
			auth:                "Token " + adminToken,
			body:                `{"username":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusCreated,
			expectedContentType: "application/json",
		},
		"TokensReturnsUsernameLowercased": {
			method:              http.MethodPost,
			path:                "/tokens",
			auth:                "Token " + adminToken,
			body:                `{"username":"Test-User","deviceName":"test-device"}`,
			expectedStatus:      http.StatusCreated,
			expectedContentType: "application/json",
		},
		"TokensReturnsCreatedWhenSchemeLowercase": {
			method:              http.MethodPost,
			path:                "/tokens",
			auth:                "token " + adminToken,
			body:                `{"username":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusCreated,
			expectedContentType: "application/json",
		},
		"TokensReturnsInvalidUsernameWhenUsernameInvalid": {
			method:              http.MethodPost,
			path:                "/tokens",
			auth:                "Token " + adminToken,
			body:                `{"username":"test user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"TokensReturnsInvalidDeviceNameWhenDeviceNameInvalid": {
			method:              http.MethodPost,
			path:                "/tokens",
			auth:                "Token " + adminToken,
			body:                `{"username":"test-user","deviceName":"test/device"}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"TokensReturnsInvalidTokenWhenTokenMissing": {
			method:              http.MethodPost,
			path:                "/tokens",
			body:                `{"username":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"TokensReturnsInvalidTokenWhenTokenWrong": {
			method:              http.MethodPost,
			path:                "/tokens",
			auth:                "Token wrong",
			body:                `{"username":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"TokensReturnsInvalidTokenWhenSchemeWrong": {
			method:              http.MethodPost,
			path:                "/tokens",
			auth:                "Bearer " + adminToken,
			body:                `{"username":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"TokensReturnsMalformedBodyWhenBodyMalformed": {
			method:              http.MethodPost,
			path:                "/tokens",
			auth:                "Token " + adminToken,
			body:                "{",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
			require.NoError(t, err)
			t.Cleanup(func() { _ = db.Close() })

			srv := httptest.NewServer(
				api.NewHandler(slog.New(slog.DiscardHandler), adminToken, tokens.NewService(db)),
			)
			t.Cleanup(srv.Close)

			req, err := http.NewRequestWithContext(
				t.Context(),
				tc.method,
				srv.URL+tc.path,
				strings.NewReader(tc.body),
			)
			require.NoError(t, err)

			if tc.auth != "" {
				req.Header.Set("Authorization", tc.auth)
			}

			resp, err := srv.Client().Do(req)
			require.NoError(t, err)

			defer func() { _ = resp.Body.Close() }()

			assert.Equal(t, tc.expectedStatus, resp.StatusCode)
			assert.Equal(t, tc.expectedContentType, resp.Header.Get("Content-Type"))

			var body map[string]any
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))

			if token, ok := body["token"]; ok {
				assert.Regexp(t, `^[0-9a-f]{64}$`, token)

				body["token"] = "<token>"
			}

			actual, err := json.Marshal(body)
			require.NoError(t, err)

			expected, err := fs.ReadFile(os.DirFS("testdata"), name+".json")
			require.NoError(t, err)

			assert.JSONEq(t, string(expected), string(actual))
		})
	}
}
