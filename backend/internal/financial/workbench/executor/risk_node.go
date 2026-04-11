// Package executor provides risk check node for strategy workbench
package executor

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/financial/risk"
	"gaas-platform/backend/internal/financial/workbench/graph"
)

// RiskCheckNode performs risk assessment before trading
type RiskCheckNode struct {
	riskEngine *risk.Engine
}

// NewRiskCheckNode creates a new risk check node executor
func NewRiskCheckNode(riskEngine *risk.Engine) *RiskCheckNode {
	return &RiskCheckNode{riskEngine: riskEngine}
}

// Type returns the node type
func (n *RiskCheckNode) Type() graph.NodeType {
	return graph.NodeTypeRiskCheck
}

// Execute executes the risk check node
func (n *RiskCheckNode) Execute(ctx context.Context, node *graph.Node, input map[string]interface{}) (map[string]interface{}, error) {
	// Get trading decision from input
	signal, _ := input["signal"].(map[string]interface{})
	if signal == nil {
		return nil, fmt.Errorf("signal is required for risk check")
	}

	action, _ := signal["action"].(string)
	if action == "HOLD" {
		// No trading action, skip risk check
		return map[string]interface{}{
			"risk_check_passed": true,
			"risk_level":        "none",
			"message":           "No trading action, risk check skipped",
		}, nil
	}

	// Get portfolio and market info
	portfolio, _ := input["portfolio"].(map[string]interface{})
	marketData, _ := input["market_data"].(map[string]interface{})

	// Build risk check request
	req := &risk.CheckRequest{
		UserID:    "", // Will be filled by executor context
		Portfolio: convertToPortfolio(portfolio),
		Order:     buildOrderFromSignal(signal, marketData),
		MarketConditions: risk.MarketConditions{
			Volatility: getFloatValue(marketData, "volatility", 0.2),
			Trend:      getStringValue(marketData, "trend", "neutral"),
		},
	}

	// Perform risk check
	result, err := n.riskEngine.CheckRisk(*req)
	if err != nil {
		return nil, fmt.Errorf("risk check failed: %w", err)
	}

	output := map[string]interface{}{
		"risk_check_passed": result.Passed,
		"risk_level":        result.RiskLevel,
		"risk_score":        result.RiskScore,
		"violations":        result.Violations,
		"recommendations":   result.Recommendations,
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
func (n *RiskCheckNode) Validate(node *graph.Node) error {
	return nil
}

// Helper functions

func convertToPortfolio(data map[string]interface{}) *risk.Portfolio {
	if data == nil {
		return &risk.Portfolio{
			Positions: []risk.Position{},
		}
	}

	portfolio := &risk.Portfolio{
		TotalValue:     getFloatValue(data, "total_value", 0),
		AvailableCash:  getFloatValue(data, "available_cash", 0),
		DailyPnL:       getFloatValue(data, "daily_pnl", 0),
		TotalReturn:    getFloatValue(data, "total_return", 0),
		Positions:      []risk.Position{},
	}

	if positions, ok := data["positions"].([]interface{}); ok {
		for _, p := range positions {
			if posMap, ok := p.(map[string]interface{}); ok {
				position := risk.Position{
					Symbol:        getStringValue(posMap, "symbol", ""),
					Size:          getFloatValue(posMap, "size", 0),
					EntryPrice:    getFloatValue(posMap, "entry_price", 0),
					CurrentPrice:  getFloatValue(posMap, "current_price", 0),
					UnrealizedPnL: getFloatValue(posMap, "unrealized_pnl", 0),
				}
				portfolio.Positions = append(portfolio.Positions, position)
			}
		}
	}

	return portfolio
}

func buildOrderFromSignal(signal map[string]interface{}, marketData map[string]interface{}) *risk.Order {
	action, _ := signal["action"].(string)
	symbol, _ := marketData["symbol"].(string)
	price := getFloatValue(marketData, "price", 0)

	// Default order size based on signal strength
	strength := getFloatValue(signal, "strength", 0.5)
	size := 0.01 * strength // Base size scaled by signal strength

	return &risk.Order{
		Symbol:    symbol,
		Side:      action,
		Size:      size,
		Price:     price,
		Type: "market",
	}
}

func getFloatValue(data map[string]interface{}, key string, defaultVal float64) float64 {
	if data == nil {
		return defaultVal
	}
	if val, ok := data[key].(float64); ok {
		return val
	}
	return defaultVal
}

func getStringValue(data map[string]interface{}, key string, defaultVal string) string {
	if data == nil {
		return defaultVal
	}
	if val, ok := data[key].(string); ok {
		return val
	}
	return defaultVal
}
