package api_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tx3stn/atolla-stats/internal/api"
)

const adminToken = "0123456789abcdef0123456789abcdef"

func TestPostTokensReturnsProblem(t *testing.T) {
	t.Parallel()

	validBody := `{"username":"test-user","deviceName":"test-device"}`

	testCases := map[string]struct {
		authorization  string
		body           string
		expectedStatus int
		expectedCode   api.ProblemCode
	}{
		"ReturnsInvalidTokenWhenTokenMissing": {
			authorization:  "",
			body:           validBody,
			expectedStatus: http.StatusUnauthorized,
			expectedCode:   api.ProblemCodeInvalidToken,
		},
		"ReturnsInvalidTokenWhenTokenWrong": {
			authorization:  "Token wrong",
			body:           validBody,
			expectedStatus: http.StatusUnauthorized,
			expectedCode:   api.ProblemCodeInvalidToken,
		},
		"ReturnsInvalidTokenWhenSchemeWrong": {
			authorization:  "Bearer " + adminToken,
			body:           validBody,
			expectedStatus: http.StatusUnauthorized,
			expectedCode:   api.ProblemCodeInvalidToken,
		},
		"ReturnsMalformedBodyWhenBodyMalformed": {
			authorization:  "Token " + adminToken,
			body:           "{",
			expectedStatus: http.StatusBadRequest,
			expectedCode:   api.ProblemCodeMalformedBody,
		},
		"ReturnsMalformedBodyWhenSchemeLowercaseAndBodyMalformed": {
			authorization:  "token " + adminToken,
			body:           "{",
			expectedStatus: http.StatusBadRequest,
			expectedCode:   api.ProblemCodeMalformedBody,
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

			api.NewHandler(slog.New(slog.DiscardHandler), adminToken).ServeHTTP(rec, req)

			var problem api.Problem
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problem))
			assert.Equal(t, tc.expectedStatus, rec.Code)
			assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
			assert.Equal(t, tc.expectedCode, problem.Code)
			assert.Equal(t, tc.expectedStatus, int(problem.Status))
		})
	}
}
