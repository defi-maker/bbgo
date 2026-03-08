package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command GetRequest requestgen -method GET
//go:generate GetRequest -url "/api/v1/klines" -type GetKLinesRequest -responseType "[]KLine"

type GetKLinesRequest struct {
	client requestgen.APIClient

	symbol   string `param:"symbol"`
	interval string `param:"interval"`
	startTime *int64 `param:"startTime,omitempty"`
	endTime   *int64 `param:"endTime,omitempty"`
	limit     *int   `param:"limit,omitempty"`
}

