package rl

import (
	"fmt"
	"math"
)

// TradingEnv represents a trading environment for RL training
type TradingEnv struct {
	InitialBalance float64
	CurrentBalance float64
	Positions      []Position
	MarketData     []MarketDataPoint
	CurrentStep    int
	CurrentIndex   int
	Symbol         string
	FeeRate        float64
	Slippage       float64
	MaxPosition    float64
	HistoryLength  int

	// State tracking
	StateHistory   []*State
	TradeHistory   []Trade
	TotalReward    float64
	EpisodeReward  float64

	// Technical indicators cache
	priceCache     []float64
	volumeCache    []float64
}

// EnvConfig represents environment configuration
type EnvConfig struct {
	InitialBalance float64
	Symbol         string
	FeeRate        float64
	Slippage       float64
	MaxPosition    float64
	HistoryLength  int
}

// NewTradingEnv creates a new trading environment
func NewTradingEnv(config *EnvConfig, marketData []MarketDataPoint) *TradingEnv {
	if config.FeeRate == 0 {
		config.FeeRate = 0.001 // 0.1% default fee
	}
	if config.Slippage == 0 {
		config.Slippage = 0.0005 // 0.05% default slippage
	}
	if config.HistoryLength == 0 {
		config.HistoryLength = 20
	}
	if config.MaxPosition == 0 {
		config.MaxPosition = 1.0
	}

	env := &TradingEnv{
		InitialBalance: config.InitialBalance,
		CurrentBalance: config.InitialBalance,
		Symbol:         config.Symbol,
		MarketData:     marketData,
		FeeRate:        config.FeeRate,
		Slippage:       config.Slippage,
		MaxPosition:    config.MaxPosition,
		HistoryLength:  config.HistoryLength,
		Positions:      []Position{},
		StateHistory:   []*State{},
		TradeHistory:   []Trade{},
		priceCache:     make([]float64, 0, len(marketData)),
		volumeCache:    make([]float64, 0, len(marketData)),
	}

	// Pre-cache price and volume data
	for _, data := range marketData {
		env.priceCache = append(env.priceCache, data.Close)
		env.volumeCache = append(env.volumeCache, data.Volume)
	}

	return env
}

// Reset resets the environment to initial state
func (env *TradingEnv) Reset() *State {
	env.CurrentBalance = env.InitialBalance
	env.Positions = []Position{}
	env.CurrentStep = 0
	env.CurrentIndex = env.HistoryLength
	env.TotalReward = 0
	env.EpisodeReward = 0
	env.StateHistory = []*State{}
	env.TradeHistory = []Trade{}

	return env.getCurrentState()
}

// Step executes an action and returns the next state, reward, and done flag
func (env *TradingEnv) Step(action Action) (*State, float64, bool) {
	if env.CurrentIndex >= len(env.MarketData) {
		return env.getCurrentState(), 0, true
	}

	currentPrice := env.MarketData[env.CurrentIndex].Close
	prevBalance := env.getTotalEquity()

	// Execute action
	switch action {
	case ActionBuy:
		env.executeBuy(currentPrice)
	case ActionSell:
		env.executeSell(currentPrice)
	case ActionClose:
		env.executeClose(currentPrice)
	case ActionHold:
		// Do nothing
	}

	// Move to next step
	env.CurrentIndex++
	env.CurrentStep++

	// Calculate reward (change in portfolio value)
	currentBalance := env.getTotalEquity()
	reward := (currentBalance - prevBalance) / prevBalance
	env.EpisodeReward += reward
	env.TotalReward += reward

	// Check if episode is done
	done := env.CurrentIndex >= len(env.MarketData)-1
	done = done || env.CurrentBalance <= env.InitialBalance*0.1 // Stop if lost 90%

	state := env.getCurrentState()
	env.StateHistory = append(env.StateHistory, state)

	return state, reward, done
}

// GetStateSize returns the size of the state vector
func (env *TradingEnv) GetStateSize() int {
	// Price history + technical indicators + position info + balance info
	return env.HistoryLength + 10 + 5
}

// GetActionSize returns the number of possible actions
func (env *TradingEnv) GetActionSize() int {
	return 4 // Hold, Buy, Sell, Close
}

// getCurrentState returns the current state
func (env *TradingEnv) getCurrentState() *State {
	if env.CurrentIndex >= len(env.MarketData) {
		return env.createStateFromIndex(len(env.MarketData) - 1)
	}
	return env.createStateFromIndex(env.CurrentIndex)
}

// createStateFromIndex creates a state from a specific index
func (env *TradingEnv) createStateFromIndex(index int) *State {
	currentPrice := env.MarketData[index].Close

	// Get price history
	startIdx := index - env.HistoryLength
	if startIdx < 0 {
		startIdx = 0
	}

	priceHistory := make([]float64, 0, env.HistoryLength)
	for i := startIdx; i <= index && i < len(env.priceCache); i++ {
		priceHistory = append(priceHistory, env.priceCache[i])
	}

	// Pad if necessary
	for len(priceHistory) < env.HistoryLength {
		priceHistory = append([]float64{priceHistory[0]}, priceHistory...)
	}

	// Calculate technical indicators
	indicators := env.calculateIndicators(index)

	// Calculate position info
	position := env.getCurrentPosition()
	positionValue := position.Size * currentPrice

	return &State{
		Price:               currentPrice,
		Balance:             env.CurrentBalance,
		Position:            position.Size,
		PositionValue:       positionValue,
		UnrealizedPnL:       env.calculateUnrealizedPnL(currentPrice),
		RealizedPnL:         env.calculateRealizedPnL(),
		PriceHistory:        priceHistory,
		TechnicalIndicators: indicators,
		Timestamp:           env.MarketData[index].Timestamp,
	}
}

// calculateIndicators calculates technical indicators
func (env *TradingEnv) calculateIndicators(index int) map[string]float64 {
	indicators := make(map[string]float64)

	if index < 1 || index >= len(env.priceCache) {
		return indicators
	}

	// Price change
	indicators["price_change"] = (env.priceCache[index] - env.priceCache[index-1]) / env.priceCache[index-1]

	// Simple Moving Averages
	indicators["sma_5"] = env.calculateSMA(index, 5)
	indicators["sma_10"] = env.calculateSMA(index, 10)
	indicators["sma_20"] = env.calculateSMA(index, 20)

	// RSI
	indicators["rsi"] = env.calculateRSI(index, 14)

	// Volatility (standard deviation)
	indicators["volatility"] = env.calculateVolatility(index, 20)

	// Volume moving average
	indicators["volume_sma"] = env.calculateVolumeSMA(index, 10)

	// Price position relative to range
	indicators["price_position"] = env.calculatePricePosition(index, 20)

	return indicators
}

// calculateSMA calculates Simple Moving Average
func (env *TradingEnv) calculateSMA(index, period int) float64 {
	if index < period-1 {
		period = index + 1
	}

	sum := 0.0
	for i := index - period + 1; i <= index; i++ {
		sum += env.priceCache[i]
	}

	return sum / float64(period)
}

// calculateRSI calculates Relative Strength Index
func (env *TradingEnv) calculateRSI(index, period int) float64 {
	if index < period {
		return 50.0
	}

	gains := 0.0
	losses := 0.0

	for i := index - period + 1; i <= index; i++ {
		change := env.priceCache[i] - env.priceCache[i-1]
		if change > 0 {
			gains += change
		} else {
			losses -= change
		}
	}

	if losses == 0 {
		return 100.0
	}

	rs := gains / losses
	return 100.0 - (100.0 / (1.0 + rs))
}

// calculateVolatility calculates price volatility
func (env *TradingEnv) calculateVolatility(index, period int) float64 {
	if index < period-1 {
		period = index + 1
	}

	// Calculate mean
	mean := env.calculateSMA(index, period)

	// Calculate standard deviation
	sumSquaredDiff := 0.0
	for i := index - period + 1; i <= index; i++ {
		diff := env.priceCache[i] - mean
		sumSquaredDiff += diff * diff
	}

	variance := sumSquaredDiff / float64(period)
	return math.Sqrt(variance) / mean
}

// calculateVolumeSMA calculates Volume Moving Average
func (env *TradingEnv) calculateVolumeSMA(index, period int) float64 {
	if index < period-1 {
		period = index + 1
	}

	sum := 0.0
	for i := index - period + 1; i <= index; i++ {
		sum += env.volumeCache[i]
	}

	avgVolume := sum / float64(period)
	if avgVolume == 0 {
		return 0
	}

	// Return ratio of current volume to average
	return env.volumeCache[index] / avgVolume
}

// calculatePricePosition calculates price position within recent range
func (env *TradingEnv) calculatePricePosition(index, period int) float64 {
	if index < period-1 {
		period = index + 1
	}

	high := env.priceCache[index-period+1]
	low := env.priceCache[index-period+1]

	for i := index - period + 2; i <= index; i++ {
		if env.priceCache[i] > high {
			high = env.priceCache[i]
		}
		if env.priceCache[i] < low {
			low = env.priceCache[i]
		}
	}

	if high == low {
		return 0.5
	}

	return (env.priceCache[index] - low) / (high - low)
}

// executeBuy executes a buy order
func (env *TradingEnv) executeBuy(price float64) {
	if env.CurrentBalance <= 0 {
		return
	}

	// Calculate position size (use 50% of available balance)
	positionValue := env.CurrentBalance * 0.5
	if positionValue <= 0 {
		return
	}

	// Apply slippage
	fillPrice := price * (1 + env.Slippage)
	size := positionValue / fillPrice

	// Check max position limit
	currentPosition := env.getCurrentPosition()
	if currentPosition.Size+size > env.MaxPosition {
		size = env.MaxPosition - currentPosition.Size
	}

	if size <= 0 {
		return
	}

	// Calculate fee
	fee := positionValue * env.FeeRate
	cost := positionValue + fee

	if cost > env.CurrentBalance {
		cost = env.CurrentBalance
		positionValue = cost / (1 + env.FeeRate)
		fee = cost - positionValue
		size = positionValue / fillPrice
	}

	env.CurrentBalance -= cost

	// Update or create position
	if currentPosition.Size > 0 {
		// Average down
		for i := range env.Positions {
			if env.Positions[i].Side == PositionSideLong {
				totalSize := env.Positions[i].Size + size
				env.Positions[i].EntryPrice = (env.Positions[i].EntryPrice*env.Positions[i].Size + fillPrice*size) / totalSize
				env.Positions[i].Size = totalSize
				break
			}
		}
	} else {
		env.Positions = append(env.Positions, Position{
			Symbol:     env.Symbol,
			Side:       PositionSideLong,
			Size:       size,
			EntryPrice: fillPrice,
			OpenedAt:   env.MarketData[env.CurrentIndex].Timestamp,
		})
	}

	env.TradeHistory = append(env.TradeHistory, Trade{
		Symbol:     env.Symbol,
		Side:       "buy",
		Size:       size,
		Price:      fillPrice,
		Fee:        fee,
		ExecutedAt: env.MarketData[env.CurrentIndex].Timestamp,
	})
}

// executeSell executes a sell (short) order
func (env *TradingEnv) executeSell(price float64) {
	if env.CurrentBalance <= 0 {
		return
	}

	// Calculate position size
	positionValue := env.CurrentBalance * 0.5
	if positionValue <= 0 {
		return
	}

	// Apply slippage
	fillPrice := price * (1 - env.Slippage)
	size := positionValue / fillPrice

	// Check max position limit
	currentPosition := env.getCurrentPosition()
	if currentPosition.Size+size > env.MaxPosition {
		size = env.MaxPosition - currentPosition.Size
	}

	if size <= 0 {
		return
	}

	// Calculate fee
	fee := positionValue * env.FeeRate
	margin := positionValue * 0.1 // 10% margin requirement

	if margin+fee > env.CurrentBalance {
		return
	}

	env.CurrentBalance -= fee

	// Create short position
	if currentPosition.Size > 0 && currentPosition.Side == PositionSideShort {
		// Add to existing short
		for i := range env.Positions {
			if env.Positions[i].Side == PositionSideShort {
				totalSize := env.Positions[i].Size + size
				env.Positions[i].EntryPrice = (env.Positions[i].EntryPrice*env.Positions[i].Size + fillPrice*size) / totalSize
				env.Positions[i].Size = totalSize
				break
			}
		}
	} else {
		env.Positions = append(env.Positions, Position{
			Symbol:     env.Symbol,
			Side:       PositionSideShort,
			Size:       size,
			EntryPrice: fillPrice,
			OpenedAt:   env.MarketData[env.CurrentIndex].Timestamp,
		})
	}

	env.TradeHistory = append(env.TradeHistory, Trade{
		Symbol:     env.Symbol,
		Side:       "sell",
		Size:       size,
		Price:      fillPrice,
		Fee:        fee,
		ExecutedAt: env.MarketData[env.CurrentIndex].Timestamp,
	})
}

// executeClose closes all positions
func (env *TradingEnv) executeClose(price float64) {
	for _, position := range env.Positions {
		env.closePosition(position, price)
	}
	env.Positions = []Position{}
}

// closePosition closes a specific position
func (env *TradingEnv) closePosition(position Position, price float64) {
	var fillPrice float64
	var pnl float64

	if position.Side == PositionSideLong {
		fillPrice = price * (1 - env.Slippage)
		pnl = (fillPrice - position.EntryPrice) * position.Size
	} else if position.Side == PositionSideShort {
		fillPrice = price * (1 + env.Slippage)
		pnl = (position.EntryPrice - fillPrice) * position.Size
	}

	// Calculate fee
	positionValue := position.Size * fillPrice
	fee := positionValue * env.FeeRate
	pnl -= fee

	env.CurrentBalance += positionValue - fee
	if position.Side == PositionSideShort {
		env.CurrentBalance -= positionValue * 0.1 // Return margin
	}

	env.TradeHistory = append(env.TradeHistory, Trade{
		Symbol:     position.Symbol,
		Side:       "close",
		Size:       position.Size,
		Price:      fillPrice,
		PnL:        pnl,
		Fee:        fee,
		ExecutedAt: env.MarketData[env.CurrentIndex].Timestamp,
	})
}

// getCurrentPosition returns the current aggregated position
func (env *TradingEnv) getCurrentPosition() Position {
	if len(env.Positions) == 0 {
		return Position{Symbol: env.Symbol, Side: PositionSideNone}
	}

	// Aggregate all positions
	totalSize := 0.0
	weightedPrice := 0.0
	side := env.Positions[0].Side

	for _, pos := range env.Positions {
		totalSize += pos.Size
		weightedPrice += pos.EntryPrice * pos.Size
	}

	if totalSize > 0 {
		weightedPrice /= totalSize
	}

	return Position{
		Symbol:     env.Symbol,
		Side:       side,
		Size:       totalSize,
		EntryPrice: weightedPrice,
	}
}

// calculateUnrealizedPnL calculates unrealized P&L
func (env *TradingEnv) calculateUnrealizedPnL(currentPrice float64) float64 {
	position := env.getCurrentPosition()
	if position.Size == 0 {
		return 0
	}

	if position.Side == PositionSideLong {
		return (currentPrice - position.EntryPrice) * position.Size
	} else if position.Side == PositionSideShort {
		return (position.EntryPrice - currentPrice) * position.Size
	}

	return 0
}

// calculateRealizedPnL calculates realized P&L
func (env *TradingEnv) calculateRealizedPnL() float64 {
	totalPnL := 0.0
	for _, trade := range env.TradeHistory {
		totalPnL += trade.PnL
	}
	return totalPnL
}

// getTotalEquity returns total equity (balance + position value)
func (env *TradingEnv) getTotalEquity() float64 {
	if len(env.MarketData) == 0 || env.CurrentIndex >= len(env.MarketData) {
		return env.CurrentBalance
	}

	currentPrice := env.MarketData[env.CurrentIndex].Close
	return env.CurrentBalance + env.calculateUnrealizedPnL(currentPrice)
}

// GetPortfolioStats returns portfolio statistics
func (env *TradingEnv) GetPortfolioStats() map[string]float64 {
	currentPrice := env.MarketData[env.CurrentIndex].Close

	return map[string]float64{
		"balance":        env.CurrentBalance,
		"position_size":  env.getCurrentPosition().Size,
		"position_value": env.getCurrentPosition().Size * currentPrice,
		"unrealized_pnl": env.calculateUnrealizedPnL(currentPrice),
		"realized_pnl":   env.calculateRealizedPnL(),
		"total_equity":   env.getTotalEquity(),
		"return_pct":     (env.getTotalEquity() - env.InitialBalance) / env.InitialBalance * 100,
	}
}

// GetStateVector returns the state as a flattened vector for neural network input
func (env *TradingEnv) GetStateVector() []float64 {
	state := env.getCurrentState()
	if state == nil {
		return make([]float64, env.GetStateSize())
	}

	vector := make([]float64, 0, env.GetStateSize())

	// Add price history (normalized)
	basePrice := state.Price
	if basePrice == 0 {
		basePrice = 1
	}
	for _, price := range state.PriceHistory {
		vector = append(vector, price/basePrice-1) // Normalize to percentage change
	}

	// Add technical indicators
	vector = append(vector, state.TechnicalIndicators["price_change"])
	vector = append(vector, state.TechnicalIndicators["sma_5"]/basePrice-1)
	vector = append(vector, state.TechnicalIndicators["sma_10"]/basePrice-1)
	vector = append(vector, state.TechnicalIndicators["sma_20"]/basePrice-1)
	vector = append(vector, state.TechnicalIndicators["rsi"]/100)
	vector = append(vector, state.TechnicalIndicators["volatility"])
	vector = append(vector, state.TechnicalIndicators["volume_sma"])
	vector = append(vector, state.TechnicalIndicators["price_position"])

	// Add position info
	vector = append(vector, state.Position/env.MaxPosition)
	vector = append(vector, state.PositionValue/env.InitialBalance)
	vector = append(vector, state.UnrealizedPnL/env.InitialBalance)
	vector = append(vector, state.RealizedPnL/env.InitialBalance)

	// Add balance info
	vector = append(vector, state.Balance/env.InitialBalance)

	// Pad to ensure consistent size
	for len(vector) < env.GetStateSize() {
		vector = append(vector, 0)
	}

	return vector
}

// Validate validates the environment state
func (env *TradingEnv) Validate() error {
	if len(env.MarketData) < env.HistoryLength {
		return fmt.Errorf("insufficient market data: need at least %d points, got %d", env.HistoryLength, len(env.MarketData))
	}
	if env.InitialBalance <= 0 {
		return fmt.Errorf("initial balance must be positive")
	}
	return nil
}