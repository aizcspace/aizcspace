// Package service provides DEX business logic
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/dex/repository"
	"gaas-platform/backend/internal/dex/types"
	"github.com/google/uuid"
)

// DEXService defines DEX service interface
type DEXService interface {
	// Order management
	CreateOrder(ctx context.Context, req *CreateOrderRequest) (*types.Order, error)
	GetOrder(ctx context.Context, orderID string) (*types.Order, error)
	CancelOrder(ctx context.Context, orderID string) error
	ListOrders(ctx context.Context, userID string, page, pageSize int) ([]*types.Order, int64, error)

	// Trading
	GetOrderBook(ctx context.Context, pair string, depth int) (*OrderBook, error)
	ListTrades(ctx context.Context, userID string, page, pageSize int) ([]*types.Trade, int64, error)

	// Liquidity pools
	CreatePool(ctx context.Context, req *CreatePoolRequest) (*types.Pool, error)
	GetPool(ctx context.Context, pair string) (*types.Pool, error)
	AddLiquidity(ctx context.Context, req *AddLiquidityRequest) (*types.Liquidity, error)
	RemoveLiquidity(ctx context.Context, liquidityID string) error
	ListPools(ctx context.Context, page, pageSize int) ([]*types.Pool, int64, error)

	// Price
	GetPrice(ctx context.Context, token string) (*types.Price, error)
}

// CreateOrderRequest represents create order request
type CreateOrderRequest struct {
	UserID    string         `json:"user_id" binding:"required"`
	Pair      string         `json:"pair" binding:"required"`
	Type      types.OrderType `json:"type" binding:"required"`
	Side      types.OrderSide `json:"side" binding:"required"`
	Price     float64        `json:"price"`
	Amount    float64        `json:"amount" binding:"required,gt=0"`
	ExpiresAt *time.Time     `json:"expires_at,omitempty"`
}

// CreatePoolRequest represents create pool request
type CreatePoolRequest struct {
	Pair     string  `json:"pair" binding:"required"`
	Token0   string  `json:"token0" binding:"required"`
	Token1   string  `json:"token1" binding:"required"`
	Reserve0 float64 `json:"reserve0" binding:"required,gt=0"`
	Reserve1 float64 `json:"reserve1" binding:"required,gt=0"`
	FeeRate  float64 `json:"fee_rate"`
}

// AddLiquidityRequest represents add liquidity request
type AddLiquidityRequest struct {
	UserID   string  `json:"user_id" binding:"required"`
	PoolID   string  `json:"pool_id" binding:"required"`
	Amount0  float64 `json:"amount0" binding:"required,gt=0"`
	Amount1  float64 `json:"amount1" binding:"required,gt=0"`
}

// OrderBook represents order book
type OrderBook struct {
	Pair   string      `json:"pair"`
	Asks   []OrderBookLevel `json:"asks"` // Sell orders
	Bids   []OrderBookLevel `json:"bids"` // Buy orders
}

// OrderBookLevel represents order book level
type OrderBookLevel struct {
	Price  float64 `json:"price"`
	Amount float64 `json:"amount"`
	Total  float64 `json:"total"`
}

// dexService implements DEXService
type dexService struct {
	repo   repository.DEXRepository
	logger *slog.Logger
}

// NewDEXService creates a new DEX service
func NewDEXService(repo repository.DEXRepository, logger *slog.Logger) DEXService {
	if logger == nil {
		logger = slog.Default()
	}
	return &dexService{
		repo:   repo,
		logger: logger,
	}
}

// CreateOrder creates a new order
func (s *dexService) CreateOrder(ctx context.Context, req *CreateOrderRequest) (*types.Order, error) {
	// Validate order
	if req.Type == types.OrderTypeLimit && req.Price <= 0 {
		return nil, errors.New("limit order requires price > 0")
	}

	order := &types.Order{
		ID:        uuid.New().String(),
		UserID:    req.UserID,
		Pair:      req.Pair,
		Type:      req.Type,
		Side:      req.Side,
		Price:     req.Price,
		Amount:    req.Amount,
		Filled:    0,
		Status:    types.OrderStatusOpen,
		ExpiresAt: req.ExpiresAt,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if req.Type == types.OrderTypeMarket {
		order.Status = types.OrderStatusPending
	}

	if err := s.repo.CreateOrder(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	s.logger.Info("order created", "order_id", order.ID, "user_id", req.UserID, "pair", req.Pair)
	return order, nil
}

// GetOrder gets an order by ID
func (s *dexService) GetOrder(ctx context.Context, orderID string) (*types.Order, error) {
	return s.repo.GetOrder(ctx, orderID)
}

// CancelOrder cancels an order
func (s *dexService) CancelOrder(ctx context.Context, orderID string) error {
	order, err := s.repo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("order not found")
	}

	if order.Status != types.OrderStatusOpen && order.Status != types.OrderStatusPending {
		return errors.New("order cannot be cancelled")
	}

	if err := s.repo.CancelOrder(ctx, orderID); err != nil {
		return err
	}

	s.logger.Info("order cancelled", "order_id", orderID)
	return nil
}

// ListOrders lists user's orders
func (s *dexService) ListOrders(ctx context.Context, userID string, page, pageSize int) ([]*types.Order, int64, error) {
	return s.repo.ListOrders(ctx, userID, "", "", page, pageSize)
}

// GetOrderBook gets order book for a pair
func (s *dexService) GetOrderBook(ctx context.Context, pair string, depth int) (*OrderBook, error) {
	if depth == 0 {
		depth = 20
	}

	// Get asks (sell orders)
	asks, err := s.repo.GetOrderBook(ctx, pair, types.OrderSideSell, depth)
	if err != nil {
		return nil, err
	}

	// Get bids (buy orders)
	bids, err := s.repo.GetOrderBook(ctx, pair, types.OrderSideBuy, depth)
	if err != nil {
		return nil, err
	}

	var askLevels []OrderBookLevel
	for _, ask := range asks {
		askLevels = append(askLevels, OrderBookLevel{
			Price:  ask.Price,
			Amount: ask.Amount,
			Total:  ask.Price * ask.Amount,
		})
	}

	var bidLevels []OrderBookLevel
	for _, bid := range bids {
		bidLevels = append(bidLevels, OrderBookLevel{
			Price:  bid.Price,
			Amount: bid.Amount,
			Total:  bid.Price * bid.Amount,
		})
	}

	return &OrderBook{
		Pair: pair,
		Asks: askLevels,
		Bids: bidLevels,
	}, nil
}

// ListTrades lists user's trades
func (s *dexService) ListTrades(ctx context.Context, userID string, page, pageSize int) ([]*types.Trade, int64, error) {
	return s.repo.ListTrades(ctx, userID, "", page, pageSize)
}

// CreatePool creates a new liquidity pool
func (s *dexService) CreatePool(ctx context.Context, req *CreatePoolRequest) (*types.Pool, error) {
	// Check if pool exists
	existing, err := s.repo.GetPool(ctx, req.Pair)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("pool already exists")
	}

	pool := &types.Pool{
		ID:          uuid.New().String(),
		Pair:        req.Pair,
		Token0:      req.Token0,
		Token1:      req.Token1,
		Reserve0:    req.Reserve0,
		Reserve1:    req.Reserve1,
		TotalSupply: 0,
		FeeRate:     req.FeeRate,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if pool.FeeRate == 0 {
		pool.FeeRate = 0.003 // Default 0.3%
	}

	if err := s.repo.CreatePool(ctx, pool); err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}

	s.logger.Info("pool created", "pool_id", pool.ID, "pair", req.Pair)
	return pool, nil
}

// GetPool gets a pool by pair
func (s *dexService) GetPool(ctx context.Context, pair string) (*types.Pool, error) {
	return s.repo.GetPool(ctx, pair)
}

// AddLiquidity adds liquidity to a pool
func (s *dexService) AddLiquidity(ctx context.Context, req *AddLiquidityRequest) (*types.Liquidity, error) {
	pool, err := s.repo.GetPool(ctx, "")
	if err != nil {
		return nil, err
	}
	if pool == nil {
		return nil, errors.New("pool not found")
	}
	pool.ID = req.PoolID // Set ID from request

	// Calculate LP tokens (simplified)
	lpAmount := req.Amount0 + req.Amount1

	liquidity := &types.Liquidity{
		ID:        uuid.New().String(),
		UserID:    req.UserID,
		PoolID:    req.PoolID,
		Amount0:   req.Amount0,
		Amount1:   req.Amount1,
		LPAmount:  lpAmount,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.AddLiquidity(ctx, liquidity); err != nil {
		return nil, fmt.Errorf("failed to add liquidity: %w", err)
	}

	// Update pool reserves
	pool.Reserve0 += req.Amount0
	pool.Reserve1 += req.Amount1
	pool.TotalSupply += lpAmount
	pool.UpdatedAt = time.Now()

	if err := s.repo.UpdatePool(ctx, pool); err != nil {
		s.logger.Error("failed to update pool", "error", err)
	}

	s.logger.Info("liquidity added", "liquidity_id", liquidity.ID, "pool_id", req.PoolID)
	return liquidity, nil
}

// RemoveLiquidity removes liquidity from a pool
func (s *dexService) RemoveLiquidity(ctx context.Context, liquidityID string) error {
	if err := s.repo.RemoveLiquidity(ctx, liquidityID); err != nil {
		return err
	}

	s.logger.Info("liquidity removed", "liquidity_id", liquidityID)
	return nil
}

// ListPools lists all pools
func (s *dexService) ListPools(ctx context.Context, page, pageSize int) ([]*types.Pool, int64, error) {
	return s.repo.ListPools(ctx, page, pageSize)
}

// GetPrice gets token price
func (s *dexService) GetPrice(ctx context.Context, token string) (*types.Price, error) {
	return s.repo.GetPrice(ctx, token)
}
