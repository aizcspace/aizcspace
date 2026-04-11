package orderbook

import (
	"testing"
	"time"

	"gaas-platform/backend/internal/dex/types"
)

func TestNewBook(t *testing.T) {
	book := NewBook("AIZC/USDT", nil)
	if book == nil {
		t.Fatal("expected book to be created")
	}
	if book.Pair != "AIZC/USDT" {
		t.Errorf("expected pair AIZC/USDT, got %s", book.Pair)
	}
	if len(book.Bids) != 0 {
		t.Errorf("expected empty bids, got %d", len(book.Bids))
	}
	if len(book.Asks) != 0 {
		t.Errorf("expected empty asks, got %d", len(book.Asks))
	}
}

func TestBook_AddOrder(t *testing.T) {
	book := NewBook("AIZC/USDT", nil)

	// Test adding buy order
	buyOrder := &types.Order{
		ID:        "buy-1",
		UserID:    "user-1",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideBuy,
		Price:     100.0,
		Amount:    10.0,
		Filled:    0,
		Status:    types.OrderStatusOpen,
		CreatedAt: time.Now(),
	}

	err := book.AddOrder(buyOrder)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify order is in the book
	order, err := book.GetOrder("buy-1")
	if err != nil {
		t.Errorf("expected to find order, got error: %v", err)
	}
	if order.ID != "buy-1" {
		t.Errorf("expected order ID buy-1, got %s", order.ID)
	}

	// Test adding sell order
	sellOrder := &types.Order{
		ID:        "sell-1",
		UserID:    "user-2",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideSell,
		Price:     101.0,
		Amount:    5.0,
		Filled:    0,
		Status:    types.OrderStatusOpen,
		CreatedAt: time.Now(),
	}

	err = book.AddOrder(sellOrder)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify best bid and ask
	bidPrice, bidAmount, hasBid := book.GetBestBid()
	if !hasBid {
		t.Error("expected to have best bid")
	}
	if bidPrice != 100.0 {
		t.Errorf("expected bid price 100.0, got %f", bidPrice)
	}
	if bidAmount != 10.0 {
		t.Errorf("expected bid amount 10.0, got %f", bidAmount)
	}

	askPrice, askAmount, hasAsk := book.GetBestAsk()
	if !hasAsk {
		t.Error("expected to have best ask")
	}
	if askPrice != 101.0 {
		t.Errorf("expected ask price 101.0, got %f", askPrice)
	}
	if askAmount != 5.0 {
		t.Errorf("expected ask amount 5.0, got %f", askAmount)
	}
}

func TestBook_RemoveOrder(t *testing.T) {
	book := NewBook("AIZC/USDT", nil)

	order := &types.Order{
		ID:        "order-1",
		UserID:    "user-1",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideBuy,
		Price:     100.0,
		Amount:    10.0,
		Filled:    0,
		Status:    types.OrderStatusOpen,
		CreatedAt: time.Now(),
	}

	// Add order
	err := book.AddOrder(order)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Remove order
	err = book.RemoveOrder("order-1")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify order is removed
	_, err = book.GetOrder("order-1")
	if err == nil {
		t.Error("expected error when getting removed order")
	}

	// Verify best bid is empty
	_, _, hasBid := book.GetBestBid()
	if hasBid {
		t.Error("expected no best bid after removing order")
	}
}

func TestBook_GetOrderBook(t *testing.T) {
	book := NewBook("AIZC/USDT", nil)

	// Add multiple buy orders
	buyOrders := []*types.Order{
		{ID: "buy-1", UserID: "user-1", Pair: "AIZC/USDT", Type: types.OrderTypeLimit, Side: types.OrderSideBuy, Price: 100.0, Amount: 10.0, CreatedAt: time.Now()},
		{ID: "buy-2", UserID: "user-2", Pair: "AIZC/USDT", Type: types.OrderTypeLimit, Side: types.OrderSideBuy, Price: 99.0, Amount: 5.0, CreatedAt: time.Now()},
		{ID: "buy-3", UserID: "user-3", Pair: "AIZC/USDT", Type: types.OrderTypeLimit, Side: types.OrderSideBuy, Price: 101.0, Amount: 8.0, CreatedAt: time.Now()},
	}

	for _, order := range buyOrders {
		err := book.AddOrder(order)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	// Add multiple sell orders
	sellOrders := []*types.Order{
		{ID: "sell-1", UserID: "user-4", Pair: "AIZC/USDT", Type: types.OrderTypeLimit, Side: types.OrderSideSell, Price: 102.0, Amount: 7.0, CreatedAt: time.Now()},
		{ID: "sell-2", UserID: "user-5", Pair: "AIZC/USDT", Type: types.OrderTypeLimit, Side: types.OrderSideSell, Price: 103.0, Amount: 3.0, CreatedAt: time.Now()},
		{ID: "sell-3", UserID: "user-6", Pair: "AIZC/USDT", Type: types.OrderTypeLimit, Side: types.OrderSideSell, Price: 101.5, Amount: 12.0, CreatedAt: time.Now()},
	}

	for _, order := range sellOrders {
		err := book.AddOrder(order)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	// Get order book
	snapshot, err := book.GetOrderBook(10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify bids are sorted by price descending
	if len(snapshot.Bids) != 3 {
		t.Errorf("expected 3 bids, got %d", len(snapshot.Bids))
	}
	if len(snapshot.Bids) > 0 && snapshot.Bids[0].Price != 101.0 {
		t.Errorf("expected highest bid 101.0, got %f", snapshot.Bids[0].Price)
	}

	// Verify asks are sorted by price ascending
	if len(snapshot.Asks) != 3 {
		t.Errorf("expected 3 asks, got %d", len(snapshot.Asks))
	}
	if len(snapshot.Asks) > 0 && snapshot.Asks[0].Price != 101.5 {
		t.Errorf("expected lowest ask 101.5, got %f", snapshot.Asks[0].Price)
	}
}

func TestManager_GetOrCreateBook(t *testing.T) {
	manager := NewManager(nil)

	// Get or create book
	book1 := manager.GetOrCreateBook("AIZC/USDT")
	if book1 == nil {
		t.Fatal("expected book to be created")
	}

	// Get same book again
	book2, exists := manager.GetBook("AIZC/USDT")
	if !exists {
		t.Error("expected book to exist")
	}
	if book1 != book2 {
		t.Error("expected same book instance")
	}

	// List books
	books := manager.ListBooks()
	if len(books) != 1 {
		t.Errorf("expected 1 book, got %d", len(books))
	}
	if books[0] != "AIZC/USDT" {
		t.Errorf("expected book AIZC/USDT, got %s", books[0])
	}
}

func TestManager_AddOrder(t *testing.T) {
	manager := NewManager(nil)

	order := &types.Order{
		ID:        "order-1",
		UserID:    "user-1",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideBuy,
		Price:     100.0,
		Amount:    10.0,
		CreatedAt: time.Now(),
	}

	err := manager.AddOrder(order)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify order book was created
	book, exists := manager.GetBook("AIZC/USDT")
	if !exists {
		t.Fatal("expected book to exist")
	}

	// Verify order is in the book
	_, err = book.GetOrder("order-1")
	if err != nil {
		t.Errorf("expected to find order: %v", err)
	}
}

func TestManager_GetBestBidAsk(t *testing.T) {
	manager := NewManager(nil)

	// Add buy order
	buyOrder := &types.Order{
		ID:        "buy-1",
		UserID:    "user-1",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideBuy,
		Price:     100.0,
		Amount:    10.0,
		CreatedAt: time.Now(),
	}
	manager.AddOrder(buyOrder)

	// Add sell order
	sellOrder := &types.Order{
		ID:        "sell-1",
		UserID:    "user-2",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideSell,
		Price:     101.0,
		Amount:    5.0,
		CreatedAt: time.Now(),
	}
	manager.AddOrder(sellOrder)

	// Get best bid/ask
	bid, ask, hasBid, hasAsk := manager.GetBestBidAsk("AIZC/USDT")
	if !hasBid {
		t.Error("expected to have best bid")
	}
	if !hasAsk {
		t.Error("expected to have best ask")
	}
	if bid != 100.0 {
		t.Errorf("expected bid 100.0, got %f", bid)
	}
	if ask != 101.0 {
		t.Errorf("expected ask 101.0, got %f", ask)
	}
}

func BenchmarkBook_AddOrder(b *testing.B) {
	book := NewBook("AIZC/USDT", nil)

	for i := 0; i < b.N; i++ {
		order := &types.Order{
			ID:        "order-" + string(rune(i)),
			UserID:    "user-1",
			Pair:      "AIZC/USDT",
			Type:      types.OrderTypeLimit,
			Side:      types.OrderSideBuy,
			Price:     float64(100 + i%100),
			Amount:    10.0,
			CreatedAt: time.Now(),
		}
		book.AddOrder(order)
	}
}

func BenchmarkBook_GetOrderBook(b *testing.B) {
	book := NewBook("AIZC/USDT", nil)

	// Add 100 orders
	for i := 0; i < 100; i++ {
		order := &types.Order{
			ID:        "order-" + string(rune(i)),
			UserID:    "user-1",
			Pair:      "AIZC/USDT",
			Type:      types.OrderTypeLimit,
			Side:      types.OrderSideBuy,
			Price:     float64(100 + i),
			Amount:    10.0,
			CreatedAt: time.Now(),
		}
		book.AddOrder(order)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		book.GetOrderBook(20)
	}
}
