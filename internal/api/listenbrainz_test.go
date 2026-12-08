package api_test

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/tx3stn/atolla-stats/internal/api"
	"github.com/tx3stn/atolla-stats/internal/api/apitest"
	"github.com/tx3stn/atolla-stats/internal/listens"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

var (
	errVerify = errors.New("verify failed")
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
					Return(tokens.Verified{Username: "test-user"}, nil).
					Once()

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
					Return(tokens.Verified{Username: "test-user"}, nil).
					Once()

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
				apitest.NewMockTokenIssuer(t),
				tc.verifier(t),
				apitest.NewMockListenSubmitter(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}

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
		ListenedAt:     new(int64(1765195200)),
		ArtistName:     "Test Artist",
		TrackName:      "Test Track",
		ReleaseName:    "Test Release",
		AdditionalInfo: map[string]any{"submission_client": "test-client"},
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

			return m
		}
	}
	submitting := func(
		batch []listens.Listen,
		err error,
	) func(t *testing.T) *apitest.MockListenSubmitter {
		return func(t *testing.T) *apitest.MockListenSubmitter {
			t.Helper()

			m := apitest.NewMockListenSubmitter(t)
			m.EXPECT().
				Submit(mock.Anything, int64(1), int64(2), listens.TypeSingle, batch).
				Return(err).
				Once()

			return m
		}
	}
	notSubmitting := func(t *testing.T) *apitest.MockListenSubmitter {
		t.Helper()

		return apitest.NewMockListenSubmitter(t)
	}

	testCases := map[string]struct {
		verifier       func(t *testing.T) *apitest.MockTokenVerifier
		submitter      func(t *testing.T) *apitest.MockListenSubmitter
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
				AdditionalInfo: map[string]any{
					"tracknumber":  3.0,
					"artist_names": []any{"Test Artist", "Other Artist"},
				},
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
				apitest.NewMockTokenIssuer(t),
				tc.verifier(t),
				tc.submitter(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}
