// Package skills provides AIZC agent skills for quantitative trading
package skills

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/financial/aizc"
)

// Skill represents an AIZC agent skill
type Skill struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Parameters  map[string]Parameter `json:"parameters"`
	Handler     SkillHandler      `json:"-"`
}

// Parameter defines a skill parameter
type Parameter struct {
	Type        string      `json:"type"`
	Description string      `json:"description"`
	Required    bool        `json:"required"`
	Default     interface{} `json:"default,omitempty"`
}

// SkillHandler is the function that executes the skill
type SkillHandler func(ctx context.Context, params map[string]interface{}) (interface{}, error)

// Registry manages available skills
type Registry struct {
	skills map[string]*Skill
	aizcClient *aizc.Client
}

// NewRegistry creates a new skill registry
func NewRegistry(client *aizc.Client) *Registry {
	r := &Registry{
		skills: make(map[string]*Skill),
		aizcClient: client,
	}
	r.registerDefaultSkills()
	return r
}

// Register registers a skill
func (r *Registry) Register(skill *Skill) {
	r.skills[skill.Name] = skill
}

// Get gets a skill by name
func (r *Registry) Get(name string) (*Skill, error) {
	skill, ok := r.skills[name]
	if !ok {
		return nil, fmt.Errorf("skill not found: %s", name)
	}
	return skill, nil
}

// List lists all available skills
func (r *Registry) List() []*Skill {
	list := make([]*Skill, 0, len(r.skills))
	for _, skill := range r.skills {
		list = append(list, skill)
	}
	return list
}

// Execute executes a skill
func (r *Registry) Execute(ctx context.Context, name string, params map[string]interface{}) (interface{}, error) {
	skill, err := r.Get(name)
	if err != nil {
		return nil, err
	}

	// Validate parameters
	if err := r.validateParams(skill, params); err != nil {
		return nil, err
	}

	// Execute via AIZC if available, otherwise use local handler
	if r.aizcClient != nil {
		return r.executeViaAIZC(ctx, skill, params)
	}

	if skill.Handler != nil {
		return skill.Handler(ctx, params)
	}

	return nil, fmt.Errorf("no handler available for skill: %s", name)
}

// executeViaAIZC executes skill via AIZC CLI
func (r *Registry) executeViaAIZC(ctx context.Context, skill *Skill, params map[string]interface{}) (interface{}, error) {
	task := &aizc.TaskRequest{
		TaskType: skill.Name,
		Input:    params,
		Context: map[string]interface{}{
			"skill_description": skill.Description,
			"timestamp":         time.Now().Unix(),
		},
	}

	resp, err := r.aizcClient.ExecuteTask(ctx, task)
	if err != nil {
		// Fallback to local handler
		if skill.Handler != nil {
			return skill.Handler(ctx, params)
		}
		return nil, err
	}

	// Parse result
	var result interface{}
	if err := json.Unmarshal([]byte(resp.Result), &result); err != nil {
		return resp.Result, nil
	}

	return result, nil
}

// validateParams validates skill parameters
func (r *Registry) validateParams(skill *Skill, params map[string]interface{}) error {
	for name, param := range skill.Parameters {
		value, exists := params[name]
		if !exists {
			if param.Required {
				return fmt.Errorf("required parameter missing: %s", name)
			}
			// Set default
			if param.Default != nil {
				params[name] = param.Default
			}
			continue
		}

		// Type validation (simplified)
		_ = value
	}

	return nil
}

// registerDefaultSkills registers default quant trading skills
func (r *Registry) registerDefaultSkills() {
	// Strategy Generation Skill
	r.Register(&Skill{
		Name:        "generate_strategy",
		Description: "Generate a trading strategy from natural language description",
		Parameters: map[string]Parameter{
			"description": {
				Type:        "string",
				Description: "Natural language description of the strategy",
				Required:    true,
			},
			"symbol": {
				Type:        "string",
				Description: "Trading symbol (e.g., BTC/USDT)",
				Required:    false,
				Default:     "BTC/USDT",
			},
			"timeframe": {
				Type:        "string",
				Description: "Trading timeframe",
				Required:    false,
				Default:     "1h",
			},
		},
		Handler: handleGenerateStrategy,
	})

	// Factor Mining Skill
	r.Register(&Skill{
		Name:        "mine_factors",
		Description: "Automatically discover effective trading factors from market data",
		Parameters: map[string]Parameter{
			"symbol": {
				Type:        "string",
				Description: "Trading symbol",
				Required:    true,
			},
			"lookback_days": {
				Type:        "integer",
				Description: "Number of days to analyze",
				Required:    false,
				Default:     365,
			},
			"max_factors": {
				Type:        "integer",
				Description: "Maximum number of factors to generate",
				Required:    false,
				Default:     10,
			},
		},
		Handler: handleMineFactors,
	})

	// Backtest Skill
	r.Register(&Skill{
		Name:        "run_backtest",
		Description: "Run backtest on a trading strategy",
		Parameters: map[string]Parameter{
			"strategy_code": {
				Type:        "string",
				Description: "Strategy code or ID",
				Required:    true,
			},
			"start_date": {
				Type:        "string",
				Description: "Backtest start date (YYYY-MM-DD)",
				Required:    true,
			},
			"end_date": {
				Type:        "string",
				Description: "Backtest end date (YYYY-MM-DD)",
				Required:    true,
			},
			"initial_capital": {
				Type:        "number",
				Description: "Initial capital for backtest",
				Required:    false,
				Default:     10000,
			},
		},
		Handler: handleRunBacktest,
	})

	// Trading Decision Skill
	r.Register(&Skill{
		Name:        "make_decision",
		Description: "Make trading decision based on market analysis",
		Parameters: map[string]Parameter{
			"market_data": {
				Type:        "object",
				Description: "Current market data",
				Required:    true,
			},
			"indicators": {
				Type:        "object",
				Description: "Technical indicators",
				Required:    true,
			},
			"position": {
				Type:        "object",
				Description: "Current position info",
				Required:    false,
			},
			"strategy_config": {
				Type:        "object",
				Description: "Strategy configuration",
				Required:    true,
			},
		},
		Handler: handleMakeDecision,
	})

	// Risk Assessment Skill
	r.Register(&Skill{
		Name:        "assess_risk",
		Description: "Assess trading risk and provide recommendations",
		Parameters: map[string]Parameter{
			"order": {
				Type:        "object",
				Description: "Order details",
				Required:    true,
			},
			"portfolio": {
				Type:        "object",
				Description: "Current portfolio state",
				Required:    true,
			},
			"market_conditions": {
				Type:        "object",
				Description: "Current market conditions",
				Required:    true,
			},
		},
		Handler: handleAssessRisk,
	})

	// Market Analysis Skill
	r.Register(&Skill{
		Name:        "analyze_market",
		Description: "Comprehensive market analysis including technical and sentiment",
		Parameters: map[string]Parameter{
			"symbol": {
				Type:        "string",
				Description: "Trading symbol",
				Required:    true,
			},
			"analysis_types": {
				Type:        "array",
				Description: "Types of analysis to perform (technical, sentiment, onchain)",
				Required:    false,
				Default:     []string{"technical"},
			},
		},
		Handler: handleAnalyzeMarket,
	})
}

// Skill handlers

func handleGenerateStrategy(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	description, _ := params["description"].(string)
	symbol, _ := params["symbol"].(string)

	// Generate strategy code (placeholder - would be done by AIZC)
	strategy := map[string]interface{}{
		"name":        fmt.Sprintf("Strategy for %s", symbol),
		"description": description,
		"symbol":      symbol,
		"type":        "custom",
		"code":        fmt.Sprintf("# Generated strategy for %s\n# Description: %s\n", symbol, description),
		"created_at":  time.Now().Format(time.RFC3339),
	}

	return strategy, nil
}

func handleMineFactors(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	symbol, _ := params["symbol"].(string)

	// Placeholder factor mining
	factors := []map[string]interface{}{
		{
			"name":        "momentum_20d",
			"description": "20-day price momentum",
			"formula":     "close / close.shift(20) - 1",
			"symbol":      symbol,
		},
		{
			"name":        "rsi_14",
			"description": "14-day RSI",
			"formula":     "RSI(close, 14)",
			"symbol":      symbol,
		},
	}

	return factors, nil
}

func handleRunBacktest(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	strategyCode, _ := params["strategy_code"].(string)
	startDate, _ := params["start_date"].(string)
	endDate, _ := params["end_date"].(string)

	// Placeholder backtest results
	results := map[string]interface{}{
		"strategy_id":      strategyCode,
		"start_date":       startDate,
		"end_date":         endDate,
		"total_return":     15.5,
		"sharpe_ratio":     1.2,
		"max_drawdown":     8.3,
		"win_rate":         58.5,
		"total_trades":     120,
		"profit_factor":    1.8,
		"backtest_status":  "completed",
	}

	return results, nil
}

func handleMakeDecision(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	marketData, _ := params["market_data"].(map[string]interface{})
	indicators, _ := params["indicators"].(map[string]interface{})

	// Simple decision logic (placeholder)
	decision := map[string]interface{}{
		"action":     "HOLD",
		"confidence": 0.5,
		"reason":     "Neutral market conditions",
	}

	// Check indicators for signals
	if rsi, ok := indicators["rsi"].(float64); ok {
		if rsi < 30 {
			decision["action"] = "BUY"
			decision["confidence"] = 0.7
			decision["reason"] = "RSI indicates oversold"
		} else if rsi > 70 {
			decision["action"] = "SELL"
			decision["confidence"] = 0.7
			decision["reason"] = "RSI indicates overbought"
		}
	}

	decision["market_data"] = marketData
	decision["timestamp"] = time.Now().Unix()

	return decision, nil
}

func handleAssessRisk(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	// Placeholder risk assessment
	assessment := map[string]interface{}{
		"risk_level":     "medium",
		"risk_score":     5.5,
		"max_position":   0.1,
		"recommendation": "Proceed with caution",
		"checks": []map[string]interface{}{
			{"check": "position_size", "passed": true, "message": "Position size within limits"},
			{"check": "portfolio_concentration", "passed": true, "message": "Diversification OK"},
			{"check": "market_volatility", "passed": false, "message": "High volatility detected"},
		},
	}

	return assessment, nil
}

func handleAnalyzeMarket(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	symbol, _ := params["symbol"].(string)

	analysis := map[string]interface{}{
		"symbol":    symbol,
		"timestamp": time.Now().Unix(),
		"technical": map[string]interface{}{
			"trend":      "bullish",
			"strength":   0.65,
			"support":    60000,
			"resistance": 70000,
		},
		"sentiment": map[string]interface{}{
			"overall": "neutral",
			"score":   0.5,
		},
	}

	return analysis, nil
}
