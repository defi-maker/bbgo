package backpackapi

import (
	"fmt"
)

// Market represents a trading market
// Based on /api/v1/markets endpoint
type Market struct {
	Symbol         string `json:"symbol"`
	BaseSymbol     string `json:"baseSymbol"`
	QuoteSymbol    string `json:"quoteSymbol"`
	MarketType     string `json:"marketType"`
	OrderBookState string `json:"orderBookState"`
	Filters        struct {
		Price struct {
			MinPrice string `json:"minPrice"`
			TickSize string `json:"tickSize"`
		} `json:"price"`
		Quantity struct {
			MinQuantity string `json:"minQuantity"`
			StepSize    string `json:"stepSize"`
		} `json:"quantity"`
	} `json:"filters"`
}

// Ticker represents 24hr ticker statistics
// Based on /api/v1/ticker and /api/v1/tickers endpoints
type Ticker struct {
	Symbol             string `json:"symbol"`
	FirstPrice         string `json:"firstPrice"`
	LastPrice          string `json:"lastPrice"`
	High               string `json:"high"`
	Low                string `json:"low"`
	Volume             string `json:"volume"`
	QuoteVolume        string `json:"quoteVolume"`
	PriceChange        string `json:"priceChange"`
	PriceChangePercent string `json:"priceChangePercent"`
	Trades             string `json:"trades"`
}

// Depth represents order book depth
// Based on /api/v1/depth endpoint
type Depth struct {
	Symbol string    `json:"symbol"`
	Bids   [][]string `json:"bids"`
	Asks   [][]string `json:"asks"`
	Timestamp int64 `json:"timestamp"`
}

// KLine represents candlestick data
// Based on /api/v1/klines endpoint
type KLine struct {
	Start      string `json:"start"`
	End        string `json:"end"`
	Open       string `json:"open"`
	Close      string `json:"close"`
	High       string `json:"high"`
	Low        string `json:"low"`
	Volume     string `json:"volume"`
	QuoteVolume string `json:"quoteVolume"`
	Trades     string `json:"trades"`
}

// KLineInterval represents supported kline intervals
type KLineInterval string

const (
	KLineInterval1m  KLineInterval = "1m"
	KLineInterval5m  KLineInterval = "5m"
	KLineInterval15m KLineInterval = "15m"
	KLineInterval30m KLineInterval = "30m"
	KLineInterval1h  KLineInterval = "1h"
	KLineInterval2h  KLineInterval = "2h"
	KLineInterval4h  KLineInterval = "4h"
	KLineInterval6h  KLineInterval = "6h"
	KLineInterval8h  KLineInterval = "8h"
	KLineInterval12h KLineInterval = "12h"
	KLineInterval1d  KLineInterval = "1d"
	KLineInterval3d  KLineInterval = "3d"
	KLineInterval1w  KLineInterval = "1w"
	KLineInterval1M  KLineInterval = "1M"
)

// Account represents account information
// Based on /api/v1/account endpoint
type Account struct {
	UserID             int64  `json:"userId"`
	Email              string `json:"email"`
	FirstName          string `json:"firstName"`
	LastName           string `json:"lastName"`
	Country            string `json:"country"`
	IsVasp             bool   `json:"isVasp"`
	IsMarketMaker      bool   `json:"isMarketMaker"`
	IsKycVerified      bool   `json:"isKycVerified"`
	IsEmailVerified    bool   `json:"isEmailVerified"`
	IsTwoFactorEnabled bool   `json:"isTwoFactorEnabled"`
	IsIdentityVerified bool   `json:"isIdentityVerified"`
	IsAddressVerified  bool   `json:"isAddressVerified"`
	CreatedAt          int64  `json:"createdAt"`
	UpdatedAt          int64  `json:"updatedAt"`
}

// Balance represents account balance
// Based on /api/v1/capital endpoint
type Balance struct {
	Symbol   string `json:"symbol"`
	Available string `json:"available"`
	Locked    string `json:"locked"`
}

// BalanceMap represents a map of balances
type BalanceMap map[string]Balance

// Order represents an order
// Based on /api/v1/orders endpoints
type Order struct {
	ID                string `json:"id"`                         // Backpack uses 'id' not 'orderId'
	ClientOrderID     string `json:"clientOrderId,omitempty"`
	Symbol            string `json:"symbol"`
	Side              string `json:"side"`
	Type              string `json:"type"`
	TimeInForce       string `json:"timeInForce"`
	Quantity          string `json:"quantity"`
	Price             string `json:"price,omitempty"`
	StopPrice         string `json:"stopPrice,omitempty"`
	QuoteOrderQty     string `json:"quoteOrderQty,omitempty"`
	ExecutedQuantity  string `json:"executedQuantity"`
	ExecutedQuoteQty  string `json:"executedQuoteQty"`
	Status            string `json:"status"`
	CreatedAt         int64  `json:"createdAt"`
	UpdatedAt         int64  `json:"updatedAt"`
	TakeProfitPrice   string `json:"takeProfitPrice,omitempty"`
	StopLossPrice     string `json:"stopLossPrice,omitempty"`
	ReduceOnly        bool   `json:"reduceOnly,omitempty"`
}

// OrderSide represents order side
type OrderSide string

const (
	OrderSideBuy  OrderSide = "Bid"
	OrderSideSell OrderSide = "Ask"
)

// OrderType represents order type
type OrderType string

const (
	OrderTypeLimit  OrderType = "Limit"
	OrderTypeMarket OrderType = "Market"
)

// TimeInForce represents time in force options
type TimeInForce string

const (
	TimeInForceGTC TimeInForce = "GTC"
	TimeInForceIOC TimeInForce = "IOC"
	TimeInForceFOK TimeInForce = "FOK"
)

// OrderStatus represents order status
type OrderStatus string

const (
	OrderStatusNew             OrderStatus = "New"
	OrderStatusPartiallyFilled OrderStatus = "PartiallyFilled"
	OrderStatusFilled          OrderStatus = "Filled"
	OrderStatusCancelled       OrderStatus = "Cancelled"
	OrderStatusExpired         OrderStatus = "Expired"
)


// Trade represents a trade/fill
type Trade struct {
	TradeID       string `json:"tradeId"`
	OrderID       string `json:"orderId"`   // Keep as orderId for now - may need verification
	Symbol        string `json:"symbol"`
	Side          string `json:"side"`
	Quantity      string `json:"quantity"`
	Price         string `json:"price"`
	QuoteQuantity string `json:"quoteQuantity"`
	Fee           string `json:"fee"`
	FeeAsset      string `json:"feeAsset"`
	Timestamp     int64  `json:"timestamp"`
	IsMaker       bool   `json:"isMaker"`
	ClientOrderID string `json:"clientOrderId,omitempty"`
}

// Deposit represents a deposit
type Deposit struct {
	ID            string `json:"id"`
	TransactionID string `json:"transactionId"`
	Symbol        string `json:"symbol"`
	Quantity      string `json:"quantity"`
	Address       string `json:"address,omitempty"`
	AddressTag    string `json:"addressTag,omitempty"`
	TxID          string `json:"txId,omitempty"`
	Confirmations int    `json:"confirmations,omitempty"`
	Status        string `json:"status"`
	CreatedAt     int64  `json:"createdAt"`
	UpdatedAt     int64  `json:"updatedAt"`
}

// Withdrawal represents a withdrawal
type Withdrawal struct {
	ID            string `json:"id"`
	TransactionID string `json:"transactionId"`
	Symbol        string `json:"symbol"`
	Quantity      string `json:"quantity"`
	Address       string `json:"address"`
	AddressTag    string `json:"addressTag,omitempty"`
	TxID          string `json:"txId,omitempty"`
	Status        string `json:"status"`
	CreatedAt     int64  `json:"createdAt"`
	UpdatedAt     int64  `json:"updatedAt"`
}

// DepositAddress represents a deposit address
type DepositAddress struct {
	Symbol   string `json:"symbol"`
	Address  string `json:"address"`
	Tag      string `json:"tag,omitempty"`
	Memo     string `json:"memo,omitempty"`
}

// Collateral represents collateral information for an account
// Based on /api/v1/capital/collateral endpoint
// CollateralAsset represents a single collateral asset in the response
type CollateralAsset struct {
	Symbol              string `json:"symbol"`
	AssetMarkPrice      string `json:"assetMarkPrice"`
	TotalQuantity       string `json:"totalQuantity"`
	BalanceNotional     string `json:"balanceNotional"`
	CollateralWeight    string `json:"collateralWeight"`
	CollateralValue     string `json:"collateralValue"`
	OpenOrderQuantity   string `json:"openOrderQuantity"`
	LendQuantity        string `json:"lendQuantity"`
	AvailableQuantity   string `json:"availableQuantity"`
}

// MarginAccountSummary represents margin account collateral summary
type MarginAccountSummary struct {
	AssetsValue         string            `json:"assetsValue"`
	BorrowLiability     string            `json:"borrowLiability"`
	Collateral          []CollateralAsset `json:"collateral"`
	IMF                 string            `json:"imf"`
	UnsettledEquity     string            `json:"unsettledEquity"`
	LiabilitiesValue    string            `json:"liabilitiesValue"`
	MarginFraction      string            `json:"marginFraction"`
	MMF                 string            `json:"mmf"`
	NetEquity           string            `json:"netEquity"`
	NetEquityAvailable  string            `json:"netEquityAvailable"`
	NetEquityLocked     string            `json:"netEquityLocked"`
	NetExposureFutures  string            `json:"netExposureFutures"`
	PnlUnrealized       string            `json:"pnlUnrealized"`
}

// APIError represents API error response
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e APIError) Error() string {
	return fmt.Sprintf("API error %d: %s", e.Code, e.Message)
}