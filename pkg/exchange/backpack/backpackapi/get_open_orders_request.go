package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command GetRequest requestgen -method GET
//go:generate GetRequest -url "/api/v1/orders" -type GetOpenOrdersRequest -responseType "[]Order"

type GetOpenOrdersRequest struct {
	client requestgen.AuthenticatedAPIClient

	symbol *string `param:"symbol,omitempty"`
}

