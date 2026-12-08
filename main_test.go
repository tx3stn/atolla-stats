package main_test

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	main "github.com/tx3stn/atolla-stats"
)

type pathStrings struct {
	healthz                   string
	tokens                    string
	listenbrainzValidateToken string
	listenbrainzSubmitListens string
}

const (
	adminToken = "0123456789abcdef0123456789abcdef"
)

var paths = pathStrings{
	healthz:                   "/healthz",
	tokens:                    "/tokens",
	listenbrainzValidateToken: "/listenbrainz/1/validate-token",
	listenbrainzSubmitListens: "/listenbrainz/1/submit-listens",
}

//nolint:maintidx
func TestEndpoints(t *testing.T) {
	t.Parallel()

	client := &http.Client{
		Transport: &http.Transport{DisableKeepAlives: true},
	}
	baseURL := startService(t, client)
	deviceToken := issueDeviceToken(t, baseURL, client)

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
			path:                paths.healthz,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"TokensReturnsCreatedWhenValid": {
			method:              http.MethodPost,
			path:                paths.tokens,
			auth:                "Token " + adminToken,
			body:                `{"username":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusCreated,
			expectedContentType: "application/json",
		},
		"TokensReturnsUsernameLowercased": {
			method:              http.MethodPost,
			path:                paths.tokens,
			auth:                "Token " + adminToken,
			body:                `{"username":"Test-User","deviceName":"test-device"}`,
			expectedStatus:      http.StatusCreated,
			expectedContentType: "application/json",
		},
		"TokensReturnsCreatedWhenSchemeLowercase": {
			method:              http.MethodPost,
			path:                paths.tokens,
			auth:                "token " + adminToken,
			body:                `{"username":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusCreated,
			expectedContentType: "application/json",
		},
		"TokensReturnsInvalidUsernameWhenUsernameInvalid": {
			method:              http.MethodPost,
			path:                paths.tokens,
			auth:                "Token " + adminToken,
			body:                `{"username":"test user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"TokensReturnsInvalidDeviceNameWhenDeviceNameInvalid": {
			method:              http.MethodPost,
			path:                paths.tokens,
			auth:                "Token " + adminToken,
			body:                `{"username":"test-user","deviceName":"test/device"}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"TokensReturnsInvalidTokenWhenTokenMissing": {
			method:              http.MethodPost,
			path:                paths.tokens,
			body:                `{"username":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"TokensReturnsInvalidTokenWhenTokenWrong": {
			method:              http.MethodPost,
			path:                paths.tokens,
			auth:                "Token wrong",
			body:                `{"username":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"TokensReturnsInvalidTokenWhenSchemeWrong": {
			method:              http.MethodPost,
			path:                paths.tokens,
			auth:                "Bearer " + adminToken,
			body:                `{"username":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"TokensReturnsMalformedBodyWhenBodyMalformed": {
			method:              http.MethodPost,
			path:                paths.tokens,
			auth:                "Token " + adminToken,
			body:                "{",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"ListenbrainzValidateTokenReturnsValidWhenTokenIssued": {
			method: http.MethodGet,
			path:   paths.listenbrainzValidateToken,
			auth:   "Token " + deviceToken,
			// Navidrome sends a body on this GET.
			body:                "{}",
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"ListenbrainzValidateTokenReturnsBadRequestWhenTokenMissing": {
			method:              http.MethodGet,
			path:                paths.listenbrainzValidateToken,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/json",
		},
		"ListenbrainzValidateTokenReturnsInvalidWhenTokenUnknown": {
			method:              http.MethodGet,
			path:                paths.listenbrainzValidateToken,
			auth:                "Token unknown",
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"ListenbrainzValidateTokenReturnsInvalidWhenAdminToken": {
			method:              http.MethodGet,
			path:                paths.listenbrainzValidateToken,
			auth:                "Token " + adminToken,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"ListenbrainzSubmitListensReturnsOKWhenSingle": {
			method: http.MethodPost,
			path:   paths.listenbrainzSubmitListens,
			auth:   "Token " + deviceToken,
			body: `{
				"listen_type": "single",
				"payload": [
					{
						"listened_at": 1765195200,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track",
							"release_name": "Test Release",
							"additional_info": {
								"submission_client": "test-client"
							}
						}
					}
				]
			}`,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"ListenbrainzSubmitListensReturnsOKWhenListenAlreadyStored": {
			method: http.MethodPost,
			path:   paths.listenbrainzSubmitListens,
			auth:   "Token " + deviceToken,
			body: `{
				"listen_type": "single",
				"payload": [
					{
						"listened_at": 1765195200,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track",
							"release_name": "Test Release",
							"additional_info": {
								"submission_client": "test-client"
							}
						}
					}
				]
			}`,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"ListenbrainzSubmitListensReturnsOKWhenImport": {
			method: http.MethodPost,
			path:   paths.listenbrainzSubmitListens,
			auth:   "Token " + deviceToken,
			body: `{
				"listen_type": "import",
				"payload": [
					{
						"listened_at": 1765195300,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "First Track"
						}
					},
					{
						"listened_at": 1765195400,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Second Track"
						}
					}
				]
			}`,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"ListenbrainzSubmitListensReturnsOKWhenPlayingNow": {
			method: http.MethodPost,
			path:   paths.listenbrainzSubmitListens,
			auth:   "Token " + deviceToken,
			body: `{
				"listen_type": "playing_now",
				"payload": [
					{
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track"
						}
					}
				]
			}`,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"ListenbrainzSubmitListensReturnsOKWhenSingleHasEveryKey": {
			method: http.MethodPost,
			path:   paths.listenbrainzSubmitListens,
			auth:   "Token " + deviceToken,
			body: `{
				"listen_type": "single",
				"payload": [
					{
						"listened_at": 1765196000,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track",
							"release_name": "Test Release",
							"additional_info": {
								"duration_ms": 215000,
								"duration_played": 200,
								"recording_mbid": "0f4b7c2e-1a3d-4e5f-8a9b-0c1d2e3f4a5b",
								"release_mbid": "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d",
								"release_group_mbid": "2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e",
								"track_mbid": "3c4d5e6f-7a8b-4c9d-0e1f-2a3b4c5d6e7f",
								"artist_mbids": ["4d5e6f7a-8b9c-4d0e-1f2a-3b4c5d6e7f8a", ""],
								"work_mbids": ["5e6f7a8b-9c0d-4e1f-2a3b-4c5d6e7f8a9b"],
								"tags": ["rock", "indie"],
								"submission_client": "atolla",
								"submission_client_version": "1.0.0",
								"media_server": "jellyfin",
								"media_server_id": "test-server",
								"media_server_item_id": "test-item",
								"media_server_album_id": "test-album",
								"media_server_playlist_id": "test-playlist",
								"media_server_artist_ids": ["test-artist"],
								"media_server_album_artist_ids": ["test-album-artist"]
							}
						}
					}
				]
			}`,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"ListenbrainzSubmitListensReturnsOKWhenImportHasEveryKey": {
			method: http.MethodPost,
			path:   paths.listenbrainzSubmitListens,
			auth:   "Token " + deviceToken,
			body: `{
				"listen_type": "import",
				"payload": [
					{
						"listened_at": 1765197000,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "First Track",
							"additional_info": {
								"duration": 215,
								"duration_played_ms": 200000,
								"recording_mbid": "6f7a8b9c-0d1e-4f2a-3b4c-5d6e7f8a9b0c",
								"tags": ["rock"],
								"submission_client": "atolla",
								"submission_client_version": "1.0.0",
								"media_server": "opensubsonic",
								"media_server_id": "test-server",
								"media_server_item_id": "test-item-1",
								"media_server_album_id": "test-album",
								"media_server_artist_ids": ["test-artist"],
								"media_server_album_artist_ids": ["test-album-artist"]
							}
						}
					},
					{
						"listened_at": 1765197300,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Second Track",
							"additional_info": {
								"duration_ms": 180000,
								"media_server": "opensubsonic",
								"media_server_id": "test-server",
								"media_server_item_id": "test-item-2",
								"media_server_playlist_id": "test-playlist"
							}
						}
					}
				]
			}`,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"ListenbrainzSubmitListensReturnsBadRequestWhenMediaServerUnknown": {
			method: http.MethodPost,
			path:   paths.listenbrainzSubmitListens,
			auth:   "Token " + deviceToken,
			body: `{
				"listen_type": "single",
				"payload": [
					{
						"listened_at": 1765198000,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track",
							"additional_info": {
								"media_server": "plex"
							}
						}
					}
				]
			}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/json",
		},
		"ListenbrainzSubmitListensReturnsBadRequestWhenBodyOverLimitForListenCount": {
			method: http.MethodPost,
			path:   paths.listenbrainzSubmitListens,
			auth:   "Token " + deviceToken,
			body: `{
				"listen_type": "single",
				"payload": [
					{
						"listened_at": 1765199000,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track"
						}
					}
				]
			}` + strings.Repeat(" ", 10240),
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/json",
		},
		"ListenbrainzSubmitListensReturnsBadRequestWhenListenedAtTooHigh": {
			method: http.MethodPost,
			path:   paths.listenbrainzSubmitListens,
			auth:   "Token " + deviceToken,
			body: `{
				"listen_type": "single",
				"payload": [
					{
						"listened_at": 4102444800,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track"
						}
					}
				]
			}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/json",
		},
		"ListenbrainzSubmitListensReturnsBadRequestWhenBodyMalformed": {
			method:              http.MethodPost,
			path:                paths.listenbrainzSubmitListens,
			auth:                "Token " + deviceToken,
			body:                "{",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/json",
		},
		"ListenbrainzSubmitListensReturnsUnauthorizedWhenTokenMissing": {
			method: http.MethodPost,
			path:   paths.listenbrainzSubmitListens,
			body: `{
				"listen_type": "single",
				"payload": [
					{
						"listened_at": 1765195200,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track"
						}
					}
				]
			}`,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/json",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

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

func issueDeviceToken(t *testing.T, baseURL string, client *http.Client) string {
	t.Helper()

	req, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		baseURL+paths.tokens,
		strings.NewReader(`{"username":"test-user","deviceName":"test-device"}`),
	)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Token "+adminToken)

	resp, err := client.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var issued struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&issued))

	return issued.Token
}

func startService(t *testing.T, client *http.Client) string {
	t.Helper()

	port := "29100"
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
			baseURL+paths.healthz,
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
