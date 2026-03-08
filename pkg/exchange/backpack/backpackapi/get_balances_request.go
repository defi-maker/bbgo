package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command GetRequest requestgen -method GET
//go:generate GetRequest -url "/api/v1/capital" -type GetBalancesRequest -responseType BalanceMap

type GetBalancesRequest struct {
	client requestgen.AuthenticatedAPIClient
}

