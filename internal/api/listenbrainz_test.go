package api_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/api"
	"github.com/tx3stn/atolla-stats/internal/api/apitest"
	"github.com/tx3stn/atolla-stats/internal/listens"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

var (
	errVerify = errors.New("verify failed")
	errTouch  = errors.New("touch failed")
	errSubmit = errors.New("submit failed")
)

func TestGetValidateToken(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		verifier            func(t *testing.T) *apitest.MockTokenVerifier
		authorization       string
		expectedStatus      int
		expectedContentType string
		expectedBody        string
	}{
		"ReturnsValidWhenTokenKnown": {
			verifier: func(t *testing.T) *apitest.MockTokenVerifier {
				t.Helper()

				m := apitest.NewMockTokenVerifier(t)
				m.EXPECT().
					Verify(mock.Anything, "test-token").
					Return(tokens.Verified{TokenID: 2, Username: "test-user"}, nil).
					Once()
				m.EXPECT().TouchToken(mock.Anything, int64(2)).Return(nil).Once()

				return m
			},
			authorization:       "Token test-token",
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody:        `{"code":200,"message":"Token valid.","valid":true,"user_name":"test-user"}`,
		},
		"ReturnsValidWhenSchemeLowercase": {
			verifier: func(t *testing.T) *apitest.MockTokenVerifier {
				t.Helper()

				m := apitest.NewMockTokenVerifier(t)
				m.EXPECT().
					Verify(mock.Anything, "test-token").
					Return(tokens.Verified{TokenID: 2, Username: "test-user"}, nil).
					Once()
				m.EXPECT().TouchToken(mock.Anything, int64(2)).Return(nil).Once()

				return m
			},
			authorization:       "token test-token",
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody:        `{"code":200,"message":"Token valid.","valid":true,"user_name":"test-user"}`,
		},
		"ReturnsInvalidWhenTokenUnknown": {
			verifier: func(t *testing.T) *apitest.MockTokenVerifier {
				t.Helper()

				m := apitest.NewMockTokenVerifier(t)
				m.EXPECT().
					Verify(mock.Anything, "test-token").
					Return(tokens.Verified{}, tokens.ErrUnknownToken).
					Once()

				return m
			},
			authorization:       "Token test-token",
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody:        `{"code":200,"message":"Token invalid.","valid":false}`,
		},
		"ReturnsBadRequestWhenTokenMissing": {
			verifier: func(t *testing.T) *apitest.MockTokenVerifier {
				t.Helper()

				m := apitest.NewMockTokenVerifier(t)
				m.EXPECT().
					Verify(mock.Anything, "").
					Return(tokens.Verified{}, tokens.ErrMissingToken).
					Once()

				return m
			},
			authorization:       "",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/json",
			expectedBody:        `{"code":400,"error":"You need to provide an Authorization token."}`,
		},
		"ReturnsBadRequestWhenSchemeWrong": {
			verifier: func(t *testing.T) *apitest.MockTokenVerifier {
				t.Helper()

				m := apitest.NewMockTokenVerifier(t)
				m.EXPECT().
					Verify(mock.Anything, "").
					Return(tokens.Verified{}, tokens.ErrMissingToken).
					Once()

				return m
			},
			authorization:       "Bearer test-token",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/json",
			expectedBody:        `{"code":400,"error":"You need to provide an Authorization token."}`,
		},
		"ReturnsInternalWhenVerifyFails": {
			verifier: func(t *testing.T) *apitest.MockTokenVerifier {
				t.Helper()

				m := apitest.NewMockTokenVerifier(t)
				m.EXPECT().
					Verify(mock.Anything, "test-token").
					Return(tokens.Verified{}, errVerify).
					Once()

				return m
			},
			authorization:       "Token test-token",
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/json",
			expectedBody:        `{"code":500,"error":"internal error"}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(
				t.Context(),
				http.MethodGet,
				"/listenbrainz/1/validate-token",
				nil,
			)
			req.Header.Set("Authorization", tc.authorization)

			rec := httptest.NewRecorder()

			api.NewHandler(
				slog.New(slog.DiscardHandler),
				adminToken,
				apitest.NewMockTokenManager(t),
				tc.verifier(t),
				apitest.NewMockListenSubmitter(t),
				apitest.NewMockStatsReader(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}

func TestGetValidateTokenLogsWarningWhenTouchFails(t *testing.T) {
	t.Parallel()

	verifier := apitest.NewMockTokenVerifier(t)
	verifier.EXPECT().
		Verify(mock.Anything, "test-token").
		Return(tokens.Verified{TokenID: 2, Username: "test-user"}, nil).
		Once()
	verifier.EXPECT().TouchToken(mock.Anything, int64(2)).Return(errTouch).Once()

	var logs bytes.Buffer

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"/listenbrainz/1/validate-token",
		nil,
	)
	req.Header.Set("Authorization", "Token test-token")

	rec := httptest.NewRecorder()

	api.NewHandler(
		slog.New(slog.NewJSONHandler(&logs, nil)),
		adminToken,
		apitest.NewMockTokenManager(t),
		verifier,
		apitest.NewMockListenSubmitter(t),
		apitest.NewMockStatsReader(t),
	).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(
		t,
		`{"code":200,"message":"Token valid.","valid":true,"user_name":"test-user"}`,
		rec.Body.String(),
	)

	var logged map[string]any
	require.NoError(t, json.Unmarshal(logs.Bytes(), &logged))
	assert.Equal(t, "WARN", logged["level"])
	assert.Equal(t, "recording token use", logged["msg"])
	assert.InDelta(t, 2, logged["token_id"], 0)
	assert.Equal(t, "touch failed", logged["error"])
	assert.NotContains(t, logs.String(), "test-token")
}

//nolint:maintidx
func TestPostSubmitListens(t *testing.T) {
	t.Parallel()

	verified := tokens.Verified{TokenID: 2, UserID: 1, Username: "test-user"}
	validBody := `{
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
	}`
	validBatch := []listens.Listen{{
		ListenedAt:       new(int64(1765195200)),
		ArtistName:       "Test Artist",
		TrackName:        "Test Track",
		ReleaseName:      "Test Release",
		SubmissionClient: "test-client",
		AdditionalInfo:   []byte(`{"submission_client":"test-client"}`),
	}}

	verifying := func(
		token string,
		result tokens.Verified,
		err error,
	) func(t *testing.T) *apitest.MockTokenVerifier {
		return func(t *testing.T) *apitest.MockTokenVerifier {
			t.Helper()

			m := apitest.NewMockTokenVerifier(t)
			m.EXPECT().Verify(mock.Anything, token).Return(result, err).Once()

			if err == nil {
				m.EXPECT().TouchToken(mock.Anything, result.TokenID).Return(nil).Once()
			}

			return m
		}
	}
	// submitting expects the batch along with the size of the body that was sent.
	submitting := func(
		batch []listens.Listen,
		err error,
	) func(t *testing.T, bodySize int64) *apitest.MockListenSubmitter {
		return func(t *testing.T, bodySize int64) *apitest.MockListenSubmitter {
			t.Helper()

			m := apitest.NewMockListenSubmitter(t)
			m.EXPECT().
				Submit(mock.Anything, int64(1), int64(2), listens.TypeSingle, batch, bodySize).
				Return(err).
				Once()

			return m
		}
	}
	notSubmitting := func(t *testing.T, _ int64) *apitest.MockListenSubmitter {
		t.Helper()

		return apitest.NewMockListenSubmitter(t)
	}

	testCases := map[string]struct {
		verifier       func(t *testing.T) *apitest.MockTokenVerifier
		submitter      func(t *testing.T, bodySize int64) *apitest.MockListenSubmitter
		authorization  string
		body           string
		expectedStatus int
		expectedBody   string
	}{
		"ReturnsOKWhenListensValid": {
			verifier:       verifying("test-token", verified, nil),
			submitter:      submitting(validBatch, nil),
			authorization:  "Token test-token",
			body:           validBody,
			expectedStatus: http.StatusOK,
			expectedBody:   `{"status":"ok"}`,
		},
		"ReturnsOKWhenOpenObjectsHaveUnknownKeys": {
			verifier: verifying("test-token", verified, nil),
			submitter: submitting([]listens.Listen{{
				ListenedAt: new(int64(1765195200)),
				ArtistName: "Test Artist",
				TrackName:  "Test Track",
				AdditionalInfo: compactJSON(t, `{
					"artist_names": ["Test Artist", "Other Artist"],
					"tracknumber": 3
				}`),
			}}, nil),
			authorization: "Token test-token",
			body: `{
				"listen_type": "single",
				"client": "test-client",
				"payload": [
					{
						"listened_at": 1765195200,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track",
							"mbid_mapping": {
								"recording_name": "Test Track"
							},
							"additional_info": {
								"tracknumber": 3,
								"artist_names": ["Test Artist", "Other Artist"]
							}
						}
					}
				]
			}`,
			expectedStatus: http.StatusOK,
			expectedBody:   `{"status":"ok"}`,
		},
		"ReturnsOKWhenEveryTypedKeySent": {
			verifier: verifying("test-token", verified, nil),
			submitter: submitting([]listens.Listen{{
				ListenedAt:                new(int64(1765195200)),
				ArtistName:                "Test Artist",
				TrackName:                 "Test Track",
				Duration:                  new(int64(215)),
				DurationPlayedMs:          new(int64(200000)),
				RecordingMBID:             "0f4b7c2e-1a3d-4e5f-8a9b-0c1d2e3f4a5b",
				ReleaseMBID:               "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d",
				ReleaseGroupMBID:          "2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e",
				TrackMBID:                 "3c4d5e6f-7a8b-4c9d-0e1f-2a3b4c5d6e7f",
				ArtistMBIDs:               []string{"4d5e6f7a-8b9c-4d0e-1f2a-3b4c5d6e7f8a"},
				WorkMBIDs:                 []string{"5e6f7a8b-9c0d-4e1f-2a3b-4c5d6e7f8a9b"},
				Tags:                      []string{"rock"},
				SubmissionClient:          "atolla",
				SubmissionClientVersion:   "1.0.0",
				MediaServer:               new("jellyfin"),
				MediaServerID:             "test-server",
				MediaServerItemID:         "test-item",
				MediaServerAlbumID:        "test-album",
				MediaServerPlaylistID:     "test-playlist",
				MediaServerArtistIDs:      []string{"test-artist"},
				MediaServerAlbumArtistIDs: []string{"test-album-artist"},
				AdditionalInfo: compactJSON(t, `{
					"artist_mbids": ["4d5e6f7a-8b9c-4d0e-1f2a-3b4c5d6e7f8a"],
					"duration": 215,
					"duration_played_ms": 200000,
					"media_server": "jellyfin",
					"media_server_album_artist_ids": ["test-album-artist"],
					"media_server_album_id": "test-album",
					"media_server_artist_ids": ["test-artist"],
					"media_server_id": "test-server",
					"media_server_item_id": "test-item",
					"media_server_playlist_id": "test-playlist",
					"recording_mbid": "0f4b7c2e-1a3d-4e5f-8a9b-0c1d2e3f4a5b",
					"release_group_mbid": "2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e",
					"release_mbid": "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d",
					"submission_client": "atolla",
					"submission_client_version": "1.0.0",
					"tags": ["rock"],
					"track_mbid": "3c4d5e6f-7a8b-4c9d-0e1f-2a3b4c5d6e7f",
					"work_mbids": ["5e6f7a8b-9c0d-4e1f-2a3b-4c5d6e7f8a9b"]
				}`),
			}}, nil),
			authorization: "Token test-token",
			body: `{
				"listen_type": "single",
				"payload": [
					{
						"listened_at": 1765195200,
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track",
							"additional_info": {
								"duration": 215,
								"duration_played_ms": 200000,
								"recording_mbid": "0f4b7c2e-1a3d-4e5f-8a9b-0c1d2e3f4a5b",
								"release_mbid": "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d",
								"release_group_mbid": "2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e",
								"track_mbid": "3c4d5e6f-7a8b-4c9d-0e1f-2a3b4c5d6e7f",
								"artist_mbids": ["4d5e6f7a-8b9c-4d0e-1f2a-3b4c5d6e7f8a"],
								"work_mbids": ["5e6f7a8b-9c0d-4e1f-2a3b-4c5d6e7f8a9b"],
								"tags": ["rock"],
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
			expectedStatus: http.StatusOK,
			expectedBody:   `{"status":"ok"}`,
		},
		"ReturnsUnauthorizedWhenTokenMissing": {
			verifier:       verifying("", tokens.Verified{}, tokens.ErrMissingToken),
			submitter:      notSubmitting,
			authorization:  "",
			body:           validBody,
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   `{"code":401,"error":"You need to provide an Authorization header."}`,
		},
		"ReturnsUnauthorizedWhenTokenUnknown": {
			verifier:       verifying("test-token", tokens.Verified{}, tokens.ErrUnknownToken),
			submitter:      notSubmitting,
			authorization:  "Token test-token",
			body:           validBody,
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   `{"code":401,"error":"Invalid authorization token."}`,
		},
		"ReturnsUnauthorizedWhenTokenUnknownAndBodyMalformed": {
			verifier:       verifying("test-token", tokens.Verified{}, tokens.ErrUnknownToken),
			submitter:      notSubmitting,
			authorization:  "Token test-token",
			body:           "{",
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   `{"code":401,"error":"Invalid authorization token."}`,
		},
		"ReturnsBadRequestWhenBodyOverPayloadLimit": {
			verifier:       verifying("test-token", verified, nil),
			submitter:      notSubmitting,
			authorization:  "Token test-token",
			body:           validBody + strings.Repeat(" ", 10240000),
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"code":400,"error":"Payload too large. Payload cannot exceed 10240000 bytes"}`,
		},
		"ReturnsUnauthorizedWhenTokenUnknownAndBodyOverPayloadLimit": {
			verifier:       verifying("test-token", tokens.Verified{}, tokens.ErrUnknownToken),
			submitter:      notSubmitting,
			authorization:  "Token test-token",
			body:           validBody + strings.Repeat(" ", 10240000),
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   `{"code":401,"error":"Invalid authorization token."}`,
		},
		"ReturnsBadRequestWhenBodyMalformed": {
			verifier:       verifying("test-token", verified, nil),
			submitter:      notSubmitting,
			authorization:  "Token test-token",
			body:           "{",
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"code":400,"error":"Cannot parse JSON document."}`,
		},
		"ReturnsBadRequestWhenListenHasUnknownKey": {
			verifier:      verifying("test-token", verified, nil),
			submitter:     notSubmitting,
			authorization: "Token test-token",
			body: `{
				"listen_type": "single",
				"payload": [
					{
						"listened_at": 1765195200,
						"recording_msid": "test-msid",
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track"
						}
					}
				]
			}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"code":400,"error":"Cannot parse JSON document."}`,
		},
		"ReturnsBadRequestWhenListenedAtIsString": {
			verifier:      verifying("test-token", verified, nil),
			submitter:     notSubmitting,
			authorization: "Token test-token",
			body: `{
				"listen_type": "single",
				"payload": [
					{
						"listened_at": "1765195200",
						"track_metadata": {
							"artist_name": "Test Artist",
							"track_name": "Test Track"
						}
					}
				]
			}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"code":400,"error":"Cannot parse JSON document."}`,
		},
		"ReturnsBadRequestWithListenIndexWhenListenInvalid": {
			verifier: verifying("test-token", verified, nil),
			submitter: submitting(
				validBatch,
				listens.ListenError{Index: 0, Err: listens.ErrTrackNameEmpty},
			),
			authorization:  "Token test-token",
			body:           validBody,
			expectedStatus: http.StatusBadRequest,
			expectedBody: `{"code":400,"error":"field track_metadata.track_name is empty.",` +
				`"listen_index":0}`,
		},
		"ReturnsBadRequestWhenBatchInvalid": {
			verifier:       verifying("test-token", verified, nil),
			submitter:      submitting(validBatch, listens.ErrMoreThanOneListen),
			authorization:  "Token test-token",
			body:           validBody,
			expectedStatus: http.StatusBadRequest,
			expectedBody: `{"code":400,"error":"JSON document contains more than listen for a ` +
				`single/playing_now. It should contain only one."}`,
		},
		"ReturnsInternalWhenSubmitFails": {
			verifier:       verifying("test-token", verified, nil),
			submitter:      submitting(validBatch, errSubmit),
			authorization:  "Token test-token",
			body:           validBody,
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"code":500,"error":"internal error"}`,
		},
		"ReturnsInternalWhenVerifyFails": {
			verifier:       verifying("test-token", tokens.Verified{}, errVerify),
			submitter:      notSubmitting,
			authorization:  "Token test-token",
			body:           validBody,
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"code":500,"error":"internal error"}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(
				t.Context(),
				http.MethodPost,
				"/listenbrainz/1/submit-listens",
				strings.NewReader(tc.body),
			)
			req.Header.Set("Authorization", tc.authorization)

			rec := httptest.NewRecorder()

			api.NewHandler(
				slog.New(slog.DiscardHandler),
				adminToken,
				apitest.NewMockTokenManager(t),
				tc.verifier(t),
				tc.submitter(t, int64(len(tc.body))),
				apitest.NewMockStatsReader(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}

// compactJSON strips the whitespace from readable JSON, giving the bytes the handler
// produces for additional_info.
func compactJSON(t *testing.T, readable string) []byte {
	t.Helper()

	var compacted bytes.Buffer
	require.NoError(t, json.Compact(&compacted, []byte(readable)))

	return compacted.Bytes()
}
