package backpackapi

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/c9s/requestgen"
	"github.com/pkg/errors"
)

const (
	ProductionAPIURL = "https://api.backpack.exchange"
	TestAPIURL       = "https://api.backpack.exchange" // Add testnet URL when available
)

type Client struct {
	requestgen.BaseAPIClient

	Key        string
	Secret     ed25519.PrivateKey
	HTTPClient *http.Client
}

func NewClient() *Client {
	baseURL, _ := url.Parse(ProductionAPIURL)
	return &Client{
		BaseAPIClient: requestgen.BaseAPIClient{
			BaseURL: baseURL,
			HttpClient: &http.Client{
				Timeout: 30 * time.Second,
			},
		},
	}
}

func (c *Client) Auth(key string, secret ed25519.PrivateKey) {
	c.Key = key
	c.Secret = secret
}

func (c *Client) NewAuthenticatedRequest(ctx context.Context, method, refURL string, params url.Values, data interface{}) (*http.Request, error) {
	relURL, err := url.Parse(refURL)
	if err != nil {
		return nil, err
	}

	path := relURL.Path
	query := params.Encode()
	
	// Build the signing string - for Backpack API, we need to extract fields from data and encode as URL params
	var signingString string
	if data != nil {
		// Convert data to URL values for signature calculation (as per Backpack API spec)
		values := url.Values{}
		
		// Handle different data types
		switch v := data.(type) {
		case map[string]interface{}:
			for key, val := range v {
				if val != nil {
					values.Set(key, fmt.Sprintf("%v", val))
				}
			}
		default:
			// Use reflection for struct types like OrderCancelPayload
			jsonData, err := json.Marshal(data)
			if err != nil {
				return nil, errors.Wrap(err, "failed to marshal request data")
			}
			
			// Parse JSON back to map for URL encoding
			var dataMap map[string]interface{}
			if err := json.Unmarshal(jsonData, &dataMap); err != nil {
				return nil, errors.Wrap(err, "failed to unmarshal data for signing")
			}
			
			// Add non-nil values to URL values
			for key, val := range dataMap {
				if val != nil {
					values.Set(key, fmt.Sprintf("%v", val))
				}
			}
		}
		
		// Sort keys alphabetically for consistent signature
		keys := make([]string, 0, len(values))
		for k := range values {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		
		// Build signing string
		var parts []string
		for _, key := range keys {
			parts = append(parts, fmt.Sprintf("%s=%s", key, values.Get(key)))
		}
		signingString = strings.Join(parts, "&")
	} else if query != "" {
		// For GET requests with query parameters
		signingString = query
	}

	return c.newAuthenticatedRequestWithData(method, path, signingString, data, query)
}

func (c *Client) newAuthenticatedRequestWithData(method, path, signingString string, data interface{}, query string) (*http.Request, error) {
	if c.Secret == nil {
		return nil, errors.New("private key is not configured")
	}

	timestamp := time.Now().UnixMilli()
	window := 5000 // Use 5000ms window as per Backpack docs

	// Determine instruction type from path and method
	instruction := getInstructionFromPathAndMethod(path, method)

	// Build the final signing string - parameters must be sorted alphabetically
	var message string
	if signingString != "" {
		message = fmt.Sprintf("instruction=%s&%s&timestamp=%d&window=%d", 
			instruction, signingString, timestamp, window)
	} else {
		message = fmt.Sprintf("instruction=%s&timestamp=%d&window=%d", 
			instruction, timestamp, window)
	}

	// Sort parameters alphabetically
	if strings.Contains(message, "&") {
		parts := strings.Split(message, "&")
		sort.Strings(parts)
		message = strings.Join(parts, "&")
	}

	// Sign the message
	signature := ed25519.Sign(c.Secret, []byte(message))
	signatureBase64 := base64.StdEncoding.EncodeToString(signature)

	// Create the request
	fullURL := c.BaseURL.ResolveReference(&url.URL{Path: path})
	
	// For GET requests, add query parameters to URL
	if method == "GET" && query != "" {
		fullURL.RawQuery = query
	}
	
	// For POST/PUT/DELETE requests with data, create JSON body
	var body io.Reader
	if (method == "POST" || method == "PUT" || method == "DELETE") && data != nil {
		// Send JSON to the API (regardless of how we calculated signature)
		jsonData, err := json.Marshal(data)
		if err != nil {
			return nil, errors.Wrap(err, "failed to marshal request body to JSON")
		}
		body = strings.NewReader(string(jsonData))
	}
	
	req, err := http.NewRequest(method, fullURL.String(), body)
	if err != nil {
		return nil, err
	}

	// Add authentication headers
	req.Header.Set("X-Timestamp", strconv.FormatInt(timestamp, 10))
	req.Header.Set("X-Window", strconv.Itoa(window))
	req.Header.Set("X-API-Key", c.Key)
	req.Header.Set("X-Signature", signatureBase64)
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

func (c *Client) newAuthenticatedRequest(method, path, signingString string) (*http.Request, error) {
	return c.newAuthenticatedRequestWithData(method, path, signingString, nil, "")
}

func getInstructionFromPathAndMethod(path, method string) string {
	// Handle method-specific instructions for the same path
	switch path {
	case "/api/v1/order":
		switch method {
		case "POST":
			return "orderExecute"
		case "DELETE":
			return "orderCancel"
		case "GET":
			return "orderQuery"
		}
	case "/api/v1/orders":
		switch method {
		case "GET":
			return "orderQueryAll"
		case "POST":
			return "orderExecute" // Batch order execution
		case "DELETE":
			return "orderCancelAll"
		}
	}
	
	// Fallback to path-only mapping
	return getInstructionFromPath(path)
}

func getInstructionFromPath(path string) string {
	// Map API paths to instruction types based on Backpack API spec
	pathMap := map[string]string{
		"/api/v1/capital":                          "balanceQuery",
		"/api/v1/capital/collateral":               "collateralQuery",
		"/api/v1/account":                          "accountQuery",
		"/api/v1/orders":                           "orderQueryAll",
		"/api/v1/order":                            "orderQuery",
		"/wapi/v1/history/orders":                  "orderHistoryQueryAll",
		"/wapi/v1/history/fills":                   "fillHistoryQueryAll",
		"/wapi/v1/capital/deposits":                "depositQueryAll",
		"/wapi/v1/capital/withdrawals":             "withdrawalQueryAll",
		"/wapi/v1/capital/deposit/address":         "depositAddressQuery",
		"/api/v1/system/status":                    "statusQuery",
		"/api/v1/ping":                             "pingQuery",
		"/api/v1/time":                             "timeQuery",
		"/api/v1/assets":                           "assetsQuery",
		"/api/v1/markets":                          "marketsQuery",
		"/api/v1/ticker":                           "tickerQuery",
		"/api/v1/tickers":                          "tickersQuery",
		"/api/v1/depth":                            "depthQuery",
		"/api/v1/trades":                           "tradesQuery",
		"/api/v1/trades/history":                   "tradesQuery",
		"/api/v1/klines":                           "klineQuery",
	}

	// Handle specific HTTP methods for the same path
	if path == "/api/v1/order" {
		// For /api/v1/order, we need to determine based on HTTP method
		// POST = orderExecute, DELETE = orderCancel, GET = orderQuery
		// Since we can't determine method here, we'll use a default
		return "orderQuery"
	}
	
	if path == "/api/v1/orders" {
		// For /api/v1/orders: GET = orderQueryAll, POST = orderExecute, DELETE = orderCancelAll  
		return "orderQueryAll"
	}

	// Check exact matches first
	if instruction, exists := pathMap[path]; exists {
		return instruction
	}

	// Then check prefix matches
	for prefix, instruction := range pathMap {
		if strings.HasPrefix(path, prefix) {
			return instruction
		}
	}

	// Default instruction for unknown paths
	return "balanceQuery"
}

// Helper function to parse base64 private key
func ParsePrivateKey(privateKeyBase64 string) (ed25519.PrivateKey, error) {
	keyBytes, err := base64.StdEncoding.DecodeString(privateKeyBase64)
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode private key")
	}

	if len(keyBytes) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid private key length")
	}

	return ed25519.PrivateKey(keyBytes), nil
}

// Helper function to parse base64 public key
func ParsePublicKey(publicKeyBase64 string) (ed25519.PublicKey, error) {
	keyBytes, err := base64.StdEncoding.DecodeString(publicKeyBase64)
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode public key")
	}

	if len(keyBytes) != ed25519.PublicKeySize {
		return nil, errors.New("invalid public key length")
	}

	return ed25519.PublicKey(keyBytes), nil
}