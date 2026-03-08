package backpack

import (
	"math"
	"strconv"
	"time"

	"github.com/c9s/bbgo/pkg/exchange/backpack/backpackapi"
	"github.com/c9s/bbgo/pkg/fixedpoint"
	"github.com/c9s/bbgo/pkg/types"
)

// ConvertMarket converts Backpack market to BBGO market
func ConvertMarket(market backpackapi.Market) types.Market {
	// Parse symbol to get base and quote currencies
	baseCurrency := market.BaseSymbol
	quoteCurrency := market.QuoteSymbol

	// Convert string values to fixedpoint.Value using the filters structure
	tickSize := fixedpoint.MustNewFromString(market.Filters.Price.TickSize)
	stepSize := fixedpoint.MustNewFromString(market.Filters.Quantity.StepSize)
	minOrderQuantity := fixedpoint.MustNewFromString(market.Filters.Quantity.MinQuantity)
	minOrderValue := fixedpoint.MustNewFromString(market.Filters.Price.MinPrice)

	// Calculate precisions
	pricePrecision := int(math.Round(math.Log10(tickSize.Float64()) * -1.0))
	volumePrecision := int(math.Round(math.Log10(stepSize.Float64()) * -1.0))

	return types.Market{
		Exchange:        Name,
		Symbol:          market.Symbol,
		LocalSymbol:     market.Symbol,
		BaseCurrency:    baseCurrency,
		QuoteCurrency:   quoteCurrency,
		PricePrecision:  pricePrecision,
		VolumePrecision: volumePrecision,
		MinNotional:     minOrderValue,
		MinQuantity:     minOrderQuantity,
		TickSize:        tickSize,
		StepSize:        stepSize,
	}
}

// ConvertTicker converts Backpack ticker to BBGO ticker
func ConvertTicker(ticker backpackapi.Ticker) types.Ticker {
	return types.Ticker{
		Time:   time.Now(), // Backpack ticker doesn't provide timestamp
		Volume: fixedpoint.MustNewFromString(ticker.Volume),
		Last:   fixedpoint.MustNewFromString(ticker.LastPrice),
		Open:   fixedpoint.MustNewFromString(ticker.FirstPrice),
		High:   fixedpoint.MustNewFromString(ticker.High),
		Low:    fixedpoint.MustNewFromString(ticker.Low),
	}
}

// ConvertTickerWithDepth converts Backpack ticker with depth data to BBGO ticker
func ConvertTickerWithDepth(ticker backpackapi.Ticker, depth backpackapi.Depth) types.Ticker {
	// Default values in case depth data is empty
	buy := fixedpoint.Zero
	sell := fixedpoint.Zero
	
	lastPrice := fixedpoint.MustNewFromString(ticker.LastPrice)
	
	// Find the best bid (highest price below or near last price)
	bestBid := fixedpoint.Zero
	for _, bid := range depth.Bids {
		if len(bid) > 0 {
			price := fixedpoint.MustNewFromString(bid[0])
			if price.Compare(bestBid) > 0 && price.Compare(lastPrice) <= 0 {
				bestBid = price
			}
		}
	}
	
	// Find the best ask (lowest price above or near last price)  
	bestAsk := fixedpoint.Zero
	for _, ask := range depth.Asks {
		if len(ask) > 0 {
			price := fixedpoint.MustNewFromString(ask[0])
			if (bestAsk.IsZero() || price.Compare(bestAsk) < 0) && price.Compare(lastPrice) >= 0 {
				bestAsk = price
			}
		}
	}
	
	buy = bestBid
	sell = bestAsk
	
	// If no valid bid/ask found from depth, use last price as fallback
	if buy.IsZero() {
		buy = lastPrice
	}
	if sell.IsZero() {
		sell = lastPrice
	}
	
	// Debug logging (can be removed later)
	// log.Infof("[DEBUG] %s: LastPrice=%s, Buy=%s, Sell=%s", ticker.Symbol, ticker.LastPrice, buy.String(), sell.String())
	
	return types.Ticker{
		Time:   time.Now(),
		Volume: fixedpoint.MustNewFromString(ticker.Volume),
		Last:   lastPrice,
		Open:   fixedpoint.MustNewFromString(ticker.FirstPrice),
		High:   fixedpoint.MustNewFromString(ticker.High),
		Low:    fixedpoint.MustNewFromString(ticker.Low),
		Buy:    buy,
		Sell:   sell,
	}
}

// ConvertOrder converts Backpack order to BBGO order
func ConvertOrder(order backpackapi.Order) types.Order {
	quantity := fixedpoint.MustNewFromString(order.Quantity)
	executedQuantity := fixedpoint.MustNewFromString(order.ExecutedQuantity)
	price := fixedpoint.MustNewFromString(order.Price)
	
	// Convert string order ID to uint64
	// Backpack uses 'id' field, not 'orderId'
	orderID, err := strconv.ParseUint(order.ID, 10, 64)
	if err != nil {
		// Log the error and order details for debugging
		log.Errorf("Failed to parse OrderID '%s' for order %+v: %v", order.ID, order, err)
		orderID = 0 // Use 0 as fallback, but this indicates a problem
	}
	
	return types.Order{
		SubmitOrder: types.SubmitOrder{
			ClientOrderID: order.ClientOrderID,
			Symbol:        order.Symbol,
			Side:          types.SideType(order.Side),
			Type:          types.OrderType(order.Type),
			Quantity:      quantity,
			Price:         price,
			StopPrice:     fixedpoint.MustNewFromString(order.StopPrice),
			TimeInForce:   types.TimeInForce(order.TimeInForce),
		},
		Exchange:         Name,
		OrderID:          orderID,
		Status:           types.OrderStatus(order.Status),
		ExecutedQuantity: executedQuantity,
		CreationTime:     types.Time(time.UnixMilli(order.CreatedAt)),
		UpdateTime:       types.Time(time.UnixMilli(order.UpdatedAt)),
	}
}

// ConvertTrade converts Backpack trade to BBGO trade
func ConvertTrade(trade backpackapi.Trade) types.Trade {
	tradeID, _ := strconv.ParseUint(trade.TradeID, 10, 64)
	orderID, _ := strconv.ParseUint(trade.OrderID, 10, 64)
	
	return types.Trade{
		ID:            tradeID,
		OrderID:       orderID,
		Symbol:        trade.Symbol,
		Price:         fixedpoint.MustNewFromString(trade.Price),
		Quantity:      fixedpoint.MustNewFromString(trade.Quantity),
		QuoteQuantity: fixedpoint.MustNewFromString(trade.QuoteQuantity),
		Side:          types.SideType(trade.Side),
		IsBuyer:       trade.IsMaker,
		IsMaker:       trade.IsMaker,
		Time:          types.Time(time.UnixMilli(trade.Timestamp)),
		Fee:           fixedpoint.MustNewFromString(trade.Fee),
		FeeCurrency:   trade.FeeAsset,
	}
}

// ConvertKLine converts Backpack kline to BBGO kline
func ConvertKLine(kline backpackapi.KLine, symbol string, interval types.Interval) types.KLine {
	// Parse start and end times from string format "2006-01-02 15:04:05"
	startTime, _ := time.Parse("2006-01-02 15:04:05", kline.Start)
	endTime, _ := time.Parse("2006-01-02 15:04:05", kline.End)
	
	return types.KLine{
		Exchange:    Name,
		Symbol:      symbol,
		Interval:    interval,
		Open:        fixedpoint.MustNewFromString(kline.Open),
		High:        fixedpoint.MustNewFromString(kline.High),
		Low:         fixedpoint.MustNewFromString(kline.Low),
		Close:       fixedpoint.MustNewFromString(kline.Close),
		Volume:      fixedpoint.MustNewFromString(kline.Volume),
		QuoteVolume: fixedpoint.MustNewFromString(kline.QuoteVolume),
		Closed:      true,
		StartTime:   types.Time(startTime),
		EndTime:     types.Time(endTime),
	}
}

// ConvertBalance converts Backpack balance to BBGO balance
func ConvertBalance(balance backpackapi.Balance) types.Balance {
	return types.Balance{
		Currency:  balance.Symbol,
		Available: fixedpoint.MustNewFromString(balance.Available),
		Locked:    fixedpoint.MustNewFromString(balance.Locked),
	}
}

// ConvertCollateralAsset converts Backpack collateral asset to BBGO balance
// For collateral assets: available = availableQuantity, locked = openOrderQuantity
func ConvertCollateralAsset(asset backpackapi.CollateralAsset) types.Balance {
	availableQuantity := fixedpoint.MustNewFromString(asset.AvailableQuantity)
	openOrderQuantity := fixedpoint.MustNewFromString(asset.OpenOrderQuantity)
	lendQuantity := fixedpoint.MustNewFromString(asset.LendQuantity)
	
	// Available = availableQuantity + lendQuantity (lending assets can be redeemed)
	// Locked = openOrderQuantity (assets locked in open orders)
	totalAvailable := availableQuantity.Add(lendQuantity)
	
	return types.Balance{
		Currency:  asset.Symbol,
		Available: totalAvailable,
		Locked:    openOrderQuantity,
	}
}