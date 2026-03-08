package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command GetRequest requestgen -method GET
//go:generate GetRequest -url "/api/v1/tickers" -type GetTickersRequest -responseType "[]Ticker"

type GetTickersRequest struct {
	client requestgen.APIClient
}

