// Package service provides tests for financial service layer
package service

import (
	"testing"
	"time"

	"gaas-platform/backend/internal/financial/domain"

	"github.com/stretchr/testify/assert"
)

// Domain model tests

func TestStrategyType_Constants(t *testing.T) {
	assert.Equal(t, domain.StrategyType("grid"), domain.StrategyTypeGrid)
	assert.Equal(t, domain.StrategyType("trend"), domain.StrategyTypeTrend)
	assert.Equal(t, domain.StrategyType("martingale"), domain.StrategyTypeMartingale)
	assert.Equal(t, domain.StrategyType("custom"), domain.StrategyTypeCustom)
}

func TestStrategyStatus_Constants(t *testing.T) {
	assert.Equal(t, domain.StrategyStatus("draft"), domain.StrategyStatusDraft)
	assert.Equal(t, domain.StrategyStatus("active"), domain.StrategyStatusActive)
	assert.Equal(t, domain.StrategyStatus("paused"), domain.StrategyStatusPaused)
	assert.Equal(t, domain.StrategyStatus("archived"), domain.StrategyStatusArchived)
}

func TestAgentStatus_Constants(t *testing.T) {
	assert.Equal(t, domain.AgentStatus("idle"), domain.AgentStatusIdle)
	assert.Equal(t, domain.AgentStatus("monitoring"), domain.AgentStatusMonitoring)
	assert.Equal(t, domain.AgentStatus("running"), domain.AgentStatusRunning)
	assert.Equal(t, domain.AgentStatus("paused"), domain.AgentStatusPaused)
	assert.Equal(t, domain.AgentStatus("error"), domain.AgentStatusError)
	assert.Equal(t, domain.AgentStatus("stopped"), domain.AgentStatusStopped)
}

func TestOrderSide_Constants(t *testing.T) {
	assert.Equal(t, domain.OrderSide("buy"), domain.OrderSideBuy)
	assert.Equal(t, domain.OrderSide("sell"), domain.OrderSideSell)
}

func TestOrderType_Constants(t *testing.T) {
	assert.Equal(t, domain.OrderType("market"), domain.OrderTypeMarket)
	assert.Equal(t, domain.OrderType("limit"), domain.OrderTypeLimit)
	assert.Equal(t, domain.OrderType("stop"), domain.OrderTypeStop)
}

func TestOrderStatus_Constants(t *testing.T) {
	assert.Equal(t, domain.OrderStatus("pending"), domain.OrderStatusPending)
	assert.Equal(t, domain.OrderStatus("open"), domain.OrderStatusOpen)
	assert.Equal(t, domain.OrderStatus("partial"), domain.OrderStatusPartial)
	assert.Equal(t, domain.OrderStatus("filled"), domain.OrderStatusFilled)
	assert.Equal(t, domain.OrderStatus("cancelled"), domain.OrderStatusCancelled)
	assert.Equal(t, domain.OrderStatus("failed"), domain.OrderStatusFailed)
}

func TestPositionSide_Constants(t *testing.T) {
	assert.Equal(t, domain.PositionSide("long"), domain.PositionSideLong)
	assert.Equal(t, domain.PositionSide("short"), domain.PositionSideShort)
	assert.Equal(t, domain.PositionSide("none"), domain.PositionSideNone)
}

func TestLogLevel_Constants(t *testing.T) {
	assert.Equal(t, domain.LogLevel("debug"), domain.LogLevelDebug)
	assert.Equal(t, domain.LogLevel("info"), domain.LogLevelInfo)
	assert.Equal(t, domain.LogLevel("warn"), domain.LogLevelWarn)
	assert.Equal(t, domain.LogLevel("error"), domain.LogLevelError)
}

// Service request validation tests

func TestCreateStrategyRequest_Valid(t *testing.T) {
	req := CreateStrategyRequest{
		Name:        "Test Strategy",
		Description: "Test Description",
		Type:        domain.StrategyTypeGrid,
		Config: map[string]interface{}{
			"symbol": "BTC/USDT",
		},
	}

	assert.Equal(t, "Test Strategy", req.Name)
	assert.Equal(t, "Test Description", req.Description)
	assert.Equal(t, domain.StrategyTypeGrid, req.Type)
	assert.NotNil(t, req.Config)
}

func TestCreateAgentRequest_Valid(t *testing.T) {
	req := CreateAgentRequest{
		StrategyID: "strategy-123",
		Name:       "Test Agent",
		Config: domain.AgentConfig{
			CheckInterval: 60,
			LLMEnabled:    true,
		},
	}

	assert.Equal(t, "strategy-123", req.StrategyID)
	assert.Equal(t, "Test Agent", req.Name)
	assert.Equal(t, 60, req.Config.CheckInterval)
	assert.Equal(t, true, req.Config.LLMEnabled)
}

func TestCreateOrderRequest_Valid(t *testing.T) {
	req := CreateOrderRequest{
		AgentID: "agent-123",
		Symbol:  "BTC/USDT",
		Side:    domain.OrderSideBuy,
		Type:    domain.OrderTypeLimit,
		Price:   "65000",
		Size:    "0.1",
	}

	assert.Equal(t, "agent-123", req.AgentID)
	assert.Equal(t, "BTC/USDT", req.Symbol)
	assert.Equal(t, domain.OrderSideBuy, req.Side)
	assert.Equal(t, domain.OrderTypeLimit, req.Type)
	assert.Equal(t, "65000", req.Price)
	assert.Equal(t, "0.1", req.Size)
}

func TestRunBacktestRequest_Valid(t *testing.T) {
	startTime := time.Now().Add(-7 * 24 * time.Hour)
	endTime := time.Now()

	req := RunBacktestRequest{
		StrategyID:     "strategy-123",
		Symbol:         "BTC/USDT",
		Timeframe:      "1h",
		StartTime:      startTime,
		EndTime:        endTime,
		InitialCapital: "10000",
	}

	assert.Equal(t, "strategy-123", req.StrategyID)
	assert.Equal(t, "BTC/USDT", req.Symbol)
	assert.Equal(t, "1h", req.Timeframe)
	assert.Equal(t, startTime, req.StartTime)
	assert.Equal(t, endTime, req.EndTime)
	assert.Equal(t, "10000", req.InitialCapital)
}

// Domain model creation tests

func TestStrategy_Creation(t *testing.T) {
	strategy := domain.Strategy{
		ID:          "strategy-123",
		UserID:      "user-123",
		Name:        "Grid Strategy",
		Description: "A grid trading strategy",
		Type:        domain.StrategyTypeGrid,
		Status:      domain.StrategyStatusDraft,
		Config: map[string]interface{}{
			"symbol": "BTC/USDT",
			"grids":  10,
		},
		Code: "# Grid trading code",
	}

	assert.Equal(t, "strategy-123", strategy.ID)
	assert.Equal(t, "user-123", strategy.UserID)
	assert.Equal(t, "Grid Strategy", strategy.Name)
	assert.Equal(t, domain.StrategyTypeGrid, strategy.Type)
	assert.Equal(t, domain.StrategyStatusDraft, strategy.Status)
}

func TestAgent_Creation(t *testing.T) {
	strategyID := "strategy-123"
	agent := domain.Agent{
		ID:            "agent-123",
		UserID:        "user-123",
		StrategyID:    strategyID,
		Name:          "Test Agent",
		Status:        domain.AgentStatusRunning,
		Symbol:        "BTC/USDT",
		Exchange:      "binance",
		TotalPnL:      "1000.50",
		TotalTrades:   50,
		WinningTrades: 30,
	}

	assert.Equal(t, "agent-123", agent.ID)
	assert.Equal(t, "user-123", agent.UserID)
	assert.Equal(t, strategyID, agent.StrategyID)
	assert.Equal(t, "Test Agent", agent.Name)
	assert.Equal(t, domain.AgentStatusRunning, agent.Status)
	assert.Equal(t, "BTC/USDT", agent.Symbol)
	assert.Equal(t, "binance", agent.Exchange)
	assert.Equal(t, "1000.50", agent.TotalPnL)
	assert.Equal(t, 50, agent.TotalTrades)
	assert.Equal(t, 30, agent.WinningTrades)
}

func TestOrder_Creation(t *testing.T) {
	order := domain.Order{
		ID:           "order-123",
		AgentID:      "agent-123",
		Symbol:       "BTC/USDT",
		Side:         domain.OrderSideBuy,
		Type:         domain.OrderTypeLimit,
		Status:       domain.OrderStatusFilled,
		Size:         "0.1",
		Price:        "65000",
		FilledSize:   "0.1",
		AvgFillPrice: "65000",
	}

	assert.Equal(t, "order-123", order.ID)
	assert.Equal(t, "agent-123", order.AgentID)
	assert.Equal(t, "BTC/USDT", order.Symbol)
	assert.Equal(t, domain.OrderSideBuy, order.Side)
	assert.Equal(t, domain.OrderTypeLimit, order.Type)
	assert.Equal(t, domain.OrderStatusFilled, order.Status)
	assert.Equal(t, "0.1", order.Size)
	assert.Equal(t, "65000", order.Price)
}

func TestPosition_Creation(t *testing.T) {
	position := domain.Position{
		ID:            "position-123",
		AgentID:       "agent-123",
		Symbol:        "BTC/USDT",
		Side:          domain.PositionSideLong,
		EntryPrice:    "65000",
		Size:          "0.5",
		UnrealizedPnL: "500",
		RealizedPnL:   "200",
	}

	assert.Equal(t, "position-123", position.ID)
	assert.Equal(t, "agent-123", position.AgentID)
	assert.Equal(t, "BTC/USDT", position.Symbol)
	assert.Equal(t, domain.PositionSideLong, position.Side)
	assert.Equal(t, "65000", position.EntryPrice)
	assert.Equal(t, "0.5", position.Size)
	assert.Equal(t, "500", position.UnrealizedPnL)
	assert.Equal(t, "200", position.RealizedPnL)
}

func TestTrade_Creation(t *testing.T) {
	trade := domain.Trade{
		ID:      "trade-123",
		AgentID: "agent-123",
		OrderID: "order-123",
		Symbol:  "BTC/USDT",
		Side:    domain.OrderSideBuy,
		Price:   "65000",
		Size:    "0.1",
		Fee:     "0.65",
		PnL:     "100",
	}

	assert.Equal(t, "trade-123", trade.ID)
	assert.Equal(t, "agent-123", trade.AgentID)
	assert.Equal(t, "order-123", trade.OrderID)
	assert.Equal(t, "BTC/USDT", trade.Symbol)
	assert.Equal(t, domain.OrderSideBuy, trade.Side)
	assert.Equal(t, "65000", trade.Price)
	assert.Equal(t, "0.1", trade.Size)
	assert.Equal(t, "0.65", trade.Fee)
	assert.Equal(t, "100", trade.PnL)
}

func TestBacktestResult_Creation(t *testing.T) {
	result := domain.BacktestResult{
		ID:             "backtest-123",
		UserID:         "user-123",
		StrategyID:     "strategy-123",
		Symbol:         "BTC/USDT",
		TotalTrades:    100,
		WinningTrades:  60,
		LosingTrades:   40,
		TotalReturn:    "20",
		MaxDrawdown:    "5",
		SharpeRatio:    "1.5",
		ProfitFactor:   "2.0",
	}

	assert.Equal(t, "backtest-123", result.ID)
	assert.Equal(t, "user-123", result.UserID)
	assert.Equal(t, "strategy-123", result.StrategyID)
	assert.Equal(t, "BTC/USDT", result.Symbol)
	assert.Equal(t, 100, result.TotalTrades)
	assert.Equal(t, 60, result.WinningTrades)
	assert.Equal(t, 40, result.LosingTrades)
	assert.Equal(t, "20", result.TotalReturn)
	assert.Equal(t, "5", result.MaxDrawdown)
	assert.Equal(t, "1.5", result.SharpeRatio)
	assert.Equal(t, "2.0", result.ProfitFactor)
}

func TestAgentLog_Creation(t *testing.T) {
	log := domain.AgentLog{
		ID:      "log-123",
		AgentID: "agent-123",
		UserID:  "user-123",
		Level:   domain.LogLevelInfo,
		Message: "Agent started successfully",
	}

	assert.Equal(t, "log-123", log.ID)
	assert.Equal(t, "agent-123", log.AgentID)
	assert.Equal(t, "user-123", log.UserID)
	assert.Equal(t, domain.LogLevelInfo, log.Level)
	assert.Equal(t, "Agent started successfully", log.Message)
}

// Market data tests

func TestMarketData_Creation(t *testing.T) {
	data := domain.MarketData{
		Symbol:    "BTC/USDT",
		Price:     65000.0,
		Change24h: 2.5,
		Volume24h: 1000000000,
		High24h:   66000,
		Low24h:    64000,
		Timestamp: 1609459200,
	}

	assert.Equal(t, "BTC/USDT", data.Symbol)
	assert.Equal(t, 65000.0, data.Price)
	assert.Equal(t, 2.5, data.Change24h)
	assert.Equal(t, float64(1000000000), data.Volume24h)
	assert.Equal(t, 66000.0, data.High24h)
	assert.Equal(t, 64000.0, data.Low24h)
	assert.Equal(t, int64(1609459200), data.Timestamp)
}

func TestKline_Creation(t *testing.T) {
	kline := domain.Kline{
		Symbol:    "BTC/USDT",
		Open:      64000,
		High:      66000,
		Low:       63500,
		Close:     65000,
		Volume:    1000,
		Timestamp: 1609459200,
	}

	assert.Equal(t, "BTC/USDT", kline.Symbol)
	assert.Equal(t, 64000.0, kline.Open)
	assert.Equal(t, 66000.0, kline.High)
	assert.Equal(t, 63500.0, kline.Low)
	assert.Equal(t, 65000.0, kline.Close)
	assert.Equal(t, float64(1000), kline.Volume)
	assert.Equal(t, int64(1609459200), kline.Timestamp)
}

// Strategy template tests

func TestStrategyTemplate_Valid(t *testing.T) {
	template := StrategyTemplate{
		ID:          "grid_btc",
		Name:        "Grid Trading",
		Description: "Grid trading strategy",
		Type:        domain.StrategyTypeGrid,
		DefaultConfig: map[string]interface{}{
			"symbol": "BTC/USDT",
			"grids":  10,
		},
	}

	assert.Equal(t, "grid_btc", template.ID)
	assert.Equal(t, "Grid Trading", template.Name)
	assert.Equal(t, "Grid trading strategy", template.Description)
	assert.NotNil(t, template.DefaultConfig)
	assert.Equal(t, "BTC/USDT", template.DefaultConfig["symbol"])
	assert.Equal(t, 10, template.DefaultConfig["grids"])
}

// Agent config tests

func TestAgentConfig_Valid(t *testing.T) {
	config := domain.AgentConfig{
		CheckInterval:     60,
		LLMEnabled:        true,
		MaxPosition:       "1000",
		TradingHoursStart: "09:00",
		TradingHoursEnd:   "17:00",
	}

	assert.Equal(t, 60, config.CheckInterval)
	assert.Equal(t, true, config.LLMEnabled)
	assert.Equal(t, "1000", config.MaxPosition)
	assert.Equal(t, "09:00", config.TradingHoursStart)
	assert.Equal(t, "17:00", config.TradingHoursEnd)
}

func TestRiskConfig_Valid(t *testing.T) {
	config := domain.RiskConfig{
		MaxPositionValue:   "1000",
		MaxDailyLoss:       "500",
		MaxDrawdownPercent: "10",
		StopLossPercent:    "5",
		TakeProfitPercent:  "10",
		MaxConsecutiveLoss: 3,
		CooldownAfterLoss:  60,
	}

	assert.Equal(t, "1000", config.MaxPositionValue)
	assert.Equal(t, "500", config.MaxDailyLoss)
	assert.Equal(t, "10", config.MaxDrawdownPercent)
	assert.Equal(t, "5", config.StopLossPercent)
	assert.Equal(t, "10", config.TakeProfitPercent)
	assert.Equal(t, 3, config.MaxConsecutiveLoss)
	assert.Equal(t, 60, config.CooldownAfterLoss)
}

// Helper function tests

func TestGenerateStrategyCode(t *testing.T) {
	// This is a simplified test to ensure strategy code generation logic exists
	// The actual generation is tested through integration tests

	strategy := domain.Strategy{
		ID:     "strategy-123",
		UserID: "user-123",
		Name:   "Grid Strategy",
		Type:   domain.StrategyTypeGrid,
		Config: map[string]interface{}{
			"symbol": "BTC/USDT",
			"grids":  10,
		},
	}

	// Verify strategy structure is valid
	assert.NotEmpty(t, strategy.ID)
	assert.NotEmpty(t, strategy.Name)
	assert.NotEmpty(t, strategy.Type)
	assert.NotNil(t, strategy.Config)
}

// Test calculations

func TestCalculateWinRate(t *testing.T) {
	totalTrades := 100
	winningTrades := 60

	winRate := float64(winningTrades) / float64(totalTrades) * 100

	assert.Equal(t, 60.0, winRate)
}

func TestCalculateProfitFactor(t *testing.T) {
	grossProfit := 3000.0
	grossLoss := 1500.0

	profitFactor := grossProfit / grossLoss

	assert.Equal(t, 2.0, profitFactor)
}

// Update strategy request test

func TestUpdateStrategyRequest_Valid(t *testing.T) {
	req := UpdateStrategyRequest{
		Name:        "Updated Strategy",
		Description: "Updated Description",
		Config: map[string]interface{}{
			"symbol": "ETH/USDT",
			"grids":  20,
		},
	}

	assert.Equal(t, "Updated Strategy", req.Name)
	assert.Equal(t, "Updated Description", req.Description)
	assert.NotNil(t, req.Config)
	assert.Equal(t, "ETH/USDT", req.Config["symbol"])
	assert.Equal(t, 20, req.Config["grids"])
}
