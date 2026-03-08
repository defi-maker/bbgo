package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command GetRequest requestgen -method GET
//go:generate GetRequest -url "/api/v1/orders/history" -type GetOrderHistoryRequest -responseType "[]Order"

type GetOrderHistoryRequest struct {
	client requestgen.AuthenticatedAPIClient

	symbol *string `param:"symbol,query"`
	from   *int64  `param:"from,query"`
	to     *int64  `param:"to,query"`
}

func (c *Client) NewGetOrderHistoryRequest() *GetOrderHistoryRequest {
	return &GetOrderHistoryRequest{client: c}
}
