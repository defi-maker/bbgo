package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command GetRequest requestgen -method GET
//go:generate GetRequest -url "/api/v1/depth" -type GetDepthRequest -responseType Depth

type GetDepthRequest struct {
	client requestgen.APIClient

	symbol string `param:"symbol"`
	limit  *int   `param:"limit,omitempty"`
}

