package main_test

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	main "github.com/tx3stn/atolla-stats"
)

const (
	adminToken = "0123456789abcdef0123456789abcdef"
	// firstPort sits below the range the OS picks ports from for :0 listeners and outgoing
	// connections, so nothing else on the machine is given a test's port while it's in use.
	firstPort = 29100
)

// nextPort gives each test its own port.
var nextPort atomic.Int32

// client doesn't keep connections alive. A pooled client can leave a connection open that
// never sends a request, and Shutdown waits up to 5 seconds for one of those.
var client = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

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

			baseURL := startService(t)

			req, err := http.NewRequestWithContext(
				t.Context(),
				tc.method,
				baseURL+tc.path,
				strings.NewReader(tc.body),
			)
			require.NoError(t, err)

			if tc.auth != "" {
				req.Header.Set("Authorization", tc.auth)
			}

			resp, err := client.Do(req)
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

func startService(t *testing.T) string {
	t.Helper()

	port := strconv.Itoa(firstPort + int(nextPort.Add(1)))
	env := map[string]string{
		"ATOLLA_STATS_ADMIN_TOKEN": adminToken,
		"ATOLLA_STATS_DB_PATH":     filepath.Join(t.TempDir(), "test.db"),
		"ATOLLA_STATS_PORT":        port,
	}

	errs := make(chan error, 1)

	go func() {
		errs <- main.Run(t.Context(), func(key string) string { return env[key] }, io.Discard)
	}()

	t.Cleanup(func() { require.NoError(t, <-errs) })

	baseURL := "http://127.0.0.1:" + port

	require.Eventually(t, func() bool {
		req, err := http.NewRequestWithContext(
			t.Context(),
			http.MethodGet,
			baseURL+"/healthz",
			nil,
		)
		if err != nil {
			return false
		}

		resp, err := client.Do(req)
		if err != nil {
			return false
		}

		_ = resp.Body.Close()

		return resp.StatusCode == http.StatusOK
	}, 5*time.Second, 10*time.Millisecond)

	return baseURL
}
