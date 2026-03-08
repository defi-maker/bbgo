package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command GetRequest requestgen -method GET
//go:generate GetRequest -url "/api/v1/markets" -type GetMarketsRequest -responseType "[]Market"

type GetMarketsRequest struct {
	client requestgen.APIClient
}

