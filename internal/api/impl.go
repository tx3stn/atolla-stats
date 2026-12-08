// Package api serves the routes defined in openapi.yaml.
package api

import (
	"log/slog"
	"net/http"
)

// Server implements the handler for every operation in openapi.yaml.
type Server struct{}

// NewServer returns a Server.
func NewServer() Server {
	return Server{}
}

// NewHandler returns the configured http handler.
func NewHandler(logger *slog.Logger, adminToken string) http.Handler {
	strictHandler := NewStrictHandlerWithOptions(NewServer(), nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
			writeProblem(w, Problem{
				Code:   "invalid_body",
				Status: http.StatusBadRequest,
				Title:  "the request body isn't valid JSON",
			})
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			logger.Error(
				"handling request",
				slog.String("path", r.URL.Path),
				slog.Any("error", err),
			)
			writeProblem(w, Problem{
				Code:   "internal_error",
				Status: http.StatusInternalServerError,
				Title:  "internal error",
			})
		},
	})

	return HandlerWithOptions(strictHandler, StdHTTPServerOptions{
		BaseRouter:  http.NewServeMux(),
		Middlewares: []MiddlewareFunc{requireAdminToken(adminToken)},
	})
}
