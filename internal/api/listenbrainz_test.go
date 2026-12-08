package api_test

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/tx3stn/atolla-stats/internal/api"
	"github.com/tx3stn/atolla-stats/internal/api/apitest"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

var errVerify = errors.New("verify failed")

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
				m.EXPECT().Verify(mock.Anything, "test-token").Return("test-user", nil).Once()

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
				m.EXPECT().Verify(mock.Anything, "test-token").Return("test-user", nil).Once()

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
					Return("", tokens.ErrUnknownToken).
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
				m.EXPECT().Verify(mock.Anything, "").Return("", tokens.ErrMissingToken).Once()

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
				m.EXPECT().Verify(mock.Anything, "").Return("", tokens.ErrMissingToken).Once()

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
				m.EXPECT().Verify(mock.Anything, "test-token").Return("", errVerify).Once()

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
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}
