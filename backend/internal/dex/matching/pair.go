// Package matching provides trading pair management
package matching

import (
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"gaas-platform/backend/internal/dex/types"
)

// PairManager manages trading pairs
type PairManager struct {
	pairs  map[string]*types.TradingPair
	mu     sync.RWMutex
	logger *slog.Logger
}

// NewPairManager creates a new pair manager
func NewPairManager(logger *slog.Logger) *PairManager {
	if logger == nil {
		logger = slog.Default()
	}

	return &PairManager{
		pairs:  make(map[string]*types.TradingPair),
		logger: logger,
	}
}

// AddPair adds a trading pair
func (pm *PairManager) AddPair(pair *types.TradingPair) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	// Normalize symbol
	pair.Symbol = pm.normalizeSymbol(pair.Symbol)

	// Check for duplicate
	if _, exists := pm.pairs[pair.Symbol]; exists {
		return fmt.Errorf("trading pair already exists: %s", pair.Symbol)
	}

	// Validate pair
	if err := pm.validatePair(pair); err != nil {
		return err
	}

	// Set defaults
	if pair.PricePrecision == 0 {
		pair.PricePrecision = 8
	}
	if pair.AmountPrecision == 0 {
		pair.AmountPrecision = 8
	}
	if pair.MinOrderSize == 0 {
		pair.MinOrderSize = 0.0001
	}
	if pair.MaxOrderSize == 0 {
		pair.MaxOrderSize = 1000000
	}
	if pair.MakerFeeRate == 0 {
		pair.MakerFeeRate = 0.001 // 0.1%
	}
	if pair.TakerFeeRate == 0 {
		pair.TakerFeeRate = 0.002 // 0.2%
	}

	pair.CreatedAt = time.Now()
	pair.UpdatedAt = time.Now()

	pm.pairs[pair.Symbol] = pair
	pm.logger.Info("trading pair added", "symbol", pair.Symbol)

	return nil
}

// GetPair gets a trading pair by symbol
func (pm *PairManager) GetPair(symbol string) (*types.TradingPair, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	symbol = pm.normalizeSymbol(symbol)

	pair, exists := pm.pairs[symbol]
	if !exists {
		return nil, fmt.Errorf("trading pair not found: %s", symbol)
	}

	return pair, nil
}

// UpdatePair updates a trading pair
func (pm *PairManager) UpdatePair(symbol string, updates *types.TradingPair) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	symbol = pm.normalizeSymbol(symbol)

	pair, exists := pm.pairs[symbol]
	if !exists {
		return fmt.Errorf("trading pair not found: %s", symbol)
	}

	// Update fields
	if updates.PricePrecision > 0 {
		pair.PricePrecision = updates.PricePrecision
	}
	if updates.AmountPrecision > 0 {
		pair.AmountPrecision = updates.AmountPrecision
	}
	if updates.MinOrderSize > 0 {
		pair.MinOrderSize = updates.MinOrderSize
	}
	if updates.MaxOrderSize > 0 {
		pair.MaxOrderSize = updates.MaxOrderSize
	}
	if updates.MinPrice > 0 {
		pair.MinPrice = updates.MinPrice
	}
	if updates.MaxPrice > 0 {
		pair.MaxPrice = updates.MaxPrice
	}
	if updates.MakerFeeRate >= 0 {
		pair.MakerFeeRate = updates.MakerFeeRate
	}
	if updates.TakerFeeRate >= 0 {
		pair.TakerFeeRate = updates.TakerFeeRate
	}
	pair.IsActive = updates.IsActive
	pair.UpdatedAt = time.Now()

	pm.logger.Info("trading pair updated", "symbol", symbol)
	return nil
}

// RemovePair removes a trading pair
func (pm *PairManager) RemovePair(symbol string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	symbol = pm.normalizeSymbol(symbol)

	delete(pm.pairs, symbol)
	pm.logger.Info("trading pair removed", "symbol", symbol)
	return nil
}

// ListPairs returns all trading pairs
func (pm *PairManager) ListPairs() []*types.TradingPair {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	pairs := make([]*types.TradingPair, 0, len(pm.pairs))
	for _, pair := range pm.pairs {
		pairs = append(pairs, pair)
	}

	return pairs
}

// ListActivePairs returns all active trading pairs
func (pm *PairManager) ListActivePairs() []*types.TradingPair {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	pairs := make([]*types.TradingPair, 0)
	for _, pair := range pm.pairs {
		if pair.IsActive {
			pairs = append(pairs, pair)
		}
	}

	return pairs
}

// IsActive checks if a trading pair is active
func (pm *PairManager) IsActive(symbol string) bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	symbol = pm.normalizeSymbol(symbol)

	pair, exists := pm.pairs[symbol]
	if !exists {
		return false
	}

	return pair.IsActive
}

// ValidateOrder validates an order against pair configuration
func (pm *PairManager) ValidateOrder(order *types.Order) error {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	pair, exists := pm.pairs[order.Pair]
	if !exists {
		return fmt.Errorf("trading pair not found: %s", order.Pair)
	}

	if !pair.IsActive {
		return fmt.Errorf("trading pair is not active: %s", order.Pair)
	}

	// Validate amount
	if order.Amount < pair.MinOrderSize {
		return fmt.Errorf("order amount below minimum: %f < %f", order.Amount, pair.MinOrderSize)
	}

	if order.Amount > pair.MaxOrderSize {
		return fmt.Errorf("order amount above maximum: %f > %f", order.Amount, pair.MaxOrderSize)
	}

	// Validate price for limit orders
	if order.Type == types.OrderTypeLimit {
		if order.Price <= 0 {
			return fmt.Errorf("limit order price must be positive")
		}

		if order.Price < pair.MinPrice {
			return fmt.Errorf("order price below minimum: %f < %f", order.Price, pair.MinPrice)
		}

		if order.Price > pair.MaxPrice {
			return fmt.Errorf("order price above maximum: %f > %f", order.Price, pair.MaxPrice)
		}
	}

	return nil
}

// RoundPrice rounds a price to the pair's precision
func (pm *PairManager) RoundPrice(symbol string, price float64) (float64, error) {
	pair, err := pm.GetPair(symbol)
	if err != nil {
		return 0, err
	}

	factor := 1.0
	for i := 0; i < pair.PricePrecision; i++ {
		factor *= 10
	}

	return float64(int64(price*factor+0.5)) / factor, nil
}

// RoundAmount rounds an amount to the pair's precision
func (pm *PairManager) RoundAmount(symbol string, amount float64) (float64, error) {
	pair, err := pm.GetPair(symbol)
	if err != nil {
		return 0, err
	}

	factor := 1.0
	for i := 0; i < pair.AmountPrecision; i++ {
		factor *= 10
	}

	return float64(int64(amount*factor+0.5)) / factor, nil
}

// GetFeeRates returns the maker and taker fee rates for a pair
func (pm *PairManager) GetFeeRates(symbol string) (makerRate, takerRate float64, err error) {
	pair, err := pm.GetPair(symbol)
	if err != nil {
		return 0, 0, err
	}

	return pair.MakerFeeRate, pair.TakerFeeRate, nil
}

// normalizeSymbol normalizes a trading pair symbol
func (pm *PairManager) normalizeSymbol(symbol string) string {
	// Convert to uppercase and standardize separator
	symbol = strings.ToUpper(strings.TrimSpace(symbol))
	symbol = strings.ReplaceAll(symbol, "-", "/")
	symbol = strings.ReplaceAll(symbol, "_", "/")
	return symbol
}

// validatePair validates a trading pair
func (pm *PairManager) validatePair(pair *types.TradingPair) error {
	if pair.Symbol == "" {
		return fmt.Errorf("symbol is required")
	}

	if pair.BaseToken == "" {
		return fmt.Errorf("base token is required")
	}

	if pair.QuoteToken == "" {
		return fmt.Errorf("quote token is required")
	}

	if pair.MinOrderSize < 0 {
		return fmt.Errorf("min order size cannot be negative")
	}

	if pair.MaxOrderSize <= 0 {
		return fmt.Errorf("max order size must be positive")
	}

	if pair.MinOrderSize >= pair.MaxOrderSize {
		return fmt.Errorf("min order size must be less than max order size")
	}

	if pair.MakerFeeRate < 0 || pair.MakerFeeRate > 1 {
		return fmt.Errorf("maker fee rate must be between 0 and 1")
	}

	if pair.TakerFeeRate < 0 || pair.TakerFeeRate > 1 {
		return fmt.Errorf("taker fee rate must be between 0 and 1")
	}

	return nil
}

// InitializeDefaultPairs initializes default trading pairs
func (pm *PairManager) InitializeDefaultPairs() error {
	defaultPairs := []*types.TradingPair{
		{
			Symbol:          "AIZC/USDT",
			BaseToken:       "AIZC",
			QuoteToken:      "USDT",
			PricePrecision:  8,
			AmountPrecision: 8,
			MinOrderSize:    0.0001,
			MaxOrderSize:    1000000,
			MinPrice:        0.00000001,
			MaxPrice:        100000000,
			MakerFeeRate:    0.001,
			TakerFeeRate:    0.002,
			IsActive:        true,
		},
		{
			Symbol:          "BTC/USDT",
			BaseToken:       "BTC",
			QuoteToken:      "USDT",
			PricePrecision:  2,
			AmountPrecision: 8,
			MinOrderSize:    0.00001,
			MaxOrderSize:    1000,
			MinPrice:        0.01,
			MaxPrice:        1000000,
			MakerFeeRate:    0.001,
			TakerFeeRate:    0.002,
			IsActive:        true,
		},
		{
			Symbol:          "ETH/USDT",
			BaseToken:       "ETH",
			QuoteToken:      "USDT",
			PricePrecision:  2,
			AmountPrecision: 8,
			MinOrderSize:    0.0001,
			MaxOrderSize:    10000,
			MinPrice:        0.01,
			MaxPrice:        100000,
			MakerFeeRate:    0.001,
			TakerFeeRate:    0.002,
			IsActive:        true,
		},
		{
			Symbol:          "APT/USDT",
			BaseToken:       "APT",
			QuoteToken:      "USDT",
			PricePrecision:  4,
			AmountPrecision: 8,
			MinOrderSize:    0.01,
			MaxOrderSize:    100000,
			MinPrice:        0.0001,
			MaxPrice:        10000,
			MakerFeeRate:    0.001,
			TakerFeeRate:    0.002,
			IsActive:        true,
		},
	}

	for _, pair := range defaultPairs {
		if err := pm.AddPair(pair); err != nil {
			pm.logger.Error("failed to add default pair", "symbol", pair.Symbol, "error", err)
			// Continue with other pairs
		}
	}

	return nil
}
