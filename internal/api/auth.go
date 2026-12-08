package api

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

func requireAdminToken(adminToken string) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Context().Value(AdminTokenScopes) == nil {
				next.ServeHTTP(w, r)

				return
			}

			scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
			if !strings.EqualFold(scheme, "Token") ||
				subtle.ConstantTimeCompare([]byte(token), []byte(adminToken)) != 1 {
				writeProblem(w, Problem{
					Code:   "unauthorized",
					Status: http.StatusUnauthorized,
					Title:  "the admin token is missing or wrong",
				})

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
