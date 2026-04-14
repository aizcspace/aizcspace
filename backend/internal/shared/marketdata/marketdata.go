// Package marketdata provides shared market data services for all modules
// This is a platform-level service that can be used by financial, marketplace, and other modules
package marketdata

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Provider defines the interface for market data providers
type Provider interface {
	GetPrice(ctx context.Context, symbol string) (*Price, error)
	GetKlines(ctx context.Context, symbol string, timeframe string, limit int) ([]Kline, error)
	GetOrderBook(ctx context.Context, symbol string, depth int) (*OrderBook, error)
	Get24hStats(ctx context.Context, symbol string) (*Stats24h, error)
}

// Price represents current price data
type Price struct {
	Symbol    string  `json:"symbol"`
	Price     float64 `json:"price"`
	Timestamp int64   `json:"timestamp"`
}

// Kline represents a candlestick data point
type Kline struct {
	Timestamp int64   `json:"timestamp"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    float64 `json:"volume"`
}

// OrderBook represents the order book for a symbol
type OrderBook struct {
	Symbol    string           `json:"symbol"`
	Bids      []OrderBookLevel `json:"bids"`
	Asks      []OrderBookLevel `json:"asks"`
	Timestamp int64            `json:"timestamp"`
}

// OrderBookLevel represents a price level in the order book
type OrderBookLevel struct {
	Price    float64 `json:"price"`
	Quantity float64 `json:"quantity"`
}

// Stats24h represents 24-hour statistics
type Stats24h struct {
	Symbol         string  `json:"symbol"`
	PriceChange    float64 `json:"price_change"`
	PriceChangePct float64 `json:"price_change_pct"`
	High24h        float64 `json:"high_24h"`
	Low24h         float64 `json:"low_24h"`
	Volume24h      float64 `json:"volume_24h"`
	Timestamp      int64   `json:"timestamp"`
}

// Service provides shared market data access for all platform modules
type Service struct {
	provider    Provider
	cache       *Cache
	subscribers map[string][]chan *Update
	mu          sync.RWMutex
	ttl         time.Duration
}

// Update represents a real-time market data update
type Update struct {
	Symbol     string             `json:"symbol"`
	Price      float64            `json:"price"`
	Change24h  float64            `json:"change_24h"`
	Volume24h  float64            `json:"volume_24h"`
	Timestamp  int64              `json:"timestamp"`
	Indicators map[string]float64 `json:"indicators,omitempty"`
}

// Cache provides thread-safe caching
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

// NewService creates a new shared market data service
func NewService(provider Provider) *Service {
	if provider == nil {
		panic("marketdata: provider is required")
	}
	return &Service{
		provider:    provider,
		cache:       NewCache(5 * time.Second),
		subscribers: make(map[string][]chan *Update),
		ttl:         5 * time.Second,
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
func (s *Service) SetProvider(provider Provider) {
	s.provider = provider
}

// GetPrice gets current price for a symbol
func (s *Service) GetPrice(ctx context.Context, symbol string) (*Price, error) {
	cacheKey := fmt.Sprintf("price:%s", symbol)

	if cached := s.cache.Get(cacheKey); cached != nil {
		if price, ok := cached.(*Price); ok {
			return price, nil
		}
	}

	price, err := s.provider.GetPrice(ctx, symbol)
	if err != nil {
		return nil, err
	}

	s.cache.Set(cacheKey, price)
	return price, nil
}

// GetKlines gets kline/candlestick data
func (s *Service) GetKlines(ctx context.Context, symbol string, timeframe string, limit int) ([]Kline, error) {
	cacheKey := fmt.Sprintf("klines:%s:%s:%d", symbol, timeframe, limit)

	if cached := s.cache.Get(cacheKey); cached != nil {
		if klines, ok := cached.([]Kline); ok {
			return klines, nil
		}
	}

	klines, err := s.provider.GetKlines(ctx, symbol, timeframe, limit)
	if err != nil {
		return nil, err
	}

	s.cache.Set(cacheKey, klines)
	return klines, nil
}

// GetOrderBook gets order book data
func (s *Service) GetOrderBook(ctx context.Context, symbol string, depth int) (*OrderBook, error) {
	cacheKey := fmt.Sprintf("orderbook:%s:%d", symbol, depth)

	if cached := s.cache.Get(cacheKey); cached != nil {
		if ob, ok := cached.(*OrderBook); ok {
			return ob, nil
		}
	}

	ob, err := s.provider.GetOrderBook(ctx, symbol, depth)
	if err != nil {
		return nil, err
	}

	s.cache.Set(cacheKey, ob)
	return ob, nil
}

// Get24hStats gets 24-hour statistics
func (s *Service) Get24hStats(ctx context.Context, symbol string) (*Stats24h, error) {
	cacheKey := fmt.Sprintf("24hstats:%s", symbol)

	if cached := s.cache.Get(cacheKey); cached != nil {
		if stats, ok := cached.(*Stats24h); ok {
			return stats, nil
		}
	}

	stats, err := s.provider.Get24hStats(ctx, symbol)
	if err != nil {
		return nil, err
	}

	s.cache.Set(cacheKey, stats)
	return stats, nil
}

// GetFullData gets complete market data for a symbol
func (s *Service) GetFullData(ctx context.Context, symbol string) (*Update, error) {
	price, err := s.GetPrice(ctx, symbol)
	if err != nil {
		return nil, fmt.Errorf("get price failed: %w", err)
	}

	stats, err := s.Get24hStats(ctx, symbol)
	if err != nil {
		return nil, fmt.Errorf("get 24h stats failed: %w", err)
	}

	return &Update{
		Symbol:    symbol,
		Price:     price.Price,
		Change24h: stats.PriceChangePct,
		Volume24h: stats.Volume24h,
		Timestamp: price.Timestamp,
	}, nil
}

// Subscribe creates a subscription for real-time updates
func (s *Service) Subscribe(symbol string) chan *Update {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch := make(chan *Update, 10)
	s.subscribers[symbol] = append(s.subscribers[symbol], ch)
	return ch
}

// Unsubscribe removes a subscription
func (s *Service) Unsubscribe(symbol string, ch chan *Update) {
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

// Broadcast broadcasts update to all subscribers
func (s *Service) Broadcast(symbol string, data *Update) {
	s.mu.RLock()
	subs := s.subscribers[symbol]
	s.mu.RUnlock()

	for _, ch := range subs {
		select {
		case ch <- data:
		default:
		}
	}
}

// Cache methods

func (c *Cache) Get(key string) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.data[key]
	if !exists {
		return nil
	}

	if time.Since(entry.Timestamp) > c.ttl {
		delete(c.data, key)
		return nil
	}

	return entry.Data
}

func (c *Cache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = &CacheEntry{
		Data:      value,
		Timestamp: time.Now(),
	}
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = make(map[string]*CacheEntry)
}

// MockProvider implements Provider for testing
type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (p *MockProvider) GetPrice(ctx context.Context, symbol string) (*Price, error) {
	return &Price{
		Symbol:    symbol,
		Price:     65000.0,
		Timestamp: time.Now().Unix(),
	}, nil
}

func (p *MockProvider) GetKlines(ctx context.Context, symbol string, timeframe string, limit int) ([]Kline, error) {
	klines := make([]Kline, limit)
	basePrice := 65000.0
	now := time.Now().Unix()

	for i := 0; i < limit; i++ {
		timestamp := now - int64(i*60)
		open := basePrice + float64(i)*10
		klines[limit-1-i] = Kline{
			Timestamp: timestamp,
			Open:      open,
			High:      open * 1.02,
			Low:       open * 0.98,
			Close:     open + 5,
			Volume:    1000 + float64(i)*100,
		}
	}
	return klines, nil
}

func (p *MockProvider) GetOrderBook(ctx context.Context, symbol string, depth int) (*OrderBook, error) {
	bids := make([]OrderBookLevel, 10)
	asks := make([]OrderBookLevel, 10)
	basePrice := 65000.0

	for i := 0; i < 10; i++ {
		bids[i] = OrderBookLevel{
			Price:    basePrice - float64(i+1)*10,
			Quantity: 0.5 + float64(i)*0.1,
		}
		asks[i] = OrderBookLevel{
			Price:    basePrice + float64(i+1)*10,
			Quantity: 0.5 + float64(i)*0.1,
		}
	}

	return &OrderBook{
		Symbol:    symbol,
		Bids:      bids,
		Asks:      asks,
		Timestamp: time.Now().Unix(),
	}, nil
}

func (p *MockProvider) Get24hStats(ctx context.Context, symbol string) (*Stats24h, error) {
	return &Stats24h{
		Symbol:         symbol,
		PriceChange:    1500.0,
		PriceChangePct: 2.5,
		High24h:        67000.0,
		Low24h:         63000.0,
		Volume24h:      1000000000.0,
		Timestamp:      time.Now().Unix(),
	}, nil
}
