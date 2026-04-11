package matching

import (
	"testing"
	"time"

	"gaas-platform/backend/internal/dex/orderbook"
	"gaas-platform/backend/internal/dex/types"
)

func TestPairManager_AddPair(t *testing.T) {
	pm := NewPairManager(nil)

	pair := &types.TradingPair{
		Symbol:       "AIZC/USDT",
		BaseToken:    "AIZC",
		QuoteToken:   "USDT",
		MinOrderSize: 0.0001,
		MaxOrderSize: 1000000,
	}

	err := pm.AddPair(pair)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify pair was added
	retrieved, err := pm.GetPair("AIZC/USDT")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if retrieved.Symbol != "AIZC/USDT" {
		t.Errorf("expected symbol AIZC/USDT, got %s", retrieved.Symbol)
	}

	// Test duplicate pair
	err = pm.AddPair(pair)
	if err == nil {
		t.Error("expected error for duplicate pair")
	}
}

func TestPairManager_ValidateOrder(t *testing.T) {
	pm := NewPairManager(nil)

	pair := &types.TradingPair{
		Symbol:          "AIZC/USDT",
		BaseToken:       "AIZC",
		QuoteToken:      "USDT",
		MinOrderSize:    0.0001,
		MaxOrderSize:    1000000,
		MinPrice:        0.00000001,
		MaxPrice:        100000000,
		IsActive:        true,
	}
	pm.AddPair(pair)

	tests := []struct {
		name    string
		order   *types.Order
		wantErr bool
	}{
		{
			name: "valid limit order",
			order: &types.Order{
				Pair:   "AIZC/USDT",
				Type:   types.OrderTypeLimit,
				Price:  100.0,
				Amount: 1.0,
			},
			wantErr: false,
		},
		{
			name: "valid market order",
			order: &types.Order{
				Pair:   "AIZC/USDT",
				Type:   types.OrderTypeMarket,
				Amount: 1.0,
			},
			wantErr: false,
		},
		{
			name: "amount below minimum",
			order: &types.Order{
				Pair:   "AIZC/USDT",
				Type:   types.OrderTypeLimit,
				Price:  100.0,
				Amount: 0.00001,
			},
			wantErr: true,
		},
		{
			name: "amount above maximum",
			order: &types.Order{
				Pair:   "AIZC/USDT",
				Type:   types.OrderTypeLimit,
				Price:  100.0,
				Amount: 2000000,
			},
			wantErr: true,
		},
		{
			name: "price below minimum",
			order: &types.Order{
				Pair:   "AIZC/USDT",
				Type:   types.OrderTypeLimit,
				Price:  0.000000001,
				Amount: 1.0,
			},
			wantErr: true,
		},
		{
			name: "limit order without price",
			order: &types.Order{
				Pair:   "AIZC/USDT",
				Type:   types.OrderTypeLimit,
				Price:  0,
				Amount: 1.0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := pm.ValidateOrder(tt.order)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateOrder() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPairManager_RoundPrice(t *testing.T) {
	pm := NewPairManager(nil)

	pair := &types.TradingPair{
		Symbol:         "AIZC/USDT",
		BaseToken:      "AIZC",
		QuoteToken:     "USDT",
		PricePrecision: 2,
		AmountPrecision: 4,
		MinOrderSize:   0.0001,
		MaxOrderSize:   1000000,
	}
	if err := pm.AddPair(pair); err != nil {
		t.Fatalf("failed to add pair: %v", err)
	}

	rounded, err := pm.RoundPrice("AIZC/USDT", 100.123456)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if rounded != 100.12 {
		t.Errorf("expected 100.12, got %f", rounded)
	}
}

func TestPairManager_RoundAmount(t *testing.T) {
	pm := NewPairManager(nil)

	pair := &types.TradingPair{
		Symbol:          "AIZC/USDT",
		BaseToken:       "AIZC",
		QuoteToken:      "USDT",
		PricePrecision:  2,
		AmountPrecision: 4,
		MinOrderSize:    0.0001,
		MaxOrderSize:    1000000,
	}
	if err := pm.AddPair(pair); err != nil {
		t.Fatalf("failed to add pair: %v", err)
	}

	rounded, err := pm.RoundAmount("AIZC/USDT", 1.12345678)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if rounded != 1.1235 {
		t.Errorf("expected 1.1235, got %f", rounded)
	}
}

func TestEngine_MatchPair(t *testing.T) {
	obm := orderbook.NewManager(nil)
	pm := NewPairManager(nil)

	// Add trading pair
	pair := &types.TradingPair{
		Symbol:          "AIZC/USDT",
		BaseToken:       "AIZC",
		QuoteToken:      "USDT",
		PricePrecision:  2,
		AmountPrecision: 4,
		MinOrderSize:    0.0001,
		MaxOrderSize:    1000000,
		MakerFeeRate:    0.001,
		TakerFeeRate:    0.002,
		IsActive:        true,
	}
	if err := pm.AddPair(pair); err != nil {
		t.Fatalf("failed to add pair: %v", err)
	}

	engine := NewEngine(obm, pm, nil)

	// Add buy order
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
	obm.AddOrder(buyOrder)

	// Add sell order at matching price
	sellOrder := &types.Order{
		ID:        "sell-1",
		UserID:    "user-2",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideSell,
		Price:     100.0,
		Amount:    5.0,
		Filled:    0,
		Status:    types.OrderStatusOpen,
		CreatedAt: time.Now().Add(time.Second), // Sell order is newer (taker)
	}
	obm.AddOrder(sellOrder)

	// Match
	err := engine.MatchPair("AIZC/USDT")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify orders were matched
	updatedBuy, _ := obm.GetOrder("buy-1")
	if updatedBuy.Filled != 5.0 {
		t.Errorf("expected buy order filled 5.0, got %f", updatedBuy.Filled)
	}
	if updatedBuy.Status != types.OrderStatusPartial {
		t.Errorf("expected status partial, got %s", updatedBuy.Status)
	}

	// Sell order should be fully filled and removed
	_, err = obm.GetOrder("sell-1")
	if err == nil {
		t.Error("expected sell order to be removed after full fill")
	}
}

func TestEngine_MatchOrder_MarketBuy(t *testing.T) {
	obm := orderbook.NewManager(nil)
	pm := NewPairManager(nil)

	pair := &types.TradingPair{
		Symbol:          "AIZC/USDT",
		BaseToken:       "AIZC",
		QuoteToken:      "USDT",
		PricePrecision:  2,
		AmountPrecision: 4,
		MinOrderSize:    0.0001,
		MaxOrderSize:    1000000,
		MakerFeeRate:    0.001,
		TakerFeeRate:    0.002,
		IsActive:        true,
	}
	if err := pm.AddPair(pair); err != nil {
		t.Fatalf("failed to add pair: %v", err)
	}

	engine := NewEngine(obm, pm, nil)

	// Add sell order to the book
	sellOrder := &types.Order{
		ID:        "sell-1",
		UserID:    "user-2",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideSell,
		Price:     100.0,
		Amount:    10.0,
		Filled:    0,
		Status:    types.OrderStatusOpen,
		CreatedAt: time.Now(),
	}
	obm.AddOrder(sellOrder)

	// Create market buy order
	marketBuy := &types.Order{
		ID:        "market-buy-1",
		UserID:    "user-1",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeMarket,
		Side:      types.OrderSideBuy,
		Amount:    5.0,
		Filled:    0,
		Status:    types.OrderStatusPending,
		CreatedAt: time.Now(),
	}

	result, err := engine.MatchOrder(marketBuy)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result.FilledAmount != 5.0 {
		t.Errorf("expected filled amount 5.0, got %f", result.FilledAmount)
	}

	if result.Status != types.OrderStatusFilled {
		t.Errorf("expected status filled, got %s", result.Status)
	}

	if len(result.Trades) != 1 {
		t.Errorf("expected 1 trade, got %d", len(result.Trades))
	}
}

func TestEngine_MatchOrder_MarketSell(t *testing.T) {
	obm := orderbook.NewManager(nil)
	pm := NewPairManager(nil)

	pair := &types.TradingPair{
		Symbol:          "AIZC/USDT",
		BaseToken:       "AIZC",
		QuoteToken:      "USDT",
		PricePrecision:  2,
		AmountPrecision: 4,
		MinOrderSize:    0.0001,
		MaxOrderSize:    1000000,
		MakerFeeRate:    0.001,
		TakerFeeRate:    0.002,
		IsActive:        true,
	}
	if err := pm.AddPair(pair); err != nil {
		t.Fatalf("failed to add pair: %v", err)
	}

	engine := NewEngine(obm, pm, nil)

	// Add buy order to the book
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
	obm.AddOrder(buyOrder)

	// Create market sell order
	marketSell := &types.Order{
		ID:        "market-sell-1",
		UserID:    "user-2",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeMarket,
		Side:      types.OrderSideSell,
		Amount:    5.0,
		Filled:    0,
		Status:    types.OrderStatusPending,
		CreatedAt: time.Now(),
	}

	result, err := engine.MatchOrder(marketSell)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result.FilledAmount != 5.0 {
		t.Errorf("expected filled amount 5.0, got %f", result.FilledAmount)
	}

	if result.Status != types.OrderStatusFilled {
		t.Errorf("expected status filled, got %s", result.Status)
	}
}

func TestEngine_MatchOrder_LimitBuy(t *testing.T) {
	obm := orderbook.NewManager(nil)
	pm := NewPairManager(nil)

	pair := &types.TradingPair{
		Symbol:          "AIZC/USDT",
		BaseToken:       "AIZC",
		QuoteToken:      "USDT",
		PricePrecision:  2,
		AmountPrecision: 4,
		MinOrderSize:    0.0001,
		MaxOrderSize:    1000000,
		MakerFeeRate:    0.001,
		TakerFeeRate:    0.002,
		IsActive:        true,
	}
	if err := pm.AddPair(pair); err != nil {
		t.Fatalf("failed to add pair: %v", err)
	}

	engine := NewEngine(obm, pm, nil)

	// Add sell order to the book
	sellOrder := &types.Order{
		ID:        "sell-1",
		UserID:    "user-2",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideSell,
		Price:     99.0,
		Amount:    10.0,
		Filled:    0,
		Status:    types.OrderStatusOpen,
		CreatedAt: time.Now(),
	}
	obm.AddOrder(sellOrder)

	// Create limit buy order at higher price
	limitBuy := &types.Order{
		ID:        "limit-buy-1",
		UserID:    "user-1",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideBuy,
		Price:     100.0,
		Amount:    5.0,
		Filled:    0,
		Status:    types.OrderStatusOpen,
		CreatedAt: time.Now().Add(time.Second), // Newer order (taker)
	}

	result, err := engine.MatchOrder(limitBuy)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result.FilledAmount != 5.0 {
		t.Errorf("expected filled amount 5.0, got %f", result.FilledAmount)
	}

	if result.Status != types.OrderStatusFilled {
		t.Errorf("expected status filled, got %s", result.Status)
	}
}

func TestEngine_MatchOrder_NoMatch(t *testing.T) {
	obm := orderbook.NewManager(nil)
	pm := NewPairManager(nil)

	pair := &types.TradingPair{
		Symbol:          "AIZC/USDT",
		BaseToken:       "AIZC",
		QuoteToken:      "USDT",
		PricePrecision:  2,
		AmountPrecision: 4,
		MinOrderSize:    0.0001,
		MaxOrderSize:    1000000,
		MakerFeeRate:    0.001,
		TakerFeeRate:    0.002,
		IsActive:        true,
	}
	if err := pm.AddPair(pair); err != nil {
		t.Fatalf("failed to add pair: %v", err)
	}

	engine := NewEngine(obm, pm, nil)

	// Add sell order at high price
	sellOrder := &types.Order{
		ID:        "sell-1",
		UserID:    "user-2",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideSell,
		Price:     110.0,
		Amount:    10.0,
		Filled:    0,
		Status:    types.OrderStatusOpen,
		CreatedAt: time.Now(),
	}
	obm.AddOrder(sellOrder)

	// Create limit buy order at lower price (no match)
	limitBuy := &types.Order{
		ID:        "limit-buy-1",
		UserID:    "user-1",
		Pair:      "AIZC/USDT",
		Type:      types.OrderTypeLimit,
		Side:      types.OrderSideBuy,
		Price:     100.0,
		Amount:    5.0,
		Filled:    0,
		Status:    types.OrderStatusOpen,
		CreatedAt: time.Now(),
	}

	result, err := engine.MatchOrder(limitBuy)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result.FilledAmount != 0 {
		t.Errorf("expected filled amount 0, got %f", result.FilledAmount)
	}

	if result.Status != types.OrderStatusOpen {
		t.Errorf("expected status open, got %s", result.Status)
	}

	// Order should be in the book
	book, _ := obm.GetBook("AIZC/USDT")
	_, err = book.GetOrder("limit-buy-1")
	if err != nil {
		t.Error("expected order to be in the book")
	}
}

func BenchmarkEngine_MatchOrder(b *testing.B) {
	obm := orderbook.NewManager(nil)
	pm := NewPairManager(nil)

	pair := &types.TradingPair{
		Symbol:          "AIZC/USDT",
		BaseToken:       "AIZC",
		QuoteToken:      "USDT",
		PricePrecision:  2,
		AmountPrecision: 4,
		MinOrderSize:    0.0001,
		MaxOrderSize:    1000000,
		MakerFeeRate:    0.001,
		TakerFeeRate:    0.002,
		IsActive:        true,
	}
	if err := pm.AddPair(pair); err != nil {
		b.Fatalf("failed to add pair: %v", err)
	}

	engine := NewEngine(obm, pm, nil)

	// Pre-populate order book
	for i := 0; i < 100; i++ {
		order := &types.Order{
			ID:        "sell-" + string(rune(i)),
			UserID:    "user-1",
			Pair:      "AIZC/USDT",
			Type:      types.OrderTypeLimit,
			Side:      types.OrderSideSell,
			Price:     float64(100 + i),
			Amount:    10.0,
			CreatedAt: time.Now(),
		}
		obm.AddOrder(order)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		marketBuy := &types.Order{
			ID:        "market-buy-" + string(rune(i)),
			UserID:    "user-2",
			Pair:      "AIZC/USDT",
			Type:      types.OrderTypeMarket,
			Side:      types.OrderSideBuy,
			Amount:    1.0,
			CreatedAt: time.Now(),
		}
		engine.MatchOrder(marketBuy)
	}
}
