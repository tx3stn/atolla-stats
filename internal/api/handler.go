// Package api serves the routes defined in openapi.yaml.
package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/tx3stn/atolla-stats/internal/listens"
	"github.com/tx3stn/atolla-stats/internal/stats"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

// TokenManager issues, lists and revokes device tokens.
type TokenManager interface {
	Issue(ctx context.Context, username, deviceName string) (tokens.Issued, error)
	List(ctx context.Context) ([]tokens.Token, error)
	Revoke(ctx context.Context, tokenID int64) error
}

// TokenVerifier returns the stored token and the user a device token was issued to, and
// records the token's use.
type TokenVerifier interface {
	Verify(ctx context.Context, token string) (tokens.Verified, error)
	TouchToken(ctx context.Context, tokenID int64) error
}

// ListenSubmitter validates and stores listens.
type ListenSubmitter interface {
	Submit(
		ctx context.Context,
		userID, tokenID int64,
		listenType listens.ListenType,
		batch []listens.Listen,
		bodySize int64,
	) error
}

// StatsReader lists a user's listens and ranks their most played items.
type StatsReader interface {
	Listens(ctx context.Context, userID int64, query stats.ListensQuery) ([]stats.Listen, error)
	TopAlbums(ctx context.Context, userID int64, query stats.Query) ([]stats.Album, error)
	TopArtists(ctx context.Context, userID int64, query stats.Query) ([]stats.Artist, error)
	TopPlaylists(ctx context.Context, userID int64, query stats.Query) ([]stats.Playlist, error)
	TopTracks(ctx context.Context, userID int64, query stats.Query) ([]stats.Track, error)
}

// handler implements every operation in openapi.yaml.
type handler struct {
	tokens  TokenManager
	listens ListenSubmitter
	stats   StatsReader
}

// NewHandler returns the configured http handler.
func NewHandler(
	logger *slog.Logger,
	adminToken string,
	manager TokenManager,
	verifier TokenVerifier,
	submitter ListenSubmitter,
	reader StatsReader,
) http.Handler {
	internalError := func(w http.ResponseWriter, r *http.Request, err error) {
		logger.Error(
			"handling request",
			slog.String("path", r.URL.Path),
			slog.Any("error", err),
		)

		// ListenBrainz clients decide whether to retry from the integer code in this shape,
		// and can't decode a Problem.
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
	}

	strictHandler := NewStrictHandlerWithOptions(
		handler{tokens: manager, listens: submitter, stats: reader},
		nil,
		StrictHTTPServerOptions{
			RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
				if strings.HasPrefix(r.URL.Path, "/listenbrainz/") {
					// ListenBrainz checks the token before it parses the body.
					auth, _ := r.Context().Value(deviceAuthKey{}).(deviceAuth)
					if lbErr, ok := unauthorized(auth.err); ok {
						writeListenBrainzError(w, lbErr)

						return
					}

					if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
						writeListenBrainzError(w, ListenBrainzError{
							Code:  http.StatusBadRequest,
							Error: "Payload too large. Payload cannot exceed 10240000 bytes",
						})

						return
					}

					writeListenBrainzError(w, ListenBrainzError{
						Code:  http.StatusBadRequest,
						Error: "Cannot parse JSON document.",
					})

					return
				}

				writeProblem(w, Problem{
					Code:   ProblemCodeMalformedBody,
					Status: http.StatusBadRequest,
					Title:  "malformed body",
				})
			},
			ResponseErrorHandlerFunc: internalError,
		},
	)

	return HandlerWithOptions(strictHandler, StdHTTPServerOptions{
		Middlewares: []MiddlewareFunc{
			requireAdminToken(adminToken),
			deviceToken(verifier, logger),
			limitBody,
		},
		ErrorHandlerFunc: invalidParameter(adminToken, verifier, internalError),
	})
}
