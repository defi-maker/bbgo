package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command GetRequest requestgen -method GET
//go:generate GetRequest -url "/api/v1/account" -type GetAccountRequest -responseType Account

type GetAccountRequest struct {
	client requestgen.AuthenticatedAPIClient
}

