// Package api serves the routes defined in openapi.yaml.
package api

import "net/http"

// Server implements the handler for every operation in openapi.yaml.
type Server struct{}

// NewServer returns a Server.
func NewServer() Server {
	return Server{}
}

// NewHandler returns the configured http handler.
func NewHandler() http.Handler {
	return HandlerFromMux(NewStrictHandler(NewServer(), nil), http.NewServeMux())
}
