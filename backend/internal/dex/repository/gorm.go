// Package repository provides GORM implementation for DEX data access
package repository

import (
	"context"
	"errors"
	"fmt"

	"gaas-platform/backend/internal/dex/types"
	"gorm.io/gorm"
)

// GormDEXRepository implements DEXRepository with GORM
type GormDEXRepository struct {
	db *gorm.DB
}

// NewGormDEXRepository creates a new DEX repository
func NewGormDEXRepository(db *gorm.DB) *GormDEXRepository {
	return &GormDEXRepository{db: db}
}

// NewGormRepository is an alias for NewGormDEXRepository for compatibility
func NewGormRepository(db *gorm.DB) *GormDEXRepository {
	return NewGormDEXRepository(db)
}

// CreateOrder creates a new order
func (r *GormDEXRepository) CreateOrder(ctx context.Context, order *types.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}

// GetOrder gets an order by ID
func (r *GormDEXRepository) GetOrder(ctx context.Context, id string) (*types.Order, error) {
	var order types.Order
	if err := r.db.WithContext(ctx).First(&order, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

// UpdateOrder updates an order
func (r *GormDEXRepository) UpdateOrder(ctx context.Context, order *types.Order) error {
	return r.db.WithContext(ctx).Save(order).Error
}

// DeleteOrder deletes an order by ID
func (r *GormDEXRepository) DeleteOrder(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Order{}, "id = ?", id).Error
}

// CancelOrder is an alias for DeleteOrder
func (r *GormDEXRepository) CancelOrder(ctx context.Context, id string) error {
	return r.DeleteOrder(ctx, id)
}

// ListOrders lists orders for a user with pagination
func (r *GormDEXRepository) ListOrders(ctx context.Context, userID string, pair string, status types.OrderStatus, page, pageSize int) ([]*types.Order, int64, error) {
	var orders []*types.Order
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Order{}).Where("user_id = ?", userID)
	if pair != "" {
		query = query.Where("pair = ?", pair)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// ListOpenOrders lists open orders for a trading pair
func (r *GormDEXRepository) ListOpenOrders(ctx context.Context, pair string, side types.OrderSide, limit int) ([]*types.Order, error) {
	var orders []*types.Order
	query := r.db.WithContext(ctx).
		Where("pair = ? AND side = ? AND status IN ?", pair, side, []types.OrderStatus{types.OrderStatusOpen, types.OrderStatusPartial}).
		Order("created_at ASC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

// UpdateOrderStatus updates order status
func (r *GormDEXRepository) UpdateOrderStatus(ctx context.Context, orderID string, status types.OrderStatus) error {
	return r.db.WithContext(ctx).
		Model(&types.Order{}).
		Where("id = ?", orderID).
		Update("status", status).Error
}

// UpdateOrderFilled updates order filled amount and status
func (r *GormDEXRepository) UpdateOrderFilled(ctx context.Context, orderID string, filled float64, status types.OrderStatus) error {
	return r.db.WithContext(ctx).
		Model(&types.Order{}).
		Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"filled": filled,
			"status": status,
		}).Error
}

// CreateTrade creates a new trade record
func (r *GormDEXRepository) CreateTrade(ctx context.Context, trade *types.Trade) error {
	return r.db.WithContext(ctx).Create(trade).Error
}

// GetTrade gets a trade by ID
func (r *GormDEXRepository) GetTrade(ctx context.Context, id string) (*types.Trade, error) {
	var trade types.Trade
	if err := r.db.WithContext(ctx).First(&trade, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &trade, nil
}

// ListTrades lists trades for a user with pagination
func (r *GormDEXRepository) ListTrades(ctx context.Context, userID string, pair string, page, pageSize int) ([]*types.Trade, int64, error) {
	var trades []*types.Trade
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Trade{}).Where("user_id = ?", userID)
	if pair != "" {
		query = query.Where("pair = ?", pair)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&trades).Error; err != nil {
		return nil, 0, err
	}

	return trades, total, nil
}

// ListTradesByOrder lists all trades for an order
func (r *GormDEXRepository) ListTradesByOrder(ctx context.Context, orderID string) ([]*types.Trade, error) {
	var trades []*types.Trade
	if err := r.db.WithContext(ctx).
		Where("order_id = ?", orderID).
		Order("created_at ASC").
		Find(&trades).Error; err != nil {
		return nil, err
	}
	return trades, nil
}

// CreatePool creates a new liquidity pool
func (r *GormDEXRepository) CreatePool(ctx context.Context, pool *types.Pool) error {
	return r.db.WithContext(ctx).Create(pool).Error
}

// GetPool gets a pool by ID
func (r *GormDEXRepository) GetPool(ctx context.Context, id string) (*types.Pool, error) {
	var pool types.Pool
	if err := r.db.WithContext(ctx).First(&pool, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &pool, nil
}

// GetPoolByPair gets a pool by trading pair
func (r *GormDEXRepository) GetPoolByPair(ctx context.Context, pair string) (*types.Pool, error) {
	var pool types.Pool
	if err := r.db.WithContext(ctx).Where("pair = ?", pair).First(&pool).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &pool, nil
}

// UpdatePool updates a liquidity pool
func (r *GormDEXRepository) UpdatePool(ctx context.Context, pool *types.Pool) error {
	return r.db.WithContext(ctx).Save(pool).Error
}

// UpdatePoolReserves updates pool reserves
func (r *GormDEXRepository) UpdatePoolReserves(ctx context.Context, poolID string, reserve0, reserve1 float64) error {
	return r.db.WithContext(ctx).
		Model(&types.Pool{}).
		Where("id = ?", poolID).
		Updates(map[string]interface{}{
			"reserve0": reserve0,
			"reserve1": reserve1,
		}).Error
}

// ListPools lists all liquidity pools with pagination
func (r *GormDEXRepository) ListPools(ctx context.Context, page, pageSize int) ([]*types.Pool, int64, error) {
	var pools []*types.Pool
	var total int64

	if err := r.db.WithContext(ctx).Model(&types.Pool{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&pools).Error; err != nil {
		return nil, 0, err
	}

	return pools, total, nil
}

// CreateLiquidity creates a liquidity position
func (r *GormDEXRepository) CreateLiquidity(ctx context.Context, liquidity *types.Liquidity) error {
	return r.db.WithContext(ctx).Create(liquidity).Error
}

// AddLiquidity is an alias for CreateLiquidity
func (r *GormDEXRepository) AddLiquidity(ctx context.Context, liquidity *types.Liquidity) error {
	return r.CreateLiquidity(ctx, liquidity)
}

// GetLiquidity gets a liquidity position by ID
func (r *GormDEXRepository) GetLiquidity(ctx context.Context, id string) (*types.Liquidity, error) {
	var liquidity types.Liquidity
	if err := r.db.WithContext(ctx).First(&liquidity, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &liquidity, nil
}

// GetLiquidityByUserAndPool gets liquidity position for a user in a pool
func (r *GormDEXRepository) GetLiquidityByUserAndPool(ctx context.Context, userID, poolID string) (*types.Liquidity, error) {
	var liquidity types.Liquidity
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND pool_id = ?", userID, poolID).
		First(&liquidity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &liquidity, nil
}

// UpdateLiquidity updates a liquidity position
func (r *GormDEXRepository) UpdateLiquidity(ctx context.Context, liquidity *types.Liquidity) error {
	return r.db.WithContext(ctx).Save(liquidity).Error
}

// DeleteLiquidity deletes a liquidity position
func (r *GormDEXRepository) DeleteLiquidity(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Liquidity{}, "id = ?", id).Error
}

// RemoveLiquidity is an alias for DeleteLiquidity
func (r *GormDEXRepository) RemoveLiquidity(ctx context.Context, id string) error {
	return r.DeleteLiquidity(ctx, id)
}

// ListLiquidityByUser lists all liquidity positions for a user
func (r *GormDEXRepository) ListLiquidityByUser(ctx context.Context, userID string, page, pageSize int) ([]*types.Liquidity, int64, error) {
	var positions []*types.Liquidity
	var total int64

	if err := r.db.WithContext(ctx).Model(&types.Liquidity{}).
		Where("user_id = ?", userID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&positions).Error; err != nil {
		return nil, 0, err
	}

	return positions, total, nil
}

// ListLiquidityByPool lists all liquidity positions in a pool
func (r *GormDEXRepository) ListLiquidityByPool(ctx context.Context, poolID string, page, pageSize int) ([]*types.Liquidity, int64, error) {
	var positions []*types.Liquidity
	var total int64

	if err := r.db.WithContext(ctx).Model(&types.Liquidity{}).
		Where("pool_id = ?", poolID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).
		Where("pool_id = ?", poolID).
		Order("lp_amount DESC").
		Offset(offset).Limit(pageSize).
		Find(&positions).Error; err != nil {
		return nil, 0, err
	}

	return positions, total, nil
}

// UpdateOrderBook updates order book entry
func (r *GormDEXRepository) UpdateOrderBook(ctx context.Context, book *types.OrderBook) error {
	return r.db.WithContext(ctx).Save(book).Error
}

// GetOrderBook gets order book entries for a pair
func (r *GormDEXRepository) GetOrderBook(ctx context.Context, pair string, side types.OrderSide, limit int) ([]*types.OrderBook, error) {
	var books []*types.OrderBook
	query := r.db.WithContext(ctx).
		Where("pair = ? AND side = ?", pair, side).
		Order("price DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if err := query.Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

// DeleteOrderBookEntry deletes an order book entry
func (r *GormDEXRepository) DeleteOrderBookEntry(ctx context.Context, pair string, side types.OrderSide, price float64) error {
	return r.db.WithContext(ctx).
		Where("pair = ? AND side = ? AND price = ?", pair, side, price).
		Delete(&types.OrderBook{}).Error
}

// UpdatePrice updates token price
func (r *GormDEXRepository) UpdatePrice(ctx context.Context, price *types.Price) error {
	return r.db.WithContext(ctx).Save(price).Error
}

// GetPrice gets token price
func (r *GormDEXRepository) GetPrice(ctx context.Context, token string) (*types.Price, error) {
	var price types.Price
	if err := r.db.WithContext(ctx).First(&price, "token = ?", token).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &price, nil
}

// ListPrices lists all token prices
func (r *GormDEXRepository) ListPrices(ctx context.Context) ([]*types.Price, error) {
	var prices []*types.Price
	if err := r.db.WithContext(ctx).Find(&prices).Error; err != nil {
		return nil, err
	}
	return prices, nil
}

// Get24hVolume calculates 24h trading volume for a pair
func (r *GormDEXRepository) Get24hVolume(ctx context.Context, pair string) (float64, error) {
	var volume float64
	err := r.db.WithContext(ctx).
		Model(&types.Trade{}).
		Where("pair = ? AND created_at > NOW() - INTERVAL '24 hours'", pair).
		Select("COALESCE(SUM(total), 0)").
		Scan(&volume).Error
	return volume, err
}

// GetUserTradeStats gets trading statistics for a user
func (r *GormDEXRepository) GetUserTradeStats(ctx context.Context, userID string) (*UserTradeStats, error) {
	stats := &UserTradeStats{}

	// Total trades
	if err := r.db.WithContext(ctx).
		Model(&types.Trade{}).
		Where("user_id = ?", userID).
		Count(&stats.TotalTrades).Error; err != nil {
		return nil, err
	}

	// Total volume
	if err := r.db.WithContext(ctx).
		Model(&types.Trade{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(total), 0)").
		Scan(&stats.TotalVolume).Error; err != nil {
		return nil, err
	}

	// Total fees
	if err := r.db.WithContext(ctx).
		Model(&types.Trade{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(fee), 0)").
		Scan(&stats.TotalFees).Error; err != nil {
		return nil, err
	}

	return stats, nil
}

// UserTradeStats represents user trading statistics
type UserTradeStats struct {
	TotalTrades int64
	TotalVolume float64
	TotalFees   float64
}

// Transaction executes a function within a database transaction
func (r *GormDEXRepository) Transaction(ctx context.Context, fn func(*GormDEXRepository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := &GormDEXRepository{db: tx}
		return fn(txRepo)
	})
}

// EnsureTables creates the necessary tables if they don't exist
func (r *GormDEXRepository) EnsureTables() error {
	return r.db.AutoMigrate(&types.Order{}, &types.Trade{}, &types.Pool{}, &types.Liquidity{}, &types.OrderBook{}, &types.Price{})
}

// CancelExpiredOrders cancels all expired orders
func (r *GormDEXRepository) CancelExpiredOrders(ctx context.Context) error {
	return r.db.WithContext(ctx).
		Model(&types.Order{}).
		Where("status IN ? AND expires_at < NOW()", []types.OrderStatus{types.OrderStatusPending, types.OrderStatusOpen, types.OrderStatusPartial}).
		Update("status", types.OrderStatusExpired).Error
}

// GetTopPairs gets top trading pairs by volume
func (r *GormDEXRepository) GetTopPairs(ctx context.Context, limit int) ([]*PairVolume, error) {
	var pairs []*PairVolume
	err := r.db.WithContext(ctx).
		Model(&types.Trade{}).
		Select("pair, COALESCE(SUM(total), 0) as volume, COUNT(*) as trades").
		Where("created_at > NOW() - INTERVAL '24 hours'").
		Group("pair").
		Order("volume DESC").
		Limit(limit).
		Scan(&pairs).Error
	return pairs, err
}

// PairVolume represents pair trading volume
type PairVolume struct {
	Pair   string  `json:"pair"`
	Volume float64 `json:"volume"`
	Trades int64   `json:"trades"`
}

// CreateTradingPair creates a new trading pair
func (r *GormDEXRepository) CreateTradingPair(ctx context.Context, pair *types.TradingPair) error {
	return r.db.WithContext(ctx).Create(pair).Error
}

// GetTradingPair gets a trading pair by symbol
func (r *GormDEXRepository) GetTradingPair(ctx context.Context, symbol string) (*types.TradingPair, error) {
	var pair types.TradingPair
	if err := r.db.WithContext(ctx).Where("symbol = ?", symbol).First(&pair).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &pair, nil
}

// UpdateTradingPair updates a trading pair
func (r *GormDEXRepository) UpdateTradingPair(ctx context.Context, pair *types.TradingPair) error {
	return r.db.WithContext(ctx).Save(pair).Error
}

// ListTradingPairs lists all trading pairs
func (r *GormDEXRepository) ListTradingPairs(ctx context.Context) ([]*types.TradingPair, error) {
	var pairs []*types.TradingPair
	if err := r.db.WithContext(ctx).Find(&pairs).Error; err != nil {
		return nil, err
	}
	return pairs, nil
}

// ListActiveTradingPairs lists all active trading pairs
func (r *GormDEXRepository) ListActiveTradingPairs(ctx context.Context) ([]*types.TradingPair, error) {
	var pairs []*types.TradingPair
	if err := r.db.WithContext(ctx).Where("is_active = ?", true).Find(&pairs).Error; err != nil {
		return nil, err
	}
	return pairs, nil
}

// GetOrderBookDepth gets order book depth for a pair
func (r *GormDEXRepository) GetOrderBookDepth(ctx context.Context, pair string) (*OrderBookDepth, error) {
	depth := &OrderBookDepth{Pair: pair}

	// Get bids
	bids, err := r.GetOrderBook(ctx, pair, types.OrderSideBuy, 100)
	if err != nil {
		return nil, fmt.Errorf("get bids failed: %w", err)
	}
	depth.Bids = bids

	// Calculate total bid amount
	for _, bid := range bids {
		depth.TotalBidAmount += bid.Amount
	}

	// Get asks
	asks, err := r.GetOrderBook(ctx, pair, types.OrderSideSell, 100)
	if err != nil {
		return nil, fmt.Errorf("get asks failed: %w", err)
	}
	depth.Asks = asks

	// Calculate total ask amount
	for _, ask := range asks {
		depth.TotalAskAmount += ask.Amount
	}

	return depth, nil
}

// OrderBookDepth represents order book depth
type OrderBookDepth struct {
	Pair           string             `json:"pair"`
	Bids           []*types.OrderBook `json:"bids"`
	Asks           []*types.OrderBook `json:"asks"`
	TotalBidAmount float64            `json:"total_bid_amount"`
	TotalAskAmount float64            `json:"total_ask_amount"`
}
