package api

import (
	"context"
	"crypto/subtle"
	"log/slog"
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

func isAdminToken(r *http.Request, adminToken string) bool {
	token := headerToken(r)

	return token != "" && subtle.ConstantTimeCompare([]byte(token), []byte(adminToken)) == 1
}

func requireAdminToken(adminToken string) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Context().Value(AdminTokenScopes) == nil {
				next.ServeHTTP(w, r)

				return
			}

			if !isAdminToken(r, adminToken) {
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

// invalidParameter answers a path parameter that doesn't parse. The generated wrapper
// parses path parameters before any middleware runs, so the admin token is checked here.
func invalidParameter(adminToken string) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, _ error) {
		if !isAdminToken(r, adminToken) {
			writeProblem(w, Problem{
				Code:   ProblemCodeInvalidToken,
				Status: http.StatusUnauthorized,
				Title:  "invalid token",
			})

			return
		}

		writeProblem(w, Problem{
			Code:   ProblemCodeInvalidTokenId,
			Status: http.StatusBadRequest,
			Title:  "invalid token id",
		})
	}
}

// deviceToken verifies the device token and stores the result for the handler. It never
// writes a response: validate-token answers an unknown token with a 200. A failed write of
// the token's last use is logged and the request carries on.
func deviceToken(verifier TokenVerifier, logger *slog.Logger) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Context().Value(DeviceTokenScopes) == nil {
				next.ServeHTTP(w, r)

				return
			}

			verified, err := verifier.Verify(r.Context(), headerToken(r))
			if err == nil {
				if touchErr := verifier.TouchToken(r.Context(), verified.TokenID); touchErr != nil {
					logger.Warn(
						"recording token use",
						slog.Int64("token_id", verified.TokenID),
						slog.Any("error", touchErr),
					)
				}
			}

			ctx := context.WithValue(
				r.Context(),
				deviceAuthKey{},
				deviceAuth{verified: verified, err: err},
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
