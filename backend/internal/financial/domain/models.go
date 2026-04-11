// Package domain contains domain models for financial workbench
package domain

import (
	"time"
)

// Strategy represents a trading strategy
type Strategy struct {
	ID          string                 `json:"id" gorm:"primaryKey"`
	UserID      string                 `json:"user_id" gorm:"index"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Type        StrategyType           `json:"type"`
	Status      StrategyStatus         `json:"status"`
	Config      map[string]interface{} `json:"config" gorm:"serializer:json"`
	Code        string                 `json:"code"` // Generated strategy code
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// StrategyType represents strategy type
type StrategyType string

const (
	StrategyTypeGrid       StrategyType = "grid"       // Grid trading
	StrategyTypeTrend      StrategyType = "trend"      // Trend following
	StrategyTypeMartingale StrategyType = "martingale" // Martingale
	StrategyTypeCustom     StrategyType = "custom"     // Custom strategy
)

// StrategyStatus represents strategy status
type StrategyStatus string

const (
	StrategyStatusDraft    StrategyStatus = "draft"
	StrategyStatusActive   StrategyStatus = "active"
	StrategyStatusPaused   StrategyStatus = "paused"
	StrategyStatusArchived StrategyStatus = "archived"
)

// Agent represents a trading agent
type Agent struct {
	ID            string     `json:"id" gorm:"primaryKey"`
	UserID        string     `json:"user_id" gorm:"index"`
	StrategyID    string     `json:"strategy_id" gorm:"index"`
	Name          string     `json:"name"`
	Status        AgentStatus `json:"status"`
	Config        AgentConfig `json:"config" gorm:"serializer:json"`
	RiskConfig    RiskConfig  `json:"risk_config" gorm:"serializer:json"`
	Symbol        string     `json:"symbol"`
	Exchange      string     `json:"exchange"`
	LastActiveAt  *time.Time `json:"last_active_at"`
	TotalPnL      string     `json:"total_pnl" gorm:"type:decimal(20,8)"`
	TotalTrades   int        `json:"total_trades"`
	WinningTrades int        `json:"winning_trades"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// AgentStatus represents agent status
type AgentStatus string

const (
	AgentStatusIdle       AgentStatus = "idle"
	AgentStatusMonitoring AgentStatus = "monitoring"
	AgentStatusRunning    AgentStatus = "running"
	AgentStatusPaused     AgentStatus = "paused"
	AgentStatusError      AgentStatus = "error"
	AgentStatusStopped    AgentStatus = "stopped"
)

// AgentConfig represents agent configuration
type AgentConfig struct {
	CheckInterval     int    `json:"check_interval"`      // seconds
	LLMEnabled        bool   `json:"llm_enabled"`
	MaxPosition       string `json:"max_position"`        // decimal string
	TradingHoursStart string `json:"trading_hours_start"` // HH:MM format
	TradingHoursEnd   string `json:"trading_hours_end"`   // HH:MM format
}

// RiskConfig represents risk configuration
type RiskConfig struct {
	MaxPositionValue   string `json:"max_position_value"`   // decimal string
	MaxDailyLoss       string `json:"max_daily_loss"`       // decimal string
	MaxDrawdownPercent string `json:"max_drawdown_percent"` // decimal string
	StopLossPercent    string `json:"stop_loss_percent"`    // decimal string
	TakeProfitPercent  string `json:"take_profit_percent"`  // decimal string
	MaxConsecutiveLoss int    `json:"max_consecutive_loss"`
	CooldownAfterLoss  int    `json:"cooldown_after_loss"` // minutes
}

// Order represents a trading order
type Order struct {
	ID              string      `json:"id" gorm:"primaryKey"`
	UserID          string      `json:"user_id" gorm:"index"`
	AgentID         string      `json:"agent_id" gorm:"index"`
	StrategyID      string      `json:"strategy_id" gorm:"index"`
	Symbol          string      `json:"symbol"`
	Side            OrderSide   `json:"side"`
	Type            OrderType   `json:"type"`
	Status          OrderStatus `json:"status"`
	Size            string      `json:"size" gorm:"type:decimal(20,8)"`
	Price           string      `json:"price" gorm:"type:decimal(20,8)"`
	FilledSize      string      `json:"filled_size" gorm:"type:decimal(20,8)"`
	AvgFillPrice    string      `json:"avg_fill_price" gorm:"type:decimal(20,8)"`
	StopLoss        string      `json:"stop_loss" gorm:"type:decimal(20,8)"`
	TakeProfit      string      `json:"take_profit" gorm:"type:decimal(20,8)"`
	ClientOrderID   string      `json:"client_order_id"`
	ExchangeOrderID string      `json:"exchange_order_id"`
	Exchange        string      `json:"exchange"`
	ErrorMessage    string      `json:"error_message"`
	ExecutedAt      *time.Time  `json:"executed_at"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

// OrderSide represents order side
type OrderSide string

const (
	OrderSideBuy  OrderSide = "buy"
	OrderSideSell OrderSide = "sell"
)

// OrderType represents order type
type OrderType string

const (
	OrderTypeMarket OrderType = "market"
	OrderTypeLimit  OrderType = "limit"
	OrderTypeStop   OrderType = "stop"
)

// OrderStatus represents order status
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusOpen      OrderStatus = "open"
	OrderStatusPartial   OrderStatus = "partial"
	OrderStatusFilled    OrderStatus = "filled"
	OrderStatusCancelled OrderStatus = "cancelled"
	OrderStatusFailed    OrderStatus = "failed"
)

// Position represents a trading position
type Position struct {
	ID            string       `json:"id" gorm:"primaryKey"`
	UserID        string       `json:"user_id" gorm:"index"`
	AgentID       string       `json:"agent_id" gorm:"index"`
	Symbol        string       `json:"symbol"`
	Side          PositionSide `json:"side"`
	Size          string       `json:"size" gorm:"type:decimal(20,8)"`
	EntryPrice    string       `json:"entry_price" gorm:"type:decimal(20,8)"`
	MarkPrice     string       `json:"mark_price" gorm:"type:decimal(20,8)"`
	UnrealizedPnL string       `json:"unrealized_pnl" gorm:"type:decimal(20,8)"`
	RealizedPnL   string       `json:"realized_pnl" gorm:"type:decimal(20,8)"`
	Leverage      string       `json:"leverage" gorm:"type:decimal(20,4)"`
	Exchange      string       `json:"exchange"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

// PositionSide represents position side
type PositionSide string

const (
	PositionSideLong  PositionSide = "long"
	PositionSideShort PositionSide = "short"
	PositionSideNone  PositionSide = "none"
)

// Trade represents a completed trade
type Trade struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	UserID     string    `json:"user_id" gorm:"index"`
	AgentID    string    `json:"agent_id" gorm:"index"`
	OrderID    string    `json:"order_id" gorm:"index"`
	Symbol     string    `json:"symbol"`
	Side       OrderSide `json:"side"`
	Size       string    `json:"size" gorm:"type:decimal(20,8)"`
	Price      string    `json:"price" gorm:"type:decimal(20,8)"`
	PnL        string    `json:"pnl" gorm:"type:decimal(20,8)"`
	Fee        string    `json:"fee" gorm:"type:decimal(20,8)"`
	Exchange   string    `json:"exchange"`
	ExecutedAt time.Time `json:"executed_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// BacktestResult represents backtest results
type BacktestResult struct {
	ID               string    `json:"id" gorm:"primaryKey"`
	StrategyID       string    `json:"strategy_id" gorm:"index"`
	UserID           string    `json:"user_id" gorm:"index"`
	Symbol           string    `json:"symbol"`
	Timeframe        string    `json:"timeframe"`
	StartTime        time.Time `json:"start_time"`
	EndTime          time.Time `json:"end_time"`
	InitialCapital   string    `json:"initial_capital" gorm:"type:decimal(20,8)"`
	FinalEquity      string    `json:"final_equity" gorm:"type:decimal(20,8)"`
	TotalReturn      string    `json:"total_return" gorm:"type:decimal(20,8)"`
	AnnualizedReturn string    `json:"annualized_return" gorm:"type:decimal(20,8)"`
	SharpeRatio      string    `json:"sharpe_ratio" gorm:"type:decimal(20,4)"`
	MaxDrawdown      string    `json:"max_drawdown" gorm:"type:decimal(20,8)"`
	WinRate          string    `json:"win_rate" gorm:"type:decimal(20,4)"`
	ProfitFactor     string    `json:"profit_factor" gorm:"type:decimal(20,4)"`
	TotalTrades      int       `json:"total_trades"`
	WinningTrades    int       `json:"winning_trades"`
	LosingTrades     int       `json:"losing_trades"`
	AvgTradeReturn   string    `json:"avg_trade_return" gorm:"type:decimal(20,8)"`
	TradesData       string    `json:"trades_data" gorm:"type:text"` // JSON array
	EquityCurve      string    `json:"equity_curve" gorm:"type:text"` // JSON array
	CreatedAt        time.Time `json:"created_at"`
}

// MarketData represents market price data
type MarketData struct {
	Symbol    string  `json:"symbol"`
	Price     float64 `json:"price"`
	Change24h float64 `json:"change_24h"`
	Volume24h float64 `json:"volume_24h"`
	High24h   float64 `json:"high_24h"`
	Low24h    float64 `json:"low_24h"`
	Timestamp int64   `json:"timestamp"`
}

// Kline represents OHLCV data
type Kline struct {
	Symbol    string  `json:"symbol"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    float64 `json:"volume"`
	Timestamp int64   `json:"timestamp"`
}

// AgentLog represents agent activity logs
type AgentLog struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	AgentID   string    `json:"agent_id" gorm:"index"`
	UserID    string    `json:"user_id" gorm:"index"`
	Level     LogLevel  `json:"level"`
	Message   string    `json:"message"`
	Metadata  string    `json:"metadata" gorm:"type:text"` // JSON
	CreatedAt time.Time `json:"created_at"`
}

// LogLevel represents log level
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)
