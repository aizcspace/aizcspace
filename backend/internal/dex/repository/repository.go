// Package repository provides DEX data access
package repository

import (
	"context"
	"gaas-platform/backend/internal/dex/types"
)

// DEXRepository defines DEX data access interface
type DEXRepository interface {
	// Order operations
	CreateOrder(ctx context.Context, order *types.Order) error
	GetOrder(ctx context.Context, id string) (*types.Order, error)
	UpdateOrder(ctx context.Context, order *types.Order) error
	DeleteOrder(ctx context.Context, id string) error
	UpdateOrderStatus(ctx context.Context, orderID string, status types.OrderStatus) error
	UpdateOrderFilled(ctx context.Context, orderID string, filled float64, status types.OrderStatus) error
	ListOrders(ctx context.Context, userID string, pair string, status types.OrderStatus, page, pageSize int) ([]*types.Order, int64, error)
	ListOpenOrders(ctx context.Context, pair string, side types.OrderSide, limit int) ([]*types.Order, error)
	ListTradesByOrder(ctx context.Context, orderID string) ([]*types.Trade, error)
	CancelOrder(ctx context.Context, orderID string) error
	CancelExpiredOrders(ctx context.Context) error

	// Trade operations
	CreateTrade(ctx context.Context, trade *types.Trade) error
	GetTrade(ctx context.Context, id string) (*types.Trade, error)
	ListTrades(ctx context.Context, userID string, pair string, page, pageSize int) ([]*types.Trade, int64, error)
	Get24hVolume(ctx context.Context, pair string) (float64, error)
	GetUserTradeStats(ctx context.Context, userID string) (*UserTradeStats, error)

	// Order book operations
	GetOrderBook(ctx context.Context, pair string, side types.OrderSide, limit int) ([]*types.OrderBook, error)
	UpdateOrderBook(ctx context.Context, entry *types.OrderBook) error
	DeleteOrderBookEntry(ctx context.Context, pair string, side types.OrderSide, price float64) error
	GetOrderBookDepth(ctx context.Context, pair string) (*OrderBookDepth, error)

	// Pool operations
	CreatePool(ctx context.Context, pool *types.Pool) error
	GetPool(ctx context.Context, id string) (*types.Pool, error)
	GetPoolByPair(ctx context.Context, pair string) (*types.Pool, error)
	UpdatePool(ctx context.Context, pool *types.Pool) error
	UpdatePoolReserves(ctx context.Context, poolID string, reserve0, reserve1 float64) error
	ListPools(ctx context.Context, page, pageSize int) ([]*types.Pool, int64, error)
	GetTopPairs(ctx context.Context, limit int) ([]*PairVolume, error)

	// Liquidity operations
	AddLiquidity(ctx context.Context, liquidity *types.Liquidity) error
	CreateLiquidity(ctx context.Context, liquidity *types.Liquidity) error
	GetLiquidity(ctx context.Context, id string) (*types.Liquidity, error)
	GetLiquidityByUserAndPool(ctx context.Context, userID, poolID string) (*types.Liquidity, error)
	UpdateLiquidity(ctx context.Context, liquidity *types.Liquidity) error
	DeleteLiquidity(ctx context.Context, id string) error
	RemoveLiquidity(ctx context.Context, id string) error
	ListLiquidityByUser(ctx context.Context, userID string, page, pageSize int) ([]*types.Liquidity, int64, error)
	ListLiquidityByPool(ctx context.Context, poolID string, page, pageSize int) ([]*types.Liquidity, int64, error)

	// Price operations
	GetPrice(ctx context.Context, token string) (*types.Price, error)
	UpdatePrice(ctx context.Context, price *types.Price) error
	ListPrices(ctx context.Context) ([]*types.Price, error)

	// Trading pair operations
	CreateTradingPair(ctx context.Context, pair *types.TradingPair) error
	GetTradingPair(ctx context.Context, symbol string) (*types.TradingPair, error)
	UpdateTradingPair(ctx context.Context, pair *types.TradingPair) error
	ListTradingPairs(ctx context.Context) ([]*types.TradingPair, error)
	ListActiveTradingPairs(ctx context.Context) ([]*types.TradingPair, error)

	// Transaction
	Transaction(ctx context.Context, fn func(*GormDEXRepository) error) error

	// Admin
	EnsureTables() error
}
