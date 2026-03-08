package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command GetRequest requestgen -method GET
//go:generate GetRequest -url "/api/v1/fills" -type GetFillsRequest -responseType "[]Trade"

type GetFillsRequest struct {
	client requestgen.AuthenticatedAPIClient

	symbol *string `param:"symbol,query"`
	from   *int64  `param:"from,query"`
	to     *int64  `param:"to,query"`
}

func (c *Client) NewGetFillsRequest() *GetFillsRequest {
	return &GetFillsRequest{client: c}
}
