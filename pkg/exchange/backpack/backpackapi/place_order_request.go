package backpackapi

import (
	"github.com/c9s/requestgen"
)

//go:generate -command PostRequest requestgen -method POST
//go:generate PostRequest -url "/api/v1/order" -type PlaceOrderRequest -responseType Order

type PlaceOrderRequest struct {
	client requestgen.AuthenticatedAPIClient

	symbol        string  `param:"symbol"`
	side          string  `param:"side"`
	orderType     string  `param:"orderType"`
	quantity      *string `param:"quantity,omitempty"`
	price         *string `param:"price,omitempty"`
	timeInForce   *string `param:"timeInForce,omitempty"`
	clientOrderID *string `param:"clientId,omitempty"`
	reduceOnly    *bool   `param:"reduceOnly,omitempty"`
	postOnly      *bool   `param:"postOnly,omitempty"`
}

