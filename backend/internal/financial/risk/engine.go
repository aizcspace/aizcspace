// Package risk provides risk management for financial trading
package risk

import (
	"context"
	"fmt"
	"log"
	"math"
	"strings"
	"sync"
	"time"

	"gaas-platform/backend/internal/financial/agent"
	"gaas-platform/backend/internal/financial/domain"
)

// Engine manages risk rules and checks
type Engine struct {
	rules      map[string]Rule
	limits     map[string]*RiskLimits
	mu         sync.RWMutex
	violations []Violation
}

// Rule represents a risk rule
type Rule interface {
	Name() string
	Check(ctx context.Context, params CheckParams) (*CheckResult, error)
}

// CheckParams contains parameters for risk checking
type CheckParams struct {
	UserID        string
	AgentID       string
	Symbol        string
	Action        string // BUY, SELL
	Size          float64
	Price         float64
	CurrentPositions []domain.Position
	OrderHistory  []domain.Order
	AccountBalance float64
	DailyStats    *DailyStats
}

// CheckResult represents the result of a risk check

type CheckResult struct {
	Passed          bool                   `json:"passed"`
	RuleName        string                 `json:"rule_name"`
	Message         string                 `json:"message"`
	Severity        Severity               `json:"severity"`
	RiskLevel       string                 `json:"risk_level"`
	RiskScore       float64                `json:"risk_score"`
	Violations      []string               `json:"violations"`
	Recommendations []string               `json:"recommendations"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
}

// Severity represents the severity of a risk violation
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
	SeverityFatal    Severity = "fatal"
)

// RiskLimits defines risk limits for a user or agent
type RiskLimits struct {
	UserID            string  `json:"user_id"`
	AgentID           string  `json:"agent_id,omitempty"`
	MaxPositionSize   float64 `json:"max_position_size"`    // 最大仓位
	MaxPositionValue  float64 `json:"max_position_value"`   // 最大仓位价值
	MaxDailyLoss      float64 `json:"max_daily_loss"`       // 单日最大亏损
	MaxDailyTrades    int     `json:"max_daily_trades"`     // 单日最大交易次数
	MaxDrawdown       float64 `json:"max_drawdown"`         // 最大回撤百分比
	MaxLeverage       float64 `json:"max_leverage"`         // 最大杠杆倍数
	StopLossPercent   float64 `json:"stop_loss_percent"`    // 止损百分比
	TakeProfitPercent float64 `json:"take_profit_percent"`  // 止盈百分比
	MaxOpenPositions  int     `json:"max_open_positions"`   // 最大持仓数量
	UpdatedAt         time.Time `json:"updated_at"`
}

// DailyStats tracks daily trading statistics
type DailyStats struct {
	UserID        string    `json:"user_id"`
	Date          time.Time `json:"date"`
	TotalTrades   int       `json:"total_trades"`
	WinningTrades int       `json:"winning_trades"`
	LosingTrades  int       `json:"losing_trades"`
	TotalPnL      float64   `json:"total_pnl"`
	MaxLoss       float64   `json:"max_loss"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Violation records a risk rule violation
type Violation struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	AgentID   string    `json:"agent_id"`
	RuleName  string    `json:"rule_name"`
	Message   string    `json:"message"`
	Severity  Severity  `json:"severity"`
	Timestamp time.Time `json:"timestamp"`
	Params    CheckParams `json:"params"`
}

// NewEngine creates a new risk engine
func NewEngine() *Engine {
	engine := &Engine{
		rules:      make(map[string]Rule),
		limits:     make(map[string]*RiskLimits),
		violations: make([]Violation, 0),
	}

	// Register default rules
	engine.RegisterRule(&PositionSizeRule{})
	engine.RegisterRule(&DailyLossRule{})
	engine.RegisterRule(&MaxDrawdownRule{})
	engine.RegisterRule(&DailyTradeLimitRule{})
	engine.RegisterRule(&LeverageRule{})
	engine.RegisterRule(&ConcentrationRule{})

	return engine
}

// RegisterRule registers a risk rule
func (e *Engine) RegisterRule(rule Rule) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.rules[rule.Name()] = rule
	log.Printf("Registered risk rule: %s", rule.Name())
}

// SetLimits sets risk limits for a user or agent
func (e *Engine) SetLimits(limits *RiskLimits) {
	e.mu.Lock()
	defer e.mu.Unlock()

	key := e.getLimitsKey(limits.UserID, limits.AgentID)
	limits.UpdatedAt = time.Now()
	e.limits[key] = limits
}

// GetLimits gets risk limits for a user or agent
func (e *Engine) GetLimits(userID, agentID string) *RiskLimits {
	e.mu.RLock()
	defer e.mu.RUnlock()

	// Try agent-specific limits first
	if agentID != "" {
		key := e.getLimitsKey(userID, agentID)
		if limits, ok := e.limits[key]; ok {
			return limits
		}
	}

	// Fall back to user limits
	key := e.getLimitsKey(userID, "")
	if limits, ok := e.limits[key]; ok {
		return limits
	}

	// Return default limits
	return e.getDefaultLimits(userID, agentID)
}

// CheckOrder checks if an order passes all risk rules
func (e *Engine) CheckOrder(ctx context.Context, params CheckParams) (*RiskCheckReport, error) {
	e.mu.RLock()
	rules := make([]Rule, 0, len(e.rules))
	for _, rule := range e.rules {
		rules = append(rules, rule)
	}
	e.mu.RUnlock()

	report := &RiskCheckReport{
		UserID:    params.UserID,
		AgentID:   params.AgentID,
		Timestamp: time.Now(),
		Results:   make([]CheckResult, 0),
		Passed:    true,
	}

	// Run all risk checks
	for _, rule := range rules {
		result, err := rule.Check(ctx, params)
		if err != nil {
			log.Printf("Risk check error for rule %s: %v", rule.Name(), err)
			continue
		}

		report.Results = append(report.Results, *result)

		if !result.Passed {
			report.Passed = false
			if result.Severity == SeverityFatal || result.Severity == SeverityCritical {
				// Record violation
				e.recordViolation(params, result)
			}
		}
	}

	return report, nil
}

// CheckTradeDecision checks a trade decision from an agent
func (e *Engine) CheckTradeDecision(ctx context.Context, decision *agent.TradeDecision, agent *agent.TradingAgent, positions []domain.Position) (*RiskCheckReport, error) {
	limits := e.GetLimits(agent.UserID, agent.ID)

	size, _ := parseFloat(decision.Size)
	price, _ := parseFloat(decision.Price)

	params := CheckParams{
		UserID:           agent.UserID,
		AgentID:          agent.ID,
		Symbol:           agent.Symbol,
		Action:           decision.Action,
		Size:             size,
		Price:            price,
		CurrentPositions: positions,
		AccountBalance:   limits.MaxPositionValue, // Use as proxy
	}

	return e.CheckOrder(ctx, params)
}

// recordViolation records a risk violation
func (e *Engine) recordViolation(params CheckParams, result *CheckResult) {
	violation := Violation{
		ID:        generateID(),
		UserID:    params.UserID,
		AgentID:   params.AgentID,
		RuleName:  result.RuleName,
		Message:   result.Message,
		Severity:  result.Severity,
		Timestamp: time.Now(),
		Params:    params,
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	e.violations = append(e.violations, violation)

	log.Printf("Risk violation recorded: %s - %s (severity: %s)",
		result.RuleName, result.Message, result.Severity)
}

// GetViolations gets recent violations for a user
func (e *Engine) GetViolations(userID string, limit int) []Violation {
	e.mu.RLock()
	defer e.mu.RUnlock()

	var result []Violation
	count := 0
	for i := len(e.violations) - 1; i >= 0 && count < limit; i-- {
		if e.violations[i].UserID == userID {
			result = append(result, e.violations[i])
			count++
		}
	}

	return result
}

// getLimitsKey generates a key for limits lookup
func (e *Engine) getLimitsKey(userID, agentID string) string {
	if agentID != "" {
		return fmt.Sprintf("%s:%s", userID, agentID)
	}
	return userID
}

// getDefaultLimits returns default risk limits
func (e *Engine) getDefaultLimits(userID, agentID string) *RiskLimits {
	return &RiskLimits{
		UserID:            userID,
		AgentID:           agentID,
		MaxPositionSize:   1.0,      // 1 BTC max
		MaxPositionValue:  100000.0, // $100k max
		MaxDailyLoss:      10000.0,  // $10k daily loss limit
		MaxDailyTrades:    100,      // 100 trades per day
		MaxDrawdown:       20.0,     // 20% max drawdown
		MaxLeverage:       3.0,      // 3x max leverage
		StopLossPercent:   5.0,      // 5% stop loss
		TakeProfitPercent: 10.0,     // 10% take profit
		MaxOpenPositions:  10,       // 10 max positions
		UpdatedAt:         time.Now(),
	}
}

// RiskCheckReport contains the results of a risk check
type RiskCheckReport struct {
	UserID    string        `json:"user_id"`
	AgentID   string        `json:"agent_id"`
	Timestamp time.Time     `json:"timestamp"`
	Results   []CheckResult `json:"results"`
	Passed    bool          `json:"passed"`
}

// Helper functions

func parseFloat(s string) (float64, error) {
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return f, err
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// CalculatePositionValue calculates the value of a position
func CalculatePositionValue(position domain.Position, currentPrice float64) float64 {
	size, _ := parseFloat(position.Size)
	return math.Abs(size) * currentPrice
}

// CalculateUnrealizedPnL calculates unrealized P&L for a position
func CalculateUnrealizedPnL(position domain.Position, currentPrice float64) float64 {
	entryPrice, _ := parseFloat(position.EntryPrice)
	size, _ := parseFloat(position.Size)

	if position.Side == domain.PositionSideLong {
		return (currentPrice - entryPrice) * size
	}
	return (entryPrice - currentPrice) * math.Abs(size)
}


// CheckRisk performs a comprehensive risk check
func (e *Engine) CheckRisk(req CheckRequest) (*CheckResult, error) {
	// Build CheckParams from CheckRequest
	params := CheckParams{
		UserID: req.UserID,
	}

	if req.Order != nil {
		params.Symbol = req.Order.Symbol
		params.Action = strings.ToUpper(req.Order.Side)
		params.Size = req.Order.Size
		params.Price = req.Order.Price
	}

	if params.Price == 0 {
		params.Price = req.MarketConditions.Price
	}

	if req.Portfolio != nil {
		params.AccountBalance = req.Portfolio.Balance
		if params.AccountBalance == 0 {
			params.AccountBalance = req.Portfolio.AvailableCash
		}
		if params.AccountBalance == 0 {
			params.AccountBalance = req.Portfolio.TotalValue
		}

		// Convert risk.Positions to domain.Positions
		params.CurrentPositions = make([]domain.Position, 0, len(req.Portfolio.Positions))
		for _, pos := range req.Portfolio.Positions {
			params.CurrentPositions = append(params.CurrentPositions, domain.Position{
				ID:            pos.ID,
				Symbol:        pos.Symbol,
				Side:          domain.PositionSide(pos.Side),
				Size:          fmt.Sprintf("%f", pos.Size),
				EntryPrice:    fmt.Sprintf("%f", pos.EntryPrice),
				MarkPrice:     fmt.Sprintf("%f", pos.CurrentPrice),
				UnrealizedPnL: fmt.Sprintf("%f", pos.UnrealizedPnL),
			})
		}
	}

	// Run all registered risk rules
	report, err := e.CheckOrder(context.Background(), params)
	if err != nil {
		return nil, fmt.Errorf("risk check failed: %w", err)
	}

	// Aggregate results into a comprehensive CheckResult
	result := &CheckResult{
		Passed:          report.Passed,
		RuleName:        "comprehensive_check",
		Violations:      []string{},
		Recommendations: []string{},
	}

	if report.Passed {
		result.Message = "All risk checks passed"
		result.Severity = SeverityInfo
		result.RiskLevel = "low"
		result.RiskScore = 0.0
		return result, nil
	}

	// Compute aggregated risk level and score from failed checks
	maxSeverity := SeverityInfo
	severityScore := 0.0
	for _, r := range report.Results {
		if r.Passed {
			continue
		}
		result.Violations = append(result.Violations, fmt.Sprintf("[%s] %s", r.RuleName, r.Message))
		if r.Metadata != nil {
			if rec, ok := r.Metadata["recommendation"].(string); ok && rec != "" {
				result.Recommendations = append(result.Recommendations, rec)
			}
		}

		switch r.Severity {
		case SeverityFatal:
			maxSeverity = SeverityFatal
			severityScore = math.Max(severityScore, 100.0)
		case SeverityCritical:
			if maxSeverity != SeverityFatal {
				maxSeverity = SeverityCritical
			}
			severityScore = math.Max(severityScore, 80.0)
		case SeverityWarning:
			if maxSeverity != SeverityFatal && maxSeverity != SeverityCritical {
				maxSeverity = SeverityWarning
			}
			severityScore = math.Max(severityScore, 50.0)
		default:
			severityScore = math.Max(severityScore, 20.0)
		}
	}

	result.Severity = maxSeverity
	result.RiskScore = severityScore
	switch maxSeverity {
	case SeverityFatal:
		result.RiskLevel = "extreme"
		result.Message = "Risk check failed with fatal violations"
	case SeverityCritical:
		result.RiskLevel = "high"
		result.Message = "Risk check failed with critical violations"
	case SeverityWarning:
		result.RiskLevel = "medium"
		result.Message = "Risk check failed with warnings"
	default:
		result.RiskLevel = "low"
		result.Message = "Risk check failed"
	}

	return result, nil
}
