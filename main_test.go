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
	statsAlbums               string
	statsArtists              string
	statsListens              string
	statsPlaylists            string
	statsTracks               string
}

const (
	adminToken = "0123456789abcdef0123456789abcdef"
)

var paths = pathStrings{
	healthz:                   "/healthz",
	tokens:                    "/tokens",
	listenbrainzValidateToken: "/listenbrainz/1/validate-token",
	listenbrainzSubmitListens: "/listenbrainz/1/submit-listens",
	statsAlbums:               "/stats/albums",
	statsArtists:              "/stats/artists",
	statsListens:              "/stats/listens",
	statsPlaylists:            "/stats/playlists",
	statsTracks:               "/stats/tracks",
}

//nolint:maintidx
func TestEndpoints(t *testing.T) {
	t.Parallel()

	client := &http.Client{
		Transport: &http.Transport{DisableKeepAlives: true},
	}
	baseURL := startService(t, client, "29100")
	deviceToken := issueDeviceToken(t, baseURL, client, "test-device")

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
		"TokensIDReturnsNotFoundWhenTokenUnknown": {
			method:              http.MethodDelete,
			path:                paths.tokens + "/999999",
			auth:                "Token " + adminToken,
			expectedStatus:      http.StatusNotFound,
			expectedContentType: "application/problem+json",
		},
		"TokensIDReturnsInvalidTokenIDWhenIDNotInteger": {
			method:              http.MethodDelete,
			path:                paths.tokens + "/abc",
			auth:                "Token " + adminToken,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"TokensIDReturnsInvalidTokenWhenIDNotIntegerAndTokenMissing": {
			method:              http.MethodDelete,
			path:                paths.tokens + "/abc",
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"TokensIDReturnsInvalidTokenWhenTokenWrong": {
			method:              http.MethodDelete,
			path:                paths.tokens + "/999999",
			auth:                "Token wrong",
			expectedStatus:      http.StatusUnauthorized,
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
		"StatsTracksReturnsOKWhenNoListens": {
			method: http.MethodGet,
			path: paths.statsTracks + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"StatsTracksReturnsInvalidTokenWhenTokenMissing": {
			method: http.MethodGet,
			path: paths.statsTracks + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"StatsTracksReturnsInvalidTokenWhenFromMalformedAndTokenMissing": {
			method: http.MethodGet,
			path: paths.statsTracks + "?from=last-month&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"StatsTracksReturnsInvalidRangeWhenFromNotBeforeTo": {
			method: http.MethodGet,
			path: paths.statsTracks + "?from=2011-01-01T00:00:00Z&to=2010-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"StatsTracksReturnsInvalidRangeWhenFromMalformed": {
			method: http.MethodGet,
			path: paths.statsTracks + "?from=last-month&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"StatsTracksReturnsInvalidLimitWhenLimitTooHigh": {
			method: http.MethodGet,
			path: paths.statsTracks + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=101&orderBy=listenCount",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"StatsTracksReturnsInvalidOrderByWhenOrderByMissing": {
			method: http.MethodGet,
			path: paths.statsTracks + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"StatsAlbumsReturnsOKWhenNoListens": {
			method: http.MethodGet,
			path: paths.statsAlbums + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"StatsAlbumsReturnsInvalidTokenWhenTokenMissing": {
			method: http.MethodGet,
			path: paths.statsAlbums + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"StatsAlbumsReturnsInvalidLimitWhenLimitNotInteger": {
			method: http.MethodGet,
			path: paths.statsAlbums + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=ten&orderBy=listenCount",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"StatsArtistsReturnsOKWhenNoListens": {
			method: http.MethodGet,
			path: paths.statsArtists + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"StatsArtistsReturnsInvalidTokenWhenTokenMissing": {
			method: http.MethodGet,
			path: paths.statsArtists + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"StatsArtistsReturnsInvalidOrderByWhenOrderByUnknown": {
			method: http.MethodGet,
			path: paths.statsArtists + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=plays",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"StatsPlaylistsReturnsOKWhenNoListens": {
			method: http.MethodGet,
			path: paths.statsPlaylists + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"StatsPlaylistsReturnsInvalidTokenWhenTokenMissing": {
			method: http.MethodGet,
			path: paths.statsPlaylists + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"StatsPlaylistsReturnsInvalidRangeWhenToMissing": {
			method:              http.MethodGet,
			path:                paths.statsPlaylists + "?from=2010-01-01T00:00:00Z&limit=10&orderBy=listenCount",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
		},
		"StatsListensReturnsOKWhenNoListens": {
			method: http.MethodGet,
			path: paths.statsListens + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=newest",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
		},
		"StatsListensReturnsInvalidTokenWhenTokenMissing": {
			method: http.MethodGet,
			path: paths.statsListens + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=newest",
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
		},
		"StatsListensReturnsInvalidOrderByWhenOrderByListenCount": {
			method: http.MethodGet,
			path: paths.statsListens + "?from=2010-01-01T00:00:00Z&to=2011-01-01T00:00:00Z" +
				"&limit=10&orderBy=listenCount",
			auth:                "Token " + deviceToken,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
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

// TestTokensLifecycle has its own service because GET /tokens lists every token, including
// the ones TestEndpoints issues in parallel.
func TestTokensLifecycle(t *testing.T) {
	t.Parallel()

	client := &http.Client{
		Transport: &http.Transport{DisableKeepAlives: true},
	}
	baseURL := startService(t, client, "29101")
	revoked := issueDeviceToken(t, baseURL, client, "test-device")
	kept := issueDeviceToken(t, baseURL, client, "other-device")

	type listedToken struct {
		TokenID    int64      `json:"tokenId"`
		Username   string     `json:"username"`
		DeviceName string     `json:"deviceName"`
		CreatedAt  time.Time  `json:"createdAt"`
		LastUsedAt *time.Time `json:"lastUsedAt"`
	}

	listTokens := func(t *testing.T) []listedToken {
		t.Helper()

		status, body := send(t, client, http.MethodGet, baseURL+paths.tokens, adminToken, "")
		require.Equal(t, http.StatusOK, status)
		assert.NotContains(t, body, revoked)
		assert.NotContains(t, body, kept)
		assert.NotContains(t, body, "hash")

		var list struct {
			Tokens []listedToken `json:"tokens"`
		}
		require.NoError(t, json.Unmarshal([]byte(body), &list))

		return list.Tokens
	}

	validates := func(t *testing.T, token string) bool {
		t.Helper()

		status, body := send(
			t,
			client,
			http.MethodGet,
			baseURL+paths.listenbrainzValidateToken,
			token,
			"",
		)
		require.Equal(t, http.StatusOK, status)

		var validated struct {
			Valid bool `json:"valid"`
		}
		require.NoError(t, json.Unmarshal([]byte(body), &validated))

		return validated.Valid
	}

	listed := listTokens(t)
	require.Len(t, listed, 2)
	assert.Equal(t, int64(1), listed[0].TokenID)
	assert.Equal(t, "test-user", listed[0].Username)
	assert.Equal(t, "test-device", listed[0].DeviceName)
	assert.False(t, listed[0].CreatedAt.IsZero())
	assert.Nil(t, listed[0].LastUsedAt)
	assert.Equal(t, int64(2), listed[1].TokenID)
	assert.Equal(t, "other-device", listed[1].DeviceName)
	assert.Nil(t, listed[1].LastUsedAt)

	assert.True(t, validates(t, revoked))

	listed = listTokens(t)
	require.Len(t, listed, 2)
	assert.NotNil(t, listed[0].LastUsedAt)
	assert.Nil(t, listed[1].LastUsedAt)

	status, body := send(t, client, http.MethodDelete, baseURL+paths.tokens+"/1", adminToken, "")
	assert.Equal(t, http.StatusNoContent, status)
	assert.Empty(t, body)

	status, _ = send(
		t,
		client,
		http.MethodPost,
		baseURL+paths.listenbrainzSubmitListens,
		revoked,
		`{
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
	)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.False(t, validates(t, revoked))
	assert.True(t, validates(t, kept))

	status, _ = send(t, client, http.MethodDelete, baseURL+paths.tokens+"/1", adminToken, "")
	assert.Equal(t, http.StatusNotFound, status)
}

// TestStats has its own service, so the listens TestEndpoints submits in parallel don't change
// the rankings.
func TestStats(t *testing.T) {
	t.Parallel()

	client := &http.Client{
		Transport: &http.Transport{DisableKeepAlives: true},
	}
	baseURL := startService(t, client, "29102")
	deviceToken := issueDeviceToken(t, baseURL, client, "test-device")

	status, _ := send(
		t,
		client,
		http.MethodPost,
		baseURL+paths.listenbrainzSubmitListens,
		deviceToken,
		`{
			"listen_type": "import",
			"payload": [
				{
					"listened_at": 1762000000,
					"track_metadata": {
						"artist_name": "Test Artist",
						"track_name": "Test Track",
						"release_name": "Test Album",
						"additional_info": {
							"duration_played_ms": 200000,
							"media_server": "jellyfin",
							"media_server_id": "test-server",
							"media_server_item_id": "track-a",
							"media_server_album_id": "album-a",
							"media_server_artist_ids": ["artist-a"],
							"media_server_album_artist_ids": ["album-artist"],
							"media_server_playlist_id": "playlist-a"
						}
					}
				},
				{
					"listened_at": 1762000300,
					"track_metadata": {
						"artist_name": "Test Artist",
						"track_name": "Test Track",
						"release_name": "Test Album",
						"additional_info": {
							"duration_played_ms": 200000,
							"media_server": "jellyfin",
							"media_server_id": "test-server",
							"media_server_item_id": "track-a",
							"media_server_album_id": "album-a",
							"media_server_artist_ids": ["artist-a"]
						}
					}
				},
				{
					"listened_at": 1762000600,
					"track_metadata": {
						"artist_name": "Other Artist",
						"track_name": "Other Track",
						"additional_info": {
							"duration_played_ms": 500000,
							"media_server": "jellyfin",
							"media_server_id": "test-server",
							"media_server_item_id": "track-b",
							"media_server_album_id": "album-b",
							"media_server_artist_ids": ["artist-b"],
							"media_server_playlist_id": "playlist-b"
						}
					}
				},
				{
					"listened_at": 1762000900,
					"track_metadata": {
						"artist_name": "Test Artist",
						"track_name": "Test Track"
					}
				},
				{
					"listened_at": 1762001200,
					"track_metadata": {
						"artist_name": "Test Artist",
						"track_name": "Third Track",
						"release_name": "Test Album",
						"additional_info": {
							"duration_played_ms": 50000,
							"media_server": "jellyfin",
							"media_server_id": "test-server",
							"media_server_item_id": "track-c",
							"media_server_album_id": "album-a",
							"media_server_artist_ids": ["artist-a", "artist-b"],
							"media_server_playlist_id": "playlist-a"
						}
					}
				}
			]
		}`,
	)
	require.Equal(t, http.StatusOK, status)

	trackA := `{
		"mediaServerId": "test-server",
		"trackId": "track-a",
		"trackName": "Test Track",
		"artistName": "Test Artist",
		"albumName": "Test Album",
		"listenCount": 2,
		"listenedMs": 400000
	}`
	trackB := `{
		"mediaServerId": "test-server",
		"trackId": "track-b",
		"trackName": "Other Track",
		"artistName": "Other Artist",
		"albumName": null,
		"listenCount": 1,
		"listenedMs": 500000
	}`
	trackC := `{
		"mediaServerId": "test-server",
		"trackId": "track-c",
		"trackName": "Third Track",
		"artistName": "Test Artist",
		"albumName": "Test Album",
		"listenCount": 1,
		"listenedMs": 50000
	}`
	albumA := `{
		"mediaServerId": "test-server",
		"albumId": "album-a",
		"albumName": "Test Album",
		"listenCount": 3,
		"listenedMs": 450000
	}`
	albumB := `{
		"mediaServerId": "test-server",
		"albumId": "album-b",
		"albumName": null,
		"listenCount": 1,
		"listenedMs": 500000
	}`
	artistA := `{
		"mediaServerId": "test-server",
		"artistId": "artist-a",
		"listenCount": 3,
		"listenedMs": 450000
	}`
	artistB := `{
		"mediaServerId": "test-server",
		"artistId": "artist-b",
		"listenCount": 2,
		"listenedMs": 550000
	}`
	playlistA := `{
		"mediaServerId": "test-server",
		"playlistId": "playlist-a",
		"listenCount": 2,
		"listenedMs": 250000
	}`
	playlistB := `{
		"mediaServerId": "test-server",
		"playlistId": "playlist-b",
		"listenCount": 1,
		"listenedMs": 500000
	}`
	firstListen := `{
		"listenedAt": "2025-11-01T12:26:40Z",
		"mediaServerId": "test-server",
		"trackId": "track-a",
		"trackName": "Test Track",
		"artistName": "Test Artist",
		"artistIds": ["artist-a"],
		"albumId": "album-a",
		"albumName": "Test Album",
		"playlistId": "playlist-a",
		"listenedMs": 200000
	}`
	secondListen := `{
		"listenedAt": "2025-11-01T12:31:40Z",
		"mediaServerId": "test-server",
		"trackId": "track-a",
		"trackName": "Test Track",
		"artistName": "Test Artist",
		"artistIds": ["artist-a"],
		"albumId": "album-a",
		"albumName": "Test Album",
		"playlistId": null,
		"listenedMs": 200000
	}`
	thirdListen := `{
		"listenedAt": "2025-11-01T12:36:40Z",
		"mediaServerId": "test-server",
		"trackId": "track-b",
		"trackName": "Other Track",
		"artistName": "Other Artist",
		"artistIds": ["artist-b"],
		"albumId": "album-b",
		"albumName": null,
		"playlistId": "playlist-b",
		"listenedMs": 500000
	}`
	window := "?from=2025-11-01T00:00:00Z&to=2025-12-01T00:00:00Z&limit=10"
	windowBeforeTrackC := "?from=2025-11-01T00:00:00Z&to=2025-11-01T12:45:00Z&limit=10"

	testCases := map[string]struct {
		path         string
		expectedBody string
	}{
		"StatsTracksRanksByListenCount": {
			path:         paths.statsTracks + window + "&orderBy=listenCount",
			expectedBody: `{"tracks": [` + trackA + `,` + trackB + `,` + trackC + `]}`,
		},
		"StatsTracksRanksByListenedMs": {
			path:         paths.statsTracks + window + "&orderBy=listenedMs",
			expectedBody: `{"tracks": [` + trackB + `,` + trackA + `,` + trackC + `]}`,
		},
		"StatsAlbumsRanksByListenCount": {
			path:         paths.statsAlbums + window + "&orderBy=listenCount",
			expectedBody: `{"albums": [` + albumA + `,` + albumB + `]}`,
		},
		"StatsAlbumsRanksByListenedMs": {
			path:         paths.statsAlbums + window + "&orderBy=listenedMs",
			expectedBody: `{"albums": [` + albumB + `,` + albumA + `]}`,
		},
		"StatsArtistsRanksByListenCount": {
			path:         paths.statsArtists + window + "&orderBy=listenCount",
			expectedBody: `{"artists": [` + artistA + `,` + artistB + `]}`,
		},
		"StatsArtistsRanksByListenedMs": {
			path:         paths.statsArtists + window + "&orderBy=listenedMs",
			expectedBody: `{"artists": [` + artistB + `,` + artistA + `]}`,
		},
		"StatsPlaylistsRanksByListenCount": {
			path:         paths.statsPlaylists + window + "&orderBy=listenCount",
			expectedBody: `{"playlists": [` + playlistA + `,` + playlistB + `]}`,
		},
		"StatsPlaylistsRanksByListenedMs": {
			path:         paths.statsPlaylists + window + "&orderBy=listenedMs",
			expectedBody: `{"playlists": [` + playlistB + `,` + playlistA + `]}`,
		},
		"StatsListensListsNewestFirst": {
			path: paths.statsListens + windowBeforeTrackC + "&orderBy=newest",
			expectedBody: `{"listens": [` + thirdListen + `,` + secondListen + `,` +
				firstListen + `]}`,
		},
		"StatsListensListsOldestFirst": {
			path: paths.statsListens + windowBeforeTrackC + "&orderBy=oldest",
			expectedBody: `{"listens": [` + firstListen + `,` + secondListen + `,` +
				thirdListen + `]}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			status, body := send(t, client, http.MethodGet, baseURL+tc.path, deviceToken, "")

			assert.Equal(t, http.StatusOK, status)
			assert.JSONEq(t, tc.expectedBody, body)
		})
	}
}

// send makes a request with a `Token <token>` Authorization header and returns the status
// and body.
func send(
	t *testing.T,
	client *http.Client,
	method, url, token, body string,
) (int, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Authorization", "Token "+token)

	resp, err := client.Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, string(respBody)
}

func issueDeviceToken(t *testing.T, baseURL string, client *http.Client, deviceName string) string {
	t.Helper()

	req, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		baseURL+paths.tokens,
		strings.NewReader(`{"username":"test-user","deviceName":"`+deviceName+`"}`),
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

func startService(t *testing.T, client *http.Client, port string) string {
	t.Helper()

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
