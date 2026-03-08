package backpack

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/c9s/bbgo/pkg/fixedpoint"
	"github.com/c9s/bbgo/pkg/types"
	"github.com/pkg/errors"
)

const (
	WebSocketURL = "wss://ws.backpack.exchange"
)

type Stream struct {
	types.StandardStream

	key    string
	secret ed25519.PrivateKey

	// subscription tracking
	pendingSubscriptions []string
	
	// internal subscription tracking for reconnection recovery
	subscribedStreams map[string]bool
	streamMutex       sync.RWMutex

	// connection state tracking
	connected bool
	connMutex sync.RWMutex

	// last candle tracking for deduplication (like KuCoin/BitGet pattern)
	lastCandle  map[string]types.KLine
	candleMutex sync.RWMutex

	// channels
	bookTickerCallbacks []func(bookTicker types.BookTicker)
	tradeCallbacks      []func(trade types.Trade)
	orderCallbacks      []func(order types.Order)
	depthCallbacks      []func(depth types.SliceOrderBook)
	tickerCallbacks     []func(ticker types.Ticker)
}

func NewStream(key string, secret ed25519.PrivateKey) *Stream {
	stream := &Stream{
		StandardStream:    types.NewStandardStream(),
		key:               key,
		secret:            secret,
		lastCandle:        make(map[string]types.KLine),
		subscribedStreams: make(map[string]bool),
	}

	// Set up connection handler to send subscriptions after connection
	stream.OnConnect(func() {
		stream.setConnected(true)
		// Ensure we have subscriptions to send after reconnection
		stream.ensureSubscriptions()
		stream.sendSubscriptions()
	})

	stream.OnDisconnect(func() {
		stream.setConnected(false)
	})

	return stream
}

func (s *Stream) setConnected(connected bool) {
	s.connMutex.Lock()
	defer s.connMutex.Unlock()
	s.connected = connected
}

func (s *Stream) isConnected() bool {
	s.connMutex.RLock()
	defer s.connMutex.RUnlock()
	return s.connected && s.Conn != nil
}

func (s *Stream) Connect(ctx context.Context) error {
	// Set endpoint creator
	s.SetEndpointCreator(func(ctx context.Context) (string, error) {
		return WebSocketURL, nil
	})

	// Set parser to handle incoming messages
	s.SetParser(func(message []byte) (interface{}, error) {
		err := s.handleMessage(message)
		return nil, err
	})

	// Auto-subscribe to private streams BEFORE connection is established
	// This ensures the subscription is added to pendingSubscriptions before sendSubscriptions() is called
	if !s.GetPublicOnly() {
		s.SubscribeOrderUpdates(func(order types.Order) {
			// This callback is handled by StandardStream.EmitOrderUpdate in handleOrderUpdate
			// No additional processing needed here since order callbacks are managed internally
		})
	}

	// Connect using StandardStream
	err := s.StandardStream.Connect(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (s *Stream) handleMessage(message []byte) error {
	var msg WebSocketMessage
	if err := json.Unmarshal(message, &msg); err != nil {
		return errors.Wrap(err, "failed to unmarshal websocket message")
	}

	// Debug log for account streams only (not all WebSocket messages)
	if strings.HasPrefix(msg.Stream, "account.") {
		log.Infof("Received account stream message: %s", msg.Stream)
	}

	// Debug log for K-line streams (disabled to reduce noise)
	// if strings.HasPrefix(msg.Stream, "kline.") {
	//	log.Infof("Received K-line message for stream: %s", msg.Stream)
	// }

	switch msg.Stream {
	case "bookTicker":
		return s.handleBookTicker(msg.Data)
	case "trade":
		return s.handleTrade(msg.Data)
	case "depth":
		return s.handleDepth(msg.Data)
	case "ticker":
		return s.handleTicker(msg.Data)
	case "account.orderUpdate":
		return s.handleOrderUpdate(msg.Data)
	default:
		if strings.HasPrefix(msg.Stream, "bookTicker.") {
			return s.handleBookTicker(msg.Data)
		} else if strings.HasPrefix(msg.Stream, "trade.") {
			return s.handleTrade(msg.Data)
		} else if strings.HasPrefix(msg.Stream, "depth.") {
			return s.handleDepth(msg.Data)
		} else if strings.HasPrefix(msg.Stream, "ticker.") {
			return s.handleTicker(msg.Data)
		} else if strings.HasPrefix(msg.Stream, "kline.") {
			return s.handleKLine(msg.Stream, msg.Data)
		} else if strings.HasPrefix(msg.Stream, "account.orderUpdate") {
			return s.handleOrderUpdate(msg.Data)
		} else {
			log.Infof("Unknown stream message: %s", msg.Stream)
		}
	}

	return nil
}

func (s *Stream) handleBookTicker(data json.RawMessage) error {
	var bookTicker BookTickerMessage
	if err := json.Unmarshal(data, &bookTicker); err != nil {
		return err
	}

	ticker := types.BookTicker{
		Symbol:   bookTicker.Symbol,
		Buy:      fixedpoint.MustNewFromString(bookTicker.BidPrice),
		BuySize:  fixedpoint.MustNewFromString(bookTicker.BidSize),
		Sell:     fixedpoint.MustNewFromString(bookTicker.AskPrice),
		SellSize: fixedpoint.MustNewFromString(bookTicker.AskSize),
	}

	for _, callback := range s.bookTickerCallbacks {
		callback(ticker)
	}

	return nil
}

func (s *Stream) handleTrade(data json.RawMessage) error {
	var trade TradeMessage
	if err := json.Unmarshal(data, &trade); err != nil {
		return err
	}

	t := types.Trade{
		ID:            uint64(fixedpoint.MustNewFromString(trade.TradeID).Int()),
		Symbol:        trade.Symbol,
		Price:         fixedpoint.MustNewFromString(trade.Price),
		Quantity:      fixedpoint.MustNewFromString(trade.Quantity),
		QuoteQuantity: fixedpoint.MustNewFromString(trade.QuoteQuantity),
		Side:          types.SideType(trade.Side),
		IsMaker:       trade.IsBuyerMaker,
		Time:          types.Time(time.UnixMicro(trade.Timestamp / 1000)),
	}

	for _, callback := range s.tradeCallbacks {
		callback(t)
	}

	return nil
}

func (s *Stream) handleDepth(data json.RawMessage) error {
	var depth DepthMessage
	if err := json.Unmarshal(data, &depth); err != nil {
		return err
	}

	d := types.SliceOrderBook{
		Symbol: depth.Symbol,
		Time:   time.UnixMicro(depth.Timestamp / 1000),
	}

	// Convert bids and asks
	for _, bid := range depth.Bids {
		if len(bid) >= 2 {
			d.Bids = append(d.Bids, types.PriceVolume{
				Price:  fixedpoint.MustNewFromString(bid[0]),
				Volume: fixedpoint.MustNewFromString(bid[1]),
			})
		}
	}

	for _, ask := range depth.Asks {
		if len(ask) >= 2 {
			d.Asks = append(d.Asks, types.PriceVolume{
				Price:  fixedpoint.MustNewFromString(ask[0]),
				Volume: fixedpoint.MustNewFromString(ask[1]),
			})
		}
	}

	for _, callback := range s.depthCallbacks {
		callback(d)
	}

	return nil
}

func (s *Stream) handleTicker(data json.RawMessage) error {
	var ticker TickerMessage
	if err := json.Unmarshal(data, &ticker); err != nil {
		return err
	}

	// Create ticker with volume and price stats
	t := types.Ticker{
		Time:   time.UnixMicro(ticker.Timestamp / 1000),
		Volume: fixedpoint.MustNewFromString(ticker.Volume),
		Last:   fixedpoint.MustNewFromString(ticker.Last),
		Open:   fixedpoint.MustNewFromString(ticker.Open),
		High:   fixedpoint.MustNewFromString(ticker.High),
		Low:    fixedpoint.MustNewFromString(ticker.Low),
		// Buy/Sell will be populated from bookTicker when available
		Buy:  fixedpoint.MustNewFromString(ticker.Last),
		Sell: fixedpoint.MustNewFromString(ticker.Last),
	}

	// If we have bookTicker data available, use that instead
	// The bookTicker will override these values when it arrives
	for _, callback := range s.tickerCallbacks {
		callback(t)
	}

	return nil
}

func (s *Stream) handleKLine(streamName string, data json.RawMessage) error {
	var klineMsg KLineMessage
	if err := json.Unmarshal(data, &klineMsg); err != nil {
		return err
	}

	// Extract interval from stream name: "kline.{interval}.{symbol}"
	parts := strings.Split(streamName, ".")
	if len(parts) < 3 {
		return fmt.Errorf("invalid kline stream name format: %s", streamName)
	}
	interval := types.Interval(parts[1])

	// Parse start and end times from string format "2025-07-20T13:25:00"
	startTime, err := time.Parse("2006-01-02T15:04:05", klineMsg.StartTime)
	if err != nil {
		return fmt.Errorf("failed to parse start time %s: %w", klineMsg.StartTime, err)
	}

	endTime, err := time.Parse("2006-01-02T15:04:05", klineMsg.CloseTime)
	if err != nil {
		return fmt.Errorf("failed to parse end time %s: %w", klineMsg.CloseTime, err)
	}

	// Convert to BBGO KLine format
	kline := types.KLine{
		Exchange:                 types.ExchangeBackpack,
		Symbol:                   klineMsg.Symbol,
		Interval:                 interval,
		StartTime:                types.Time(startTime),
		EndTime:                  types.Time(endTime),
		Open:                     fixedpoint.MustNewFromString(klineMsg.Open),
		Close:                    fixedpoint.MustNewFromString(klineMsg.Close),
		High:                     fixedpoint.MustNewFromString(klineMsg.High),
		Low:                      fixedpoint.MustNewFromString(klineMsg.Low),
		Volume:                   fixedpoint.MustNewFromString(klineMsg.Volume),
		QuoteVolume:              fixedpoint.Zero, // Not provided in Backpack API
		TakerBuyBaseAssetVolume:  fixedpoint.Zero, // Not provided in Backpack API
		TakerBuyQuoteAssetVolume: fixedpoint.Zero, // Not provided in Backpack API
		LastTradeID:              0,               // Not provided in Backpack API
		NumberOfTrades:           uint64(klineMsg.TradeCount),
		Closed:                   klineMsg.IsClosed,
	}

	// Simple and consistent K-line handling like other exchanges
	// Create cache key for basic deduplication
	cacheKey := fmt.Sprintf("%s-%s-%d", klineMsg.Symbol, interval, startTime.Unix())

	s.candleMutex.Lock()
	defer s.candleMutex.Unlock()

	// Basic deduplication: skip if we already processed this exact closed K-line
	if lastCandle, exists := s.lastCandle[cacheKey]; exists && lastCandle.Closed && klineMsg.IsClosed {
		return nil
	}

	// Store the K-line
	s.lastCandle[cacheKey] = kline

	// Emit events like other exchanges: simple logic based on closed status
	if klineMsg.IsClosed {
		s.StandardStream.EmitKLineClosed(kline)
	} else {
		s.StandardStream.EmitKLine(kline)
	}

	return nil
}

func (s *Stream) handleOrderUpdate(data json.RawMessage) error {
	var orderUpdate OrderUpdateMessage
	if err := json.Unmarshal(data, &orderUpdate); err != nil {
		return err
	}

	orderID, err := strconv.ParseUint(orderUpdate.OrderID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid order ID: %s", orderUpdate.OrderID)
	}

	// Map Backpack side format to BBGO format
	var side types.SideType
	switch orderUpdate.Side {
	case "Bid":
		side = types.SideTypeBuy
	case "Ask":
		side = types.SideTypeSell
	default:
		side = types.SideType(orderUpdate.Side)
	}

	// Map Backpack order type to BBGO format
	var orderType types.OrderType
	switch orderUpdate.OrderType {
	case "LIMIT":
		orderType = types.OrderTypeLimit
	case "MARKET":
		orderType = types.OrderTypeMarket
	default:
		orderType = types.OrderType(orderUpdate.OrderType)
	}

	// Map Backpack order state to BBGO status
	var status types.OrderStatus
	switch orderUpdate.OrderState {
	case "New":
		status = types.OrderStatusNew
	case "Partially_filled":
		status = types.OrderStatusPartiallyFilled
	case "Filled":
		status = types.OrderStatusFilled
	case "Cancelled":
		status = types.OrderStatusCanceled
	case "Expired":
		status = types.OrderStatusExpired
	default:
		status = types.OrderStatus(orderUpdate.OrderState)
	}

	order := types.Order{
		SubmitOrder: types.SubmitOrder{
			ClientOrderID: orderUpdate.ClientOrderID,
			Symbol:        orderUpdate.Symbol,
			Side:          side,
			Type:          orderType,
			Quantity:      fixedpoint.MustNewFromString(orderUpdate.Quantity),
			Price:         fixedpoint.MustNewFromString(orderUpdate.Price),
		},
		OrderID:          orderID,
		Status:           status,
		ExecutedQuantity: fixedpoint.MustNewFromString(orderUpdate.ExecutedQuantity),
		CreationTime:     types.Time(time.UnixMicro(orderUpdate.EventTime)),
		UpdateTime:       types.Time(time.UnixMicro(orderUpdate.EventTime)),
	}

	// Handle different event types
	switch orderUpdate.EventType {
	case "orderAccepted":
		log.Infof("Order accepted: %s %s %s@%s (ID: %d)",
			orderUpdate.Symbol, orderUpdate.Side, orderUpdate.Quantity, orderUpdate.Price, orderID)
		// Emit order update for accepted orders
		s.StandardStream.EmitOrderUpdate(order)
		for _, callback := range s.orderCallbacks {
			callback(order)
		}

	case "orderCancelled":
		log.Infof("Order cancelled: %s (ID: %d)", orderUpdate.Symbol, orderID)
		// Emit order update for cancelled orders
		s.StandardStream.EmitOrderUpdate(order)
		for _, callback := range s.orderCallbacks {
			callback(order)
		}

	case "orderExpired":
		log.Infof("Order expired: %s (ID: %d)", orderUpdate.Symbol, orderID)
		// Emit order update for expired orders
		s.StandardStream.EmitOrderUpdate(order)
		for _, callback := range s.orderCallbacks {
			callback(order)
		}

	case "orderFill":
		// Parse fill-specific fields
		fillQuantity := fixedpoint.MustNewFromString(orderUpdate.FillQuantity)
		fillPrice := fixedpoint.MustNewFromString(orderUpdate.FillPrice)

		// Parse TradeID from json.RawMessage (can be string or number)
		var tradeIDInt uint64
		var tradeIDStr string
		if len(orderUpdate.TradeID) > 0 {
			// Try to unmarshal as number first
			var tradeIDNum uint64
			if err := json.Unmarshal(orderUpdate.TradeID, &tradeIDNum); err == nil {
				tradeIDInt = tradeIDNum
				tradeIDStr = strconv.FormatUint(tradeIDNum, 10)
			} else {
				// Try to unmarshal as string
				if err := json.Unmarshal(orderUpdate.TradeID, &tradeIDStr); err == nil {
					parsed, parseErr := strconv.ParseUint(tradeIDStr, 10, 64)
					if parseErr == nil {
						tradeIDInt = parsed
					} else {
						log.WithError(parseErr).Warnf("Failed to parse trade ID string: %s", tradeIDStr)
						tradeIDInt = orderID // Fallback to order ID
						tradeIDStr = strconv.FormatUint(orderID, 10)
					}
				} else {
					log.WithError(err).Warnf("Failed to unmarshal trade ID: %s", string(orderUpdate.TradeID))
					tradeIDInt = orderID // Fallback to order ID
					tradeIDStr = strconv.FormatUint(orderID, 10)
				}
			}
		} else {
			tradeIDInt = orderID // Fallback to order ID if TradeID is empty
			tradeIDStr = strconv.FormatUint(orderID, 10)
		}

		log.Infof("Order fill: %s %s %s@%s (fillQty: %s, fillPrice: %s, isMaker: %v, ID: %d, TradeID: %s)",
			orderUpdate.Symbol, orderUpdate.Side, orderUpdate.Quantity, orderUpdate.Price,
			fillQuantity.String(), fillPrice.String(), orderUpdate.IsMaker, orderID, tradeIDStr)

		// Generate trade event for position updates
		trade := types.Trade{
			ID:            tradeIDInt,
			OrderID:       orderID,
			Symbol:        orderUpdate.Symbol,
			Price:         fillPrice,
			Quantity:      fillQuantity,
			QuoteQuantity: fillQuantity.Mul(fillPrice),
			Side:          side,
			IsMaker:       orderUpdate.IsMaker,
			Time:          types.Time(time.UnixMicro(orderUpdate.EventTime)),
			Fee:           fixedpoint.Zero, // Will be set below if available
			FeeCurrency:   orderUpdate.FeeAsset,
		}

		// Parse fee if available
		if orderUpdate.Fee != "" {
			trade.Fee = fixedpoint.MustNewFromString(orderUpdate.Fee)
		}

		// Emit the trade event to update positions
		s.StandardStream.EmitTradeUpdate(trade)

		// Emit order update for filled orders
		s.StandardStream.EmitOrderUpdate(order)
		for _, callback := range s.orderCallbacks {
			callback(order)
		}

	case "orderModified":
		log.Infof("Order modified: %s (ID: %d)", orderUpdate.Symbol, orderID)
		// Emit order update for modified orders
		s.StandardStream.EmitOrderUpdate(order)
		for _, callback := range s.orderCallbacks {
			callback(order)
		}

	default:
		// Handle unknown event types - emit order update and log warning
		log.Warnf("Unknown order event type: %s for order %d", orderUpdate.EventType, orderID)
		s.StandardStream.EmitOrderUpdate(order)
		for _, callback := range s.orderCallbacks {
			callback(order)
		}
	}

	return nil
}

func (s *Stream) SubscribeBookTicker(symbol string, callback func(types.BookTicker)) {
	streamName := fmt.Sprintf("bookTicker.%s", symbol)
	s.subscribe(streamName)
	s.recordSubscription(streamName)
	s.bookTickerCallbacks = append(s.bookTickerCallbacks, callback)
}

func (s *Stream) SubscribeTrades(symbol string, callback func(types.Trade)) {
	streamName := fmt.Sprintf("trade.%s", symbol)
	s.subscribe(streamName)
	s.recordSubscription(streamName)
	s.tradeCallbacks = append(s.tradeCallbacks, callback)
}

func (s *Stream) SubscribeDepth(symbol string, callback func(types.SliceOrderBook)) {
	streamName := fmt.Sprintf("depth.%s", symbol)
	s.subscribe(streamName)
	s.recordSubscription(streamName)
	s.depthCallbacks = append(s.depthCallbacks, callback)
}

func (s *Stream) SubscribeTicker(symbol string, callback func(types.Ticker)) {
	streamName := fmt.Sprintf("ticker.%s", symbol)
	s.subscribe(streamName)
	s.recordSubscription(streamName)
	s.tickerCallbacks = append(s.tickerCallbacks, callback)
}

func (s *Stream) SubscribeKLines(symbol string, interval types.Interval, callback func(types.KLine)) {
	streamName := fmt.Sprintf("kline.%s.%s", interval, symbol)

	// Check if already subscribed to avoid duplicates
	for _, existing := range s.pendingSubscriptions {
		if existing == streamName {
			return
		}
	}

	s.pendingSubscriptions = append(s.pendingSubscriptions, streamName)
	s.recordSubscription(streamName)
	// Note: callback is ignored, K-lines are emitted through StandardStream like other exchanges
}

func (s *Stream) Subscribe(channel types.Channel, symbol string, options types.SubscribeOptions) {
	switch channel {
	case types.KLineChannel:
		s.SubscribeKLines(symbol, options.Interval, nil) // Remove duplicate emission
	case types.BookChannel:
		s.SubscribeDepth(symbol, func(depth types.SliceOrderBook) {
			s.StandardStream.EmitBookSnapshot(depth)
		})
	case types.MarketTradeChannel:
		s.SubscribeTrades(symbol, func(trade types.Trade) {
			s.StandardStream.EmitTradeUpdate(trade)
		})
	}
}

// recordSubscription records a subscription for reconnection recovery
func (s *Stream) recordSubscription(streamName string) {
	s.streamMutex.Lock()
	defer s.streamMutex.Unlock()
	s.subscribedStreams[streamName] = true
}

// ensureSubscriptions ensures we have pending subscriptions after reconnection
func (s *Stream) ensureSubscriptions() {
	// Only rebuild if we have no pending subscriptions (likely after reconnection)
	if len(s.pendingSubscriptions) > 0 {
		return
	}
	
	log.Debugf("no pending subscriptions found, rebuilding from internal records")
	
	// Use our internal subscription tracking instead of relying on StandardStream
	s.streamMutex.RLock()
	recordedStreams := make([]string, 0, len(s.subscribedStreams))
	for streamName := range s.subscribedStreams {
		recordedStreams = append(recordedStreams, streamName)
	}
	s.streamMutex.RUnlock()
	
	// Rebuild subscriptions from our internal records
	if len(recordedStreams) > 0 {
		s.pendingSubscriptions = append(s.pendingSubscriptions, recordedStreams...)
		log.Infof("rebuilt %d subscriptions from internal records", len(recordedStreams))
	} else {
		log.Warnf("no internal subscription records found")
	}
	
	// Always ensure private subscriptions
	if !s.GetPublicOnly() {
		hasPrivateSubscription := false
		for _, sub := range s.pendingSubscriptions {
			if strings.HasPrefix(sub, "account.") {
				hasPrivateSubscription = true
				break
			}
		}
		if !hasPrivateSubscription {
			s.pendingSubscriptions = append(s.pendingSubscriptions, "account.orderUpdate")
			s.recordSubscription("account.orderUpdate")
			log.Infof("added private subscription for reconnection")
		}
	}
	
	if len(s.pendingSubscriptions) == 0 {
		log.Errorf("no subscriptions available after reconnection, this will affect functionality")
	} else {
		log.Infof("total %d subscriptions ready for reconnection", len(s.pendingSubscriptions))
	}
}

func (s *Stream) sendSubscriptions() {
	if !s.isConnected() {
		log.Warnf("WebSocket connection not ready for sending subscriptions")
		return
	}

	if len(s.pendingSubscriptions) == 0 {
		log.Debugf("no pending subscriptions to send")
		return
	}

	log.Infof("sending %d pending subscriptions", len(s.pendingSubscriptions))

	// Copy pending subscriptions and clear the original list to avoid blocking
	subscriptions := make([]string, len(s.pendingSubscriptions))
	copy(subscriptions, s.pendingSubscriptions)
	s.pendingSubscriptions = nil

	// Send subscriptions asynchronously to prevent blocking connection reconnection
	go func() {
		// Add timeout protection to prevent goroutine leaks
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		var successCount int
		for _, streamName := range subscriptions {
			select {
			case <-ctx.Done():
				log.Warnf("subscription sending timeout for %s", streamName)
				break
			default:
				if err := s.subscribeWithRetry(streamName, 3); err != nil {
					log.WithError(err).Errorf("failed to subscribe to %s after retries", streamName)
				} else {
					successCount++
				}
			}
		}

		log.Infof("subscription sending completed: %d/%d successful", successCount, len(subscriptions))
	}()
}

func (s *Stream) SubscribeOrderUpdates(callback func(types.Order)) {
	streamName := "account.orderUpdate"
	s.pendingSubscriptions = append(s.pendingSubscriptions, streamName)
	s.recordSubscription(streamName)
	s.orderCallbacks = append(s.orderCallbacks, callback)
}

func (s *Stream) SubscribeOrderUpdatesForSymbol(symbol string, callback func(types.Order)) {
	streamName := fmt.Sprintf("account.orderUpdate.%s", symbol)
	s.pendingSubscriptions = append(s.pendingSubscriptions, streamName)
	s.recordSubscription(streamName)
	s.orderCallbacks = append(s.orderCallbacks, callback)
}

func (s *Stream) subscribeWithRetry(streamName string, maxRetries int) error {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		if !s.isConnected() {
			return fmt.Errorf("WebSocket connection not available")
		}

		err := s.doSubscribe(streamName)
		if err == nil {
			log.Debugf("successfully subscribed to %s", streamName)
			return nil
		}

		lastErr = err
		log.WithError(err).Warnf("subscription attempt %d/%d failed for %s", i+1, maxRetries, streamName)

		if i < maxRetries-1 {
			// Check if still connected before retrying
			if !s.isConnected() {
				return fmt.Errorf("connection lost during retry for %s", streamName)
			}
			time.Sleep(time.Duration(i+1) * time.Second) // exponential backoff
		}
	}
	return fmt.Errorf("failed to subscribe to %s after %d attempts: %w", streamName, maxRetries, lastErr)
}

func (s *Stream) subscribe(streamName string) {
	if err := s.doSubscribe(streamName); err != nil {
		log.WithError(err).Errorf("failed to subscribe to %s", streamName)
	}
}

func (s *Stream) doSubscribe(streamName string) error {
	if !s.isConnected() {
		return fmt.Errorf("WebSocket connection not ready")
	}

	subscribeMsg := SubscribeMessage{
		Method: "SUBSCRIBE",
		Params: []string{streamName},
	}

	if strings.HasPrefix(streamName, "account.") {
		// Private streams require authentication
		timestamp := time.Now().UnixMilli()
		window := 5000

		message := fmt.Sprintf("instruction=subscribe&timestamp=%d&window=%d", timestamp, window)
		signature := ed25519.Sign(s.secret, []byte(message))
		signatureBase64 := base64.StdEncoding.EncodeToString(signature)

		subscribeMsg.Signature = []string{
			s.key,
			signatureBase64,
			strconv.FormatInt(timestamp, 10),
			strconv.Itoa(window),
		}
	}

	return s.Conn.WriteJSON(subscribeMsg)
}

func (s *Stream) Close() error {
	return s.StandardStream.Close()
}

// WebSocket message structures
type WebSocketMessage struct {
	Stream string          `json:"stream"`
	Data   json.RawMessage `json:"data"`
}

type SubscribeMessage struct {
	Method    string   `json:"method"`
	Params    []string `json:"params"`
	Signature []string `json:"signature,omitempty"`
}

type BookTickerMessage struct {
	Symbol    string `json:"s"`
	BidPrice  string `json:"b"`
	BidSize   string `json:"B"`
	AskPrice  string `json:"a"`
	AskSize   string `json:"A"`
	UpdateID  string `json:"u"`
	Timestamp int64  `json:"E"`
}

type TradeMessage struct {
	Symbol        string `json:"s"`
	TradeID       string `json:"t"`
	Price         string `json:"p"`
	Quantity      string `json:"q"`
	QuoteQuantity string `json:"Q"`
	Timestamp     int64  `json:"T"`
	Side          string `json:"S"`
	IsBuyerMaker  bool   `json:"m"`
}

type DepthMessage struct {
	Symbol    string     `json:"s"`
	Bids      [][]string `json:"b"`
	Asks      [][]string `json:"a"`
	Timestamp int64      `json:"E"`
}

type TickerMessage struct {
	Symbol             string `json:"s"`
	Open               string `json:"o"`
	Last               string `json:"c"`
	High               string `json:"h"`
	Low                string `json:"l"`
	Volume             string `json:"v"`
	QuoteVolume        string `json:"V"`
	PriceChange        string `json:"P"`
	PriceChangePercent string `json:"p"`
	Timestamp          int64  `json:"E"`
}

type KLineMessage struct {
	EventType  string `json:"e"` // Event type
	EventTime  int64  `json:"E"` // Event time in microseconds
	Symbol     string `json:"s"` // Symbol
	StartTime  string `json:"t"` // K-Line start time as string (e.g., "2025-07-20T13:25:00")
	CloseTime  string `json:"T"` // K-Line close time as string (e.g., "2025-07-20T13:30:00")
	Open       string `json:"o"` // Open price
	Close      string `json:"c"` // Close price
	High       string `json:"h"` // High price
	Low        string `json:"l"` // Low price
	Volume     string `json:"v"` // Base asset volume
	TradeCount int64  `json:"n"` // Number of trades
	IsClosed   bool   `json:"X"` // Is this k-line closed?
}

type OrderUpdateMessage struct {
	EventType        string          `json:"e"` // Event type
	EventTime        int64           `json:"E"` // Event time in microseconds
	Symbol           string          `json:"s"` // Symbol
	ClientOrderID    string          `json:"c"` // Client order ID
	Side             string          `json:"S"` // Side
	OrderType        string          `json:"o"` // Order type
	TimeInForce      string          `json:"f"` // Time in force
	Quantity         string          `json:"q"` // Quantity
	Price            string          `json:"p"` // Price
	OrderState       string          `json:"X"` // Order state
	OrderID          string          `json:"i"` // Order ID
	TradeID          json.RawMessage `json:"t"` // Trade ID (can be string or number)
	FillQuantity     string          `json:"l"` // Fill quantity (only present for orderFill events)
	ExecutedQuantity string          `json:"z"` // Executed quantity
	ExecutedQuoteQty string          `json:"Z"` // Executed quantity in quote
	FillPrice        string          `json:"L"` // Fill price (only present for orderFill events)
	IsMaker          bool            `json:"m"` // Whether the order was maker (only present for orderFill events)
	Fee              string          `json:"n"` // Fee (only present for orderFill events)
	FeeAsset         string          `json:"N"` // Fee symbol (only present for orderFill events)
	EngineTimestamp  int64           `json:"T"` // Engine timestamp in microseconds
	Origin           string          `json:"O"` // Origin of the update
}
