package api

import (
	"context"
	"net/http"
)

// PostTokens handles POST /tokens.
//
// TODO: issue the token once the store exists.
func (Server) PostTokens(
	context.Context,
	PostTokensRequestObject,
) (PostTokensResponseObject, error) {
	return PostTokens500ApplicationProblemPlusJSONResponse{
		Code:   "not_implemented",
		Status: http.StatusInternalServerError,
		Title:  "issuing tokens isn't implemented yet",
	}, nil
}
