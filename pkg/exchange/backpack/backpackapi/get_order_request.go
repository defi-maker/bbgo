package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command GetRequest requestgen -method GET
//go:generate GetRequest -url "/api/v1/order" -type GetOrderRequest -responseType Order

type GetOrderRequest struct {
	client requestgen.AuthenticatedAPIClient

	symbol    string  `param:"symbol"`
	orderID   *string `param:"orderId,omitempty"`
	clientID  *string `param:"clientId,omitempty"`
}