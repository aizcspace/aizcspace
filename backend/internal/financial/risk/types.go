package risk

import "time"

// CheckRequest represents a risk check request
type CheckRequest struct {
	UserID           string
	Order            *Order
	Portfolio        *Portfolio
	MarketConditions MarketConditions
	Timestamp        time.Time
}

// MarketConditions represents current market conditions
type MarketConditions struct {
	Symbol     string
	Price      float64
	Volatility float64
	Volume24h  float64
	Trend      string // "bullish", "bearish", "neutral"
	Timestamp  time.Time
}

// Portfolio represents a trading portfolio
type Portfolio struct {
	ID          string
	UserID      string
	Positions   []Position
	Balance     float64
	MarginUsed  float64
	MarginAvail float64
	TotalValue  float64
	AvailableCash float64
	DailyPnL    float64
	TotalReturn float64
	UpdatedAt   time.Time
}

// Position represents a trading position
type Position struct {
	ID            string
	Symbol        string
	Side          string // "long" or "short"
	Size          float64
	EntryPrice    float64
	MarkPrice     float64
	UnrealizedPnL float64
	CurrentPrice  float64
	Margin        float64
	Leverage      float64
	OpenedAt      time.Time
}

// Order represents a trading order
type Order struct {
	ID          string
	Symbol      string
	Side        string // "buy" or "sell"
	Type        string // "market", "limit", "stop"
	Size        float64
	Price       float64
	StopPrice   float64
	TimeInForce string
	Status      string
	CreatedAt   time.Time
}
