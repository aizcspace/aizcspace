// Package marketdata provides unified market data services for the marketplace
package marketdata

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/financial/market"
)

// Service provides unified market data access
type Service struct {
	provider    market.DataProvider
	indicator   *market.Indicator
	cache       *Cache
	subscribers map[string][]chan *MarketDataUpdate
	mu          sync.RWMutex
}

// Cache provides simple caching for market data
type Cache struct {
	data map[string]*CacheEntry
	mu   sync.RWMutex
	ttl  time.Duration
}

// CacheEntry represents a cached value
type CacheEntry struct {
	Data      interface{}
	Timestamp time.Time
}

// MarketDataUpdate represents a real-time market data update
type MarketDataUpdate struct {
	Symbol     string             `json:"symbol"`
	Price      float64            `json:"price"`
	Change24h  float64            `json:"change_24h"`
	Volume24h  float64            `json:"volume_24h"`
	Timestamp  int64              `json:"timestamp"`
	Indicators map[string]float64 `json:"indicators,omitempty"`
}

// NewService creates a new market data service
func NewService(provider market.DataProvider) *Service {
	if provider == nil {
		panic("marketdata: provider is required")
	}
	return &Service{
		provider:    provider,
		indicator:   market.NewIndicator(),
		cache:       NewCache(5 * time.Second),
		subscribers: make(map[string][]chan *MarketDataUpdate),
	}
}

// NewCache creates a new cache with specified TTL
func NewCache(ttl time.Duration) *Cache {
	return &Cache{
		data: make(map[string]*CacheEntry),
		ttl:  ttl,
	}
}

// SetProvider sets the market data provider
func (s *Service) SetProvider(provider market.DataProvider) {
	s.provider = provider
}

// GetPrice gets current price for a symbol
func (s *Service) GetPrice(ctx context.Context, symbol string) (*market.PriceData, error) {
	// Check cache
	if cached := s.cache.Get(symbol + ":price"); cached != nil {
		if price, ok := cached.(*market.PriceData); ok {
			return price, nil
		}
	}

	// Fetch from provider
	price, err := s.provider.GetPrice(ctx, symbol)
	if err != nil {
		return nil, err
	}

	// Cache the result
	s.cache.Set(symbol+":price", price)

	return price, nil
}

// GetKlines gets kline/candlestick data
func (s *Service) GetKlines(ctx context.Context, symbol string, timeframe string, limit int) ([]market.Kline, error) {
	cacheKey := fmt.Sprintf("%s:klines:%s:%d", symbol, timeframe, limit)

	// Check cache
	if cached := s.cache.Get(cacheKey); cached != nil {
		if klines, ok := cached.([]market.Kline); ok {
			return klines, nil
		}
	}

	// Fetch from provider
	klines, err := s.provider.GetKlines(ctx, symbol, timeframe, limit)
	if err != nil {
		return nil, err
	}

	// Cache the result
	s.cache.Set(cacheKey, klines)

	return klines, nil
}

// GetOrderBook gets order book data
func (s *Service) GetOrderBook(ctx context.Context, symbol string, depth int) (*market.OrderBook, error) {
	cacheKey := fmt.Sprintf("%s:orderbook:%d", symbol, depth)

	// Check cache
	if cached := s.cache.Get(cacheKey); cached != nil {
		if ob, ok := cached.(*market.OrderBook); ok {
			return ob, nil
		}
	}

	// Fetch from provider
	ob, err := s.provider.GetOrderBook(ctx, symbol, depth)
	if err != nil {
		return nil, err
	}

	// Cache the result (shorter TTL for order book)
	s.cache.Set(cacheKey, ob)

	return ob, nil
}

// Get24hStats gets 24-hour statistics
func (s *Service) Get24hStats(ctx context.Context, symbol string) (*market.Stats24h, error) {
	cacheKey := symbol + ":24hstats"

	// Check cache
	if cached := s.cache.Get(cacheKey); cached != nil {
		if stats, ok := cached.(*market.Stats24h); ok {
			return stats, nil
		}
	}

	// Fetch from provider
	stats, err := s.provider.Get24hStats(ctx, symbol)
	if err != nil {
		return nil, err
	}

	// Cache the result
	s.cache.Set(cacheKey, stats)

	return stats, nil
}

// GetIndicators gets technical indicators for a symbol
func (s *Service) GetIndicators(ctx context.Context, symbol string) (map[string]float64, error) {
	// Get klines for indicator calculation
	klines, err := s.GetKlines(ctx, symbol, "1h", 100)
	if err != nil {
		return nil, err
	}

	return s.indicator.CalculateIndicators(klines), nil
}

// GetFullMarketData gets complete market data for a symbol
func (s *Service) GetFullMarketData(ctx context.Context, symbol string) (*MarketDataUpdate, error) {
	price, err := s.GetPrice(ctx, symbol)
	if err != nil {
		return nil, fmt.Errorf("get price failed: %w", err)
	}

	stats, err := s.Get24hStats(ctx, symbol)
	if err != nil {
		return nil, fmt.Errorf("get 24h stats failed: %w", err)
	}

	indicators, err := s.GetIndicators(ctx, symbol)
	if err != nil {
		indicators = make(map[string]float64)
	}

	return &MarketDataUpdate{
		Symbol:     symbol,
		Price:      price.Price,
		Change24h:  stats.PriceChangePct,
		Volume24h:  stats.Volume24h,
		Timestamp:  price.Timestamp,
		Indicators: indicators,
	}, nil
}

// Subscribe creates a subscription for real-time market data updates
func (s *Service) Subscribe(symbol string) chan *MarketDataUpdate {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch := make(chan *MarketDataUpdate, 10)
	s.subscribers[symbol] = append(s.subscribers[symbol], ch)

	return ch
}

// Unsubscribe removes a subscription
func (s *Service) Unsubscribe(symbol string, ch chan *MarketDataUpdate) {
	s.mu.Lock()
	defer s.mu.Unlock()

	subs := s.subscribers[symbol]
	for i, sub := range subs {
		if sub == ch {
			close(sub)
			s.subscribers[symbol] = append(subs[:i], subs[i+1:]...)
			break
		}
	}
}

// Broadcast broadcasts market data update to all subscribers
func (s *Service) Broadcast(symbol string, data *MarketDataUpdate) {
	s.mu.RLock()
	subs := s.subscribers[symbol]
	s.mu.RUnlock()

	for _, ch := range subs {
		select {
		case ch <- data:
		default:
			// Channel is full, skip
		}
	}
}

// GetCache returns the cache instance
func (s *Service) GetCache() *Cache {
	return s.cache
}

// GetProvider returns the data provider
func (s *Service) GetProvider() market.DataProvider {
	return s.provider
}

// Cache methods

// Get gets a value from cache
func (c *Cache) Get(key string) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.data[key]
	if !exists {
		return nil
	}

	// Check if expired
	if time.Since(entry.Timestamp) > c.ttl {
		delete(c.data, key)
		return nil
	}

	return entry.Data
}

// Set sets a value in cache
func (c *Cache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = &CacheEntry{
		Data:      value,
		Timestamp: time.Now(),
	}
}

// Delete removes a value from cache
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.data, key)
}

// Clear clears all cache entries
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = make(map[string]*CacheEntry)
}

// Kline represents a candlestick/kline data point
type Kline struct {
	Symbol    string
	Timestamp time.Time
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    float64
}
