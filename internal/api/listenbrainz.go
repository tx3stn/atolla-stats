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

	if lbErr, ok := unauthorized(auth.err); ok {
		return PostSubmitListens401JSONResponse(lbErr), nil
	}

	if auth.err != nil {
		return nil, fmt.Errorf("verifying token: %w", auth.err)
	}

	batch := make([]listens.Listen, 0, len(request.Body.Payload))
	for _, listen := range request.Body.Payload {
		batch = append(batch, toListen(listen))
	}

	err := h.listens.Submit(
		ctx,
		auth.verified.UserID,
		auth.verified.TokenID,
		listens.ListenType(request.Body.ListenType),
		batch,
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

func toListen(listen Listen) listens.Listen {
	converted := listens.Listen{
		ListenedAt: listen.ListenedAt,
		ArtistName: listen.TrackMetadata.ArtistName,
		TrackName:  listen.TrackMetadata.TrackName,
	}

	if listen.TrackMetadata.ReleaseName != nil {
		converted.ReleaseName = *listen.TrackMetadata.ReleaseName
	}

	if listen.TrackMetadata.AdditionalInfo != nil {
		converted.AdditionalInfo = *listen.TrackMetadata.AdditionalInfo
	}

	return converted
}

func writeListenBrainzError(w http.ResponseWriter, lbErr ListenBrainzError) {
	body, _ := json.Marshal(lbErr) //nolint:errchkjson

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(int(lbErr.Code))
	_, _ = w.Write(body)
}
