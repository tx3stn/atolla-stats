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
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

const adminToken = "0123456789abcdef0123456789abcdef"

var errIssue = errors.New("issue failed")

func TestPostTokens(t *testing.T) {
	t.Parallel()

	validBody := `{"username":"test-user","deviceName":"test-device"}`

	testCases := map[string]struct {
		adminToken          string
		issuer              func(t *testing.T) *apitest.MockTokenIssuer
		authorization       string
		body                string
		expectedStatus      int
		expectedContentType string
		expectedBody        string
	}{
		"ReturnsCreatedWhenValid": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				m := apitest.NewMockTokenIssuer(t)
				m.EXPECT().
					Issue(mock.Anything, "test-user", "test-device").
					Return(tokens.Issued{
						Username:   "test-user",
						DeviceName: "test-device",
						Token:      "test-token",
					}, nil).
					Once()

				return m
			},
			authorization:       "Token " + adminToken,
			body:                validBody,
			expectedStatus:      http.StatusCreated,
			expectedContentType: "application/json",
			expectedBody:        `{"username":"test-user","deviceName":"test-device","token":"test-token"}`,
		},
		"ReturnsInvalidUsernameWhenUsernameInvalid": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				m := apitest.NewMockTokenIssuer(t)
				m.EXPECT().
					Issue(mock.Anything, "test user", "test-device").
					Return(tokens.Issued{}, tokens.ErrInvalidUsername).
					Once()

				return m
			},
			authorization:       "Token " + adminToken,
			body:                `{"username":"test user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_username","status":400,"title":"invalid username"}`,
		},
		"ReturnsInvalidDeviceNameWhenDeviceNameInvalid": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				m := apitest.NewMockTokenIssuer(t)
				m.EXPECT().
					Issue(mock.Anything, "test-user", "test/device").
					Return(tokens.Issued{}, tokens.ErrInvalidDeviceName).
					Once()

				return m
			},
			authorization:       "Token " + adminToken,
			body:                `{"username":"test-user","deviceName":"test/device"}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_device_name","status":400,"title":"invalid device name"}`,
		},
		"ReturnsInternalWhenIssueFails": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				m := apitest.NewMockTokenIssuer(t)
				m.EXPECT().
					Issue(mock.Anything, "test-user", "test-device").
					Return(tokens.Issued{}, errIssue).
					Once()

				return m
			},
			authorization:       "Token " + adminToken,
			body:                validBody,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
		"ReturnsInvalidTokenWhenTokenMissing": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				return apitest.NewMockTokenIssuer(t)
			},
			authorization:       "",
			body:                validBody,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInvalidTokenWhenTokenWrong": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				return apitest.NewMockTokenIssuer(t)
			},
			authorization:       "Token wrong",
			body:                validBody,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInvalidTokenWhenSchemeWrong": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				return apitest.NewMockTokenIssuer(t)
			},
			authorization:       "Bearer " + adminToken,
			body:                validBody,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsMalformedBodyWhenBodyMalformed": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				return apitest.NewMockTokenIssuer(t)
			},
			authorization:       "Token " + adminToken,
			body:                "{",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"malformed_body","status":400,"title":"malformed body"}`,
		},
		"ReturnsMalformedBodyWhenSchemeLowercaseAndBodyMalformed": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				return apitest.NewMockTokenIssuer(t)
			},
			authorization:       "token " + adminToken,
			body:                "{",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"malformed_body","status":400,"title":"malformed body"}`,
		},
		"ReturnsInvalidTokenWhenTokenAndAdminTokenEmpty": {
			adminToken: "",
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				return apitest.NewMockTokenIssuer(t)
			},
			authorization:       "Token ",
			body:                validBody,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsMalformedBodyWhenBodyHasUnknownField": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				return apitest.NewMockTokenIssuer(t)
			},
			authorization:       "Token " + adminToken,
			body:                `{"username":"test-user","deviceName":"test-device","extra":1}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"malformed_body","status":400,"title":"malformed body"}`,
		},
		"ReturnsMalformedBodyWhenFieldNameCaseDiffers": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				return apitest.NewMockTokenIssuer(t)
			},
			authorization:       "Token " + adminToken,
			body:                `{"USERNAME":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"malformed_body","status":400,"title":"malformed body"}`,
		},
		"ReturnsMalformedBodyWhenFieldNameDuplicated": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				return apitest.NewMockTokenIssuer(t)
			},
			authorization:       "Token " + adminToken,
			body:                `{"username":"test-user","username":"other-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"malformed_body","status":400,"title":"malformed body"}`,
		},
		"ReturnsMalformedBodyWhenBodyHasTrailingData": {
			adminToken: adminToken,
			issuer: func(t *testing.T) *apitest.MockTokenIssuer {
				t.Helper()

				return apitest.NewMockTokenIssuer(t)
			},
			authorization:       "Token " + adminToken,
			body:                validBody + " trailing",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"malformed_body","status":400,"title":"malformed body"}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(
				t.Context(),
				http.MethodPost,
				"/tokens",
				strings.NewReader(tc.body),
			)
			req.Header.Set("Authorization", tc.authorization)

			rec := httptest.NewRecorder()

			api.NewHandler(
				slog.New(slog.DiscardHandler),
				tc.adminToken,
				tc.issuer(t),
				apitest.NewMockTokenVerifier(t),
				apitest.NewMockListenSubmitter(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}
