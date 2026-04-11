// Package executor provides signal generation node for strategy workbench
package executor

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/financial/workbench/graph"
)

// SignalNode generates trading signals based on analysis
type SignalNode struct{}

// NewSignalNode creates a new signal node executor
func NewSignalNode() *SignalNode {
	return &SignalNode{}
}

// Type returns the node type
func (n *SignalNode) Type() graph.NodeType {
	return graph.NodeTypeSignal
}

// Execute executes the signal generation node
func (n *SignalNode) Execute(ctx context.Context, node *graph.Node, input map[string]interface{}) (map[string]interface{}, error) {
	// Get signal generation parameters
	signalType, _ := node.Config.Parameters["signal_type"].(string)
	if signalType == "" {
		signalType = "combined"
	}

	// Get analysis results from input
	technical, _ := input["technical"].(map[string]interface{})
	indicators, _ := input["indicators"].(map[string]interface{})
	sentiment, _ := input["sentiment"].(map[string]interface{})

	// Generate signal
	signal := n.generateSignal(signalType, technical, indicators, sentiment)

	output := map[string]interface{}{
		"signal":      signal,
		"signal_type": signalType,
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
func (n *SignalNode) Validate(node *graph.Node) error {
	return nil
}

// generateSignal generates trading signal based on analysis
func (n *SignalNode) generateSignal(signalType string, technical, indicators, sentiment map[string]interface{}) map[string]interface{} {
	signal := map[string]interface{}{
		"action":     "HOLD",
		"strength":   0.0,
		"confidence": 0.5,
		"reasons":    []string{},
	}

	var buyScore, sellScore float64
	var reasons []string

	// Technical analysis signals
	if trend, ok := technical["trend"].(string); ok {
		switch trend {
		case "bullish":
			buyScore += 0.3
			reasons = append(reasons, "Bullish trend detected")
		case "bearish":
			sellScore += 0.3
			reasons = append(reasons, "Bearish trend detected")
		}
	}

	// Indicator signals
	if rsi, ok := indicators["rsi"].(float64); ok {
		if rsi < 30 {
			buyScore += 0.25
			reasons = append(reasons, fmt.Sprintf("RSI oversold (%.2f)", rsi))
		} else if rsi > 70 {
			sellScore += 0.25
			reasons = append(reasons, fmt.Sprintf("RSI overbought (%.2f)", rsi))
		}
	}

	if macd, ok := indicators["macd"].(float64); ok {
		if macd > 0 {
			buyScore += 0.2
			reasons = append(reasons, "MACD positive")
		} else {
			sellScore += 0.2
			reasons = append(reasons, "MACD negative")
		}
	}

	if ema20, ok := indicators["ema20"].(float64); ok {
		if ema50, ok := indicators["ema50"].(float64); ok {
			if ema20 > ema50 {
				buyScore += 0.15
				reasons = append(reasons, "EMA20 above EMA50")
			} else {
				sellScore += 0.15
				reasons = append(reasons, "EMA20 below EMA50")
			}
		}
	}

	// Sentiment analysis
	if sentiment != nil {
		if overall, ok := sentiment["overall"].(string); ok {
			switch overall {
			case "positive":
				buyScore += 0.1
				reasons = append(reasons, "Positive market sentiment")
			case "negative":
				sellScore += 0.1
				reasons = append(reasons, "Negative market sentiment")
			}
		}
	}

	// Determine final signal
	if buyScore > sellScore && buyScore > 0.3 {
		signal["action"] = "BUY"
		signal["strength"] = buyScore
		signal["confidence"] = min(buyScore+0.3, 0.95)
	} else if sellScore > buyScore && sellScore > 0.3 {
		signal["action"] = "SELL"
		signal["strength"] = sellScore
		signal["confidence"] = min(sellScore+0.3, 0.95)
	} else {
		signal["action"] = "HOLD"
		signal["strength"] = 0
		signal["confidence"] = 0.5
		reasons = append(reasons, "No clear signal")
	}

	signal["reasons"] = reasons
	signal["buy_score"] = buyScore
	signal["sell_score"] = sellScore

	return signal
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
