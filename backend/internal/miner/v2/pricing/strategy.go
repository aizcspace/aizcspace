// Package pricing provides pricing strategy and calculation for miner v2
package pricing

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// Engine provides pricing calculations
type Engine struct {
	db *gorm.DB
}

// Strategy represents a miner's pricing strategy
type Strategy struct {
	ID            string    `json:"id" gorm:"primaryKey"`
	AccountID     string    `json:"account_id" gorm:"index"`
	BaseDiscount  float64   `json:"base_discount" gorm:"not null"` // 0.01-0.99
	IsActive      bool      `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Timeslot represents a time-based price discount
type Timeslot struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	StrategyID string    `json:"strategy_id" gorm:"index;not null"`
	StartHour  int       `json:"start_hour" gorm:"not null"`  // 0-23
	EndHour    int       `json:"end_hour" gorm:"not null"`    // 1-24
	Discount   float64   `json:"discount" gorm:"not null"`    // 0.01-0.99
}

// GetDiscount returns the base discount for the strategy.
// For time-based discounts, use Engine.GetEffectiveDiscount.
func (s *Strategy) GetDiscount(hour int) float64 {
	if s == nil {
		return 1.0
	}
	return s.BaseDiscount
}

// GetEffectiveDiscount returns the effective discount for a strategy at a given hour,
// checking the database for any active timeslots that may provide a better discount.
func (e *Engine) GetEffectiveDiscount(strategyID string, hour int) float64 {
	var strategy Strategy
	if err := e.db.Where("id = ?", strategyID).First(&strategy).Error; err != nil {
		return 0.80
	}

	discount := strategy.BaseDiscount

	// Check timeslots for time-based discount
	var slots []Timeslot
	if err := e.db.Where("strategy_id = ? AND start_hour <= ? AND end_hour > ?", strategyID, hour, hour).Find(&slots).Error; err == nil {
		for _, slot := range slots {
			if slot.Discount < discount {
				discount = slot.Discount
			}
		}
	}

	return discount
}

// NewEngine creates a new pricing engine
func NewEngine(db *gorm.DB) *Engine {
	return &Engine{db: db}
}

// GetStrategy returns pricing strategy for a miner/account
func (e *Engine) GetStrategy(minerID string) (*Strategy, error) {
	var strategy Strategy
	err := e.db.Where("account_id = ? AND is_active = ?", minerID, true).First(&strategy).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("no active strategy found")
		}
		return nil, err
	}
	return &strategy, nil
}

// UpdateStrategy updates the base discount for a strategy
func (e *Engine) UpdateStrategy(accountID string, baseDiscount float64) error {
	if baseDiscount < 0.01 || baseDiscount > 0.99 {
		return errors.New("discount must be between 0.01 and 0.99")
	}

	result := e.db.Model(&Strategy{}).
		Where("account_id = ?", accountID).
		Update("base_discount", baseDiscount)

	if result.RowsAffected == 0 {
		// Create new strategy
		strategy := &Strategy{
			ID:           generateID(),
			AccountID:    accountID,
			BaseDiscount: baseDiscount,
			IsActive:     true,
		}
		return e.db.Create(strategy).Error
	}

	return nil
}

// AddTimeslot adds a time slot to a strategy
func (e *Engine) AddTimeslot(slot *Timeslot) error {
	if slot.StartHour < 0 || slot.StartHour >= 24 {
		return errors.New("start_hour must be between 0 and 23")
	}
	if slot.EndHour <= slot.StartHour || slot.EndHour > 24 {
		return errors.New("end_hour must be between start_hour+1 and 24")
	}
	if slot.Discount < 0.01 || slot.Discount > 0.99 {
		return errors.New("discount must be between 0.01 and 0.99")
	}

	slot.ID = 0 // Let GORM auto-generate
	return e.db.Create(slot).Error
}

// CalculatePrice calculates the final price for a model
func (e *Engine) CalculatePrice(ctx context.Context, model string, tokens int64) (cost int64, err error) {
	// Try to get official price from database first
	var mp ModelPricing
	if err := e.db.Where("model_id = ? AND is_default = ?", model, true).First(&mp).Error; err == nil {
		if mp.OfficialInputPrice > 0 {
			cost = int64(mp.OfficialInputPrice * float64(tokens) / 1_000_000)
			return cost, nil
		}
	}

	// Fallback to built-in official prices
	officialPrice := getOfficialPrice(model)

	// Calculate cost per 1M tokens
	cost = int64(officialPrice * float64(tokens) / 1_000_000)

	return cost, nil
}

// GetPrice returns the official price for a model (satisfies reward.OracleService).
func (e *Engine) GetPrice(model string) (float64, error) {
	return getOfficialPrice(model), nil
}

// getOfficialPrice returns the official price for a model (per 1M tokens in USD)
func getOfficialPrice(model string) float64 {
	prices := map[string]float64{
		"gpt-4":                   30.0,
		"gpt-4-turbo":             10.0,
		"gpt-4o":                  2.5,
		"gpt-4o-mini":             0.15,
		"gpt-3.5-turbo":           2.0,
		"claude-3-opus":           15.0,
		"claude-3-sonnet":         3.0,
		"claude-3-5-sonnet":       3.0,
		"claude-3-haiku":          0.25,
		"gemini-pro":              1.25,
		"gemini-1.5-pro":          3.5,
		"gemini-1.5-flash":        0.35,
		"text-embedding-3-small":  0.02,
		"text-embedding-3-large":  0.13,
		"text-embedding-ada-002":  0.10,
		"kimi-k2.5":               1.0,
		"deepseek-v3":             0.14,
		"deepseek-r1":             0.55,
		"qwen-3.5-122b":           1.6,
		"glm-4.7":                 0.5,
	}

	if price, ok := prices[model]; ok {
		return price
	}

	// Prefix matching for variants
	for key, price := range prices {
		if len(model) > len(key) && model[:len(key)] == key {
			return price
		}
	}

	return 10.0 // default
}

// Calculator provides price calculation utilities
type Calculator struct {
	strategy *Strategy
}

// NewCalculator creates a new calculator
func NewCalculator(strategy *Strategy) *Calculator {
	return &Calculator{strategy: strategy}
}

// CalculateCost calculates the cost for a request
func (c *Calculator) CalculateCost(officialPrice float64, tokens int64, hour int) float64 {
	// Apply base discount
	discount := 1.0
	if c.strategy != nil {
		discount = c.strategy.GetDiscount(hour)
	}
	finalPrice := officialPrice * discount

	// Calculate cost
	cost := finalPrice * float64(tokens) / 1_000_000

	return cost
}

func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
