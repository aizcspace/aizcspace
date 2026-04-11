// Package matching provides high-performance order matching engine
package matching

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/dex/orderbook"
	"gaas-platform/backend/internal/dex/types"
	"github.com/google/uuid"
)

// Engine represents the matching engine
type Engine struct {
	orderbookManager *orderbook.Manager
	pairManager      *PairManager
	tradeCh          chan *types.TradeResult
	logger           *slog.Logger
	mu               sync.RWMutex
	running          bool
}

// NewEngine creates a new matching engine
func NewEngine(orderbookManager *orderbook.Manager, pairManager *PairManager, logger *slog.Logger) *Engine {
	if logger == nil {
		logger = slog.Default()
	}

	return &Engine{
		orderbookManager: orderbookManager,
		pairManager:      pairManager,
		tradeCh:          make(chan *types.TradeResult, 1000),
		logger:           logger,
		running:          false,
	}
}

// Start starts the matching engine
func (e *Engine) Start(ctx context.Context) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.running {
		return
	}

	e.running = true
	e.logger.Info("matching engine started")

	// Start background goroutine for continuous matching
	go e.matchingLoop(ctx)
}

// Stop stops the matching engine
func (e *Engine) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.running = false
	e.logger.Info("matching engine stopped")
}

// IsRunning returns whether the engine is running
func (e *Engine) IsRunning() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.running
}

// matchingLoop continuously matches orders
func (e *Engine) matchingLoop(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !e.IsRunning() {
				return
			}
			e.matchAllBooks()
		}
	}
}

// matchAllBooks matches orders in all order books
func (e *Engine) matchAllBooks() {
	pairs := e.orderbookManager.ListBooks()

	for _, pair := range pairs {
		if err := e.MatchPair(pair); err != nil {
			e.logger.Error("failed to match pair", "pair", pair, "error", err)
		}
	}
}

// MatchPair matches orders for a specific trading pair
func (e *Engine) MatchPair(pair string) error {
	book, exists := e.orderbookManager.GetBook(pair)
	if !exists {
		return fmt.Errorf("order book not found: %s", pair)
	}

	// Get trading pair config
	pairConfig, err := e.pairManager.GetPair(pair)
	if err != nil {
		return fmt.Errorf("trading pair not found: %s", pair)
	}

	if !pairConfig.IsActive {
		return fmt.Errorf("trading pair is not active: %s", pair)
	}

	// Continuously match until no more matches possible
	for {
		matched, _, err := e.matchOnce(book, pairConfig)
		if err != nil {
			e.logger.Error("matching error", "pair", pair, "error", err)
			return err
		}

		if !matched {
			break
		}
	}

	return nil
}

// matchOnce performs one matching iteration and returns whether a match occurred and the matched amount
func (e *Engine) matchOnce(book *orderbook.Book, pairConfig *types.TradingPair) (bool, float64, error) {
	// Get best bid and ask
	bidPrice, _, hasBid := book.GetBestBid()
	askPrice, _, hasAsk := book.GetBestAsk()

	if !hasBid || !hasAsk {
		return false, 0, nil
	}

	// Check if orders can match (bid price >= ask price)
	if bidPrice < askPrice {
		return false, 0, nil
	}

	// Get orders at these price levels
	bidOrders := book.GetOrdersByPrice(types.OrderSideBuy, bidPrice)
	askOrders := book.GetOrdersByPrice(types.OrderSideSell, askPrice)

	if len(bidOrders) == 0 || len(askOrders) == 0 {
		return false, 0, nil
	}

	// Get the oldest orders (price-time priority)
	buyOrder := bidOrders[0]
	sellOrder := askOrders[0]

	// Find the oldest orders at this price level
	for _, order := range bidOrders {
		if order.CreatedAt.Before(buyOrder.CreatedAt) {
			buyOrder = order
		}
	}

	for _, order := range askOrders {
		if order.CreatedAt.Before(sellOrder.CreatedAt) {
			sellOrder = order
		}
	}

	// Calculate match amount
	buyRemaining := buyOrder.Amount - buyOrder.Filled
	sellRemaining := sellOrder.Amount - sellOrder.Filled
	matchAmount := min(buyRemaining, sellRemaining)

	if matchAmount <= 0 {
		return false, 0, nil
	}

	// Match price is the maker's price (the order that was in the book first)
	// If buy order is older, use bid price; otherwise use ask price
	var matchPrice float64
	if buyOrder.CreatedAt.Before(sellOrder.CreatedAt) {
		matchPrice = bidPrice
	} else {
		matchPrice = askPrice
	}

	// Execute the match
	if err := e.executeMatch(book, buyOrder, sellOrder, matchPrice, matchAmount, pairConfig); err != nil {
		return false, 0, err
	}

	return true, matchAmount, nil
}

// executeMatch executes a single match between two orders
func (e *Engine) executeMatch(
	book *orderbook.Book,
	buyOrder *types.Order,
	sellOrder *types.Order,
	matchPrice float64,
	matchAmount float64,
	pairConfig *types.TradingPair,
) error {
	total := matchPrice * matchAmount

	// Calculate fees (taker pays fee)
	var buyFee, sellFee float64

	// Determine who is the taker (the newer order)
	if buyOrder.CreatedAt.After(sellOrder.CreatedAt) {
		// Buy order is taker
		buyFee = total * pairConfig.TakerFeeRate
		sellFee = total * pairConfig.MakerFeeRate
	} else {
		// Sell order is taker
		buyFee = total * pairConfig.MakerFeeRate
		sellFee = total * pairConfig.TakerFeeRate
	}

	// Update orders
	buyOrder.Filled += matchAmount
	sellOrder.Filled += matchAmount

	// Update order statuses
	if buyOrder.Filled >= buyOrder.Amount {
		buyOrder.Status = types.OrderStatusFilled
	} else {
		buyOrder.Status = types.OrderStatusPartial
	}

	if sellOrder.Filled >= sellOrder.Amount {
		sellOrder.Status = types.OrderStatusFilled
	} else {
		sellOrder.Status = types.OrderStatusPartial
	}

	buyOrder.UpdatedAt = time.Now()
	sellOrder.UpdatedAt = time.Now()

	// Update order book (only for limit orders that are in the book)
	if buyOrder.Type == types.OrderTypeLimit {
		if err := book.UpdateOrder(buyOrder); err != nil {
			return fmt.Errorf("failed to update buy order: %w", err)
		}
	}

	if sellOrder.Type == types.OrderTypeLimit {
		if err := book.UpdateOrder(sellOrder); err != nil {
			return fmt.Errorf("failed to update sell order: %w", err)
		}
	}

	// Create trade results
	buyTrade := &types.TradeResult{
		TradeID:        uuid.New().String(),
		OrderID:        buyOrder.ID,
		CounterOrderID: sellOrder.ID,
		Pair:           pairConfig.Symbol,
		Side:           types.OrderSideBuy,
		Price:          matchPrice,
		Amount:         matchAmount,
		Total:          total,
		Fee:            buyFee,
		FeeCurrency:    pairConfig.QuoteToken,
		Timestamp:      time.Now(),
	}

	sellTrade := &types.TradeResult{
		TradeID:        uuid.New().String(),
		OrderID:        sellOrder.ID,
		CounterOrderID: buyOrder.ID,
		Pair:           pairConfig.Symbol,
		Side:           types.OrderSideSell,
		Price:          matchPrice,
		Amount:         matchAmount,
		Total:          total,
		Fee:            sellFee,
		FeeCurrency:    pairConfig.QuoteToken,
		Timestamp:      time.Now(),
	}

	// Send trades to channel
	select {
	case e.tradeCh <- buyTrade:
	default:
		e.logger.Warn("trade channel full, dropping trade", "trade_id", buyTrade.TradeID)
	}

	select {
	case e.tradeCh <- sellTrade:
	default:
		e.logger.Warn("trade channel full, dropping trade", "trade_id", sellTrade.TradeID)
	}

	e.logger.Debug("order matched",
		"pair", pairConfig.Symbol,
		"price", matchPrice,
		"amount", matchAmount,
		"buy_order", buyOrder.ID,
		"sell_order", sellOrder.ID,
	)

	return nil
}

// MatchOrder matches a single order immediately
func (e *Engine) MatchOrder(order *types.Order) (*types.MatchingResult, error) {
	if order.Type != types.OrderTypeMarket && order.Type != types.OrderTypeLimit {
		return nil, fmt.Errorf("unsupported order type: %s", order.Type)
	}

	pairConfig, err := e.pairManager.GetPair(order.Pair)
	if err != nil {
		return nil, err
	}

	book := e.orderbookManager.GetOrCreateBook(order.Pair)

	result := &types.MatchingResult{
		Order:        order,
		Trades:       make([]*types.TradeResult, 0),
		FilledAmount: 0,
		Remaining:    order.Amount,
		Status:       types.OrderStatusOpen,
	}

	// For market orders, match immediately
	if order.Type == types.OrderTypeMarket {
		result.Status = types.OrderStatusPending

		// Match against existing orders
		for result.Remaining > 0 {
			var matched bool
			var err error

			if order.Side == types.OrderSideBuy {
				matched, err = e.matchMarketBuy(book, order, pairConfig, result)
			} else {
				matched, err = e.matchMarketSell(book, order, pairConfig, result)
			}

			if err != nil {
				return nil, err
			}

			if !matched {
				break
			}
		}

		// Update final status
		if result.FilledAmount >= order.Amount {
			result.Status = types.OrderStatusFilled
		} else if result.FilledAmount > 0 {
			result.Status = types.OrderStatusPartial
		} else {
			result.Status = types.OrderStatusCancelled // No fill for market order
		}
	} else {
		// For limit orders, add to book and try to match
		if err := book.AddOrder(order); err != nil {
			return nil, fmt.Errorf("failed to add order to book: %w", err)
		}

		// Try to match immediately
		for result.Remaining > 0 {
			matched, matchedAmount, err := e.matchOnce(book, pairConfig)
			if err != nil {
				return nil, err
			}
			if !matched {
				break
			}

			// Update result with matched amount
			result.FilledAmount += matchedAmount
			result.Remaining -= matchedAmount
		}

		// Get updated order status
		updatedOrder, _ := book.GetOrder(order.ID)
		if updatedOrder != nil {
			result.FilledAmount = updatedOrder.Filled
			result.Remaining = updatedOrder.Amount - updatedOrder.Filled
			result.Status = updatedOrder.Status
		} else {
			// Order not in book - it was fully filled and removed
			result.Remaining = 0
			if result.FilledAmount >= order.Amount {
				result.Status = types.OrderStatusFilled
			} else if result.FilledAmount > 0 {
				result.Status = types.OrderStatusPartial
			}
		}
	}

	return result, nil
}

// matchMarketBuy matches a market buy order
func (e *Engine) matchMarketBuy(
	book *orderbook.Book,
	order *types.Order,
	pairConfig *types.TradingPair,
	result *types.MatchingResult,
) (bool, error) {
	askPrice, _, hasAsk := book.GetBestAsk()
	if !hasAsk {
		return false, nil
	}

	askOrders := book.GetOrdersByPrice(types.OrderSideSell, askPrice)
	if len(askOrders) == 0 {
		return false, nil
	}

	// Get oldest sell order
	sellOrder := askOrders[0]
	for _, o := range askOrders {
		if o.CreatedAt.Before(sellOrder.CreatedAt) {
			sellOrder = o
		}
	}

	// Calculate match amount
	sellRemaining := sellOrder.Amount - sellOrder.Filled
	matchAmount := min(result.Remaining, sellRemaining)

	if matchAmount <= 0 {
		return false, nil
	}

	// Execute match
	if err := e.executeMatch(book, order, sellOrder, askPrice, matchAmount, pairConfig); err != nil {
		return false, err
	}

	// Create trade result for the market buy order
	total := askPrice * matchAmount
	buyFee := total * pairConfig.TakerFeeRate // Market order is always taker

	trade := &types.TradeResult{
		TradeID:        uuid.New().String(),
		OrderID:        order.ID,
		CounterOrderID: sellOrder.ID,
		Pair:           pairConfig.Symbol,
		Side:           types.OrderSideBuy,
		Price:          askPrice,
		Amount:         matchAmount,
		Total:          total,
		Fee:            buyFee,
		FeeCurrency:    pairConfig.QuoteToken,
		Timestamp:      time.Now(),
	}
	result.Trades = append(result.Trades, trade)

	result.FilledAmount += matchAmount
	result.Remaining -= matchAmount

	return true, nil
}

// matchMarketSell matches a market sell order
func (e *Engine) matchMarketSell(
	book *orderbook.Book,
	order *types.Order,
	pairConfig *types.TradingPair,
	result *types.MatchingResult,
) (bool, error) {
	bidPrice, _, hasBid := book.GetBestBid()
	if !hasBid {
		return false, nil
	}

	bidOrders := book.GetOrdersByPrice(types.OrderSideBuy, bidPrice)
	if len(bidOrders) == 0 {
		return false, nil
	}

	// Get oldest buy order
	buyOrder := bidOrders[0]
	for _, o := range bidOrders {
		if o.CreatedAt.Before(buyOrder.CreatedAt) {
			buyOrder = o
		}
	}

	// Calculate match amount
	buyRemaining := buyOrder.Amount - buyOrder.Filled
	matchAmount := min(result.Remaining, buyRemaining)

	if matchAmount <= 0 {
		return false, nil
	}

	// Execute match
	if err := e.executeMatch(book, buyOrder, order, bidPrice, matchAmount, pairConfig); err != nil {
		return false, err
	}

	// Create trade result for the market sell order
	total := bidPrice * matchAmount
	sellFee := total * pairConfig.TakerFeeRate // Market order is always taker

	trade := &types.TradeResult{
		TradeID:        uuid.New().String(),
		OrderID:        order.ID,
		CounterOrderID: buyOrder.ID,
		Pair:           pairConfig.Symbol,
		Side:           types.OrderSideSell,
		Price:          bidPrice,
		Amount:         matchAmount,
		Total:          total,
		Fee:            sellFee,
		FeeCurrency:    pairConfig.QuoteToken,
		Timestamp:      time.Now(),
	}
	result.Trades = append(result.Trades, trade)

	result.FilledAmount += matchAmount
	result.Remaining -= matchAmount

	return true, nil
}

// GetTradeChannel returns the trade channel
func (e *Engine) GetTradeChannel() <-chan *types.TradeResult {
	return e.tradeCh
}

// min returns the minimum of two float64 values
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
