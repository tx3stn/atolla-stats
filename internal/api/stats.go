package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/tx3stn/atolla-stats/internal/stats"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

// GetStatsTracks handles GET /stats/tracks.
func (h handler) GetStatsTracks(
	ctx context.Context,
	request GetStatsTracksRequestObject,
) (GetStatsTracksResponseObject, error) {
	auth := ctx.Value(deviceAuthKey{}).(deviceAuth) //nolint:forcetypeassert // set by deviceToken

	if problem, ok := deviceUnauthorized(auth.err); ok {
		return GetStatsTracks401ApplicationProblemPlusJSONResponse{
			DeviceUnauthorizedApplicationProblemPlusJSONResponse(problem),
		}, nil
	}

	if auth.err != nil {
		return nil, fmt.Errorf("verifying token: %w", auth.err)
	}

	tracks, err := h.stats.TopTracks(ctx, auth.verified.UserID, stats.Query{
		From:    request.Params.From,
		To:      request.Params.To,
		Limit:   request.Params.Limit,
		OrderBy: stats.OrderBy(request.Params.OrderBy),
	})

	var queryErr stats.Error

	switch {
	case errors.As(err, &queryErr):
		return GetStatsTracks400ApplicationProblemPlusJSONResponse{
			InvalidStatsQueryApplicationProblemPlusJSONResponse(statsProblem(queryErr)),
		}, nil
	case err != nil:
		return nil, fmt.Errorf("ranking tracks: %w", err)
	}

	response := GetStatsTracks200JSONResponse{Tracks: make([]TrackStats, 0, len(tracks))}
	for _, track := range tracks {
		response.Tracks = append(response.Tracks, TrackStats{
			MediaServerId: track.MediaServerID,
			TrackId:       track.TrackID,
			TrackName:     track.TrackName,
			ArtistName:    track.ArtistName,
			AlbumName:     track.AlbumName,
			ListenCount:   track.ListenCount,
			ListenedMs:    track.ListenedMs,
		})
	}

	return response, nil
}

// GetStatsAlbums handles GET /stats/albums.
func (h handler) GetStatsAlbums(
	ctx context.Context,
	request GetStatsAlbumsRequestObject,
) (GetStatsAlbumsResponseObject, error) {
	auth := ctx.Value(deviceAuthKey{}).(deviceAuth) //nolint:forcetypeassert // set by deviceToken

	if problem, ok := deviceUnauthorized(auth.err); ok {
		return GetStatsAlbums401ApplicationProblemPlusJSONResponse{
			DeviceUnauthorizedApplicationProblemPlusJSONResponse(problem),
		}, nil
	}

	if auth.err != nil {
		return nil, fmt.Errorf("verifying token: %w", auth.err)
	}

	albums, err := h.stats.TopAlbums(ctx, auth.verified.UserID, stats.Query{
		From:    request.Params.From,
		To:      request.Params.To,
		Limit:   request.Params.Limit,
		OrderBy: stats.OrderBy(request.Params.OrderBy),
	})

	var queryErr stats.Error

	switch {
	case errors.As(err, &queryErr):
		return GetStatsAlbums400ApplicationProblemPlusJSONResponse{
			InvalidStatsQueryApplicationProblemPlusJSONResponse(statsProblem(queryErr)),
		}, nil
	case err != nil:
		return nil, fmt.Errorf("ranking albums: %w", err)
	}

	response := GetStatsAlbums200JSONResponse{Albums: make([]AlbumStats, 0, len(albums))}
	for _, album := range albums {
		response.Albums = append(response.Albums, AlbumStats{
			MediaServerId: album.MediaServerID,
			AlbumId:       album.AlbumID,
			AlbumName:     album.AlbumName,
			ListenCount:   album.ListenCount,
			ListenedMs:    album.ListenedMs,
		})
	}

	return response, nil
}

// GetStatsArtists handles GET /stats/artists.
//
//nolint:dupl // oapi-codegen generates separate types for each operation
func (h handler) GetStatsArtists(
	ctx context.Context,
	request GetStatsArtistsRequestObject,
) (GetStatsArtistsResponseObject, error) {
	auth := ctx.Value(deviceAuthKey{}).(deviceAuth) //nolint:forcetypeassert // set by deviceToken

	if problem, ok := deviceUnauthorized(auth.err); ok {
		return GetStatsArtists401ApplicationProblemPlusJSONResponse{
			DeviceUnauthorizedApplicationProblemPlusJSONResponse(problem),
		}, nil
	}

	if auth.err != nil {
		return nil, fmt.Errorf("verifying token: %w", auth.err)
	}

	artists, err := h.stats.TopArtists(ctx, auth.verified.UserID, stats.Query{
		From:    request.Params.From,
		To:      request.Params.To,
		Limit:   request.Params.Limit,
		OrderBy: stats.OrderBy(request.Params.OrderBy),
	})

	var queryErr stats.Error

	switch {
	case errors.As(err, &queryErr):
		return GetStatsArtists400ApplicationProblemPlusJSONResponse{
			InvalidStatsQueryApplicationProblemPlusJSONResponse(statsProblem(queryErr)),
		}, nil
	case err != nil:
		return nil, fmt.Errorf("ranking artists: %w", err)
	}

	response := GetStatsArtists200JSONResponse{Artists: make([]ArtistStats, 0, len(artists))}
	for _, artist := range artists {
		response.Artists = append(response.Artists, ArtistStats{
			MediaServerId: artist.MediaServerID,
			ArtistId:      artist.ArtistID,
			ListenCount:   artist.ListenCount,
			ListenedMs:    artist.ListenedMs,
		})
	}

	return response, nil
}

// GetStatsPlaylists handles GET /stats/playlists.
//
//nolint:dupl // oapi-codegen generates separate types for each operation
func (h handler) GetStatsPlaylists(
	ctx context.Context,
	request GetStatsPlaylistsRequestObject,
) (GetStatsPlaylistsResponseObject, error) {
	auth := ctx.Value(deviceAuthKey{}).(deviceAuth) //nolint:forcetypeassert // set by deviceToken

	if problem, ok := deviceUnauthorized(auth.err); ok {
		return GetStatsPlaylists401ApplicationProblemPlusJSONResponse{
			DeviceUnauthorizedApplicationProblemPlusJSONResponse(problem),
		}, nil
	}

	if auth.err != nil {
		return nil, fmt.Errorf("verifying token: %w", auth.err)
	}

	playlists, err := h.stats.TopPlaylists(ctx, auth.verified.UserID, stats.Query{
		From:    request.Params.From,
		To:      request.Params.To,
		Limit:   request.Params.Limit,
		OrderBy: stats.OrderBy(request.Params.OrderBy),
	})

	var queryErr stats.Error

	switch {
	case errors.As(err, &queryErr):
		return GetStatsPlaylists400ApplicationProblemPlusJSONResponse{
			InvalidStatsQueryApplicationProblemPlusJSONResponse(statsProblem(queryErr)),
		}, nil
	case err != nil:
		return nil, fmt.Errorf("ranking playlists: %w", err)
	}

	response := GetStatsPlaylists200JSONResponse{
		Playlists: make([]PlaylistStats, 0, len(playlists)),
	}
	for _, playlist := range playlists {
		response.Playlists = append(response.Playlists, PlaylistStats{
			MediaServerId: playlist.MediaServerID,
			PlaylistId:    playlist.PlaylistID,
			ListenCount:   playlist.ListenCount,
			ListenedMs:    playlist.ListenedMs,
		})
	}

	return response, nil
}

// invalidStatsParameter answers a stats query parameter that's missing or doesn't parse,
// once the device token checks out.
func invalidStatsParameter(
	w http.ResponseWriter,
	r *http.Request,
	err error,
	verifier TokenVerifier,
	internalError func(http.ResponseWriter, *http.Request, error),
) {
	_, verifyErr := verifier.Verify(r.Context(), headerToken(r))

	if problem, ok := deviceUnauthorized(verifyErr); ok {
		writeProblem(w, problem)

		return
	}

	if verifyErr != nil {
		internalError(w, r, fmt.Errorf("verifying token: %w", verifyErr))

		return
	}

	writeProblem(w, statsProblem(statsParamError(err)))
}

// statsParamError returns the stats error for a query parameter that's missing or doesn't
// parse. The generated wrapper reports both with the parameter's name.
//
//nolint:goconst // the generated wrapper's parameter names
func statsParamError(err error) stats.Error {
	var name string

	if required, ok := errors.AsType[*RequiredParamError](err); ok {
		name = required.ParamName
	}

	if invalid, ok := errors.AsType[*InvalidParamFormatError](err); ok {
		name = invalid.ParamName
	}

	switch name {
	case "limit":
		return stats.ErrInvalidLimit
	case "orderBy":
		return stats.ErrInvalidOrderBy
	default:
		// from and to
		return stats.ErrInvalidRange
	}
}

// statsProblem returns the 400 for an invalid stats query, titled with the error's message.
func statsProblem(err stats.Error) Problem {
	var code ProblemCode

	switch err {
	case stats.ErrInvalidRange:
		code = ProblemCodeInvalidRange
	case stats.ErrInvalidLimit:
		code = ProblemCodeInvalidLimit
	case stats.ErrInvalidOrderBy:
		code = ProblemCodeInvalidOrderBy
	}

	return Problem{
		Code:   code,
		Status: http.StatusBadRequest,
		Title:  err.Error(),
	}
}

// deviceUnauthorized returns the 401 for a missing or unknown device token.
func deviceUnauthorized(err error) (Problem, bool) {
	if errors.Is(err, tokens.ErrMissingToken) || errors.Is(err, tokens.ErrUnknownToken) {
		return invalidToken(), true
	}

	return Problem{}, false
}

// GetStatsListens handles GET /stats/listens.
func (h handler) GetStatsListens(
	ctx context.Context,
	request GetStatsListensRequestObject,
) (GetStatsListensResponseObject, error) {
	auth := ctx.Value(deviceAuthKey{}).(deviceAuth) //nolint:forcetypeassert // set by deviceToken

	if problem, ok := deviceUnauthorized(auth.err); ok {
		return GetStatsListens401ApplicationProblemPlusJSONResponse{
			DeviceUnauthorizedApplicationProblemPlusJSONResponse(problem),
		}, nil
	}

	if auth.err != nil {
		return nil, fmt.Errorf("verifying token: %w", auth.err)
	}

	listens, err := h.stats.Listens(ctx, auth.verified.UserID, stats.ListensQuery{
		From:    request.Params.From,
		To:      request.Params.To,
		Limit:   request.Params.Limit,
		OrderBy: stats.ListenOrder(request.Params.OrderBy),
	})

	var queryErr stats.Error

	switch {
	case errors.As(err, &queryErr):
		return GetStatsListens400ApplicationProblemPlusJSONResponse{
			InvalidStatsQueryApplicationProblemPlusJSONResponse(statsProblem(queryErr)),
		}, nil
	case err != nil:
		return nil, fmt.Errorf("listing listens: %w", err)
	}

	response := GetStatsListens200JSONResponse{Listens: make([]StoredListen, 0, len(listens))}
	for _, listen := range listens {
		response.Listens = append(response.Listens, StoredListen{
			ListenedAt:    listen.ListenedAt,
			MediaServerId: listen.MediaServerID,
			TrackId:       listen.TrackID,
			TrackName:     listen.TrackName,
			ArtistName:    listen.ArtistName,
			ArtistIds:     listen.ArtistIDs,
			AlbumId:       listen.AlbumID,
			AlbumName:     listen.AlbumName,
			PlaylistId:    listen.PlaylistID,
			ListenedMs:    listen.ListenedMs,
		})
	}

	return response, nil
}
