package api_test

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/tx3stn/atolla-stats/internal/api"
	"github.com/tx3stn/atolla-stats/internal/api/apitest"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

const adminToken = "0123456789abcdef0123456789abcdef"

var (
	errIssue  = errors.New("issue failed")
	errList   = errors.New("list failed")
	errRevoke = errors.New("revoke failed")
)

func TestPostTokens(t *testing.T) {
	t.Parallel()

	validBody := `{"username":"test-user","deviceName":"test-device"}`

	testCases := map[string]struct {
		adminToken          string
		manager             func(t *testing.T) *apitest.MockTokenManager
		authorization       string
		body                string
		expectedStatus      int
		expectedContentType string
		expectedBody        string
	}{
		"ReturnsCreatedWhenValid": {
			adminToken: adminToken,
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				m := apitest.NewMockTokenManager(t)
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
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				m := apitest.NewMockTokenManager(t)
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
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				m := apitest.NewMockTokenManager(t)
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
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				m := apitest.NewMockTokenManager(t)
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
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				return apitest.NewMockTokenManager(t)
			},
			authorization:       "",
			body:                validBody,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInvalidTokenWhenTokenWrong": {
			adminToken: adminToken,
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				return apitest.NewMockTokenManager(t)
			},
			authorization:       "Token wrong",
			body:                validBody,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInvalidTokenWhenSchemeWrong": {
			adminToken: adminToken,
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				return apitest.NewMockTokenManager(t)
			},
			authorization:       "Bearer " + adminToken,
			body:                validBody,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsMalformedBodyWhenBodyMalformed": {
			adminToken: adminToken,
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				return apitest.NewMockTokenManager(t)
			},
			authorization:       "Token " + adminToken,
			body:                "{",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"malformed_body","status":400,"title":"malformed body"}`,
		},
		"ReturnsMalformedBodyWhenSchemeLowercaseAndBodyMalformed": {
			adminToken: adminToken,
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				return apitest.NewMockTokenManager(t)
			},
			authorization:       "token " + adminToken,
			body:                "{",
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"malformed_body","status":400,"title":"malformed body"}`,
		},
		"ReturnsInvalidTokenWhenTokenAndAdminTokenEmpty": {
			adminToken: "",
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				return apitest.NewMockTokenManager(t)
			},
			authorization:       "Token ",
			body:                validBody,
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsMalformedBodyWhenBodyHasUnknownField": {
			adminToken: adminToken,
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				return apitest.NewMockTokenManager(t)
			},
			authorization:       "Token " + adminToken,
			body:                `{"username":"test-user","deviceName":"test-device","extra":1}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"malformed_body","status":400,"title":"malformed body"}`,
		},
		"ReturnsMalformedBodyWhenFieldNameCaseDiffers": {
			adminToken: adminToken,
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				return apitest.NewMockTokenManager(t)
			},
			authorization:       "Token " + adminToken,
			body:                `{"USERNAME":"test-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"malformed_body","status":400,"title":"malformed body"}`,
		},
		"ReturnsMalformedBodyWhenFieldNameDuplicated": {
			adminToken: adminToken,
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				return apitest.NewMockTokenManager(t)
			},
			authorization:       "Token " + adminToken,
			body:                `{"username":"test-user","username":"other-user","deviceName":"test-device"}`,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"malformed_body","status":400,"title":"malformed body"}`,
		},
		"ReturnsMalformedBodyWhenBodyHasTrailingData": {
			adminToken: adminToken,
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				return apitest.NewMockTokenManager(t)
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
				tc.manager(t),
				apitest.NewMockTokenVerifier(t),
				apitest.NewMockListenSubmitter(t),
				apitest.NewMockStatsReader(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}

func TestGetTokens(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, 12, 9, 8, 39, 27, 0, time.UTC)
	lastUsedAt := time.Date(2026, 12, 9, 9, 12, 3, 0, time.UTC)

	testCases := map[string]struct {
		manager             func(t *testing.T) *apitest.MockTokenManager
		authorization       string
		expectedStatus      int
		expectedContentType string
		expectedBody        string
	}{
		"ReturnsTokens": {
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				m := apitest.NewMockTokenManager(t)
				m.EXPECT().List(mock.Anything).Return([]tokens.Token{
					{
						ID:         1,
						Username:   "test-user",
						DeviceName: "test-device",
						CreatedAt:  createdAt,
						LastUsedAt: &lastUsedAt,
					},
					{
						ID:         2,
						Username:   "test-user",
						DeviceName: "other-device",
						CreatedAt:  createdAt,
					},
				}, nil).Once()

				return m
			},
			authorization:       "Token " + adminToken,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody: `{
				"tokens": [
					{
						"tokenId": 1,
						"username": "test-user",
						"deviceName": "test-device",
						"createdAt": "2026-12-09T08:39:27Z",
						"lastUsedAt": "2026-12-09T09:12:03Z"
					},
					{
						"tokenId": 2,
						"username": "test-user",
						"deviceName": "other-device",
						"createdAt": "2026-12-09T08:39:27Z",
						"lastUsedAt": null
					}
				]
			}`,
		},
		"ReturnsEmptyListWhenNoTokens": {
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				m := apitest.NewMockTokenManager(t)
				m.EXPECT().List(mock.Anything).Return(nil, nil).Once()

				return m
			},
			authorization:       "Token " + adminToken,
			expectedStatus:      http.StatusOK,
			expectedContentType: "application/json",
			expectedBody:        `{"tokens":[]}`,
		},
		"ReturnsInternalWhenListFails": {
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				m := apitest.NewMockTokenManager(t)
				m.EXPECT().List(mock.Anything).Return(nil, errList).Once()

				return m
			},
			authorization:       "Token " + adminToken,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
		"ReturnsInvalidTokenWhenTokenWrong": {
			manager: func(t *testing.T) *apitest.MockTokenManager {
				t.Helper()

				return apitest.NewMockTokenManager(t)
			},
			authorization:       "Token wrong",
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/tokens", nil)
			req.Header.Set("Authorization", tc.authorization)

			rec := httptest.NewRecorder()

			api.NewHandler(
				slog.New(slog.DiscardHandler),
				adminToken,
				tc.manager(t),
				apitest.NewMockTokenVerifier(t),
				apitest.NewMockListenSubmitter(t),
				apitest.NewMockStatsReader(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}

func TestDeleteToken(t *testing.T) {
	t.Parallel()

	revoking := func(err error) func(t *testing.T) *apitest.MockTokenManager {
		return func(t *testing.T) *apitest.MockTokenManager {
			t.Helper()

			m := apitest.NewMockTokenManager(t)
			m.EXPECT().Revoke(mock.Anything, int64(2)).Return(err).Once()

			return m
		}
	}
	notCalled := func(t *testing.T) *apitest.MockTokenManager {
		t.Helper()

		return apitest.NewMockTokenManager(t)
	}

	testCases := map[string]struct {
		manager             func(t *testing.T) *apitest.MockTokenManager
		path                string
		authorization       string
		expectedStatus      int
		expectedContentType string
		expectedBody        string
	}{
		"ReturnsNoContentWhenRevoked": {
			manager:        revoking(nil),
			path:           "/tokens/2",
			authorization:  "Token " + adminToken,
			expectedStatus: http.StatusNoContent,
		},
		"ReturnsTokenNotFoundWhenTokenUnknown": {
			manager:             revoking(tokens.ErrTokenNotFound),
			path:                "/tokens/2",
			authorization:       "Token " + adminToken,
			expectedStatus:      http.StatusNotFound,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"token_not_found","status":404,"title":"token not found"}`,
		},
		"ReturnsInternalWhenRevokeFails": {
			manager:             revoking(errRevoke),
			path:                "/tokens/2",
			authorization:       "Token " + adminToken,
			expectedStatus:      http.StatusInternalServerError,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"internal","status":500,"title":"internal error"}`,
		},
		"ReturnsInvalidTokenIDWhenIDNotInteger": {
			manager:             notCalled,
			path:                "/tokens/abc",
			authorization:       "Token " + adminToken,
			expectedStatus:      http.StatusBadRequest,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token_id","status":400,"title":"invalid token id"}`,
		},
		"ReturnsInvalidTokenWhenIDNotIntegerAndTokenMissing": {
			manager:             notCalled,
			path:                "/tokens/abc",
			authorization:       "",
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
		"ReturnsInvalidTokenWhenTokenWrong": {
			manager:             notCalled,
			path:                "/tokens/2",
			authorization:       "Token wrong",
			expectedStatus:      http.StatusUnauthorized,
			expectedContentType: "application/problem+json",
			expectedBody:        `{"code":"invalid_token","status":401,"title":"invalid token"}`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, tc.path, nil)
			req.Header.Set("Authorization", tc.authorization)

			rec := httptest.NewRecorder()

			api.NewHandler(
				slog.New(slog.DiscardHandler),
				adminToken,
				tc.manager(t),
				apitest.NewMockTokenVerifier(t),
				apitest.NewMockListenSubmitter(t),
				apitest.NewMockStatsReader(t),
			).ServeHTTP(rec, req)

			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, tc.expectedContentType, rec.Header().Get("Content-Type"))

			if tc.expectedBody == "" {
				assert.Empty(t, rec.Body.String())

				return
			}

			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
		})
	}
}
