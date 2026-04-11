// Package repository provides data access layer for financial module
package repository

import (
	"context"
	"time"

	"gaas-platform/backend/internal/financial/domain"

	"gorm.io/gorm"
)

// StrategyRepository handles strategy data access
type StrategyRepository struct {
	db *gorm.DB
}

// NewStrategyRepository creates a new strategy repository
func NewStrategyRepository(db *gorm.DB) *StrategyRepository {
	return &StrategyRepository{db: db}
}

// Create creates a new strategy
func (r *StrategyRepository) Create(ctx context.Context, strategy *domain.Strategy) error {
	return r.db.WithContext(ctx).Create(strategy).Error
}

// GetByID gets a strategy by ID
func (r *StrategyRepository) GetByID(ctx context.Context, id string) (*domain.Strategy, error) {
	var strategy domain.Strategy
	err := r.db.WithContext(ctx).First(&strategy, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &strategy, nil
}

// ListByUserID lists strategies by user ID
func (r *StrategyRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]domain.Strategy, int64, error) {
	var strategies []domain.Strategy
	var total int64

	err := r.db.WithContext(ctx).Model(&domain.Strategy{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&strategies).Error

	return strategies, total, err
}

// Update updates a strategy
func (r *StrategyRepository) Update(ctx context.Context, strategy *domain.Strategy) error {
	strategy.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(strategy).Error
}

// Delete deletes a strategy
func (r *StrategyRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Strategy{}, "id = ?", id).Error
}

// AgentRepository handles agent data access
type AgentRepository struct {
	db *gorm.DB
}

// NewAgentRepository creates a new agent repository
func NewAgentRepository(db *gorm.DB) *AgentRepository {
	return &AgentRepository{db: db}
}

// Create creates a new agent
func (r *AgentRepository) Create(ctx context.Context, agent *domain.Agent) error {
	return r.db.WithContext(ctx).Create(agent).Error
}

// GetByID gets an agent by ID
func (r *AgentRepository) GetByID(ctx context.Context, id string) (*domain.Agent, error) {
	var agent domain.Agent
	err := r.db.WithContext(ctx).First(&agent, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &agent, nil
}

// ListByUserID lists agents by user ID
func (r *AgentRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]domain.Agent, int64, error) {
	var agents []domain.Agent
	var total int64

	err := r.db.WithContext(ctx).Model(&domain.Agent{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&agents).Error

	return agents, total, err
}

// Update updates an agent
func (r *AgentRepository) Update(ctx context.Context, agent *domain.Agent) error {
	agent.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(agent).Error
}

// Delete deletes an agent
func (r *AgentRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Agent{}, "id = ?", id).Error
}

// OrderRepository handles order data access
type OrderRepository struct {
	db *gorm.DB
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// Create creates a new order
func (r *OrderRepository) Create(ctx context.Context, order *domain.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}

// GetByID gets an order by ID
func (r *OrderRepository) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	var order domain.Order
	err := r.db.WithContext(ctx).First(&order, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// ListByAgentID lists orders by agent ID
func (r *OrderRepository) ListByAgentID(ctx context.Context, agentID string, page, pageSize int) ([]domain.Order, int64, error) {
	var orders []domain.Order
	var total int64

	err := r.db.WithContext(ctx).Model(&domain.Order{}).Where("agent_id = ?", agentID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("agent_id = ?", agentID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&orders).Error

	return orders, total, err
}

// Update updates an order
func (r *OrderRepository) Update(ctx context.Context, order *domain.Order) error {
	order.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(order).Error
}

// PositionRepository handles position data access
type PositionRepository struct {
	db *gorm.DB
}

// NewPositionRepository creates a new position repository
func NewPositionRepository(db *gorm.DB) *PositionRepository {
	return &PositionRepository{db: db}
}

// Create creates a new position
func (r *PositionRepository) Create(ctx context.Context, position *domain.Position) error {
	return r.db.WithContext(ctx).Create(position).Error
}

// GetByAgentIDAndSymbol gets a position by agent ID and symbol
func (r *PositionRepository) GetByAgentIDAndSymbol(ctx context.Context, agentID, symbol string) (*domain.Position, error) {
	var position domain.Position
	err := r.db.WithContext(ctx).Where("agent_id = ? AND symbol = ?", agentID, symbol).First(&position).Error
	if err != nil {
		return nil, err
	}
	return &position, nil
}

// ListByAgentID lists positions by agent ID
func (r *PositionRepository) ListByAgentID(ctx context.Context, agentID string) ([]domain.Position, error) {
	var positions []domain.Position
	err := r.db.WithContext(ctx).Where("agent_id = ?", agentID).Find(&positions).Error
	return positions, err
}

// Update updates a position
func (r *PositionRepository) Update(ctx context.Context, position *domain.Position) error {
	position.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(position).Error
}

// Delete deletes a position
func (r *PositionRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Position{}, "id = ?", id).Error
}

// TradeRepository handles trade data access
type TradeRepository struct {
	db *gorm.DB
}

// NewTradeRepository creates a new trade repository
func NewTradeRepository(db *gorm.DB) *TradeRepository {
	return &TradeRepository{db: db}
}

// Create creates a new trade
func (r *TradeRepository) Create(ctx context.Context, trade *domain.Trade) error {
	return r.db.WithContext(ctx).Create(trade).Error
}

// ListByAgentID lists trades by agent ID
func (r *TradeRepository) ListByAgentID(ctx context.Context, agentID string, page, pageSize int) ([]domain.Trade, int64, error) {
	var trades []domain.Trade
	var total int64

	err := r.db.WithContext(ctx).Model(&domain.Trade{}).Where("agent_id = ?", agentID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("agent_id = ?", agentID).
		Order("executed_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&trades).Error

	return trades, total, err
}

// GetPnLStats gets P&L statistics
func (r *TradeRepository) GetPnLStats(ctx context.Context, agentID string) (map[string]interface{}, error) {
	var totalTrades int64
	var winningTrades int64
	var totalPnL float64
	var totalFee float64

	err := r.db.WithContext(ctx).Model(&domain.Trade{}).Where("agent_id = ?", agentID).Count(&totalTrades).Error
	if err != nil {
		return nil, err
	}

	err = r.db.WithContext(ctx).Model(&domain.Trade{}).
		Where("agent_id = ? AND pnl > 0", agentID).
		Count(&winningTrades).Error
	if err != nil {
		return nil, err
	}

	// Get total PnL and fee
	err = r.db.WithContext(ctx).Model(&domain.Trade{}).
		Where("agent_id = ?", agentID).
		Select("COALESCE(SUM(CAST(pnl AS DECIMAL)), 0) as total_pnl, COALESCE(SUM(CAST(fee AS DECIMAL)), 0) as total_fee").
		Row().Scan(&totalPnL, &totalFee)
	if err != nil {
		return nil, err
	}

	winRate := 0.0
	if totalTrades > 0 {
		winRate = float64(winningTrades) / float64(totalTrades) * 100
	}

	return map[string]interface{}{
		"total_trades":   totalTrades,
		"winning_trades": winningTrades,
		"losing_trades":  totalTrades - winningTrades,
		"win_rate":       winRate,
		"total_pnl":      totalPnL,
		"total_fee":      totalFee,
		"net_pnl":        totalPnL - totalFee,
	}, nil
}

// BacktestResultRepository handles backtest result data access
type BacktestResultRepository struct {
	db *gorm.DB
}

// NewBacktestResultRepository creates a new backtest result repository
func NewBacktestResultRepository(db *gorm.DB) *BacktestResultRepository {
	return &BacktestResultRepository{db: db}
}

// Create creates a new backtest result
func (r *BacktestResultRepository) Create(ctx context.Context, result *domain.BacktestResult) error {
	return r.db.WithContext(ctx).Create(result).Error
}

// GetByID gets a backtest result by ID
func (r *BacktestResultRepository) GetByID(ctx context.Context, id string) (*domain.BacktestResult, error) {
	var result domain.BacktestResult
	err := r.db.WithContext(ctx).First(&result, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// ListByStrategyID lists backtest results by strategy ID
func (r *BacktestResultRepository) ListByStrategyID(ctx context.Context, strategyID string, page, pageSize int) ([]domain.BacktestResult, int64, error) {
	var results []domain.BacktestResult
	var total int64

	err := r.db.WithContext(ctx).Model(&domain.BacktestResult{}).Where("strategy_id = ?", strategyID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("strategy_id = ?", strategyID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&results).Error

	return results, total, err
}

// Delete deletes a backtest result
func (r *BacktestResultRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.BacktestResult{}, "id = ?", id).Error
}

// AgentLogRepository handles agent log data access
type AgentLogRepository struct {
	db *gorm.DB
}

// NewAgentLogRepository creates a new agent log repository
func NewAgentLogRepository(db *gorm.DB) *AgentLogRepository {
	return &AgentLogRepository{db: db}
}

// Create creates a new agent log
func (r *AgentLogRepository) Create(ctx context.Context, log *domain.AgentLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

// ListByAgentID lists agent logs
func (r *AgentLogRepository) ListByAgentID(ctx context.Context, agentID string, level string, page, pageSize int) ([]domain.AgentLog, int64, error) {
	var logs []domain.AgentLog
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.AgentLog{}).Where("agent_id = ?", agentID)
	if level != "" {
		query = query.Where("level = ?", level)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&logs).Error

	return logs, total, err
}

// CleanupOldLogs deletes logs older than specified duration
func (r *AgentLogRepository) CleanupOldLogs(ctx context.Context, agentID string, olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	return r.db.WithContext(ctx).Where("agent_id = ? AND created_at < ?", agentID, cutoff).Delete(&domain.AgentLog{}).Error
}
