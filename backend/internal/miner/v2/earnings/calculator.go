// Package earnings provides earnings calculation for miner v2
package earnings

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Calculator calculates earnings for miners
type Calculator struct {
	db     *gorm.DB
	config *CalculatorConfig
}

// CalculatorConfig holds calculator configuration
type CalculatorConfig struct {
	PlatformFeePercent float64 // Platform fee percentage (e.g., 20 for 20%)
	MinPayoutAmount    int64   // Minimum payout amount in AIT
}

// DefaultCalculatorConfig returns default calculator configuration
func DefaultCalculatorConfig() *CalculatorConfig {
	return &CalculatorConfig{
		PlatformFeePercent: 20.0,
		MinPayoutAmount:    1000, // 1000 AIT
	}
}

// NewCalculator creates a new earnings calculator
func NewCalculator(db *gorm.DB, config *CalculatorConfig) *Calculator {
	if config == nil {
		config = DefaultCalculatorConfig()
	}
	return &Calculator{db: db, config: config}
}

// UsageRecord represents a usage record for earnings calculation
type UsageRecord struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	MinerID      string    `json:"miner_id" gorm:"index;not null"`
	AccountID    string    `json:"account_id" gorm:"index"`
	DeploymentID string    `json:"deployment_id" gorm:"index"`

	// Usage details
	Model        string    `json:"model"`
	InputTokens  int64     `json:"input_tokens"`
	OutputTokens int64     `json:"output_tokens"`
	TotalTokens  int64     `json:"total_tokens"`

	// Pricing
	InputPrice   float64   `json:"input_price"`  // Price per 1K tokens
	OutputPrice  float64   `json:"output_price"` // Price per 1K tokens
	TotalCost    float64   `json:"total_cost"`   // Total cost in USD

	// Earnings
	MinerEarnings  int64     `json:"miner_earnings"`  // AIT tokens
	PlatformFee    int64     `json:"platform_fee"`    // AIT tokens

	// Timestamps
	CreatedAt    time.Time `json:"created_at"`
}

// CalculateEarnings calculates earnings from usage
func (c *Calculator) CalculateEarnings(ctx context.Context, minerID string, usage *UsageInput) (*EarningsResult, error) {
	// Validate input
	if usage.InputTokens < 0 || usage.OutputTokens < 0 {
		return nil, errors.New("token counts cannot be negative")
	}

	// Get pricing
	inputPrice, outputPrice, err := c.getPricing(usage.Model)
	if err != nil {
		return nil, err
	}

	// Calculate costs
	inputCost := float64(usage.InputTokens) * inputPrice / 1000.0
	outputCost := float64(usage.OutputTokens) * outputPrice / 1000.0
	totalCost := inputCost + outputCost

	// Convert to AIT (assume 1 USD = 100 AIT for this example)
	aitRate := 100.0
	totalAIT := int64(totalCost * aitRate)

	// Calculate platform fee
	platformFee := int64(float64(totalAIT) * c.config.PlatformFeePercent / 100.0)
	minerEarnings := totalAIT - platformFee

	result := &EarningsResult{
		MinerID:       minerID,
		Model:         usage.Model,
		InputTokens:   usage.InputTokens,
		OutputTokens:  usage.OutputTokens,
		TotalTokens:   usage.InputTokens + usage.OutputTokens,
		InputCost:     inputCost,
		OutputCost:    outputCost,
		TotalCost:     totalCost,
		MinerEarnings: minerEarnings,
		PlatformFee:   platformFee,
		AITRate:       aitRate,
	}

	return result, nil
}

// RecordUsage records usage and creates earnings
func (c *Calculator) RecordUsage(ctx context.Context, record *UsageRecord) error {
	if record.ID == "" {
		record.ID = generateUsageID()
	}
	record.CreatedAt = time.Now()

	return c.db.Create(record).Error
}

// GetUsageHistory returns usage history for a miner
func (c *Calculator) GetUsageHistory(minerID string, start, end time.Time, limit int) ([]UsageRecord, error) {
	var records []UsageRecord
	query := c.db.Where("miner_id = ?", minerID)

	if !start.IsZero() {
		query = query.Where("created_at >= ?", start)
	}
	if !end.IsZero() {
		query = query.Where("created_at <= ?", end)
	}

	err := query.Order("created_at DESC").Limit(limit).Find(&records).Error
	if err != nil {
		return nil, err
	}

	return records, nil
}

// GetTotalEarnings returns total earnings for a miner
func (c *Calculator) GetTotalEarnings(minerID string) (int64, error) {
	var total int64
	err := c.db.Model(&UsageRecord{}).
		Where("miner_id = ?", minerID).
		Select("COALESCE(SUM(miner_earnings), 0)").
		Scan(&total).Error
	return total, err
}

// GetEarningsByModel returns earnings grouped by model
func (c *Calculator) GetEarningsByModel(minerID string) (map[string]int64, error) {
	var results []struct {
		Model   string
		Earnings int64
	}

	err := c.db.Model(&UsageRecord{}).
		Where("miner_id = ?", minerID).
		Select("model, SUM(miner_earnings) as earnings").
		Group("model").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	earnings := make(map[string]int64)
	for _, r := range results {
		earnings[r.Model] = r.Earnings
	}

	return earnings, nil
}

// getPricing gets pricing for a model
func (c *Calculator) getPricing(model string) (inputPrice, outputPrice float64, err error) {
	// Try to get from database first (miner_model_pricing table)
	if c.db != nil {
		var record struct {
			InputPrice  float64
			OutputPrice float64
		}
		res := c.db.Raw(`
			SELECT input_price, output_price
			FROM miner_model_pricing
			WHERE model_id = ? AND status = 'active'
			ORDER BY is_default DESC, updated_at DESC
			LIMIT 1
		`, model).Scan(&record)
		if res.Error == nil && res.RowsAffected > 0 && record.InputPrice > 0 {
			return record.InputPrice, record.OutputPrice, nil
		}
	}

	// Fallback to built-in official prices (per 1K tokens in USD)
	prices := map[string]struct {
		Input  float64
		Output float64
	}{
		"gpt-4":                   {Input: 30.0, Output: 60.0},
		"gpt-4-turbo":             {Input: 10.0, Output: 30.0},
		"gpt-4o":                  {Input: 2.5, Output: 10.0},
		"gpt-4o-mini":             {Input: 0.15, Output: 0.6},
		"gpt-3.5-turbo":           {Input: 0.5, Output: 1.5},
		"claude-3-opus":           {Input: 15.0, Output: 75.0},
		"claude-3-sonnet":         {Input: 3.0, Output: 15.0},
		"claude-3-5-sonnet":       {Input: 3.0, Output: 15.0},
		"claude-3-haiku":          {Input: 0.25, Output: 1.25},
		"gemini-pro":              {Input: 0.5, Output: 1.5},
		"gemini-1.5-pro":          {Input: 3.5, Output: 10.5},
		"gemini-1.5-flash":        {Input: 0.35, Output: 1.05},
		"text-embedding-3-small":  {Input: 0.02, Output: 0.02},
		"text-embedding-3-large":  {Input: 0.13, Output: 0.13},
		"text-embedding-ada-002":  {Input: 0.10, Output: 0.10},
		"kimi-k2.5":               {Input: 1.0, Output: 3.0},
		"deepseek-v3":             {Input: 0.14, Output: 0.28},
		"deepseek-r1":             {Input: 0.55, Output: 2.19},
		"qwen-3.5-122b":           {Input: 1.6, Output: 3.2},
		"glm-4.7":                 {Input: 0.5, Output: 1.5},
	}

	if p, ok := prices[model]; ok {
		return p.Input, p.Output, nil
	}

	// Try prefix matching for unknown variants
	for key, p := range prices {
		if len(model) > len(key) && model[:len(key)] == key {
			return p.Input, p.Output, nil
		}
	}

	// Default pricing
	return 10.0, 20.0, nil
}

// UsageInput represents input for usage calculation
type UsageInput struct {
	Model        string
	InputTokens  int64
	OutputTokens int64
}

// EarningsResult represents the result of earnings calculation
type EarningsResult struct {
	MinerID       string  `json:"miner_id"`
	Model         string  `json:"model"`
	InputTokens   int64   `json:"input_tokens"`
	OutputTokens  int64   `json:"output_tokens"`
	TotalTokens   int64   `json:"total_tokens"`
	InputCost     float64 `json:"input_cost"`
	OutputCost    float64 `json:"output_cost"`
	TotalCost     float64 `json:"total_cost"`
	MinerEarnings int64   `json:"miner_earnings"`
	PlatformFee   int64   `json:"platform_fee"`
	AITRate       float64 `json:"ait_rate"`
}

// DailyEarnings represents earnings for a day
type DailyEarnings struct {
	Date     time.Time `json:"date"`
	Earnings int64     `json:"earnings"`
	Usage    int64     `json:"usage"`
}

// GetDailyEarnings returns daily earnings for a date range
func (c *Calculator) GetDailyEarnings(minerID string, start, end time.Time) ([]DailyEarnings, error) {
	var results []struct {
		Date     time.Time
		Earnings int64
		Usage    int64
	}

	err := c.db.Raw(`
		SELECT
			DATE(created_at) as date,
			SUM(miner_earnings) as earnings,
			SUM(total_tokens) as usage
		FROM usage_records
		WHERE miner_id = ? AND created_at BETWEEN ? AND ?
		GROUP BY DATE(created_at)
		ORDER BY date DESC
	`, minerID, start, end).Scan(&results).Error

	if err != nil {
		return nil, err
	}

	daily := make([]DailyEarnings, len(results))
	for i, r := range results {
		daily[i] = DailyEarnings{
			Date:     r.Date,
			Earnings: r.Earnings,
			Usage:    r.Usage,
		}
	}

	return daily, nil
}

// generateUsageID generates a unique usage ID
func generateUsageID() string {
	return fmt.Sprintf("usage-%d-%s", time.Now().Unix(), randomHex(8))
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
