package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command GetRequest requestgen -method GET
//go:generate GetRequest -url "/api/v1/ticker" -type GetTickerRequest -responseType Ticker

type GetTickerRequest struct {
	client requestgen.APIClient

	symbol string `param:"symbol"`
}

