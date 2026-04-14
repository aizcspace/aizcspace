// Package risk provides risk rules implementation
package risk

import (
	"context"
	"fmt"
	"math"
	"time"

	"gaas-platform/backend/internal/financial/domain"
)

// PositionSizeRule checks position size limits
type PositionSizeRule struct{}

func (r *PositionSizeRule) Name() string {
	return "position_size"
}

func (r *PositionSizeRule) Check(ctx context.Context, params CheckParams) (*CheckResult, error) {
	// Default limits
	maxPositionValue := 100000.0
	maxPositionSize := 1.0

	// Calculate total position value
	currentPositionValue := 0.0
	for _, pos := range params.CurrentPositions {
		if pos.Symbol == params.Symbol {
			value := CalculatePositionValue(pos, params.Price)
			currentPositionValue += value
		}
	}

	// Calculate new position value after order
	orderValue := params.Size * params.Price
	newTotalValue := currentPositionValue
	if params.Action == "BUY" {
		newTotalValue += orderValue
	}

	result := &CheckResult{
		RuleName: r.Name(),
		Metadata: map[string]interface{}{
			"current_value": currentPositionValue,
			"order_value":   orderValue,
			"new_total":     newTotalValue,
		},
	}

	// Check position value limit
	if newTotalValue > maxPositionValue {
		result.Passed = false
		result.Severity = SeverityCritical
		result.Message = fmt.Sprintf(
			"Position value limit exceeded: $%.2f > $%.2f",
			newTotalValue, maxPositionValue)
		return result, nil
	}

	// Check position size limit
	if params.Size > maxPositionSize {
		result.Passed = false
		result.Severity = SeverityCritical
		result.Message = fmt.Sprintf(
			"Position size limit exceeded: %.4f > %.4f",
			params.Size, maxPositionSize)
		return result, nil
	}

	result.Passed = true
	result.Severity = SeverityInfo
	result.Message = fmt.Sprintf("Position size check passed: $%.2f", newTotalValue)

	return result, nil
}

// DailyLossRule checks daily loss limits
type DailyLossRule struct{}

func (r *DailyLossRule) Name() string {
	return "daily_loss"
}

func (r *DailyLossRule) Check(ctx context.Context, params CheckParams) (*CheckResult, error) {
	limits := &RiskLimits{MaxDailyLoss: 10000} // Default

	result := &CheckResult{
		RuleName: r.Name(),
	}

	// Calculate current daily P&L
	dailyPnL := 0.0
	if params.DailyStats != nil {
		dailyPnL = params.DailyStats.TotalPnL
	}

	// Estimate order P&L (simplified)
	orderPnL := 0.0
	if params.Action == "SELL" {
		// Assume some positions are being closed at a loss
		orderPnL = -params.Size * params.Price * 0.01 // Assume 1% loss
	}

	projectedDailyPnL := dailyPnL + orderPnL

	// Check daily loss limit
	if projectedDailyPnL < -limits.MaxDailyLoss {
		result.Passed = false
		result.Severity = SeverityFatal
		result.Message = fmt.Sprintf(
			"Daily loss limit reached: $%.2f (limit: $%.2f)",
			math.Abs(projectedDailyPnL), limits.MaxDailyLoss)
		result.Metadata = map[string]interface{}{
			"current_pnl":    dailyPnL,
			"projected_pnl":  projectedDailyPnL,
			"daily_limit":    limits.MaxDailyLoss,
		}
		return result, nil
	}

	result.Passed = true
	result.Severity = SeverityInfo
	result.Message = fmt.Sprintf("Daily loss check passed: $%.2f/$%.2f",
		math.Abs(dailyPnL), limits.MaxDailyLoss)

	return result, nil
}

// MaxDrawdownRule checks portfolio drawdown
type MaxDrawdownRule struct{}

func (r *MaxDrawdownRule) Name() string {
	return "max_drawdown"
}

func (r *MaxDrawdownRule) Check(ctx context.Context, params CheckParams) (*CheckResult, error) {
	limits := &RiskLimits{MaxDrawdown: 20.0} // Default 20%

	result := &CheckResult{
		RuleName: r.Name(),
	}

	// Calculate current drawdown from positions
	peakValue := params.AccountBalance // Simplified - should track actual peak
	currentValue := params.AccountBalance

	for _, pos := range params.CurrentPositions {
		unrealizedPnL := CalculateUnrealizedPnL(pos, params.Price)
		currentValue += unrealizedPnL
	}

	drawdown := 0.0
	if peakValue > 0 {
		drawdown = (peakValue - currentValue) / peakValue * 100
	}

	// Estimate impact of new order
	if params.Action == "BUY" {
		// Buying increases exposure
		projectedDrawdown := drawdown + 0.5 // Assume small increase
		if projectedDrawdown > limits.MaxDrawdown {
			result.Passed = false
			result.Severity = SeverityCritical
			result.Message = fmt.Sprintf(
				"Max drawdown limit would be exceeded: %.2f%% > %.2f%%",
				projectedDrawdown, limits.MaxDrawdown)
			result.Metadata = map[string]interface{}{
				"current_drawdown": drawdown,
				"max_drawdown":     limits.MaxDrawdown,
			}
			return result, nil
		}
	}

	result.Passed = true
	result.Severity = SeverityInfo
	result.Message = fmt.Sprintf("Drawdown check passed: %.2f%%/%.2f%%",
		drawdown, limits.MaxDrawdown)

	return result, nil
}

// DailyTradeLimitRule checks daily trade count
type DailyTradeLimitRule struct{}

func (r *DailyTradeLimitRule) Name() string {
	return "daily_trade_limit"
}

func (r *DailyTradeLimitRule) Check(ctx context.Context, params CheckParams) (*CheckResult, error) {
	limits := &RiskLimits{MaxDailyTrades: 100} // Default

	result := &CheckResult{
		RuleName: r.Name(),
	}

	// Count today's trades
	todayTrades := 0
	if params.DailyStats != nil {
		todayTrades = params.DailyStats.TotalTrades
	}

	// Count orders from today
	today := time.Now().UTC().Truncate(24 * time.Hour)
	for _, order := range params.OrderHistory {
		if order.CreatedAt.UTC().Truncate(24*time.Hour).Equal(today) {
			todayTrades++
		}
	}

	if todayTrades >= limits.MaxDailyTrades {
		result.Passed = false
		result.Severity = SeverityWarning
		result.Message = fmt.Sprintf(
			"Daily trade limit reached: %d/%d",
			todayTrades, limits.MaxDailyTrades)
		result.Metadata = map[string]interface{}{
			"today_trades": todayTrades,
			"daily_limit":  limits.MaxDailyTrades,
		}
		return result, nil
	}

	result.Passed = true
	result.Severity = SeverityInfo
	result.Message = fmt.Sprintf("Daily trade limit check passed: %d/%d",
		todayTrades, limits.MaxDailyTrades)

	return result, nil
}

// LeverageRule checks leverage limits
type LeverageRule struct{}

func (r *LeverageRule) Name() string {
	return "leverage"
}

func (r *LeverageRule) Check(ctx context.Context, params CheckParams) (*CheckResult, error) {
	limits := &RiskLimits{MaxLeverage: 3.0} // Default 3x

	result := &CheckResult{
		RuleName: r.Name(),
	}

	// Calculate current leverage
	positionValue := 0.0
	for _, pos := range params.CurrentPositions {
		positionValue += CalculatePositionValue(pos, params.Price)
	}

	// Add new order value
	newOrderValue := params.Size * params.Price
	totalExposure := positionValue + newOrderValue

	leverage := 0.0
	if params.AccountBalance > 0 {
		leverage = totalExposure / params.AccountBalance
	}

	if leverage > limits.MaxLeverage {
		result.Passed = false
		result.Severity = SeverityCritical
		result.Message = fmt.Sprintf(
			"Leverage limit exceeded: %.2fx > %.2fx",
			leverage, limits.MaxLeverage)
		result.Metadata = map[string]interface{}{
			"current_leverage": leverage,
			"max_leverage":     limits.MaxLeverage,
			"exposure":         totalExposure,
			"balance":          params.AccountBalance,
		}
		return result, nil
	}

	result.Passed = true
	result.Severity = SeverityInfo
	result.Message = fmt.Sprintf("Leverage check passed: %.2fx/%.2fx",
		leverage, limits.MaxLeverage)

	return result, nil
}

// ConcentrationRule checks for over-concentration in single asset
type ConcentrationRule struct{}

func (r *ConcentrationRule) Name() string {
	return "concentration"
}

func (r *ConcentrationRule) Check(ctx context.Context, params CheckParams) (*CheckResult, error) {
	maxConcentration := 50.0 // Default max 50% in single asset

	result := &CheckResult{
		RuleName: r.Name(),
	}

	// Calculate total portfolio value
	totalValue := params.AccountBalance
	for _, pos := range params.CurrentPositions {
		totalValue += CalculatePositionValue(pos, params.Price)
	}

	// Calculate current symbol value
	symbolValue := 0.0
	for _, pos := range params.CurrentPositions {
		if pos.Symbol == params.Symbol {
			symbolValue += CalculatePositionValue(pos, params.Price)
		}
	}

	// Add new order
	if params.Action == "BUY" {
		symbolValue += params.Size * params.Price
	}

	concentration := 0.0
	if totalValue > 0 {
		concentration = (symbolValue / totalValue) * 100
	}

	if concentration > maxConcentration {
		result.Passed = false
		result.Severity = SeverityWarning
		result.Message = fmt.Sprintf(
			"Concentration limit exceeded: %.1f%% > %.1f%% in %s",
			concentration, maxConcentration, params.Symbol)
		result.Metadata = map[string]interface{}{
			"concentration": concentration,
			"max_allowed":   maxConcentration,
			"symbol":        params.Symbol,
		}
		return result, nil
	}

	result.Passed = true
	result.Severity = SeverityInfo
	result.Message = fmt.Sprintf("Concentration check passed: %.1f%%/%.1f%% in %s",
		concentration, maxConcentration, params.Symbol)

	return result, nil
}

// VolatilityRule checks if market volatility is too high for trading
type VolatilityRule struct {
	ATRThreshold float64 // Average True Range threshold
}

func (r *VolatilityRule) Name() string {
	return "volatility"
}

func (r *VolatilityRule) Check(ctx context.Context, params CheckParams) (*CheckResult, error) {
	if r.ATRThreshold == 0 {
		r.ATRThreshold = 5.0 // Default 5%
	}

	result := &CheckResult{
		RuleName: r.Name(),
	}

	// Simplified volatility check based on recent order history price range
	// In a full implementation, fetch ATR from a market data service
	var prices []float64
	for _, order := range params.OrderHistory {
		if order.Symbol != params.Symbol {
			continue
		}
		price, err := parseFloat(order.Price)
		if err != nil || price <= 0 {
			continue
		}
		prices = append(prices, price)
	}

	if len(prices) >= 2 {
		minPrice := prices[0]
		maxPrice := prices[0]
		for _, p := range prices[1:] {
			if p < minPrice {
				minPrice = p
			}
			if p > maxPrice {
				maxPrice = p
			}
		}

		volatilityPct := 0.0
		if minPrice > 0 {
			volatilityPct = (maxPrice - minPrice) / minPrice * 100
		}

		result.Metadata = map[string]interface{}{
			"price_range_pct":   volatilityPct,
			"atr_threshold_pct": r.ATRThreshold,
			"sample_count":      len(prices),
		}

		if volatilityPct > r.ATRThreshold {
			result.Passed = false
			result.Severity = SeverityWarning
			result.Message = fmt.Sprintf(
				"High volatility detected: %.2f%% price range > %.2f%% threshold for %s",
				volatilityPct, r.ATRThreshold, params.Symbol)
			return result, nil
		}

		result.Passed = true
		result.Severity = SeverityInfo
		result.Message = fmt.Sprintf(
			"Volatility check passed: %.2f%%/%.2f%% for %s",
			volatilityPct, r.ATRThreshold, params.Symbol)
		return result, nil
	}

	// Not enough historical data to assess volatility
	result.Passed = true
	result.Severity = SeverityInfo
	result.Message = fmt.Sprintf(
		"Volatility check passed (insufficient history for %s, need >=2 price points)",
		params.Symbol)
	result.Metadata = map[string]interface{}{
		"sample_count":      len(prices),
		"atr_threshold_pct": r.ATRThreshold,
	}

	return result, nil
}

// StopLossRule checks if stop loss should be triggered
type StopLossRule struct{}

func (r *StopLossRule) Name() string {
	return "stop_loss"
}

func (r *StopLossRule) Check(ctx context.Context, params CheckParams) (*CheckResult, error) {
	limits := &RiskLimits{StopLossPercent: 5.0} // Default 5%

	result := &CheckResult{
		RuleName: r.Name(),
	}

	// Check existing positions for stop loss
	for _, pos := range params.CurrentPositions {
		if pos.Symbol != params.Symbol {
			continue
		}

		entryPrice, _ := parseFloat(pos.EntryPrice)
		if entryPrice == 0 {
			continue
		}

		// Calculate loss percentage
		lossPct := ((entryPrice - params.Price) / entryPrice) * 100

		if pos.Side == domain.PositionSideLong && lossPct > limits.StopLossPercent {
			result.Passed = false
			result.Severity = SeverityCritical
			result.Message = fmt.Sprintf(
				"Stop loss triggered: %.2f%% loss > %.2f%% limit for %s",
				lossPct, limits.StopLossPercent, params.Symbol)
			result.Metadata = map[string]interface{}{
				"position_id":  pos.ID,
				"entry_price":  entryPrice,
				"current":      params.Price,
				"loss_percent": lossPct,
			}
			return result, nil
		}
	}

	result.Passed = true
	result.Severity = SeverityInfo
	result.Message = "Stop loss check passed"

	return result, nil
}

// TradingHoursRule checks if trading is allowed during current hours
type TradingHoursRule struct {
	AllowedHours []int // Hours allowed for trading (0-23)
}

func (r *TradingHoursRule) Name() string {
	return "trading_hours"
}

func (r *TradingHoursRule) Check(ctx context.Context, params CheckParams) (*CheckResult, error) {
	if len(r.AllowedHours) == 0 {
		// Default: allow all hours
		r.AllowedHours = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23}
	}

	result := &CheckResult{
		RuleName: r.Name(),
	}

	currentHour := time.Now().Hour()
	allowed := false
	for _, h := range r.AllowedHours {
		if h == currentHour {
			allowed = true
			break
		}
	}

	if !allowed {
		result.Passed = false
		result.Severity = SeverityInfo
		result.Message = fmt.Sprintf("Trading not allowed at hour %d", currentHour)
		return result, nil
	}

	result.Passed = true
	result.Severity = SeverityInfo
	result.Message = fmt.Sprintf("Trading hours check passed (hour %d)", currentHour)

	return result, nil
}
