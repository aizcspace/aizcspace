// Package orderbook provides high-performance order book management
package orderbook

import (
	"container/heap"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/dex/types"
)

// PriceLevel represents a price level in the order book
type PriceLevel struct {
	Price   float64
	Amount  float64
	Orders  []*OrderNode
}

// OrderNode represents an order in the linked list
type OrderNode struct {
	Order      *types.Order
	Prev       *OrderNode
	Next       *OrderNode
	Timestamp  time.Time
}

// BuyOrderHeap implements a max-heap for buy orders (highest price first)
type BuyOrderHeap []*PriceLevel

func (h BuyOrderHeap) Len() int           { return len(h) }
func (h BuyOrderHeap) Less(i, j int) bool { return h[i].Price > h[j].Price } // Max heap
func (h BuyOrderHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *BuyOrderHeap) Push(x interface{}) {
	*h = append(*h, x.(*PriceLevel))
}
func (h *BuyOrderHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// SellOrderHeap implements a min-heap for sell orders (lowest price first)
type SellOrderHeap []*PriceLevel

func (h SellOrderHeap) Len() int           { return len(h) }
func (h SellOrderHeap) Less(i, j int) bool { return h[i].Price < h[j].Price } // Min heap
func (h SellOrderHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *SellOrderHeap) Push(x interface{}) {
	*h = append(*h, x.(*PriceLevel))
}
func (h *SellOrderHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// Book represents an order book for a trading pair
type Book struct {
	Pair      string
	Bids      BuyOrderHeap   // Buy orders (max heap)
	Asks      SellOrderHeap  // Sell orders (min heap)
	BidIndex  map[float64]*PriceLevel // Price -> PriceLevel index
	AskIndex  map[float64]*PriceLevel // Price -> PriceLevel index
	OrderMap  map[string]*OrderNode   // OrderID -> OrderNode
	mu        sync.RWMutex
	logger    *slog.Logger
}

// NewBook creates a new order book
func NewBook(pair string, logger *slog.Logger) *Book {
	if logger == nil {
		logger = slog.Default()
	}

	return &Book{
		Pair:     pair,
		Bids:     make(BuyOrderHeap, 0),
		Asks:     make(SellOrderHeap, 0),
		BidIndex: make(map[float64]*PriceLevel),
		AskIndex: make(map[float64]*PriceLevel),
		OrderMap: make(map[string]*OrderNode),
		logger:   logger,
	}
}

// AddOrder adds an order to the order book
func (b *Book) AddOrder(order *types.Order) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	node := &OrderNode{
		Order:     order,
		Timestamp: time.Now(),
	}

	if order.Side == types.OrderSideBuy {
		b.addBuyOrder(node)
	} else {
		b.addSellOrder(node)
	}

	b.OrderMap[order.ID] = node
	b.logger.Debug("order added to book", "order_id", order.ID, "pair", b.Pair, "side", order.Side)
	return nil
}

// addBuyOrder adds a buy order to the bid side
func (b *Book) addBuyOrder(node *OrderNode) {
	price := node.Order.Price

	// Check if price level exists
	if level, exists := b.BidIndex[price]; exists {
		// Add to existing price level
		level.Amount += node.Order.Amount - node.Order.Filled
		level.Orders = append(level.Orders, node)
	} else {
		// Create new price level
		level := &PriceLevel{
			Price:  price,
			Amount: node.Order.Amount - node.Order.Filled,
			Orders: []*OrderNode{node},
		}
		b.BidIndex[price] = level
		heap.Push(&b.Bids, level)
	}
}

// addSellOrder adds a sell order to the ask side
func (b *Book) addSellOrder(node *OrderNode) {
	price := node.Order.Price

	// Check if price level exists
	if level, exists := b.AskIndex[price]; exists {
		// Add to existing price level
		level.Amount += node.Order.Amount - node.Order.Filled
		level.Orders = append(level.Orders, node)
	} else {
		// Create new price level
		level := &PriceLevel{
			Price:  price,
			Amount: node.Order.Amount - node.Order.Filled,
			Orders: []*OrderNode{node},
		}
		b.AskIndex[price] = level
		heap.Push(&b.Asks, level)
	}
}

// RemoveOrder removes an order from the order book
func (b *Book) RemoveOrder(orderID string) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	node, exists := b.OrderMap[orderID]
	if !exists {
		return fmt.Errorf("order not found: %s", orderID)
	}

	if node.Order.Side == types.OrderSideBuy {
		b.removeBuyOrder(node)
	} else {
		b.removeSellOrder(node)
	}

	delete(b.OrderMap, orderID)
	b.logger.Debug("order removed from book", "order_id", orderID)
	return nil
}

// removeBuyOrder removes a buy order
func (b *Book) removeBuyOrder(node *OrderNode) {
	price := node.Order.Price
	if level, exists := b.BidIndex[price]; exists {
		remaining := node.Order.Amount - node.Order.Filled
		level.Amount -= remaining

		// Remove order from level
		for i, order := range level.Orders {
			if order.Order.ID == node.Order.ID {
				level.Orders = append(level.Orders[:i], level.Orders[i+1:]...)
				break
			}
		}

		// Remove empty price level
		if len(level.Orders) == 0 {
			delete(b.BidIndex, price)
		}
	}
}

// removeSellOrder removes a sell order
func (b *Book) removeSellOrder(node *OrderNode) {
	price := node.Order.Price
	if level, exists := b.AskIndex[price]; exists {
		remaining := node.Order.Amount - node.Order.Filled
		level.Amount -= remaining

		// Remove order from level
		for i, order := range level.Orders {
			if order.Order.ID == node.Order.ID {
				level.Orders = append(level.Orders[:i], level.Orders[i+1:]...)
				break
			}
		}

		// Remove empty price level
		if len(level.Orders) == 0 {
			delete(b.AskIndex, price)
		}
	}
}

// UpdateOrder updates an order in the book
func (b *Book) UpdateOrder(order *types.Order) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	node, exists := b.OrderMap[order.ID]
	if !exists {
		return fmt.Errorf("order not found: %s", order.ID)
	}

	// Update the order
	oldFilled := node.Order.Filled
	node.Order.Filled = order.Filled
	node.Order.Status = order.Status

	// Update price level amount
	price := node.Order.Price
	if node.Order.Side == types.OrderSideBuy {
		if level, exists := b.BidIndex[price]; exists {
			level.Amount += (order.Filled - oldFilled)
		}
	} else {
		if level, exists := b.AskIndex[price]; exists {
			level.Amount += (order.Filled - oldFilled)
		}
	}

	// If fully filled, remove from book
	if order.Status == types.OrderStatusFilled {
		if node.Order.Side == types.OrderSideBuy {
			b.removeBuyOrder(node)
		} else {
			b.removeSellOrder(node)
		}
		delete(b.OrderMap, order.ID)
	}

	return nil
}

// GetBestBid returns the best (highest) bid price and amount
func (b *Book) GetBestBid() (float64, float64, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if len(b.Bids) == 0 {
		return 0, 0, false
	}

	// Re-heapify to ensure correct order
	heap.Init(&b.Bids)

	for len(b.Bids) > 0 {
		level := b.Bids[0]
		if level.Amount > 0 {
			return level.Price, level.Amount, true
		}
		heap.Pop(&b.Bids)
	}

	return 0, 0, false
}

// GetBestAsk returns the best (lowest) ask price and amount
func (b *Book) GetBestAsk() (float64, float64, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if len(b.Asks) == 0 {
		return 0, 0, false
	}

	// Re-heapify to ensure correct order
	heap.Init(&b.Asks)

	for len(b.Asks) > 0 {
		level := b.Asks[0]
		if level.Amount > 0 {
			return level.Price, level.Amount, true
		}
		heap.Pop(&b.Asks)
	}

	return 0, 0, false
}

// GetOrderBook returns the order book snapshot
func (b *Book) GetOrderBook(depth int) (*types.OrderBookSnapshot, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if depth == 0 {
		depth = 20
	}

	snapshot := &types.OrderBookSnapshot{
		Pair: b.Pair,
		Bids: make([]types.OrderBookLevel, 0),
		Asks: make([]types.OrderBookLevel, 0),
	}

	// Get bids (sorted by price descending)
	bids := make([]*PriceLevel, len(b.Bids))
	copy(bids, b.Bids)

	// Simple bubble sort for bids (descending)
	for i := 0; i < len(bids); i++ {
		for j := i + 1; j < len(bids); j++ {
			if bids[i].Price < bids[j].Price {
				bids[i], bids[j] = bids[j], bids[i]
			}
		}
	}

	for i, level := range bids {
		if i >= depth {
			break
		}
		if level.Amount > 0 {
			snapshot.Bids = append(snapshot.Bids, types.OrderBookLevel{
				Price:  level.Price,
				Amount: level.Amount,
			})
		}
	}

	// Get asks (sorted by price ascending)
	asks := make([]*PriceLevel, len(b.Asks))
	copy(asks, b.Asks)

	// Simple bubble sort for asks (ascending)
	for i := 0; i < len(asks); i++ {
		for j := i + 1; j < len(asks); j++ {
			if asks[i].Price > asks[j].Price {
				asks[i], asks[j] = asks[j], asks[i]
			}
		}
	}

	for i, level := range asks {
		if i >= depth {
			break
		}
		if level.Amount > 0 {
			snapshot.Asks = append(snapshot.Asks, types.OrderBookLevel{
				Price:  level.Price,
				Amount: level.Amount,
			})
		}
	}

	snapshot.Timestamp = time.Now()
	return snapshot, nil
}

// GetOrder returns an order by ID
func (b *Book) GetOrder(orderID string) (*types.Order, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	node, exists := b.OrderMap[orderID]
	if !exists {
		return nil, fmt.Errorf("order not found: %s", orderID)
	}

	return node.Order, nil
}

// GetOrdersByPrice returns all orders at a specific price level
func (b *Book) GetOrdersByPrice(side types.OrderSide, price float64) []*types.Order {
	b.mu.RLock()
	defer b.mu.RUnlock()

	var level *PriceLevel
	var exists bool

	if side == types.OrderSideBuy {
		level, exists = b.BidIndex[price]
	} else {
		level, exists = b.AskIndex[price]
	}

	if !exists {
		return nil
	}

	orders := make([]*types.Order, 0, len(level.Orders))
	for _, node := range level.Orders {
		orders = append(orders, node.Order)
	}

	return orders
}

// GetVolumeAtPrice returns the total volume at a specific price
func (b *Book) GetVolumeAtPrice(side types.OrderSide, price float64) float64 {
	b.mu.RLock()
	defer b.mu.RUnlock()

	var level *PriceLevel
	var exists bool

	if side == types.OrderSideBuy {
		level, exists = b.BidIndex[price]
	} else {
		level, exists = b.AskIndex[price]
	}

	if !exists {
		return 0
	}

	return level.Amount
}

// Clear removes all orders from the book
func (b *Book) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.Bids = make(BuyOrderHeap, 0)
	b.Asks = make(SellOrderHeap, 0)
	b.BidIndex = make(map[float64]*PriceLevel)
	b.AskIndex = make(map[float64]*PriceLevel)
	b.OrderMap = make(map[string]*OrderNode)
}

// OrderBookSnapshot represents a snapshot of the order book
type OrderBookSnapshot struct {
	Pair      string                `json:"pair"`
	Bids      []types.OrderBookLevel `json:"bids"`
	Asks      []types.OrderBookLevel `json:"asks"`
	Timestamp time.Time             `json:"timestamp"`
}

// Manager manages multiple order books
type Manager struct {
	books  map[string]*Book
	mu     sync.RWMutex
	logger *slog.Logger
}

// NewManager creates a new order book manager
func NewManager(logger *slog.Logger) *Manager {
	if logger == nil {
		logger = slog.Default()
	}

	return &Manager{
		books:  make(map[string]*Book),
		logger: logger,
	}
}

// GetOrCreateBook gets or creates an order book for a pair
func (m *Manager) GetOrCreateBook(pair string) *Book {
	m.mu.Lock()
	defer m.mu.Unlock()

	if book, exists := m.books[pair]; exists {
		return book
	}

	book := NewBook(pair, m.logger)
	m.books[pair] = book
	m.logger.Info("order book created", "pair", pair)
	return book
}

// GetBook gets an order book for a pair
func (m *Manager) GetBook(pair string) (*Book, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	book, exists := m.books[pair]
	return book, exists
}

// GetOrder retrieves an order by ID from the appropriate book
func (m *Manager) GetOrder(orderID string) (*types.Order, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Search in all books
	for _, book := range m.books {
		order, err := book.GetOrder(orderID)
		if err == nil {
			return order, nil
		}
	}

	return nil, fmt.Errorf("order not found: %s", orderID)
}

// RemoveBook removes an order book
func (m *Manager) RemoveBook(pair string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.books, pair)
	m.logger.Info("order book removed", "pair", pair)
}

// ListBooks returns all order book pairs
func (m *Manager) ListBooks() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	pairs := make([]string, 0, len(m.books))
	for pair := range m.books {
		pairs = append(pairs, pair)
	}

	return pairs
}

// ClearAll clears all order books
func (m *Manager) ClearAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, book := range m.books {
		book.Clear()
	}
}

// AddOrder adds an order to the appropriate book
func (m *Manager) AddOrder(order *types.Order) error {
	book := m.GetOrCreateBook(order.Pair)
	return book.AddOrder(order)
}

// RemoveOrder removes an order from its book
func (m *Manager) RemoveOrder(pair, orderID string) error {
	book, exists := m.GetBook(pair)
	if !exists {
		return fmt.Errorf("order book not found: %s", pair)
	}

	return book.RemoveOrder(orderID)
}

// UpdateOrder updates an order in its book
func (m *Manager) UpdateOrder(order *types.Order) error {
	book, exists := m.GetBook(order.Pair)
	if !exists {
		return fmt.Errorf("order book not found: %s", order.Pair)
	}

	return book.UpdateOrder(order)
}

// GetOrderBook returns the order book snapshot for a pair
func (m *Manager) GetOrderBook(pair string, depth int) (*types.OrderBookSnapshot, error) {
	book, exists := m.GetBook(pair)
	if !exists {
		return nil, fmt.Errorf("order book not found: %s", pair)
	}

	return book.GetOrderBook(depth)
}

// GetBestBidAsk returns the best bid and ask for a pair
func (m *Manager) GetBestBidAsk(pair string) (bestBid, bestAsk float64, hasBid, hasAsk bool) {
	book, exists := m.GetBook(pair)
	if !exists {
		return 0, 0, false, false
	}

	bidPrice, _, hasBid := book.GetBestBid()
	askPrice, _, hasAsk := book.GetBestAsk()

	return bidPrice, askPrice, hasBid, hasAsk
}
