package api

import "context"

// GetHealthz handles GET /healthz.
//
//nolint:ireturn
func (Server) GetHealthz(
	context.Context,
	GetHealthzRequestObject,
) (GetHealthzResponseObject, error) {
	return GetHealthz200JSONResponse{Status: HealthStatusOk}, nil
}
