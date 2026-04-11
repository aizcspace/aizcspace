// Package executor provides trade execution node for strategy workbench
package executor

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/financial/workbench/graph"
)

// ExecuteNode handles trade execution
type ExecuteNode struct {
	// Trade execution service (would integrate with DEX module)
	executionService interface{}
}

// NewExecuteNode creates a new execute node executor
func NewExecuteNode() *ExecuteNode {
	return &ExecuteNode{}
}

// Type returns the node type
func (n *ExecuteNode) Type() graph.NodeType {
	return graph.NodeTypeExecute
}

// Execute executes the trade execution node
func (n *ExecuteNode) Execute(ctx context.Context, node *graph.Node, input map[string]interface{}) (map[string]interface{}, error) {
	// Check if risk check passed
	riskPassed, _ := input["risk_check_passed"].(bool)
	if !riskPassed {
		return map[string]interface{}{
			"executed": false,
			"reason":   "Risk check failed or not performed",
		}, nil
	}

	// Get signal and market data
	signal, _ := input["signal"].(map[string]interface{})
	if signal == nil {
		return nil, fmt.Errorf("signal is required for execution")
	}

	action, _ := signal["action"].(string)
	if action == "HOLD" {
		return map[string]interface{}{
			"executed": false,
			"reason":   "No trading action (HOLD)",
		}, nil
	}

	marketData, _ := input["market_data"].(map[string]interface{})
	symbol, _ := marketData["symbol"].(string)
	price := getFloatValue(marketData, "price", 0)

	// Get order parameters
	confidence := getFloatValue(signal, "confidence", 0.5)
	strength := getFloatValue(signal, "strength", 0.5)

	// Calculate order size based on confidence and strength
	size := calculateOrderSize(confidence, strength, node.Config.Parameters)

	// Execute trade (mock implementation)
	// In real implementation, this would call DEX module
	tradeResult := map[string]interface{}{
		"order_id":      generateOrderID(),
		"symbol":        symbol,
		"action":        action,
		"side":          action,
		"size":          size,
		"price":         price,
		"filled_price":  price * (1 + 0.001), // Slight slippage
		"filled_size":   size,
		"status":        "filled",
		"timestamp":     time.Now().Unix(),
		"confidence":    confidence,
		"signal_strength": strength,
	}

	output := map[string]interface{}{
		"executed":      true,
		"trade_result":  tradeResult,
		"execution_time": time.Now().Format(time.RFC3339),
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
func (n *ExecuteNode) Validate(node *graph.Node) error {
	return nil
}

// calculateOrderSize calculates order size based on signal and config
func calculateOrderSize(confidence, strength float64, params map[string]interface{}) float64 {
	// Base size
	baseSize := 0.01

	// Get max size from config
	maxSize := 0.1
	if max, ok := params["max_position_size"].(float64); ok {
		maxSize = max
	}

	// Scale by confidence and strength
	size := baseSize * confidence * strength

	// Apply limits
	if size > maxSize {
		size = maxSize
	}
	if size < 0.001 {
		size = 0.001
	}

	return size
}

func generateOrderID() string {
	return fmt.Sprintf("order_%d", time.Now().UnixNano())
}
