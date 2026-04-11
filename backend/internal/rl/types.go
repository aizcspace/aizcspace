// Package rl provides reinforcement learning capabilities for trading
package rl

import (
	"time"
)

// Action represents a trading action
type Action int

const (
	ActionHold Action = iota
	ActionBuy
	ActionSell
	ActionClose
)

// State represents the environment state
type State struct {
	Price          float64
	Balance        float64
	Position       float64
	PositionValue  float64
	UnrealizedPnL  float64
	RealizedPnL    float64
	PriceHistory   []float64
	TechnicalIndicators map[string]float64
	Timestamp      time.Time
}

// Position represents a trading position
type Position struct {
	Symbol      string
	Side        PositionSide
	Size        float64
	EntryPrice  float64
	MarkPrice   float64
	UnrealizedPnL float64
	RealizedPnL float64
	OpenedAt    time.Time
}

// PositionSide represents position side
type PositionSide int

const (
	PositionSideNone PositionSide = iota
	PositionSideLong
	PositionSideShort
)

// MarketDataPoint represents a single market data point
type MarketDataPoint struct {
	Symbol    string
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    float64
	Timestamp time.Time
}

// Trade represents a completed trade
type Trade struct {
	ID         string
	Symbol     string
	Side       string
	Size       float64
	Price      float64
	PnL        float64
	Fee        float64
	ExecutedAt time.Time
}

// TrainingConfig represents RL training configuration
type TrainingConfig struct {
	Algorithm      string                 `json:"algorithm"`       // ppo, sac, dqn
	Environment    string                 `json:"environment"`     // trading, portfolio
	Symbol         string                 `json:"symbol"`
	Timeframe      string                 `json:"timeframe"`
	StartDate      time.Time              `json:"start_date"`
	EndDate        time.Time              `json:"end_date"`
	InitialBalance float64                `json:"initial_balance"`
	Episodes       int                    `json:"episodes"`
	BatchSize      int                    `json:"batch_size"`
	LearningRate   float64                `json:"learning_rate"`
	Gamma          float64                `json:"gamma"`
	HyperParams    map[string]interface{} `json:"hyper_params"`
}

// TrainingStatus represents training job status
type TrainingStatus struct {
	ID            string                 `json:"id"`
	Status        string                 `json:"status"` // pending, running, completed, failed
	Progress      float64                `json:"progress"`
	CurrentEpisode int                   `json:"current_episode"`
	TotalEpisodes int                    `json:"total_episodes"`
	CurrentReward float64                `json:"current_reward"`
	AvgReward     float64                `json:"avg_reward"`
	Loss          float64                `json:"loss"`
	Metrics       map[string]interface{} `json:"metrics"`
	Error         string                 `json:"error,omitempty"`
	StartedAt     time.Time              `json:"started_at"`
	CompletedAt   *time.Time             `json:"completed_at,omitempty"`
}

// Model represents a trained RL model
type Model struct {
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	Algorithm     string                 `json:"algorithm"`
	Version       string                 `json:"version"`
	Status        string                 `json:"status"` // training, ready, deployed, archived
	Config        *TrainingConfig        `json:"config"`
	Metrics       map[string]interface{} `json:"metrics"`
	FilePath      string                 `json:"file_path"`
	Size          int64                  `json:"size"`
	Checksum      string                 `json:"checksum"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
	DeployedAt    *time.Time             `json:"deployed_at,omitempty"`
}

// BacktestResult represents RL backtest results
type BacktestResult struct {
	ID               string    `json:"id"`
	ModelID          string    `json:"model_id"`
	Symbol           string    `json:"symbol"`
	Timeframe        string    `json:"timeframe"`
	StartTime        time.Time `json:"start_time"`
	EndTime          time.Time `json:"end_time"`
	InitialCapital   float64   `json:"initial_capital"`
	FinalEquity      float64   `json:"final_equity"`
	TotalReturn      float64   `json:"total_return"`
	AnnualizedReturn float64   `json:"annualized_return"`
	SharpeRatio      float64   `json:"sharpe_ratio"`
	MaxDrawdown      float64   `json:"max_drawdown"`
	WinRate          float64   `json:"win_rate"`
	ProfitFactor     float64   `json:"profit_factor"`
	TotalTrades      int       `json:"total_trades"`
	WinningTrades    int       `json:"winning_trades"`
	LosingTrades     int       `json:"losing_trades"`
	AvgTradeReturn   float64   `json:"avg_trade_return"`
	Trades           []Trade   `json:"trades"`
	EquityCurve      []float64 `json:"equity_curve"`
	CreatedAt        time.Time `json:"created_at"`
}

// InferenceRequest represents an inference request
type InferenceRequest struct {
	ModelID   string   `json:"model_id"`
	State     *State   `json:"state"`
	Timestamp int64    `json:"timestamp"`
}

// InferenceResponse represents an inference response
type InferenceResponse struct {
	Action      Action  `json:"action"`
	Confidence  float64 `json:"confidence"`
	Value       float64 `json:"value"`
	Probabilities map[Action]float64 `json:"probabilities,omitempty"`
}

// Experience represents a single training experience
type Experience struct {
	State      []float64
	Action     Action
	Reward     float64
	NextState  []float64
	Done       bool
}

// ReplayBuffer represents experience replay buffer
type ReplayBuffer struct {
	Buffer     []*Experience
	Capacity   int
	Position   int
	Size       int
}