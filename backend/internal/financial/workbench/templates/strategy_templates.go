// Package templates provides predefined strategy templates for the workbench
package templates

import (
	"gaas-platform/backend/internal/financial/workbench/graph"
)

// TemplateRegistry manages strategy templates
type TemplateRegistry struct {
	templates map[string]*graph.StrategyTemplate
}

// NewTemplateRegistry creates a new template registry
func NewTemplateRegistry() *TemplateRegistry {
	r := &TemplateRegistry{
		templates: make(map[string]*graph.StrategyTemplate),
	}
	r.registerDefaultTemplates()
	return r
}

// Register registers a template
func (r *TemplateRegistry) Register(template *graph.StrategyTemplate) {
	r.templates[template.ID] = template
}

// Get gets a template by ID
func (r *TemplateRegistry) Get(id string) (*graph.StrategyTemplate, bool) {
	template, ok := r.templates[id]
	return template, ok
}

// List lists all templates
func (r *TemplateRegistry) List() []*graph.StrategyTemplate {
	list := make([]*graph.StrategyTemplate, 0, len(r.templates))
	for _, t := range r.templates {
		list = append(list, t)
	}
	return list
}

// ListByCategory lists templates by category
func (r *TemplateRegistry) ListByCategory(category string) []*graph.StrategyTemplate {
	list := make([]*graph.StrategyTemplate, 0)
	for _, t := range r.templates {
		if t.Category == category {
			list = append(list, t)
		}
	}
	return list
}

// registerDefaultTemplates registers built-in strategy templates
func (r *TemplateRegistry) registerDefaultTemplates() {
	// Trend Following Strategy
	r.Register(&graph.StrategyTemplate{
		ID:          "trend_following_basic",
		Name:        "趋势跟踪策略",
		Description: "基于EMA交叉和MACD的趋势跟踪策略，适合趋势明显的市场",
		Category:    "trend_following",
		Tags:        []string{"trend", "ema", "macd", "beginner"},
		IsOfficial:  true,
		Workflow: graph.Workflow{
			Name:        "Trend Following Strategy",
			Description: "Follow market trends using EMA crossover and MACD",
			Nodes: []graph.Node{
				{
					ID:   "start",
					Type: graph.NodeTypeStart,
					Position: graph.Position{X: 100, Y: 100},
				},
				{
					ID:   "market_data",
					Type: graph.NodeTypeMarketData,
					Position: graph.Position{X: 300, Y: 100},
					Config: graph.NodeConfig{
						Parameters: map[string]interface{}{
							"symbol":    "BTC/USDT",
							"timeframe": "1h",
							"limit":     100,
						},
						Outputs: []string{"market_data"},
					},
				},
				{
					ID:   "indicators",
					Type: graph.NodeTypeIndicator,
					Position: graph.Position{X: 500, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"market_data"},
						Outputs: []string{"indicators"},
						Parameters: map[string]interface{}{
							"indicators": []string{"ema20", "ema50", "macd", "rsi"},
						},
					},
				},
				{
					ID:   "signal",
					Type: graph.NodeTypeSignal,
					Position: graph.Position{X: 700, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"market_data", "indicators"},
						Outputs: []string{"signal"},
						Parameters: map[string]interface{}{
							"signal_type": "trend",
						},
					},
				},
				{
					ID:   "risk_check",
					Type: graph.NodeTypeRiskCheck,
					Position: graph.Position{X: 900, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"signal", "market_data"},
						Outputs: []string{"risk_result"},
					},
				},
				{
					ID:   "execute",
					Type: graph.NodeTypeExecute,
					Position: graph.Position{X: 1100, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"signal", "risk_result"},
						Outputs: []string{"trade_result"},
						Parameters: map[string]interface{}{
							"max_position_size": 0.05,
						},
					},
				},
				{
					ID:   "end",
					Type: graph.NodeTypeEnd,
					Position: graph.Position{X: 1300, Y: 100},
				},
			},
			Edges: []graph.Edge{
				{ID: "e1", Source: "start", Target: "market_data"},
				{ID: "e2", Source: "market_data", Target: "indicators"},
				{ID: "e3", Source: "indicators", Target: "signal"},
				{ID: "e4", Source: "signal", Target: "risk_check"},
				{ID: "e5", Source: "risk_check", Target: "execute"},
				{ID: "e6", Source: "execute", Target: "end"},
			},
		},
	})

	// Mean Reversion Strategy
	r.Register(&graph.StrategyTemplate{
		ID:          "mean_reversion_basic",
		Name:        "均值回归策略",
		Description: "基于RSI和布林带反转的均值回归策略，适合震荡市场",
		Category:    "mean_reversion",
		Tags:        []string{"reversion", "rsi", "bollinger", "oscillator"},
		IsOfficial:  true,
		Workflow: graph.Workflow{
			Name:        "Mean Reversion Strategy",
			Description: "Trade mean reversion using RSI and Bollinger Bands",
			Nodes: []graph.Node{
				{
					ID:   "start",
					Type: graph.NodeTypeStart,
					Position: graph.Position{X: 100, Y: 100},
				},
				{
					ID:   "market_data",
					Type: graph.NodeTypeMarketData,
					Position: graph.Position{X: 300, Y: 100},
					Config: graph.NodeConfig{
						Parameters: map[string]interface{}{
							"symbol":    "BTC/USDT",
							"timeframe": "15m",
							"limit":     100,
						},
						Outputs: []string{"market_data"},
					},
				},
				{
					ID:   "indicators",
					Type: graph.NodeTypeIndicator,
					Position: graph.Position{X: 500, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"market_data"},
						Outputs: []string{"indicators"},
						Parameters: map[string]interface{}{
							"indicators": []string{"rsi", "sma20", "bb_upper", "bb_lower"},
						},
					},
				},
				{
					ID:   "signal",
					Type: graph.NodeTypeSignal,
					Position: graph.Position{X: 700, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"market_data", "indicators"},
						Outputs: []string{"signal"},
						Parameters: map[string]interface{}{
							"signal_type": "reversion",
						},
					},
				},
				{
					ID:   "risk_check",
					Type: graph.NodeTypeRiskCheck,
					Position: graph.Position{X: 900, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"signal", "market_data"},
						Outputs: []string{"risk_result"},
					},
				},
				{
					ID:   "execute",
					Type: graph.NodeTypeExecute,
					Position: graph.Position{X: 1100, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"signal", "risk_result"},
						Outputs: []string{"trade_result"},
						Parameters: map[string]interface{}{
							"max_position_size": 0.03,
						},
					},
				},
				{
					ID:   "end",
					Type: graph.NodeTypeEnd,
					Position: graph.Position{X: 1300, Y: 100},
				},
			},
			Edges: []graph.Edge{
				{ID: "e1", Source: "start", Target: "market_data"},
				{ID: "e2", Source: "market_data", Target: "indicators"},
				{ID: "e3", Source: "indicators", Target: "signal"},
				{ID: "e4", Source: "signal", Target: "risk_check"},
				{ID: "e5", Source: "risk_check", Target: "execute"},
				{ID: "e6", Source: "execute", Target: "end"},
			},
		},
	})

	// Grid Trading Strategy
	r.Register(&graph.StrategyTemplate{
		ID:          "grid_trading_basic",
		Name:        "网格交易策略",
		Description: "在价格区间内自动低买高卖的网格交易策略",
		Category:    "grid_trading",
		Tags:        []string{"grid", "range", "automated", "passive"},
		IsOfficial:  true,
		Workflow: graph.Workflow{
			Name:        "Grid Trading Strategy",
			Description: "Automated grid trading within price range",
			Nodes: []graph.Node{
				{
					ID:   "start",
					Type: graph.NodeTypeStart,
					Position: graph.Position{X: 100, Y: 100},
				},
				{
					ID:   "market_data",
					Type: graph.NodeTypeMarketData,
					Position: graph.Position{X: 300, Y: 100},
					Config: graph.NodeConfig{
						Parameters: map[string]interface{}{
							"symbol":    "BTC/USDT",
							"timeframe": "5m",
							"limit":     50,
						},
						Outputs: []string{"market_data"},
					},
				},
				{
					ID:   "condition",
					Type: graph.NodeTypeCondition,
					Position: graph.Position{X: 500, Y: 100},
					Config: graph.NodeConfig{
						Inputs: []string{"market_data"},
						Conditions: []graph.Condition{
							{
								ID:       "price_low",
								Name:     "Price at lower grid",
								Field:    "price",
								Operator: "lte",
								Value:    60000,
							},
							{
								ID:       "price_high",
								Name:     "Price at upper grid",
								Field:    "price",
								Operator: "gte",
								Value:    70000,
							},
						},
					},
				},
				{
					ID:   "buy_signal",
					Type: graph.NodeTypeSignal,
					Position: graph.Position{X: 700, Y: 50},
					Data: map[string]interface{}{
						"condition_id": "price_low",
					},
					Config: graph.NodeConfig{
						Inputs: []string{"market_data"},
						Outputs: []string{"signal"},
						Parameters: map[string]interface{}{
							"signal_type": "grid_buy",
						},
					},
				},
				{
					ID:   "sell_signal",
					Type: graph.NodeTypeSignal,
					Position: graph.Position{X: 700, Y: 150},
					Data: map[string]interface{}{
						"condition_id": "price_high",
					},
					Config: graph.NodeConfig{
						Inputs: []string{"market_data"},
						Outputs: []string{"signal"},
						Parameters: map[string]interface{}{
							"signal_type": "grid_sell",
						},
					},
				},
				{
					ID:   "risk_check",
					Type: graph.NodeTypeRiskCheck,
					Position: graph.Position{X: 900, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"signal", "market_data"},
						Outputs: []string{"risk_result"},
					},
				},
				{
					ID:   "execute",
					Type: graph.NodeTypeExecute,
					Position: graph.Position{X: 1100, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"signal", "risk_result"},
						Outputs: []string{"trade_result"},
						Parameters: map[string]interface{}{
							"max_position_size": 0.02,
						},
					},
				},
				{
					ID:   "end",
					Type: graph.NodeTypeEnd,
					Position: graph.Position{X: 1300, Y: 100},
				},
			},
			Edges: []graph.Edge{
				{ID: "e1", Source: "start", Target: "market_data"},
				{ID: "e2", Source: "market_data", Target: "condition"},
				{ID: "e3", Source: "condition", Target: "buy_signal", Label: "low"},
				{ID: "e4", Source: "condition", Target: "sell_signal", Label: "high"},
				{ID: "e5", Source: "buy_signal", Target: "risk_check"},
				{ID: "e6", Source: "sell_signal", Target: "risk_check"},
				{ID: "e7", Source: "risk_check", Target: "execute"},
				{ID: "e8", Source: "execute", Target: "end"},
			},
		},
	})

	// ML Prediction Strategy
	r.Register(&graph.StrategyTemplate{
		ID:          "ml_prediction_basic",
		Name:        "ML预测策略",
		Description: "使用机器学习模型预测价格走势的策略",
		Category:    "ml_prediction",
		Tags:        []string{"ml", "prediction", "ai", "advanced"},
		IsOfficial:  true,
		Workflow: graph.Workflow{
			Name:        "ML Prediction Strategy",
			Description: "ML-based price prediction strategy",
			Nodes: []graph.Node{
				{
					ID:   "start",
					Type: graph.NodeTypeStart,
					Position: graph.Position{X: 100, Y: 100},
				},
				{
					ID:   "market_data",
					Type: graph.NodeTypeMarketData,
					Position: graph.Position{X: 300, Y: 100},
					Config: graph.NodeConfig{
						Parameters: map[string]interface{}{
							"symbol":    "BTC/USDT",
							"timeframe": "1h",
							"limit":     200,
						},
						Outputs: []string{"market_data"},
					},
				},
				{
					ID:   "features",
					Type: graph.NodeTypeIndicator,
					Position: graph.Position{X: 500, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"market_data"},
						Outputs: []string{"features"},
						Parameters: map[string]interface{}{
							"indicators": []string{"rsi", "macd", "ema20", "ema50", "volume_sma", "atr"},
						},
					},
				},
				{
					ID:   "ml_model",
					Type: graph.NodeTypeMLModel,
					Position: graph.Position{X: 700, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"features"},
						Outputs: []string{"prediction"},
						Parameters: map[string]interface{}{
							"model":    "price_predictor_v1",
							"horizon":  24,
						},
					},
				},
				{
					ID:   "signal",
					Type: graph.NodeTypeSignal,
					Position: graph.Position{X: 900, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"prediction", "features"},
						Outputs: []string{"signal"},
						Parameters: map[string]interface{}{
							"signal_type": "ml_prediction",
						},
					},
				},
				{
					ID:   "risk_check",
					Type: graph.NodeTypeRiskCheck,
					Position: graph.Position{X: 1100, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"signal", "market_data"},
						Outputs: []string{"risk_result"},
					},
				},
				{
					ID:   "execute",
					Type: graph.NodeTypeExecute,
					Position: graph.Position{X: 1300, Y: 100},
					Config: graph.NodeConfig{
						Inputs:  []string{"signal", "risk_result"},
						Outputs: []string{"trade_result"},
					},
				},
				{
					ID:   "end",
					Type: graph.NodeTypeEnd,
					Position: graph.Position{X: 1500, Y: 100},
				},
			},
			Edges: []graph.Edge{
				{ID: "e1", Source: "start", Target: "market_data"},
				{ID: "e2", Source: "market_data", Target: "features"},
				{ID: "e3", Source: "features", Target: "ml_model"},
				{ID: "e4", Source: "ml_model", Target: "signal"},
				{ID: "e5", Source: "signal", Target: "risk_check"},
				{ID: "e6", Source: "risk_check", Target: "execute"},
				{ID: "e7", Source: "execute", Target: "end"},
			},
		},
	})
}
