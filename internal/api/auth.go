package api

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/tx3stn/atolla-stats/internal/tokens"
)

type deviceAuthKey struct{}

// deviceAuth is the result of verifying a request's device token.
type deviceAuth struct {
	verified tokens.Verified
	err      error
}

// headerToken returns the token from a `Token <token>` Authorization header, or "" when
// the header is missing or uses another scheme.
func headerToken(r *http.Request) string {
	scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if !strings.EqualFold(scheme, "Token") {
		return ""
	}

	return token
}

func requireAdminToken(adminToken string) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Context().Value(AdminTokenScopes) == nil {
				next.ServeHTTP(w, r)

				return
			}

			token := headerToken(r)
			if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(adminToken)) != 1 {
				writeProblem(w, Problem{
					Code:   ProblemCodeInvalidToken,
					Status: http.StatusUnauthorized,
					Title:  "invalid token",
				})

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// deviceToken verifies the device token and stores the result for the handler. It never
// writes a response: validate-token answers an unknown token with a 200.
func deviceToken(verifier TokenVerifier) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Context().Value(DeviceTokenScopes) == nil {
				next.ServeHTTP(w, r)

				return
			}

			verified, err := verifier.Verify(r.Context(), headerToken(r))
			ctx := context.WithValue(
				r.Context(),
				deviceAuthKey{},
				deviceAuth{verified: verified, err: err},
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
