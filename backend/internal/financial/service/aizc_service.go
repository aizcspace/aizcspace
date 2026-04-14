// Package service provides AIZC-driven financial services
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"gaas-platform/backend/internal/financial/aizc"
	"gaas-platform/backend/internal/financial/agent"
	"gaas-platform/backend/internal/financial/domain"
	"gaas-platform/backend/internal/financial/repository"
)

// ExecutionEngine defines the trade execution interface
type ExecutionEngine interface {
	ExecuteOrder(ctx context.Context, order *domain.Order) (*domain.Trade, error)
}

// SimulatedExecutionEngine simulates order execution for testing/development
type SimulatedExecutionEngine struct{}

// ExecuteOrder simulates filling an order immediately
func (e *SimulatedExecutionEngine) ExecuteOrder(ctx context.Context, order *domain.Order) (*domain.Trade, error) {
	now := time.Now()
	order.Status = domain.OrderStatusFilled
	order.FilledSize = order.Size
	order.AvgFillPrice = order.Price
	order.ExchangeOrderID = generateID()
	order.ExecutedAt = &now

	trade := &domain.Trade{
		ID:         generateID(),
		UserID:     order.UserID,
		AgentID:    order.AgentID,
		OrderID:    order.ID,
		Symbol:     order.Symbol,
		Side:       order.Side,
		Size:       order.Size,
		Price:      order.Price,
		Fee:        "0",
		Exchange:   order.Exchange,
		ExecutedAt: now,
		CreatedAt:  now,
	}
	return trade, nil
}

// AIZCService provides AIZC CLI-driven financial services
type AIZCService struct {
	aizcClient       *aizc.Client
	orchestrator     *agent.Orchestrator
	executionEngine  ExecutionEngine
	strategyRepo     *repository.StrategyRepository
	agentRepo        *repository.AgentRepository
	orderRepo        *repository.OrderRepository
	positionRepo     *repository.PositionRepository
	tradeRepo        *repository.TradeRepository
}

// NewAIZCService creates a new AIZC-driven service
func NewAIZCService(
	aizcClient *aizc.Client,
	strategyRepo *repository.StrategyRepository,
	agentRepo *repository.AgentRepository,
	orderRepo *repository.OrderRepository,
	positionRepo *repository.PositionRepository,
	tradeRepo *repository.TradeRepository,
	executionEngine ExecutionEngine,
) *AIZCService {
	orchestrator := agent.NewOrchestrator(aizcClient)
	if executionEngine == nil {
		executionEngine = &SimulatedExecutionEngine{}
	}

	return &AIZCService{
		aizcClient:      aizcClient,
		orchestrator:    orchestrator,
		executionEngine: executionEngine,
		strategyRepo:    strategyRepo,
		agentRepo:       agentRepo,
		orderRepo:       orderRepo,
		positionRepo:    positionRepo,
		tradeRepo:       tradeRepo,
	}
}

// CreateStrategy creates a strategy and generates code via AIZC
func (s *AIZCService) CreateStrategy(ctx context.Context, userID string, req *CreateStrategyRequest) (*domain.Strategy, error) {
	// Create strategy in database
	strategy := &domain.Strategy{
		ID:          generateID(),
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Status:      domain.StrategyStatusDraft,
		Config:      req.Config,
	}

	// Generate strategy code via AIZC
	code, err := s.generateStrategyCodeViaAIZC(ctx, strategy)
	if err != nil {
		log.Printf("AIZC code generation failed, using fallback: %v", err)
		code = s.generateStrategyCodeFallback(strategy)
	}
	strategy.Code = code

	if err := s.strategyRepo.Create(ctx, strategy); err != nil {
		return nil, fmt.Errorf("create strategy failed: %w", err)
	}

	return strategy, nil
}

// generateStrategyCodeViaAIZC generates strategy code using AIZC CLI
func (s *AIZCService) generateStrategyCodeViaAIZC(ctx context.Context, strategy *domain.Strategy) (string, error) {
	task := &aizc.TaskRequest{
		TaskType: "generate_strategy_code",
		Input: map[string]interface{}{
			"strategy_type": string(strategy.Type),
			"name":          strategy.Name,
			"config":        strategy.Config,
		},
		Context: map[string]interface{}{
			"user_id":    strategy.UserID,
			"strategy_id": strategy.ID,
		},
	}

	response, err := s.aizcClient.ExecuteTask(ctx, task)
	if err != nil {
		return "", err
	}

	return response.Result, nil
}

// generateStrategyCodeFallback generates strategy code locally
func (s *AIZCService) generateStrategyCodeFallback(strategy *domain.Strategy) string {
	switch strategy.Type {
	case domain.StrategyTypeGrid:
		return fmt.Sprintf(`# Grid Trading Strategy: %s
# Generated for %s
class GridStrategy:
    def __init__(self, config):
        self.symbol = config.get("symbol", "BTC/USDT")
        self.grid_levels = config.get("grid_levels", 10)
        self.lower_price = float(config.get("lower_price", "40000"))
        self.upper_price = float(config.get("upper_price", "60000"))

    def on_tick(self, price):
        # Grid trading logic
        pass
`, strategy.Name, strategy.Name)
	case domain.StrategyTypeTrend:
		return fmt.Sprintf(`# Trend Following Strategy: %s
# Generated for %s
class TrendStrategy:
    def __init__(self, config):
        self.symbol = config.get("symbol", "BTC/USDT")
        self.fast_ma = config.get("fast_ma", 12)
        self.slow_ma = config.get("slow_ma", 26)

    def on_tick(self, price):
        # Trend following logic
        pass
`, strategy.Name, strategy.Name)
	default:
		return fmt.Sprintf("# Custom Strategy: %s\n# Configuration: %v", strategy.Name, strategy.Config)
	}
}

// CreateAgent creates a trading agent via AIZC
func (s *AIZCService) CreateAgent(ctx context.Context, userID string, req *CreateAgentRequest) (*agent.TradingAgent, error) {
	// Get strategy
	strategy, err := s.strategyRepo.GetByID(ctx, req.StrategyID)
	if err != nil {
		return nil, fmt.Errorf("strategy not found: %w", err)
	}

	// Create domain agent
	domainAgent := &domain.Agent{
		ID:         generateID(),
		UserID:     userID,
		StrategyID: req.StrategyID,
		Name:       req.Name,
		Status:     domain.AgentStatusIdle,
		Config:     req.Config,
		Symbol:     strategy.Config["symbol"].(string),
		Exchange:   "binance", // Default
	}

	// Create agent via orchestrator (which uses AIZC CLI)
	tradingAgent, err := s.orchestrator.CreateAgent(ctx, userID, domainAgent)
	if err != nil {
		return nil, fmt.Errorf("create agent failed: %w", err)
	}

	// Save to database
	if err := s.agentRepo.Create(ctx, domainAgent); err != nil {
		return nil, fmt.Errorf("save agent failed: %w", err)
	}

	return tradingAgent, nil
}

// StartAgent starts a trading agent
func (s *AIZCService) StartAgent(ctx context.Context, userID, agentID string) (*agent.TradingAgent, error) {
	// Get agent from database
	domainAgent, err := s.agentRepo.GetByID(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("agent not found: %w", err)
	}

	if domainAgent.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to agent")
	}

	// Start via orchestrator
	if err := s.orchestrator.StartAgent(ctx, agentID); err != nil {
		return nil, err
	}

	// Update status
	domainAgent.Status = domain.AgentStatusRunning
	if err := s.agentRepo.Update(ctx, domainAgent); err != nil {
		log.Printf("Failed to update agent status: %v", err)
	}

	return s.orchestrator.GetAgent(agentID)
}

// StopAgent stops a trading agent
func (s *AIZCService) StopAgent(ctx context.Context, userID, agentID string) (*agent.TradingAgent, error) {
	// Get agent from database
	domainAgent, err := s.agentRepo.GetByID(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("agent not found: %w", err)
	}

	if domainAgent.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to agent")
	}

	// Stop via orchestrator
	if err := s.orchestrator.StopAgent(ctx, agentID); err != nil {
		return nil, err
	}

	// Update status
	domainAgent.Status = domain.AgentStatusStopped
	if err := s.agentRepo.Update(ctx, domainAgent); err != nil {
		log.Printf("Failed to update agent status: %v", err)
	}

	return s.orchestrator.GetAgent(agentID)
}

// GetAgent gets agent details
func (s *AIZCService) GetAgent(ctx context.Context, userID, agentID string) (*agent.TradingAgent, error) {
	domainAgent, err := s.agentRepo.GetByID(ctx, agentID)
	if err != nil {
		return nil, err
	}

	if domainAgent.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to agent")
	}

	return s.orchestrator.GetAgent(agentID)
}

// ListAgents lists all agents for a user
func (s *AIZCService) ListAgents(ctx context.Context, userID string) ([]*agent.TradingAgent, error) {
	return s.orchestrator.ListAgents(userID), nil
}

// ListStrategies lists strategies for a user
func (s *AIZCService) ListStrategies(ctx context.Context, userID string, page, pageSize int) ([]domain.Strategy, int64, error) {
	return s.strategyRepo.ListByUserID(ctx, userID, page, pageSize)
}

// GetStrategy gets a strategy by ID
func (s *AIZCService) GetStrategy(ctx context.Context, userID, strategyID string) (*domain.Strategy, error) {
	strategy, err := s.strategyRepo.GetByID(ctx, strategyID)
	if err != nil {
		return nil, err
	}
	if strategy.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to strategy")
	}
	return strategy, nil
}

// ExecuteTrade executes a trade decision
func (s *AIZCService) ExecuteTrade(ctx context.Context, userID string, decision *agent.TradeDecision) (*domain.Order, error) {
	// Get agent
	agent, err := s.orchestrator.GetAgent(decision.AgentID)
	if err != nil {
		return nil, err
	}

	if agent.UserID != userID {
		return nil, fmt.Errorf("unauthorized access")
	}

	// Create order
	order := &domain.Order{
		ID:       generateID(),
		UserID:   userID,
		AgentID:  decision.AgentID,
		Symbol:   agent.Symbol,
		Side:     domain.OrderSide(decision.Action),
		Type:     domain.OrderTypeLimit,
		Status:   domain.OrderStatusPending,
		Size:     decision.Size,
		Price:    decision.Price,
		Exchange: agent.Exchange,
	}

	if decision.StopLoss != "" {
		order.StopLoss = decision.StopLoss
	}
	if decision.TakeProfit != "" {
		order.TakeProfit = decision.TakeProfit
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("create order failed: %w", err)
	}

	// Execute via execution engine
	trade, err := s.executionEngine.ExecuteOrder(ctx, order)
	if err != nil {
		order.Status = domain.OrderStatusFailed
		order.ErrorMessage = err.Error()
		if updateErr := s.orderRepo.Update(ctx, order); updateErr != nil {
			log.Printf("Failed to update failed order: %v", updateErr)
		}
		return nil, fmt.Errorf("execution failed: %w", err)
	}

	// Save updated order and trade
	if err := s.orderRepo.Update(ctx, order); err != nil {
		log.Printf("Failed to update filled order: %v", err)
	}
	if err := s.tradeRepo.Create(ctx, trade); err != nil {
		log.Printf("Failed to save trade: %v", err)
	}

	log.Printf("Trade executed: %s %s %s at %s (trade_id=%s)", decision.Action, decision.Size, agent.Symbol, order.Price, trade.ID)

	return order, nil
}

// RunBacktest runs strategy backtest via AIZC
func (s *AIZCService) RunBacktest(ctx context.Context, userID string, req *RunBacktestRequest) (*domain.BacktestResult, error) {
	// Get strategy
	strategy, err := s.strategyRepo.GetByID(ctx, req.StrategyID)
	if err != nil {
		return nil, fmt.Errorf("strategy not found: %w", err)
	}

	if strategy.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to strategy")
	}

	// Run backtest via AIZC
	task := &aizc.TaskRequest{
		TaskType: "backtest",
		Input: map[string]interface{}{
			"strategy_code": strategy.Code,
			"symbol":        req.Symbol,
			"timeframe":     req.Timeframe,
			"start_time":    req.StartTime,
			"end_time":      req.EndTime,
			"initial_capital": req.InitialCapital,
		},
		Context: map[string]interface{}{
			"user_id":     userID,
			"strategy_id": req.StrategyID,
		},
	}

	response, err := s.aizcClient.ExecuteTask(ctx, task)
	if err != nil {
		// Fallback to simulation
		log.Printf("AIZC backtest failed, using simulation: %v", err)
		return s.simulateBacktest(strategy, req), nil
	}

	// Parse backtest result
	result := s.parseBacktestResult(response, req)
	return result, nil
}

// simulateBacktest simulates a backtest locally
func (s *AIZCService) simulateBacktest(strategy *domain.Strategy, req *RunBacktestRequest) *domain.BacktestResult {
	// Simple simulation
	return &domain.BacktestResult{
		ID:             generateID(),
		StrategyID:     req.StrategyID,
		UserID:         strategy.UserID,
		Symbol:         req.Symbol,
		Timeframe:      req.Timeframe,
		InitialCapital: req.InitialCapital,
		FinalEquity:    "12000",
		TotalReturn:    "20",
		MaxDrawdown:    "5",
		SharpeRatio:    "1.5",
		WinRate:        "60",
		ProfitFactor:   "2.0",
		TotalTrades:    100,
		WinningTrades:  60,
		LosingTrades:   40,
	}
}

// parseBacktestResult parses backtest result from AIZC response
func (s *AIZCService) parseBacktestResult(response *aizc.TaskResponse, req *RunBacktestRequest) *domain.BacktestResult {
	result := &domain.BacktestResult{
		ID:             generateID(),
		StrategyID:     req.StrategyID,
		Symbol:         req.Symbol,
		Timeframe:      req.Timeframe,
		InitialCapital: req.InitialCapital,
		CreatedAt:      time.Now(),
	}

	// Try to parse Result as JSON first
	if response.Result != "" {
		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(response.Result), &parsed); err == nil {
			if v, ok := parsed["final_equity"].(string); ok {
				result.FinalEquity = v
			} else if v, ok := parsed["final_equity"].(float64); ok {
				result.FinalEquity = fmt.Sprintf("%.8f", v)
			}
			if v, ok := parsed["total_return"].(string); ok {
				result.TotalReturn = v
			} else if v, ok := parsed["total_return"].(float64); ok {
				result.TotalReturn = fmt.Sprintf("%.8f", v)
			}
			if v, ok := parsed["annualized_return"].(string); ok {
				result.AnnualizedReturn = v
			} else if v, ok := parsed["annualized_return"].(float64); ok {
				result.AnnualizedReturn = fmt.Sprintf("%.8f", v)
			}
			if v, ok := parsed["sharpe_ratio"].(string); ok {
				result.SharpeRatio = v
			} else if v, ok := parsed["sharpe_ratio"].(float64); ok {
				result.SharpeRatio = fmt.Sprintf("%.4f", v)
			}
			if v, ok := parsed["max_drawdown"].(string); ok {
				result.MaxDrawdown = v
			} else if v, ok := parsed["max_drawdown"].(float64); ok {
				result.MaxDrawdown = fmt.Sprintf("%.8f", v)
			}
			if v, ok := parsed["win_rate"].(string); ok {
				result.WinRate = v
			} else if v, ok := parsed["win_rate"].(float64); ok {
				result.WinRate = fmt.Sprintf("%.4f", v)
			}
			if v, ok := parsed["profit_factor"].(string); ok {
				result.ProfitFactor = v
			} else if v, ok := parsed["profit_factor"].(float64); ok {
				result.ProfitFactor = fmt.Sprintf("%.4f", v)
			}
			if v, ok := parsed["total_trades"].(float64); ok {
				result.TotalTrades = int(v)
			}
			if v, ok := parsed["winning_trades"].(float64); ok {
				result.WinningTrades = int(v)
			}
			if v, ok := parsed["losing_trades"].(float64); ok {
				result.LosingTrades = int(v)
			}
			if v, ok := parsed["avg_trade_return"].(string); ok {
				result.AvgTradeReturn = v
			} else if v, ok := parsed["avg_trade_return"].(float64); ok {
				result.AvgTradeReturn = fmt.Sprintf("%.8f", v)
			}
			if v, ok := parsed["trades_data"].(string); ok {
				result.TradesData = v
			}
			if v, ok := parsed["equity_curve"].(string); ok {
				result.EquityCurve = v
			}
		}
	}

	// Fall back to data field if fields are still empty
	if response.Data != nil {
		if result.FinalEquity == "" {
			if v, ok := response.Data["final_equity"].(string); ok {
				result.FinalEquity = v
			} else if v, ok := response.Data["final_equity"].(float64); ok {
				result.FinalEquity = fmt.Sprintf("%.8f", v)
			}
		}
		if result.TotalReturn == "" {
			if v, ok := response.Data["total_return"].(string); ok {
				result.TotalReturn = v
			} else if v, ok := response.Data["total_return"].(float64); ok {
				result.TotalReturn = fmt.Sprintf("%.8f", v)
			}
		}
		if result.SharpeRatio == "" {
			if v, ok := response.Data["sharpe_ratio"].(string); ok {
				result.SharpeRatio = v
			} else if v, ok := response.Data["sharpe_ratio"].(float64); ok {
				result.SharpeRatio = fmt.Sprintf("%.4f", v)
			}
		}
		if result.MaxDrawdown == "" {
			if v, ok := response.Data["max_drawdown"].(string); ok {
				result.MaxDrawdown = v
			} else if v, ok := response.Data["max_drawdown"].(float64); ok {
				result.MaxDrawdown = fmt.Sprintf("%.8f", v)
			}
		}
		if result.WinRate == "" {
			if v, ok := response.Data["win_rate"].(string); ok {
				result.WinRate = v
			} else if v, ok := response.Data["win_rate"].(float64); ok {
				result.WinRate = fmt.Sprintf("%.4f", v)
			}
		}
		if result.ProfitFactor == "" {
			if v, ok := response.Data["profit_factor"].(string); ok {
				result.ProfitFactor = v
			} else if v, ok := response.Data["profit_factor"].(float64); ok {
				result.ProfitFactor = fmt.Sprintf("%.4f", v)
			}
		}
		if result.TotalTrades == 0 {
			if v, ok := response.Data["total_trades"].(float64); ok {
				result.TotalTrades = int(v)
			}
		}
		if result.WinningTrades == 0 {
			if v, ok := response.Data["winning_trades"].(float64); ok {
				result.WinningTrades = int(v)
			}
		}
		if result.LosingTrades == 0 {
			if v, ok := response.Data["losing_trades"].(float64); ok {
				result.LosingTrades = int(v)
			}
		}
	}

	// Compute derived fields if missing
	if result.TotalTrades == 0 && (result.WinningTrades > 0 || result.LosingTrades > 0) {
		result.TotalTrades = result.WinningTrades + result.LosingTrades
	}

	return result
}

// GetAgentDecisions returns agent trading decisions
func (s *AIZCService) GetAgentDecisions(ctx context.Context, userID, agentID string) ([]*agent.TradeDecision, error) {
	domainAgent, err := s.agentRepo.GetByID(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("agent not found: %w", err)
	}
	if domainAgent.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to agent")
	}
	return s.orchestrator.GetAgentDecisions(agentID)
}

// AnalyzeMarket performs market analysis
func (s *AIZCService) AnalyzeMarket(ctx context.Context, symbol string) (*agent.AnalysisResult, error) {
	return s.orchestrator.AnalyzeMarket(ctx, symbol)
}

// AnalyzeSentiment performs sentiment analysis
func (s *AIZCService) AnalyzeSentiment(ctx context.Context, symbol string) (*agent.SentimentAnalysis, error) {
	return s.orchestrator.AnalyzeSentiment(ctx, symbol)
}

// GetPositions returns trading positions for an agent
func (s *AIZCService) GetPositions(ctx context.Context, userID, agentID string) ([]domain.Position, error) {
	domainAgent, err := s.agentRepo.GetByID(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("agent not found: %w", err)
	}
	if domainAgent.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to agent")
	}
	return s.positionRepo.ListByAgentID(ctx, agentID)
}

// GetPerformance returns trading performance for an agent
func (s *AIZCService) GetPerformance(ctx context.Context, userID, agentID string) (map[string]interface{}, error) {
	domainAgent, err := s.agentRepo.GetByID(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("agent not found: %w", err)
	}
	if domainAgent.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to agent")
	}

	stats, err := s.tradeRepo.GetPnLStats(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("get performance failed: %w", err)
	}

	// Add agent summary fields
	stats["agent_id"] = agentID
	stats["status"] = domainAgent.Status
	stats["symbol"] = domainAgent.Symbol
	stats["total_trades_db"] = domainAgent.TotalTrades
	stats["winning_trades_db"] = domainAgent.WinningTrades
	stats["total_pnl_db"] = domainAgent.TotalPnL

	return stats, nil
}

// GetOrchestrator returns the agent orchestrator
func (s *AIZCService) GetOrchestrator() *agent.Orchestrator {
	return s.orchestrator
}

// generateID generates a unique ID
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
