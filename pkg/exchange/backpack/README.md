# Backpack Exchange Integration

This package provides integration with [Backpack Exchange](https://backpack.exchange), a cryptocurrency exchange that supports ED25519 signature-based authentication.

## Features

- **REST API**: Full support for all trading operations
- **WebSocket Streaming**: Real-time market data and user data streams
- **ED25519 Authentication**: Secure key-based authentication
- **Spot Trading**: Buy and sell cryptocurrencies
- **Account Management**: Balance queries and order management

## Setup

### 1. Generate API Keys

To use Backpack exchange, you need to generate API keys through their official website:

1. **Log in to Backpack Exchange**: Visit [backpack.exchange](https://backpack.exchange) and log in to your account
2. **Navigate to API Settings**: Go to Settings → API Keys section
3. **Generate New API Key**: Click "Generate New API Key"
4. **Save Your Credentials**:
   - Copy the **API Key** (public key)
   - Copy the **Secret Key** (private key)
   - **Important**: The secret key is only shown once - save it immediately

For more detailed instructions, visit: https://support.backpack.exchange/exchange/account-functions/generate-api-keys-for-backpack-exchange

### 2. Environment Variables

Set the following environment variables using the API keys from Backpack Exchange:

```bash
export BACKPACK_API_KEY="your-api-key-from-backpack"
export BACKPACK_API_SECRET="your-secret-key-from-backpack"
```

### 3. Configuration

Add Backpack exchange session to your BBGO configuration:

```yaml
sessions:
  backpack:
    exchange: backpack
    envVarPrefix: BACKPACK

exchangeStrategies:
  - on: backpack
    bollmaker:
      symbol: SOL_USDC
      interval: 1m
      quantity: 1.0
      useTickerPrice: true
      spread: 0.1%
      maxExposurePosition: 100.0
```

## API Endpoints

### REST API
- **Base URL**: `https://api.backpack.exchange`
- **Authentication**: ED25519 signatures
- **Rate Limits**: Standard rate limits apply

### WebSocket
- **URL**: `wss://ws.backpack.exchange`
- **Authentication**: Required for private streams
- **Supported streams**:
  - `bookTicker.{symbol}` - Real-time book ticker
  - `trade.{symbol}` - Trade updates
  - `depth.{symbol}` - Order book depth
  - `ticker.{symbol}` - 24hr ticker
  - `account.orderUpdate` - Order updates

## Supported Markets

Backpack supports various trading pairs with the format `{BASE}_{QUOTE}`, for example:
- `SOL_USDC`
- `BTC_USDC`
- `ETH_USDC`
- `JUP_USDC`

## Usage Examples

### Basic Trading

```go
package main

import (
    "context"
    "log"
    "time"

    "github.com/c9s/bbgo/pkg/exchange/backpack"
    "github.com/c9s/bbgo/pkg/types"
)

func main() {
    // Create exchange instance
    ex, err := backpack.New("your-api-key", "your-private-key")
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // Query markets
    markets, err := ex.QueryMarkets(ctx)
    if err != nil {
        log.Fatal(err)
    }

    // Query account balance
    balance, err := ex.QueryAccountBalances(ctx)
    if err != nil {
        log.Fatal(err)
    }

    // Place a limit order
    order, err := ex.SubmitOrder(ctx, types.SubmitOrder{
        Symbol:   "SOL_USDC",
        Side:     types.SideTypeBuy,
        Type:     types.OrderTypeLimit,
        Price:    fixedpoint.NewFromFloat(150.0),
        Quantity: fixedpoint.NewFromFloat(1.0),
    })
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("Order placed: %s", order.OrderID)
}
```

### WebSocket Streaming

```go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"

    "github.com/c9s/bbgo/pkg/exchange/backpack"
)

func main() {
    // Create exchange instance
    ex, err := backpack.New("your-api-key", "your-private-key")
    if err != nil {
        log.Fatal(err)
    }

    // Create stream
    stream := ex.NewStream()

    // Subscribe to book ticker
    stream.SubscribeBookTicker("SOL_USDC", func(ticker types.BookTicker) {
        log.Printf("Book ticker: Best bid %s @ %s, Best ask %s @ %s", 
            ticker.BestBidSize, ticker.BestBidPrice, 
            ticker.BestAskSize, ticker.BestAskPrice)
    })

    // Subscribe to trades
    stream.SubscribeTrades("SOL_USDC", func(trade types.Trade) {
        log.Printf("Trade: %s %s @ %s", trade.Side, trade.Quantity, trade.Price)
    })

    // Connect to WebSocket
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    if err := stream.Connect(ctx); err != nil {
        log.Fatal(err)
    }

    // Wait for interrupt
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt)
    <-c
}
```

## Error Handling

The Backpack exchange integration provides comprehensive error handling:

- **Authentication errors**: Invalid API key or secret
- **Rate limit errors**: Too many requests
- **Market errors**: Invalid symbol or market not available
- **Order errors**: Insufficient balance, invalid price, etc.

## Testing

To test the Backpack exchange integration:

```bash
# Test basic connectivity
go test ./pkg/exchange/backpack/...

# Test with your credentials (requires environment variables)
export BACKPACK_API_KEY="your-key"
export BACKPACK_API_SECRET="your-secret"
go test -v ./pkg/exchange/backpack/...
```

## Security Notes

- **Never commit API keys** to version control
- **Use environment variables** for sensitive configuration
- **Rotate keys regularly** for security
- **Monitor API usage** for unauthorized access

## Support

For issues with the Backpack exchange integration:

1. Check the [Backpack API documentation](https://docs.backpack.exchange)
2. Verify your API credentials and permissions
3. Check the BBGO logs for detailed error messages
4. Report issues to the BBGO GitHub repository
