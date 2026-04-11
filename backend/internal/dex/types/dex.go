// Package types provides DEX domain types
package types

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// JSONB is a custom type for PostgreSQL JSONB
type JSONB map[string]interface{}

// Value implements the driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, j)
	case string:
		return json.Unmarshal([]byte(v), j)
	default:
		return json.Unmarshal([]byte(v.(string)), j)
	}
}

// OrderType represents order type
type OrderType string

const (
	OrderTypeLimit  OrderType = "limit"
	OrderTypeMarket OrderType = "market"
)

// OrderSide represents order side
type OrderSide string

const (
	OrderSideBuy  OrderSide = "buy"
	OrderSideSell OrderSide = "sell"
)

// OrderStatus represents order status
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusOpen       OrderStatus = "open"
	OrderStatusFilled     OrderStatus = "filled"
	OrderStatusPartial    OrderStatus = "partial"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusExpired    OrderStatus = "expired"
)

// Trade represents a trade
type Trade struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OrderID     string    `json:"order_id" gorm:"not null;index"`
	UserID      string    `json:"user_id" gorm:"not null;index"`
	Pair        string    `json:"pair" gorm:"not null;index"` // e.g., "AIZC/USDT"
	Side        OrderSide `json:"side"`
	Price       float64   `json:"price"`
	Amount      float64   `json:"amount"`
	Total       float64   `json:"total"`
	Fee         float64   `json:"fee"`
	FeeCurrency string    `json:"fee_currency"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName for Trade
func (Trade) TableName() string {
	return "dex_trades"
}

// Order represents a DEX order
type Order struct {
	ID            string      `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID        string      `json:"user_id" gorm:"not null;index"`
	Pair          string      `json:"pair" gorm:"not null;index"`
	Type          OrderType   `json:"type"`
	Side          OrderSide   `json:"side"`
	Price         float64     `json:"price"`
	Amount        float64     `json:"amount"`
	Filled        float64     `json:"filled" gorm:"default:0"`
	Status        OrderStatus `json:"status" gorm:"default:'pending'"`
	ExpiresAt     *time.Time  `json:"expires_at,omitempty"`
	Metadata      JSONB       `json:"metadata" gorm:"type:jsonb"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName for Order
func (Order) TableName() string {
	return "dex_orders"
}

// OrderBook represents order book entry
type OrderBook struct {
	Pair      string    `json:"pair" gorm:"primaryKey"`
	Side      OrderSide `json:"side" gorm:"primaryKey"`
	Price     float64   `json:"price" gorm:"primaryKey"`
	Amount    float64   `json:"amount"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for OrderBook
func (OrderBook) TableName() string {
	return "dex_orderbook"
}

// Pool represents liquidity pool
type Pool struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Pair         string    `json:"pair" gorm:"not null;uniqueIndex"`
	Token0       string    `json:"token0"`
	Token1       string    `json:"token1"`
	Reserve0     float64   `json:"reserve0"`
	Reserve1     float64   `json:"reserve1"`
	TotalSupply  float64   `json:"total_supply"`
	FeeRate      float64   `json:"fee_rate" gorm:"default:0.003"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName for Pool
func (Pool) TableName() string {
	return "dex_pools"
}

// Liquidity represents user's liquidity position
type Liquidity struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID    string    `json:"user_id" gorm:"not null;index"`
	PoolID    string    `json:"pool_id" gorm:"not null;index"`
	Amount0   float64   `json:"amount0"`
	Amount1   float64   `json:"amount1"`
	LPAmount  float64   `json:"lp_amount"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for Liquidity
func (Liquidity) TableName() string {
	return "dex_liquidity"
}

// Price represents token price
type Price struct {
	Token     string    `json:"token" gorm:"primaryKey"`
	PriceUSD  float64   `json:"price_usd"`
	PriceAIZC float64   `json:"price_aizc"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName for Price
func (Price) TableName() string {
	return "dex_prices"
}

// OrderBookLevel represents a level in the order book
type OrderBookLevel struct {
	Price  float64 `json:"price"`
	Amount float64 `json:"amount"`
}

// OrderBookSnapshot represents a snapshot of the order book
type OrderBookSnapshot struct {
	Pair      string           `json:"pair"`
	Bids      []OrderBookLevel `json:"bids"`
	Asks      []OrderBookLevel `json:"asks"`
	Timestamp time.Time        `json:"timestamp"`
}

// TradeResult represents a trade result from matching
type TradeResult struct {
	TradeID       string    `json:"trade_id"`
	OrderID       string    `json:"order_id"`
	CounterOrderID string   `json:"counter_order_id"`
	Pair          string    `json:"pair"`
	Side          OrderSide `json:"side"`
	Price         float64   `json:"price"`
	Amount        float64   `json:"amount"`
	Total         float64   `json:"total"`
	Fee           float64   `json:"fee"`
	FeeCurrency   string    `json:"fee_currency"`
	Timestamp     time.Time `json:"timestamp"`
}

// MatchingResult represents the result of matching an order
type MatchingResult struct {
	Order        *Order         `json:"order"`
	Trades       []*TradeResult `json:"trades"`
	FilledAmount float64        `json:"filled_amount"`
	Remaining    float64        `json:"remaining"`
	Status       OrderStatus    `json:"status"`
}

// TradingPair represents a trading pair configuration
type TradingPair struct {
	ID            string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	BaseToken     string    `json:"base_token" gorm:"not null;index"`
	QuoteToken    string    `json:"quote_token" gorm:"not null;index"`
	Symbol        string    `json:"symbol" gorm:"not null;uniqueIndex"` // e.g., "AIZC/USDT"
	PricePrecision int      `json:"price_precision" gorm:"default:8"`
	AmountPrecision int     `json:"amount_precision" gorm:"default:8"`
	MinOrderSize  float64   `json:"min_order_size" gorm:"default:0.0001"`
	MaxOrderSize  float64   `json:"max_order_size" gorm:"default:1000000"`
	MinPrice      float64   `json:"min_price" gorm:"default:0.00000001"`
	MaxPrice      float64   `json:"max_price" gorm:"default:100000000"`
	MakerFeeRate  float64   `json:"maker_fee_rate" gorm:"default:0.001"`
	TakerFeeRate  float64   `json:"taker_fee_rate" gorm:"default:0.002"`
	IsActive      bool      `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName for TradingPair
func (TradingPair) TableName() string {
	return "dex_trading_pairs"
}
