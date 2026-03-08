package backpack

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/c9s/bbgo/pkg/exchange/backpack/backpackapi"
	"github.com/c9s/bbgo/pkg/fixedpoint"
	"github.com/c9s/bbgo/pkg/types"
)

var ErrNotImplemented = errors.New("not implemented")

const (
	Name = "backpack"
)

var log = logrus.WithField("exchange", Name)

var supportedIntervals = map[types.Interval]int{
	types.Interval1m:  1,
	types.Interval5m:  5,
	types.Interval15m: 15,
	types.Interval30m: 30,
	types.Interval1h:  60,
	types.Interval2h:  120,
	types.Interval4h:  240,
	types.Interval6h:  360,
	types.Interval12h: 720,
	types.Interval1d:  1440,
}

type Exchange struct {
	key    string
	secret ed25519.PrivateKey

	client *backpackapi.Client
	
	// Cache markets to avoid repeated queries
	markets types.MarketMap
}

func New(key, secret string) (*Exchange, error) {
	// Handle both hex and base64 encoded private keys
	var privateKeyBytes []byte
	var err error
	
	// Check if it's hex encoded (64 characters for 32 bytes or 128 characters for 64 bytes)
	if len(secret) == 64 || len(secret) == 128 {
		privateKeyBytes, err = hex.DecodeString(secret)
		if err != nil {
			return nil, fmt.Errorf("failed to decode hex private key: %w", err)
		}
		// For hex, handle both 32-byte seed and 64-byte full private key
		if len(privateKeyBytes) == 32 {
			// Convert 32-byte seed to 64-byte Ed25519 private key
			privateKeyBytes = ed25519.NewKeyFromSeed(privateKeyBytes)
		}
	} else {
		// Try base64 decoding
		privateKeyBytes, err = base64.StdEncoding.DecodeString(secret)
		if err != nil {
			return nil, fmt.Errorf("failed to decode private key (base64 or hex): %w", err)
		}
		// Handle base64 encoded 32-byte seed
		if len(privateKeyBytes) == 32 {
			privateKeyBytes = ed25519.NewKeyFromSeed(privateKeyBytes)
		}
	}
	
	// Validate the private key length
	if len(privateKeyBytes) != 64 {
		return nil, fmt.Errorf("invalid private key length: expected 64 bytes, got %d bytes", len(privateKeyBytes))
	}
	
	privateKey := ed25519.PrivateKey(privateKeyBytes)

	client := backpackapi.NewClient()
	client.Auth(key, privateKey)

	return &Exchange{
		key:    key,
		secret: privateKey,
		client: client,
	}, nil
}

func (e *Exchange) Name() types.ExchangeName {
	return Name
}

func (e *Exchange) QueryMarkets(ctx context.Context) (types.MarketMap, error) {
	// Return cached markets if available
	if e.markets != nil {
		return e.markets, nil
	}

	url := "https://api.backpack.exchange/api/v1/markets"
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to query markets: %w", err)
	}
	defer resp.Body.Close()

	var markets []backpackapi.Market
	if err := json.NewDecoder(resp.Body).Decode(&markets); err != nil {
		return nil, fmt.Errorf("failed to decode markets: %w", err)
	}

	marketMap := types.MarketMap{}
	for _, market := range markets {
		marketMap[market.Symbol] = ConvertMarket(market)
	}

	// Cache the markets
	e.markets = marketMap
	return marketMap, nil
}

func (e *Exchange) QueryTicker(ctx context.Context, symbol string) (*types.Ticker, error) {
	// Get ticker data for volume and price statistics
	tickerURL := fmt.Sprintf("https://api.backpack.exchange/api/v1/ticker?symbol=%s", symbol)
	tickerResp, err := http.Get(tickerURL)
	if err != nil {
		return nil, fmt.Errorf("failed to query ticker for %s: %w", symbol, err)
	}
	defer tickerResp.Body.Close()

	var ticker backpackapi.Ticker
	if err := json.NewDecoder(tickerResp.Body).Decode(&ticker); err != nil {
		return nil, fmt.Errorf("failed to decode ticker: %w", err)
	}

	// Get depth data for bid/ask prices
	depthURL := fmt.Sprintf("https://api.backpack.exchange/api/v1/depth?symbol=%s", symbol)
	depthResp, err := http.Get(depthURL)
	if err != nil {
		// Fallback to ticker if depth fails
		result := ConvertTicker(ticker)
		return &result, nil
	}
	defer depthResp.Body.Close()

	var depth backpackapi.Depth
	if err := json.NewDecoder(depthResp.Body).Decode(&depth); err != nil {
		// Fallback to ticker if depth decode fails
		result := ConvertTicker(ticker)
		return &result, nil
	}

	// Create ticker with bid/ask from depth
	result := ConvertTickerWithDepth(ticker, depth)
	return &result, nil
}

func (e *Exchange) QueryTickers(ctx context.Context, symbols ...string) (map[string]types.Ticker, error) {
	url := "https://api.backpack.exchange/api/v1/tickers"
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to query tickers: %w", err)
	}
	defer resp.Body.Close()

	var tickers []backpackapi.Ticker
	if err := json.NewDecoder(resp.Body).Decode(&tickers); err != nil {
		return nil, fmt.Errorf("failed to decode tickers: %w", err)
	}

	tickerMap := make(map[string]types.Ticker)
	for _, ticker := range tickers {
		// Filter by symbols if provided
		if len(symbols) > 0 {
			found := false
			for _, s := range symbols {
				if s == ticker.Symbol {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		result := ConvertTicker(ticker)
		tickerMap[ticker.Symbol] = result
	}

	return tickerMap, nil
}

func (e *Exchange) QueryAccount(ctx context.Context) (*types.Account, error) {
	account := types.NewAccount()
	account.AccountType = types.AccountTypeSpot
	account.CanDeposit = true
	account.CanTrade = true
	account.CanWithdraw = true

	// Use QueryAccountBalances to get comprehensive balance information including collateral
	balanceMap, err := e.QueryAccountBalances(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to query account balances: %w", err)
	}

	// Update account with all balances
	account.UpdateBalances(balanceMap)

	return account, nil
}

func (e *Exchange) QueryAccountBalances(ctx context.Context) (types.BalanceMap, error) {
	// Primary method: Query collateral balances which includes all asset information
	collateralReq := e.client.NewGetCollateralRequest()
	collateralResp, err := collateralReq.Do(ctx)
	if err != nil {
		// If collateral query fails, fallback to spot balances
		log.WithError(err).Warn("Failed to query collateral balances, falling back to spot balances")
		return e.querySpotBalances(ctx)
	}

	log.Infof("Successfully queried collateral summary - NetEquity: %s, NetEquityAvailable: %s", 
		collateralResp.NetEquity, collateralResp.NetEquityAvailable)

	balanceMap := make(types.BalanceMap)
	
	// Process collateral assets
	for _, asset := range collateralResp.Collateral {
		convertedBalance := ConvertCollateralAsset(asset)
		
		// Only include assets that have non-zero balances
		if convertedBalance.Available.Sign() > 0 || convertedBalance.Locked.Sign() > 0 {
			balanceMap[asset.Symbol] = convertedBalance
		}
	}

	return balanceMap, nil
}

// querySpotBalances is a fallback method when collateral API fails
func (e *Exchange) querySpotBalances(ctx context.Context) (types.BalanceMap, error) {
	req, err := e.client.NewAuthenticatedRequest(ctx, "GET", "/api/v1/capital", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create authenticated request: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to query balances: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s %s", resp.Status, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	
	log.Infof("Spot API fallback response: %s", string(body))

	var balances map[string]backpackapi.Balance
	if err := json.Unmarshal(body, &balances); err != nil {
		return nil, fmt.Errorf("failed to decode balances: %w", err)
	}

	balanceMap := make(types.BalanceMap)
	for currency, balance := range balances {
		convertedBalance := ConvertBalance(balance)
		if convertedBalance.Available.Sign() > 0 || convertedBalance.Locked.Sign() > 0 {
			balanceMap[currency] = convertedBalance
		}
	}

	return balanceMap, nil
}

func (e *Exchange) QueryKLines(ctx context.Context, symbol string, interval types.Interval, options types.KLineQueryOptions) ([]types.KLine, error) {
	if _, ok := supportedIntervals[interval]; !ok {
		return nil, fmt.Errorf("interval %s is not supported", interval)
	}

	// Build URL with parameters
	baseURL := "https://api.backpack.exchange/api/v1/klines"
	params := url.Values{}
	params.Set("symbol", symbol)
	params.Set("interval", interval.String())
	
	// Backpack API requires startTime parameter (in seconds, as string)
	if options.StartTime != nil {
		params.Set("startTime", fmt.Sprintf("%d", options.StartTime.Unix()))
	} else {
		// Default to last 24 hours if no startTime provided
		defaultStartTime := time.Now().Add(-24 * time.Hour)
		params.Set("startTime", fmt.Sprintf("%d", defaultStartTime.Unix()))
	}
	
	if options.EndTime != nil {
		params.Set("endTime", fmt.Sprintf("%d", options.EndTime.Unix()))
	}
	if options.Limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", options.Limit))
	} else {
		// Default limit
		params.Set("limit", "500")
	}

	fullURL := baseURL + "?" + params.Encode()
	resp, err := http.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("failed to query klines for %s: %w", symbol, err)
	}
	defer resp.Body.Close()

	// Handle non-200 responses
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s %s", resp.Status, string(body))
	}

	var klines []backpackapi.KLine
	if err := json.NewDecoder(resp.Body).Decode(&klines); err != nil {
		return nil, fmt.Errorf("failed to decode klines: %w", err)
	}

	var result []types.KLine
	for _, kline := range klines {
		result = append(result, ConvertKLine(kline, symbol, interval))
	}

	return result, nil
}

func (e *Exchange) QueryOrder(ctx context.Context, q types.OrderQuery) (*types.Order, error) {
	if len(q.Symbol) == 0 {
		return nil, fmt.Errorf("symbol is required")
	}

	req := e.client.NewGetOrderRequest()
	req.Symbol(q.Symbol)

	if len(q.OrderID) > 0 {
		req.OrderID(q.OrderID)
	} else if len(q.ClientOrderID) > 0 {
		req.ClientID(q.ClientOrderID)
	} else {
		return nil, fmt.Errorf("either OrderID or ClientOrderID is required")
	}

	response, err := req.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to query order: %w", err)
	}

	convertedOrder := ConvertOrder(*response)
	return &convertedOrder, nil
}

func (e *Exchange) QueryOpenOrders(ctx context.Context, symbol string) ([]types.Order, error) {
	req := e.client.NewGetOpenOrdersRequest()
	
	if len(symbol) > 0 {
		req.Symbol(symbol)
	}

	response, err := req.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to query open orders: %w", err)
	}

	var orders []types.Order
	for _, order := range response {
		orders = append(orders, ConvertOrder(order))
	}

	return orders, nil
}

func (e *Exchange) SubmitOrder(ctx context.Context, order types.SubmitOrder) (*types.Order, error) {
	if len(order.Symbol) == 0 {
		return nil, fmt.Errorf("symbol is required")
	}

	var side string
	switch order.Side {
	case types.SideTypeBuy:
		side = "Bid"
	case types.SideTypeSell:
		side = "Ask"
	default:
		return nil, fmt.Errorf("invalid side: %v", order.Side)
	}

	var orderType string
	var postOnly bool
	switch order.Type {
	case types.OrderTypeLimit:
		orderType = "Limit"
	case types.OrderTypeMarket:
		orderType = "Market"
	case types.OrderTypeLimitMaker:
		// LIMIT_MAKER maps to Limit with postOnly=true
		orderType = "Limit"
		postOnly = true
	default:
		return nil, fmt.Errorf("unsupported order type: %v", order.Type)
	}

	req := e.client.NewPlaceOrderRequest()
	req.Symbol(order.Symbol).
		Side(side).
		OrderType(orderType)

	// Get market information to format price and quantity with correct precision
	markets, err := e.QueryMarkets(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to query markets for precision: %w", err)
	}
	
	market, exists := markets[order.Symbol]
	if !exists {
		return nil, fmt.Errorf("market %s not found", order.Symbol)
	}

	if order.Quantity.Sign() > 0 {
		quantityStr := market.FormatQuantity(order.Quantity)
		req.Quantity(quantityStr)
	}

	if order.Price.Sign() > 0 && (order.Type == types.OrderTypeLimit || order.Type == types.OrderTypeLimitMaker) {
		// Format price to market's tick size precision
		priceStr := market.FormatPrice(order.Price)
		req.Price(priceStr)
	}

	if len(order.ClientOrderID) > 0 {
		req.ClientOrderID(order.ClientOrderID)
	}

	// Set time in force
	timeInForce := "GTC" // Default
	switch order.TimeInForce {
	case types.TimeInForceIOC:
		timeInForce = "IOC"
	case types.TimeInForceFOK:
		timeInForce = "FOK"
	}
	req.TimeInForce(timeInForce)

	// Set reduce only if specified
	if order.ReduceOnly {
		req.ReduceOnly(order.ReduceOnly)
	}

	// Set post only for LIMIT_MAKER orders
	if postOnly {
		req.PostOnly(postOnly)
	}

	response, err := req.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to place order: %w", err)
	}

	convertedOrder := ConvertOrder(*response)
	return &convertedOrder, nil
}

func (e *Exchange) CancelOrder(ctx context.Context, order types.Order) error {
	req := e.client.NewCancelOrderRequest()
	req.Symbol(order.Symbol)

	if order.OrderID > 0 {
		orderIDStr := strconv.FormatUint(order.OrderID, 10)
		req.OrderID(orderIDStr)
	} else if len(order.ClientOrderID) > 0 {
		req.ClientID(order.ClientOrderID)
	} else {
		return fmt.Errorf("either OrderID or ClientOrderID is required")
	}

	response, err := req.Do(ctx)
	if err != nil {
		// If order is not found, it might already be cancelled or filled
		if strings.Contains(err.Error(), "Order not found") {
			log.Warnf("Order %d not found for cancellation (likely already cancelled or filled)", order.OrderID)
			return nil // Don't treat this as an error
		}
		return fmt.Errorf("failed to cancel order: %w", err)
	}

	// If response is nil but no error, the order was not found but that's OK
	if response == nil {
		return nil
	}

	return nil
}

func (e *Exchange) CancelOrders(ctx context.Context, orders ...types.Order) error {
	if len(orders) == 0 {
		return nil // No orders to cancel
	}

	var errors []error
	for _, order := range orders {
		if err := e.CancelOrder(ctx, order); err != nil {
			errors = append(errors, fmt.Errorf("failed to cancel order %d: %w", order.OrderID, err))
		}
	}

	if len(errors) > 0 {
		// Return the first error for simplicity
		return errors[0]
	}

	return nil
}

func (e *Exchange) NewStream() types.Stream {
	return NewStream(e.key, e.secret)
}

func (e *Exchange) QueryTrades(ctx context.Context, symbol string, options *types.TradeQueryOptions) ([]types.Trade, error) {
	req := e.client.NewGetFillsRequest()
	req.Symbol(symbol)

	if options != nil {
		if options.StartTime != nil {
			req.From(options.StartTime.UnixMilli())
		}
		if options.EndTime != nil {
			req.To(options.EndTime.UnixMilli())
		}
	}

	fills, err := req.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to query trades: %w", err)
	}

	var trades []types.Trade
	for _, fill := range fills {
		trades = append(trades, ConvertTrade(fill))
	}

	return trades, nil
}

func (e *Exchange) QueryClosedOrders(ctx context.Context, symbol string, since, until time.Time, lastOrderID uint64) ([]types.Order, error) {
	req := e.client.NewGetOrderHistoryRequest()
	req.Symbol(symbol)
	req.From(since.UnixMilli())
	req.To(until.UnixMilli())

	orders, err := req.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to query closed orders: %w", err)
	}

	var result []types.Order
	for _, order := range orders {
		result = append(result, ConvertOrder(order))
	}

	return result, nil
}

// Unsupported methods
func (e *Exchange) QueryDepositHistory(ctx context.Context, asset string, since, until time.Time) ([]types.Deposit, error) {
	return nil, ErrNotImplemented
}

func (e *Exchange) QueryWithdrawHistory(ctx context.Context, asset string, since, until time.Time) ([]types.Withdraw, error) {
	return nil, ErrNotImplemented
}

func (e *Exchange) QueryRewards(ctx context.Context, startTime time.Time) ([]types.Reward, error) {
	return nil, ErrNotImplemented
}

func (e *Exchange) PlatformFeeCurrency() string {
	return "USDC"
}

func (e *Exchange) DefaultFeeRates() types.ExchangeFee {
	return types.ExchangeFee{
		MakerFeeRate: fixedpoint.NewFromFloat(0.0002), // 0.02%
		TakerFeeRate: fixedpoint.NewFromFloat(0.0008), // 0.08%
	}
}
