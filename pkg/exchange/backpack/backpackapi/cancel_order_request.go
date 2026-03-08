package backpackapi

import (
	"context"
	"github.com/c9s/requestgen"
	"net/url"
	"strings"
	log "github.com/sirupsen/logrus"
)

// OrderCancelPayload represents the request body for cancel order
type OrderCancelPayload struct {
	Symbol   string  `json:"symbol"`
	OrderID  *string `json:"orderId,omitempty"`
	ClientID *string `json:"clientId,omitempty"`
}

//go:generate -command DeleteRequest requestgen -method DELETE
//go:generate DeleteRequest -url "/api/v1/order" -type CancelOrderRequest -responseType Order
// NOTE: Generated file removed - using custom Do method to send JSON payload

type CancelOrderRequest struct {
	client requestgen.AuthenticatedAPIClient

	symbol   string  `param:"symbol"`
	orderID  *string `param:"orderId,omitempty"`
	clientID *string `param:"clientId,omitempty"`
}

func (c *Client) NewCancelOrderRequest() *CancelOrderRequest {
	return &CancelOrderRequest{client: c}
}

// Symbol sets the symbol for the cancel request
func (r *CancelOrderRequest) Symbol(symbol string) *CancelOrderRequest {
	r.symbol = symbol
	return r
}

// OrderID sets the order ID for the cancel request
func (r *CancelOrderRequest) OrderID(orderID string) *CancelOrderRequest {
	r.orderID = &orderID
	return r
}

// ClientID sets the client ID for the cancel request
func (r *CancelOrderRequest) ClientID(clientID string) *CancelOrderRequest {
	r.clientID = &clientID
	return r
}

// Override the generated Do method to send JSON payload
func (r *CancelOrderRequest) Do(ctx context.Context) (*Order, error) {
	// Create the payload
	payload := OrderCancelPayload{
		Symbol:   r.symbol,
		OrderID:  r.orderID,
		ClientID: r.clientID,
	}

	// Use empty query for DELETE requests with JSON body
	query := url.Values{}
	req, err := r.client.NewAuthenticatedRequest(ctx, "DELETE", "/api/v1/order", query, payload)
	if err != nil {
		log.WithError(err).Error("Failed to create authenticated cancel request")
		return nil, err
	}

	response, err := r.client.SendRequest(req)
	if err != nil {
		// Check for "Order not found" error - this might be acceptable in some cases
		if strings.Contains(err.Error(), "Order not found") {
			log.Warnf("Order %v not found for cancellation (might already be cancelled/filled)", payload.OrderID)
			// Return nil to indicate the order is no longer active rather than throwing an error
			// This prevents spam errors when orders are already cancelled
			return nil, nil
		}
		log.WithError(err).Error("Failed to send cancel request")
		return nil, err
	}

	var apiResponse Order
	if err := response.DecodeJSON(&apiResponse); err != nil {
		log.WithError(err).Error("Failed to decode cancel response")
		return nil, err
	}

	return &apiResponse, nil
}