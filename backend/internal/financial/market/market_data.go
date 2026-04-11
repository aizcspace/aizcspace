// Package market provides market data services for financial trading
package market

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// DataProvider defines the interface for market data providers
type DataProvider interface {
	GetPrice(ctx context.Context, symbol string) (*PriceData, error)
	GetKlines(ctx context.Context, symbol string, timeframe string, limit int) ([]Kline, error)
	GetOrderBook(ctx context.Context, symbol string, depth int) (*OrderBook, error)
	Get24hStats(ctx context.Context, symbol string) (*Stats24h, error)
}

// PriceData represents current price data
type PriceData struct {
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
	Symbol string      `json:"symbol"`
	Bids   []OrderBookLevel `json:"bids"`
	Asks   []OrderBookLevel `json:"asks"`
	Timestamp int64    `json:"timestamp"`
}

// OrderBookLevel represents a price level in the order book
type OrderBookLevel struct {
	Price    float64 `json:"price"`
	Quantity float64 `json:"quantity"`
}

// Stats24h represents 24-hour statistics
type Stats24h struct {
	Symbol        string  `json:"symbol"`
	PriceChange   float64 `json:"price_change"`
	PriceChangePct float64 `json:"price_change_pct"`
	High24h       float64 `json:"high_24h"`
	Low24h        float64 `json:"low_24h"`
	Volume24h     float64 `json:"volume_24h"`
	Timestamp     int64   `json:"timestamp"`
}

// BinanceProvider implements DataProvider for Binance API
type BinanceProvider struct {
	baseURL string
	client  *http.Client
}

// NewBinanceProvider creates a new Binance market data provider
func NewBinanceProvider() *BinanceProvider {
	return &BinanceProvider{
		baseURL: "https://api.binance.com",
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SetBaseURL sets a custom base URL (for testnet or proxy)
func (p *BinanceProvider) SetBaseURL(url string) {
	p.baseURL = url
}

// GetPrice gets current price for a symbol
func (p *BinanceProvider) GetPrice(ctx context.Context, symbol string) (*PriceData, error) {
	url := fmt.Sprintf("%s/api/v3/ticker/price?symbol=%s", p.baseURL, symbol)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binance API error: %d", resp.StatusCode)
	}

	var result struct {
		Symbol string `json:"symbol"`
		Price  string `json:"price"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	price, err := parseFloat(result.Price)
	if err != nil {
		return nil, err
	}

	return &PriceData{
		Symbol:    result.Symbol,
		Price:     price,
		Timestamp: time.Now().Unix(),
	}, nil
}

// GetKlines gets kline/candlestick data
func (p *BinanceProvider) GetKlines(ctx context.Context, symbol string, timeframe string, limit int) ([]Kline, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	url := fmt.Sprintf("%s/api/v3/klines?symbol=%s&interval=%s&limit=%d",
		p.baseURL, symbol, timeframe, limit)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binance API error: %d", resp.StatusCode)
	}

	var rawKlines [][]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&rawKlines); err != nil {
		return nil, err
	}

	klines := make([]Kline, len(rawKlines))
	for i, raw := range rawKlines {
		klines[i] = Kline{
			Timestamp: int64(raw[0].(float64)) / 1000, // Binance returns milliseconds
			Open:      parseFloatSafe(raw[1]),
			High:      parseFloatSafe(raw[2]),
			Low:       parseFloatSafe(raw[3]),
			Close:     parseFloatSafe(raw[4]),
			Volume:    parseFloatSafe(raw[5]),
		}
	}

	return klines, nil
}

// GetOrderBook gets order book data
func (p *BinanceProvider) GetOrderBook(ctx context.Context, symbol string, depth int) (*OrderBook, error) {
	if depth <= 0 {
		depth = 100
	}
	if depth > 5000 {
		depth = 5000
	}

	url := fmt.Sprintf("%s/api/v3/depth?symbol=%s&limit=%d", p.baseURL, symbol, depth)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binance API error: %d", resp.StatusCode)
	}

	var result struct {
		LastUpdateID int64       `json:"lastUpdateId"`
		Bids         [][]string  `json:"bids"`
		Asks         [][]string  `json:"asks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	orderBook := &OrderBook{
		Symbol:    symbol,
		Timestamp: time.Now().Unix(),
		Bids:      make([]OrderBookLevel, len(result.Bids)),
		Asks:      make([]OrderBookLevel, len(result.Asks)),
	}

	for i, bid := range result.Bids {
		orderBook.Bids[i] = OrderBookLevel{
			Price:    parseFloatSafe(bid[0]),
			Quantity: parseFloatSafe(bid[1]),
		}
	}

	for i, ask := range result.Asks {
		orderBook.Asks[i] = OrderBookLevel{
			Price:    parseFloatSafe(ask[0]),
			Quantity: parseFloatSafe(ask[1]),
		}
	}

	return orderBook, nil
}

// Get24hStats gets 24-hour statistics
func (p *BinanceProvider) Get24hStats(ctx context.Context, symbol string) (*Stats24h, error) {
	url := fmt.Sprintf("%s/api/v3/ticker/24hr?symbol=%s", p.baseURL, symbol)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binance API error: %d", resp.StatusCode)
	}

	var result struct {
		Symbol       string `json:"symbol"`
		PriceChange  string `json:"priceChange"`
		PriceChangePct string `json:"priceChangePercent"`
		HighPrice    string `json:"highPrice"`
		LowPrice     string `json:"lowPrice"`
		Volume       string `json:"volume"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &Stats24h{
		Symbol:         result.Symbol,
		PriceChange:    parseFloatSafe(result.PriceChange),
		PriceChangePct: parseFloatSafe(result.PriceChangePct),
		High24h:        parseFloatSafe(result.HighPrice),
		Low24h:         parseFloatSafe(result.LowPrice),
		Volume24h:      parseFloatSafe(result.Volume),
		Timestamp:      time.Now().Unix(),
	}, nil
}

// parseFloat parses a string to float64
func parseFloat(s string) (float64, error) {
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return f, err
}

// parseFloatSafe safely parses a value to float64
func parseFloatSafe(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case string:
		f, _ := parseFloat(val)
		return f
	default:
		return 0
	}
}

// MockProvider provides mock market data for testing
type MockProvider struct{}

// NewMockProvider creates a new mock data provider
func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

// GetPrice returns mock price
func (p *MockProvider) GetPrice(ctx context.Context, symbol string) (*PriceData, error) {
	return &PriceData{
		Symbol:    symbol,
		Price:     65000.0,
		Timestamp: time.Now().Unix(),
	}, nil
}

// GetKlines returns mock klines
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

// GetOrderBook returns mock order book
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

// Get24hStats returns mock 24h stats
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
