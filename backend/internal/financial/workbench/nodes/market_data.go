// Package nodes provides workflow node implementations
package nodes

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/financial/market"
	"gaas-platform/backend/internal/financial/workbench/graph"
	"gaas-platform/backend/internal/marketplace/marketdata"
)

// MarketDataNode handles market data retrieval
type MarketDataNode struct {
	marketDataSvc *marketdata.Service
}

// NewMarketDataNode creates a new market data node
func NewMarketDataNode(svc *marketdata.Service) *MarketDataNode {
	return &MarketDataNode{marketDataSvc: svc}
}

// Type returns the node type
func (n *MarketDataNode) Type() graph.NodeType {
	return graph.NodeTypeMarketData
}

// Execute executes the market data node
func (n *MarketDataNode) Execute(ctx context.Context, node *graph.Node, input map[string]interface{}) (map[string]interface{}, error) {
	// Get parameters
	symbol, _ := node.Config.Parameters["symbol"].(string)
	if symbol == "" {
		symbol = "BTC/USDT" // Default
	}

	timeframe, _ := node.Config.Parameters["timeframe"].(string)
	if timeframe == "" {
		timeframe = "1h"
	}

	limit := 100
	if l, ok := node.Config.Parameters["limit"].(float64); ok {
		limit = int(l)
	}

	// Fetch market data
	price, err := n.marketDataSvc.GetPrice(ctx, symbol)
	if err != nil {
		return nil, fmt.Errorf("get price failed: %w", err)
	}

	stats, err := n.marketDataSvc.Get24hStats(ctx, symbol)
	if err != nil {
		return nil, fmt.Errorf("get 24h stats failed: %w", err)
	}

	klines, err := n.marketDataSvc.GetKlines(ctx, symbol, timeframe, limit)
	if err != nil {
		return nil, fmt.Errorf("get klines failed: %w", err)
	}

	// Build output
	output := map[string]interface{}{
		"symbol":     symbol,
		"price":      price.Price,
		"timestamp":  price.Timestamp,
		"change_24h": stats.PriceChangePct,
		"volume_24h": stats.Volume24h,
		"high_24h":   stats.High24h,
		"low_24h":    stats.Low24h,
		"klines":     klines,
	}

	return output, nil
}

// Validate validates node configuration
func (n *MarketDataNode) Validate(node *graph.Node) error {
	if node.Config.Parameters["symbol"] == nil {
		return fmt.Errorf("symbol parameter is required")
	}
	return nil
}

// IndicatorNode handles technical indicator calculation
type IndicatorNode struct {
	marketDataSvc *marketdata.Service
}

// NewIndicatorNode creates a new indicator node
func NewIndicatorNode(svc *marketdata.Service) *IndicatorNode {
	return &IndicatorNode{marketDataSvc: svc}
}

// Type returns the node type
func (n *IndicatorNode) Type() graph.NodeType {
	return graph.NodeTypeIndicator
}

// Execute executes the indicator node
func (n *IndicatorNode) Execute(ctx context.Context, node *graph.Node, input map[string]interface{}) (map[string]interface{}, error) {
	// Get symbol from input or parameters
	symbol, _ := input["symbol"].(string)
	if symbol == "" {
		symbol, _ = node.Config.Parameters["symbol"].(string)
	}
	if symbol == "" {
		return nil, fmt.Errorf("symbol is required")
	}

	// Get indicators to calculate
	indicatorsList, _ := node.Config.Parameters["indicators"].([]interface{})
	if len(indicatorsList) == 0 {
		indicatorsList = []interface{}{"rsi", "macd", "ema20", "ema50"}
	}

	// Get klines for calculation
	klines, err := n.marketDataSvc.GetKlines(ctx, symbol, "1h", 100)
	if err != nil {
		return nil, fmt.Errorf("get klines failed: %w", err)
	}

	// Calculate indicators
	indicators := calculateIndicators(klines, indicatorsList)

	output := map[string]interface{}{
		"symbol":     symbol,
		"indicators": indicators,
		"timestamp":  time.Now().Unix(),
	}

	// Merge with input
	for k, v := range input {
		if _, ok := output[k]; !ok {
			output[k] = v
		}
	}

	return output, nil
}

// Validate validates node configuration
func (n *IndicatorNode) Validate(node *graph.Node) error {
	return nil
}

// calculateIndicators calculates technical indicators
func calculateIndicators(klines []market.Kline, indicators []interface{}) map[string]float64 {
	result := make(map[string]float64)

	if len(klines) < 50 {
		return result
	}

	// Extract close prices
	closes := make([]float64, len(klines))
	for i, k := range klines {
		closes[i] = k.Close
	}

	for _, ind := range indicators {
		switch ind.(string) {
		case "rsi":
			result["rsi"] = calculateRSI(closes, 14)
		case "macd":
			macd, _, _ := calculateMACD(closes)
			result["macd"] = macd
		case "ema20":
			result["ema20"] = calculateEMA(closes, 20)
		case "ema50":
			result["ema50"] = calculateEMA(closes, 50)
		case "sma20":
			result["sma20"] = calculateSMA(closes, 20)
		}
	}

	return result
}

// Technical analysis functions
func calculateRSI(prices []float64, period int) float64 {
	if len(prices) < period+1 {
		return 50.0
	}

	gains := 0.0
	losses := 0.0

	for i := 1; i <= period; i++ {
		change := prices[len(prices)-i] - prices[len(prices)-i-1]
		if change > 0 {
			gains += change
		} else {
			losses += -change
		}
	}

	avgGain := gains / float64(period)
	avgLoss := losses / float64(period)

	if avgLoss == 0 {
		return 100.0
	}

	rs := avgGain / avgLoss
	return 100.0 - (100.0 / (1.0 + rs))
}

func calculateSMA(prices []float64, period int) float64 {
	if len(prices) < period {
		return prices[len(prices)-1]
	}

	sum := 0.0
	for i := 0; i < period; i++ {
		sum += prices[len(prices)-1-i]
	}

	return sum / float64(period)
}

func calculateEMA(prices []float64, period int) float64 {
	if len(prices) < period {
		return prices[len(prices)-1]
	}

	multiplier := 2.0 / (float64(period) + 1.0)
	ema := calculateSMA(prices[:period], period)

	for j := period; j < len(prices); j++ {
		ema = (prices[j]-ema)*multiplier + ema
	}

	return ema
}

func calculateMACD(prices []float64) (macd, signal, histogram float64) {
	if len(prices) < 26 {
		return 0, 0, 0
	}

	ema12 := calculateEMA(prices, 12)
	ema26 := calculateEMA(prices, 26)

	macd = ema12 - ema26

	// Simplified signal line calculation
	signal = macd * 0.9 // Placeholder
	histogram = macd - signal

	return macd, signal, histogram
}
