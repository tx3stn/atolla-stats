package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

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
		UserName: &auth.username,
	}, nil
}

func writeListenBrainzError(w http.ResponseWriter, lbErr ListenBrainzError) {
	body, _ := json.Marshal(lbErr) //nolint:errchkjson

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(int(lbErr.Code))
	_, _ = w.Write(body)
}
