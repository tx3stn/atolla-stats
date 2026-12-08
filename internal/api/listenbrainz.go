package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/tx3stn/atolla-stats/internal/listens"
	"github.com/tx3stn/atolla-stats/internal/tokens"
)

// GetValidateToken handles GET /listenbrainz/1/validate-token.
func (h handler) GetValidateToken(
	ctx context.Context,
	_ GetValidateTokenRequestObject,
) (GetValidateTokenResponseObject, error) {
	auth := ctx.Value(deviceAuthKey{}).(deviceAuth) //nolint:forcetypeassert // set by deviceToken

	switch {
	case errors.Is(auth.err, tokens.ErrMissingToken):
		return GetValidateToken400JSONResponse{
			Code:  http.StatusBadRequest,
			Error: "You need to provide an Authorization token.",
		}, nil
	case errors.Is(auth.err, tokens.ErrUnknownToken):
		return GetValidateToken200JSONResponse{
			Code:    ValidateTokenResponseCodeN200,
			Message: ValidateTokenResponseMessageTokenInvalid,
			Valid:   false,
		}, nil
	case auth.err != nil:
		return nil, fmt.Errorf("verifying token: %w", auth.err)
	}

	return GetValidateToken200JSONResponse{
		Code:     ValidateTokenResponseCodeN200,
		Message:  ValidateTokenResponseMessageTokenValid,
		Valid:    true,
		UserName: &auth.verified.Username,
	}, nil
}

// PostSubmitListens handles POST /listenbrainz/1/submit-listens.
func (h handler) PostSubmitListens(
	ctx context.Context,
	request PostSubmitListensRequestObject,
) (PostSubmitListensResponseObject, error) {
	auth := ctx.Value(deviceAuthKey{}).(deviceAuth) //nolint:forcetypeassert // set by deviceToken
	body := ctx.Value(bodyKey{}).(*countedBody)     //nolint:forcetypeassert // set by limitBody

	if lbErr, ok := unauthorized(auth.err); ok {
		return PostSubmitListens401JSONResponse(lbErr), nil
	}

	if auth.err != nil {
		return nil, fmt.Errorf("verifying token: %w", auth.err)
	}

	batch := make([]listens.Listen, 0, len(request.Body.Payload))
	for _, listen := range request.Body.Payload {
		converted, err := toListen(listen)
		if err != nil {
			return nil, err
		}

		batch = append(batch, converted)
	}

	err := h.listens.Submit(
		ctx,
		auth.verified.UserID,
		auth.verified.TokenID,
		listens.ListenType(request.Body.ListenType),
		batch,
		body.read,
	)

	var (
		listenErr listens.ListenError
		ruleErr   listens.Error
	)

	switch {
	case errors.As(err, &listenErr):
		index := int64(listenErr.Index)

		return PostSubmitListens400JSONResponse{
			Code:        http.StatusBadRequest,
			Error:       listenErr.Error(),
			ListenIndex: &index,
		}, nil
	case errors.As(err, &ruleErr):
		return PostSubmitListens400JSONResponse{
			Code:  http.StatusBadRequest,
			Error: ruleErr.Error(),
		}, nil
	case err != nil:
		return nil, fmt.Errorf("submitting listens: %w", err)
	}

	return PostSubmitListens200JSONResponse{Status: SubmitListensResponseStatusOk}, nil
}

// unauthorized returns ListenBrainz's 401 for a missing or unknown device token.
func unauthorized(err error) (ListenBrainzError, bool) {
	switch {
	case errors.Is(err, tokens.ErrMissingToken):
		return ListenBrainzError{
			Code:  http.StatusUnauthorized,
			Error: "You need to provide an Authorization header.",
		}, true
	case errors.Is(err, tokens.ErrUnknownToken):
		return ListenBrainzError{
			Code:  http.StatusUnauthorized,
			Error: "Invalid authorization token.",
		}, true
	}

	return ListenBrainzError{}, false
}

func toListen(listen Listen) (listens.Listen, error) {
	converted := listens.Listen{
		ListenedAt:  listen.ListenedAt,
		ArtistName:  listen.TrackMetadata.ArtistName,
		TrackName:   listen.TrackMetadata.TrackName,
		ReleaseName: valueOf(listen.TrackMetadata.ReleaseName),
	}

	info := listen.TrackMetadata.AdditionalInfo
	if info == nil {
		return converted, nil
	}

	raw, err := json.Marshal(info)
	if err != nil {
		return listens.Listen{}, fmt.Errorf("encoding additional_info: %w", err)
	}

	converted.AdditionalInfo = raw
	converted.Duration = info.Duration
	converted.DurationMs = info.DurationMs
	converted.DurationPlayed = info.DurationPlayed
	converted.DurationPlayedMs = info.DurationPlayedMs
	converted.RecordingMBID = valueOf(info.RecordingMbid)
	converted.ReleaseMBID = valueOf(info.ReleaseMbid)
	converted.ReleaseGroupMBID = valueOf(info.ReleaseGroupMbid)
	converted.TrackMBID = valueOf(info.TrackMbid)
	converted.ArtistMBIDs = valueOf(info.ArtistMbids)
	converted.WorkMBIDs = valueOf(info.WorkMbids)
	converted.Tags = valueOf(info.Tags)
	converted.SubmissionClient = valueOf(info.SubmissionClient)
	converted.SubmissionClientVersion = valueOf(info.SubmissionClientVersion)
	converted.MediaServer = (*string)(info.MediaServer)
	converted.MediaServerID = valueOf(info.MediaServerId)
	converted.MediaServerItemID = valueOf(info.MediaServerItemId)
	converted.MediaServerAlbumID = valueOf(info.MediaServerAlbumId)
	converted.MediaServerPlaylistID = valueOf(info.MediaServerPlaylistId)
	converted.MediaServerArtistIDs = valueOf(info.MediaServerArtistIds)
	converted.MediaServerAlbumArtistIDs = valueOf(info.MediaServerAlbumArtistIds)

	return converted, nil
}

// valueOf returns what p points to, or the zero value when p is nil.
func valueOf[T any](p *T) T {
	if p == nil {
		var zero T

		return zero
	}

	return *p
}

func writeListenBrainzError(w http.ResponseWriter, lbErr ListenBrainzError) {
	body, _ := json.Marshal(lbErr) //nolint:errchkjson

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(int(lbErr.Code))
	_, _ = w.Write(body)
}
