// Package api serves the routes defined in openapi.yaml.
package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/tx3stn/atolla-stats/internal/tokens"
)

// TokenIssuer issues device tokens.
type TokenIssuer interface {
	Issue(ctx context.Context, username, deviceName string) (tokens.Issued, error)
}

// Server implements the handler for every operation in openapi.yaml.
type Server struct {
	tokens TokenIssuer
}

// NewHandler returns the configured http handler.
func NewHandler(logger *slog.Logger, adminToken string, issuer TokenIssuer) http.Handler {
	strictHandler := NewStrictHandlerWithOptions(
		Server{tokens: issuer},
		nil,
		StrictHTTPServerOptions{
			RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
				writeProblem(w, Problem{
					Code:   ProblemCodeMalformedBody,
					Status: http.StatusBadRequest,
					Title:  "malformed body",
				})
			},
			ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
				logger.Error(
					"handling request",
					slog.String("path", r.URL.Path),
					slog.Any("error", err),
				)
				writeProblem(w, Problem{
					Code:   ProblemCodeInternal,
					Status: http.StatusInternalServerError,
					Title:  "internal error",
				})
			},
		},
	)

	return HandlerWithOptions(strictHandler, StdHTTPServerOptions{
		BaseRouter:  http.NewServeMux(),
		Middlewares: []MiddlewareFunc{requireAdminToken(adminToken)},
	})
}
