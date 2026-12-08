package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/tx3stn/atolla-stats/internal/tokens"
)

// PostTokens handles POST /tokens.
func (h handler) PostTokens(
	ctx context.Context,
	request PostTokensRequestObject,
) (PostTokensResponseObject, error) {
	issued, err := h.tokens.Issue(ctx, request.Body.Username, request.Body.DeviceName)

	switch {
	case errors.Is(err, tokens.ErrInvalidUsername):
		return PostTokens400ApplicationProblemPlusJSONResponse{
			Code:   ProblemCodeInvalidUsername,
			Status: http.StatusBadRequest,
			Title:  "invalid username",
		}, nil
	case errors.Is(err, tokens.ErrInvalidDeviceName):
		return PostTokens400ApplicationProblemPlusJSONResponse{
			Code:   ProblemCodeInvalidDeviceName,
			Status: http.StatusBadRequest,
			Title:  "invalid device name",
		}, nil
	case err != nil:
		return nil, fmt.Errorf("error issuing token: %w", err)
	}

	return PostTokens201JSONResponse{
		Username:   issued.Username,
		DeviceName: issued.DeviceName,
		Token:      issued.Token,
	}, nil
}
