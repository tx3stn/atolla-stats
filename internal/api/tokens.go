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
		return nil, fmt.Errorf("issuing token: %w", err)
	}

	return PostTokens201JSONResponse{
		Username:   issued.Username,
		DeviceName: issued.DeviceName,
		Token:      issued.Token,
	}, nil
}

// GetTokens handles GET /tokens.
func (h handler) GetTokens(
	ctx context.Context,
	_ GetTokensRequestObject,
) (GetTokensResponseObject, error) {
	list, err := h.tokens.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing tokens: %w", err)
	}

	response := GetTokens200JSONResponse{Tokens: make([]Token, 0, len(list))}
	for _, token := range list {
		response.Tokens = append(response.Tokens, Token{
			TokenId:    token.ID,
			Username:   token.Username,
			DeviceName: token.DeviceName,
			CreatedAt:  token.CreatedAt,
			LastUsedAt: token.LastUsedAt,
		})
	}

	return response, nil
}

// DeleteToken handles DELETE /tokens/{id}.
func (h handler) DeleteToken(
	ctx context.Context,
	request DeleteTokenRequestObject,
) (DeleteTokenResponseObject, error) {
	err := h.tokens.Revoke(ctx, request.Id)

	switch {
	case errors.Is(err, tokens.ErrTokenNotFound):
		return DeleteToken404ApplicationProblemPlusJSONResponse{
			Code:   ProblemCodeTokenNotFound,
			Status: http.StatusNotFound,
			Title:  "token not found",
		}, nil
	case err != nil:
		return nil, fmt.Errorf("revoking token: %w", err)
	}

	return DeleteToken204Response{}, nil
}
