// Package service provides business logic for financial module
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"gaas-platform/backend/internal/financial/domain"
	"gaas-platform/backend/internal/financial/repository"

	"github.com/google/uuid"
)

// StrategyService handles strategy business logic
type StrategyService struct {
	strategyRepo *repository.StrategyRepository
}

// NewStrategyService creates a new strategy service
func NewStrategyService(strategyRepo *repository.StrategyRepository) *StrategyService {
	return &StrategyService{strategyRepo: strategyRepo}
}

// CreateStrategy creates a new trading strategy
func (s *StrategyService) CreateStrategy(ctx context.Context, userID string, req *CreateStrategyRequest) (*domain.Strategy, error) {
	strategy := &domain.Strategy{
		ID:          uuid.New().String(),
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Status:      domain.StrategyStatusDraft,
		Config:      req.Config,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Generate strategy code based on type
	strategy.Code = s.generateStrategyCode(strategy)

	if err := s.strategyRepo.Create(ctx, strategy); err != nil {
		return nil, fmt.Errorf("failed to create strategy: %w", err)
	}

	return strategy, nil
}

// GetStrategy gets a strategy by ID
func (s *StrategyService) GetStrategy(ctx context.Context, userID, id string) (*domain.Strategy, error) {
	strategy, err := s.strategyRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if strategy.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to strategy")
	}
	return strategy, nil
}

// ListStrategies lists strategies for a user
func (s *StrategyService) ListStrategies(ctx context.Context, userID string, page, pageSize int) ([]domain.Strategy, int64, error) {
	return s.strategyRepo.ListByUserID(ctx, userID, page, pageSize)
}

// UpdateStrategy updates a strategy
func (s *StrategyService) UpdateStrategy(ctx context.Context, userID, id string, req *UpdateStrategyRequest) (*domain.Strategy, error) {
	strategy, err := s.strategyRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if strategy.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to strategy")
	}

	if req.Name != "" {
		strategy.Name = req.Name
	}
	if req.Description != "" {
		strategy.Description = req.Description
	}
	if req.Config != nil {
		strategy.Config = req.Config
		strategy.Code = s.generateStrategyCode(strategy)
	}

	if err := s.strategyRepo.Update(ctx, strategy); err != nil {
		return nil, err
	}

	return strategy, nil
}

// DeleteStrategy deletes a strategy
func (s *StrategyService) DeleteStrategy(ctx context.Context, userID, id string) error {
	strategy, err := s.strategyRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if strategy.UserID != userID {
		return fmt.Errorf("unauthorized access to strategy")
	}
	return s.strategyRepo.Delete(ctx, id)
}

// generateStrategyCode generates strategy code based on type
func (s *StrategyService) generateStrategyCode(strategy *domain.Strategy) string {
	switch strategy.Type {
	case domain.StrategyTypeGrid:
		return fmt.Sprintf("# Grid Trading Strategy: %s\n# Symbol: %v\n# Grid Levels: %v\n# Lower Price: %v\n# Upper Price: %v",
			strategy.Name,
			strategy.Config["symbol"],
			strategy.Config["grid_levels"],
			strategy.Config["lower_price"],
			strategy.Config["upper_price"],
		)
	case domain.StrategyTypeTrend:
		return fmt.Sprintf("# Trend Following Strategy: %s\n# Symbol: %v\n# Fast MA: %v\n# Slow MA: %v",
			strategy.Name,
			strategy.Config["symbol"],
			strategy.Config["fast_ma"],
			strategy.Config["slow_ma"],
		)
	default:
		return fmt.Sprintf("# Custom Strategy: %s\n# Configuration: %v", strategy.Name, strategy.Config)
	}
}

// GetStrategyTemplates returns predefined strategy templates
func (s *StrategyService) GetStrategyTemplates() []StrategyTemplate {
	return []StrategyTemplate{
		{
			ID:          "grid_btc",
			Name:        "BTC Grid Trading",
			Description: "Grid trading strategy for Bitcoin",
			Type:        domain.StrategyTypeGrid,
			DefaultConfig: map[string]interface{}{
				"symbol":       "BTC/USDT",
				"grid_levels":  10,
				"lower_price":  "40000",
				"upper_price":  "60000",
				"total_amount": "1000",
			},
		},
		{
			ID:          "trend_ema",
			Name:        "EMA Trend Following",
			Description: "Trend following using EMA crossover",
			Type:        domain.StrategyTypeTrend,
			DefaultConfig: map[string]interface{}{
				"symbol":  "BTC/USDT",
				"fast_ma": 12,
				"slow_ma": 26,
				"period":  "1h",
			},
		},
	}
}

// AgentService handles trading agent business logic
type AgentService struct {
	agentRepo    *repository.AgentRepository
	strategyRepo *repository.StrategyRepository
	orderRepo    *repository.OrderRepository
	positionRepo *repository.PositionRepository
	tradeRepo    *repository.TradeRepository
	logRepo      *repository.AgentLogRepository
}

// NewAgentService creates a new agent service
func NewAgentService(
	agentRepo *repository.AgentRepository,
	strategyRepo *repository.StrategyRepository,
	orderRepo *repository.OrderRepository,
	positionRepo *repository.PositionRepository,
	tradeRepo *repository.TradeRepository,
	logRepo *repository.AgentLogRepository,
) *AgentService {
	return &AgentService{
		agentRepo:    agentRepo,
		strategyRepo: strategyRepo,
		orderRepo:    orderRepo,
		positionRepo: positionRepo,
		tradeRepo:    tradeRepo,
		logRepo:      logRepo,
	}
}

// CreateAgent creates a new trading agent
func (s *AgentService) CreateAgent(ctx context.Context, userID string, req *CreateAgentRequest) (*domain.Agent, error) {
	strategy, err := s.strategyRepo.GetByID(ctx, req.StrategyID)
	if err != nil {
		return nil, fmt.Errorf("strategy not found: %w", err)
	}
	if strategy.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to strategy")
	}

	agent := &domain.Agent{
		ID:            uuid.New().String(),
		UserID:        userID,
		StrategyID:    req.StrategyID,
		Name:          req.Name,
		Status:        domain.AgentStatusIdle,
		Config:        req.Config,
		TotalPnL:      "0",
		TotalTrades:   0,
		WinningTrades: 0,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.agentRepo.Create(ctx, agent); err != nil {
		return nil, fmt.Errorf("failed to create agent: %w", err)
	}

	s.logAgentActivity(ctx, agent.ID, userID, domain.LogLevelInfo, "Agent created", nil)

	return agent, nil
}

// GetAgent gets an agent by ID
func (s *AgentService) GetAgent(ctx context.Context, userID, id string) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if agent.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to agent")
	}
	return agent, nil
}

// ListAgents lists agents for a user
func (s *AgentService) ListAgents(ctx context.Context, userID string, page, pageSize int) ([]domain.Agent, int64, error) {
	return s.agentRepo.ListByUserID(ctx, userID, page, pageSize)
}

// StartAgent starts a trading agent
func (s *AgentService) StartAgent(ctx context.Context, userID, id string) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if agent.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to agent")
	}

	if agent.Status == domain.AgentStatusRunning {
		return agent, fmt.Errorf("agent already running")
	}

	agent.Status = domain.AgentStatusRunning
	now := time.Now()
	agent.LastActiveAt = &now

	if err := s.agentRepo.Update(ctx, agent); err != nil {
		return nil, err
	}

	s.logAgentActivity(ctx, agent.ID, userID, domain.LogLevelInfo, "Agent started", nil)

	return agent, nil
}

// StopAgent stops a trading agent
func (s *AgentService) StopAgent(ctx context.Context, userID, id string) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if agent.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to agent")
	}

	agent.Status = domain.AgentStatusStopped

	if err := s.agentRepo.Update(ctx, agent); err != nil {
		return nil, err
	}

	s.logAgentActivity(ctx, agent.ID, userID, domain.LogLevelInfo, "Agent stopped", nil)

	return agent, nil
}

// PauseAgent pauses a trading agent
func (s *AgentService) PauseAgent(ctx context.Context, userID, id string) (*domain.Agent, error) {
	agent, err := s.agentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if agent.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to agent")
	}

	agent.Status = domain.AgentStatusPaused

	if err := s.agentRepo.Update(ctx, agent); err != nil {
		return nil, err
	}

	s.logAgentActivity(ctx, agent.ID, userID, domain.LogLevelInfo, "Agent paused", nil)

	return agent, nil
}

// DeleteAgent deletes an agent
func (s *AgentService) DeleteAgent(ctx context.Context, userID, id string) error {
	agent, err := s.agentRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if agent.UserID != userID {
		return fmt.Errorf("unauthorized access to agent")
	}

	if agent.Status == domain.AgentStatusRunning {
		return fmt.Errorf("cannot delete running agent, please stop first")
	}

	return s.agentRepo.Delete(ctx, id)
}

// GetAgentLogs gets agent logs
func (s *AgentService) GetAgentLogs(ctx context.Context, userID, agentID string, level string, page, pageSize int) ([]domain.AgentLog, int64, error) {
	agent, err := s.agentRepo.GetByID(ctx, agentID)
	if err != nil {
		return nil, 0, err
	}
	if agent.UserID != userID {
		return nil, 0, fmt.Errorf("unauthorized access to agent")
	}

	return s.logRepo.ListByAgentID(ctx, agentID, level, page, pageSize)
}

// logAgentActivity logs agent activity
func (s *AgentService) logAgentActivity(ctx context.Context, agentID, userID string, level domain.LogLevel, message string, metadata map[string]interface{}) {
	metadataJSON, _ := json.Marshal(metadata)
	log := &domain.AgentLog{
		ID:        uuid.New().String(),
		AgentID:   agentID,
		UserID:    userID,
		Level:     level,
		Message:   message,
		Metadata:  string(metadataJSON),
		CreatedAt: time.Now(),
	}
	s.logRepo.Create(ctx, log)
}

// OrderService handles order business logic
type OrderService struct {
	orderRepo    *repository.OrderRepository
	positionRepo *repository.PositionRepository
	tradeRepo    *repository.TradeRepository
}

// NewOrderService creates a new order service
func NewOrderService(orderRepo *repository.OrderRepository, positionRepo *repository.PositionRepository, tradeRepo *repository.TradeRepository) *OrderService {
	return &OrderService{
		orderRepo:    orderRepo,
		positionRepo: positionRepo,
		tradeRepo:    tradeRepo,
	}
}

// CreateOrder creates a new order
func (s *OrderService) CreateOrder(ctx context.Context, userID string, req *CreateOrderRequest) (*domain.Order, error) {
	order := &domain.Order{
		ID:            uuid.New().String(),
		UserID:        userID,
		AgentID:       req.AgentID,
		StrategyID:    req.StrategyID,
		Symbol:        req.Symbol,
		Side:          req.Side,
		Type:          req.Type,
		Status:        domain.OrderStatusPending,
		Size:          req.Size,
		Price:         req.Price,
		StopLoss:      req.StopLoss,
		TakeProfit:    req.TakeProfit,
		ClientOrderID: fmt.Sprintf("%s-%d", userID, time.Now().Unix()),
		Exchange:      req.Exchange,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}

	return order, nil
}

// GetOrder gets an order by ID
func (s *OrderService) GetOrder(ctx context.Context, userID, id string) (*domain.Order, error) {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to order")
	}
	return order, nil
}

// ListOrders lists orders for an agent
func (s *OrderService) ListOrders(ctx context.Context, userID, agentID string, page, pageSize int) ([]domain.Order, int64, error) {
	return s.orderRepo.ListByAgentID(ctx, agentID, page, pageSize)
}

// GetPositions gets positions for an agent
func (s *OrderService) GetPositions(ctx context.Context, userID, agentID string) ([]domain.Position, error) {
	return s.positionRepo.ListByAgentID(ctx, agentID)
}

// GetPnLStats gets P&L statistics
func (s *OrderService) GetPnLStats(ctx context.Context, userID, agentID string) (map[string]interface{}, error) {
	return s.tradeRepo.GetPnLStats(ctx, agentID)
}

// BacktestService handles backtest business logic
type BacktestService struct {
	backtestRepo *repository.BacktestResultRepository
	strategyRepo *repository.StrategyRepository
}

// NewBacktestService creates a new backtest service
func NewBacktestService(backtestRepo *repository.BacktestResultRepository, strategyRepo *repository.StrategyRepository) *BacktestService {
	return &BacktestService{
		backtestRepo: backtestRepo,
		strategyRepo: strategyRepo,
	}
}

// RunBacktest runs a backtest
func (s *BacktestService) RunBacktest(ctx context.Context, userID string, req *RunBacktestRequest) (*domain.BacktestResult, error) {
	strategy, err := s.strategyRepo.GetByID(ctx, req.StrategyID)
	if err != nil {
		return nil, fmt.Errorf("strategy not found: %w", err)
	}
	if strategy.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to strategy")
	}

	result := s.simulateBacktest(strategy, req)

	if err := s.backtestRepo.Create(ctx, result); err != nil {
		return nil, err
	}

	return result, nil
}

// simulateBacktest simulates a backtest
func (s *BacktestService) simulateBacktest(strategy *domain.Strategy, req *RunBacktestRequest) *domain.BacktestResult {
	totalTrades := rand.Intn(100) + 20
	winningTrades := rand.Intn(totalTrades/2) + totalTrades/4

	initialCapital := 10000.0
	if req.InitialCapital != "" {
		// Parse initial capital if provided
	}

	returnRate := float64(rand.Intn(70)-20) / 100
	finalEquity := initialCapital * (1 + returnRate)
	totalReturn := returnRate * 100

	days := req.EndTime.Sub(req.StartTime).Hours() / 24
	annualizedReturn := totalReturn * (365.0 / days)

	result := &domain.BacktestResult{
		ID:               uuid.New().String(),
		StrategyID:       req.StrategyID,
		UserID:           strategy.UserID,
		Symbol:           req.Symbol,
		Timeframe:        req.Timeframe,
		StartTime:        req.StartTime,
		EndTime:          req.EndTime,
		InitialCapital:   fmt.Sprintf("%.8f", initialCapital),
		FinalEquity:      fmt.Sprintf("%.8f", finalEquity),
		TotalReturn:      fmt.Sprintf("%.8f", totalReturn),
		AnnualizedReturn: fmt.Sprintf("%.8f", annualizedReturn),
		SharpeRatio:      fmt.Sprintf("%.4f", float64(rand.Intn(20)+5)/10),
		MaxDrawdown:      fmt.Sprintf("%.8f", float64(rand.Intn(15)+5)/100),
		WinRate:          fmt.Sprintf("%.4f", float64(winningTrades)/float64(totalTrades)*100),
		ProfitFactor:     fmt.Sprintf("%.4f", float64(rand.Intn(20)+10)/10),
		TotalTrades:      totalTrades,
		WinningTrades:    winningTrades,
		LosingTrades:     totalTrades - winningTrades,
		AvgTradeReturn:   fmt.Sprintf("%.8f", totalReturn/float64(totalTrades)),
		CreatedAt:        time.Now(),
	}

	trades := make([]map[string]interface{}, totalTrades)
	for i := 0; i < totalTrades; i++ {
		pnl := float64(rand.Intn(200)-80) / 100
		trades[i] = map[string]interface{}{
			"id":          i + 1,
			"side":        []string{"buy", "sell"}[rand.Intn(2)],
			"size":        fmt.Sprintf("%.8f", float64(rand.Intn(10)+1)/10),
			"price":       fmt.Sprintf("%.8f", float64(rand.Intn(10000)+40000)),
			"pnl":         fmt.Sprintf("%.8f", pnl),
			"executed_at": time.Now().Add(-time.Duration(rand.Intn(30)) * 24 * time.Hour),
		}
	}
	tradesJSON, _ := json.Marshal(trades)
	result.TradesData = string(tradesJSON)

	equityPoints := make([]map[string]interface{}, 100)
	for i := 0; i < 100; i++ {
		equity := initialCapital + (finalEquity-initialCapital)*float64(i)/100
		equityPoints[i] = map[string]interface{}{
			"time":   time.Now().Add(-time.Duration(100-i) * 24 * time.Hour),
			"equity": fmt.Sprintf("%.8f", equity),
		}
	}
	equityJSON, _ := json.Marshal(equityPoints)
	result.EquityCurve = string(equityJSON)

	return result
}

// GetBacktestResult gets a backtest result by ID
func (s *BacktestService) GetBacktestResult(ctx context.Context, userID, id string) (*domain.BacktestResult, error) {
	result, err := s.backtestRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if result.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to backtest result")
	}
	return result, nil
}

// ListBacktestResults lists backtest results for a strategy
func (s *BacktestService) ListBacktestResults(ctx context.Context, userID, strategyID string, page, pageSize int) ([]domain.BacktestResult, int64, error) {
	return s.backtestRepo.ListByStrategyID(ctx, strategyID, page, pageSize)
}

// Request types

// CreateStrategyRequest represents create strategy request
type CreateStrategyRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Type        domain.StrategyType    `json:"type" binding:"required"`
	Config      map[string]interface{} `json:"config"`
}

// UpdateStrategyRequest represents update strategy request
type UpdateStrategyRequest struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Config      map[string]interface{} `json:"config"`
}

// CreateAgentRequest represents create agent request
type CreateAgentRequest struct {
	Name       string             `json:"name" binding:"required"`
	StrategyID string             `json:"strategy_id" binding:"required"`
	Config     domain.AgentConfig `json:"config"`
}

// CreateOrderRequest represents create order request
type CreateOrderRequest struct {
	AgentID    string            `json:"agent_id" binding:"required"`
	StrategyID string            `json:"strategy_id"`
	Symbol     string            `json:"symbol" binding:"required"`
	Side       domain.OrderSide  `json:"side" binding:"required"`
	Type       domain.OrderType  `json:"type" binding:"required"`
	Size       string            `json:"size" binding:"required"`
	Price      string            `json:"price"`
	StopLoss   string            `json:"stop_loss"`
	TakeProfit string            `json:"take_profit"`
	Exchange   string            `json:"exchange"`
}

// RunBacktestRequest represents run backtest request
type RunBacktestRequest struct {
	StrategyID     string    `json:"strategy_id" binding:"required"`
	Symbol         string    `json:"symbol" binding:"required"`
	Timeframe      string    `json:"timeframe" binding:"required"`
	StartTime      time.Time `json:"start_time" binding:"required"`
	EndTime        time.Time `json:"end_time" binding:"required"`
	InitialCapital string    `json:"initial_capital"`
}

// StrategyTemplate represents a strategy template
type StrategyTemplate struct {
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	Type          domain.StrategyType    `json:"type"`
	DefaultConfig map[string]interface{} `json:"default_config"`
}
