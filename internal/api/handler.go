// Package api serves the routes defined in openapi.yaml.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/tx3stn/atolla-stats/internal/tokens"
)

// TokenIssuer issues device tokens.
type TokenIssuer interface {
	Issue(ctx context.Context, username, deviceName string) (tokens.Issued, error)
}

// TokenVerifier returns the username a device token was issued to.
type TokenVerifier interface {
	Verify(ctx context.Context, token string) (string, error)
}

// handler implements every operation in openapi.yaml.
type handler struct {
	tokens TokenIssuer
}

// NewHandler returns the configured http handler.
func NewHandler(
	logger *slog.Logger,
	adminToken string,
	issuer TokenIssuer,
	verifier TokenVerifier,
) http.Handler {
	strictHandler := NewStrictHandlerWithOptions(
		handler{tokens: issuer},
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

				// ListenBrainz clients decide whether to retry from the integer code in
				// this shape, and can't decode a Problem.
				if strings.HasPrefix(r.URL.Path, "/listenbrainz/") {
					writeListenBrainzError(w, ListenBrainzError{
						Code:  http.StatusInternalServerError,
						Error: "internal error",
					})

					return
				}

				writeProblem(w, Problem{
					Code:   ProblemCodeInternal,
					Status: http.StatusInternalServerError,
					Title:  "internal error",
				})
			},
		},
	)

	return HandlerWithOptions(strictHandler, StdHTTPServerOptions{
		Middlewares: []MiddlewareFunc{requireAdminToken(adminToken), deviceToken(verifier)},
	})
}
