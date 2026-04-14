// Package pricing provides model-level pricing management
package pricing

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
)

// ModelPricing represents pricing for a specific model
type ModelPricing struct {
	ID            string    `json:"id" gorm:"primaryKey;size:64"`
	MinerID       string    `json:"miner_id" gorm:"index;size:64;not null"`
	UserID        string    `json:"user_id" gorm:"index;size:64;not null"`
	ModelID       string    `json:"model_id" gorm:"index;size:128;not null"` // e.g., "gpt-4", "claude-3-opus"
	Provider      string    `json:"provider" gorm:"size:32;not null"`         // openai, claude, gemini

	// Pricing in AIT per 1000 tokens
	InputPrice  float64 `json:"input_price" gorm:"default:0.001"`  // per 1K input tokens
	OutputPrice float64 `json:"output_price" gorm:"default:0.002"` // per 1K output tokens

	// Discount for miner earnings (e.g., 0.8 means miner gets 80% of user payment)
	MinerDiscount float64 `json:"miner_discount" gorm:"default:0.8"`

	// Official price reference (from oracle)
	OfficialInputPrice  float64 `json:"official_input_price" gorm:"default:0.01"`
	OfficialOutputPrice float64 `json:"official_output_price" gorm:"default:0.03"`

	// Status
	Status    string `json:"status" gorm:"size:16;default:'active'"` // active, inactive, suspended
	IsDefault bool   `json:"is_default" gorm:"default:false"`        // use official pricing

	// Concurrency limits
	MaxConcurrency int `json:"max_concurrency" gorm:"default:10"` // max requests per second

	// Staking requirement in AIT
	StakeAIT float64 `json:"stake_ait" gorm:"default:0"`

	// Metadata
	Description string `json:"description" gorm:"size:512"`
	Region      string `json:"region" gorm:"size:64"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name
func (ModelPricing) TableName() string {
	return "miner_model_pricing"
}

// EffectiveInputPrice returns the effective input price
func (mp *ModelPricing) EffectiveInputPrice() float64 {
	if mp.IsDefault {
		return mp.OfficialInputPrice
	}
	return mp.InputPrice
}

// EffectiveOutputPrice returns the effective output price
func (mp *ModelPricing) EffectiveOutputPrice() float64 {
	if mp.IsDefault {
		return mp.OfficialOutputPrice
	}
	return mp.OutputPrice
}

// CalculateCost calculates the cost for a request
func (mp *ModelPricing) CalculateCost(inputTokens, outputTokens int64) (userCost, minerReward float64) {
	inputCost := float64(inputTokens) / 1000 * mp.EffectiveInputPrice()
	outputCost := float64(outputTokens) / 1000 * mp.EffectiveOutputPrice()
	userCost = inputCost + outputCost

	// Miner gets discounted amount
	minerReward = userCost * mp.MinerDiscount

	return userCost, minerReward
}

// ModelPricingManager manages model-level pricing
type ModelPricingManager struct {
	db     *gorm.DB
	logger *slog.Logger
	mu     sync.RWMutex
	cache  map[string]*ModelPricing // key: userID:modelID
}

// NewModelPricingManager creates a new pricing manager
func NewModelPricingManager(db *gorm.DB, logger *slog.Logger) *ModelPricingManager {
	return &ModelPricingManager{
		db:     db,
		logger: logger,
		cache:  make(map[string]*ModelPricing),
	}
}

// SetModelPricing sets pricing for a model
func (pm *ModelPricingManager) SetModelPricing(ctx context.Context, userID, minerID string, pricing *ModelPricing) error {
	pricing.UserID = userID
	pricing.MinerID = minerID
	pricing.UpdatedAt = time.Now()

	if pricing.ID == "" {
		pricing.ID = generatePricingID()
		pricing.CreatedAt = time.Now()
		if err := pm.db.Create(pricing).Error; err != nil {
			return fmt.Errorf("create pricing: %w", err)
		}
	} else {
		if err := pm.db.Save(pricing).Error; err != nil {
			return fmt.Errorf("update pricing: %w", err)
		}
	}

	// Update cache
	pm.mu.Lock()
	key := pm.cacheKey(userID, pricing.ModelID)
	pm.cache[key] = pricing
	pm.mu.Unlock()

	pm.logger.Info("model pricing set",
		"user_id", userID,
		"model", pricing.ModelID,
		"input_price", pricing.InputPrice,
		"output_price", pricing.OutputPrice,
		"miner_discount", pricing.MinerDiscount,
	)

	return nil
}

// GetModelPricing gets pricing for a model
func (pm *ModelPricingManager) GetModelPricing(ctx context.Context, userID, modelID string) (*ModelPricing, error) {
	// Check cache
	pm.mu.RLock()
	key := pm.cacheKey(userID, modelID)
	if pricing, ok := pm.cache[key]; ok {
		pm.mu.RUnlock()
		return pricing, nil
	}
	pm.mu.RUnlock()

	// Load from database
	var pricing ModelPricing
	if err := pm.db.Where("user_id = ? AND model_id = ?", userID, modelID).First(&pricing).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Return default pricing
			return pm.GetDefaultPricing(userID, modelID), nil
		}
		return nil, err
	}

	// Update cache
	pm.mu.Lock()
	pm.cache[key] = &pricing
	pm.mu.Unlock()

	return &pricing, nil
}

// GetUserPricing gets all pricing for a user
func (pm *ModelPricingManager) GetUserPricing(ctx context.Context, userID string) ([]*ModelPricing, error) {
	var pricing []*ModelPricing
	if err := pm.db.Where("user_id = ?", userID).Find(&pricing).Error; err != nil {
		return nil, err
	}
	return pricing, nil
}

// GetAvailableModels gets all available models with pricing for a user
func (pm *ModelPricingManager) GetAvailableModels(ctx context.Context, userID string) ([]*ModelPricing, error) {
	var pricing []*ModelPricing
	if err := pm.db.Where("user_id = ? AND status = ?", userID, "active").Find(&pricing).Error; err != nil {
		return nil, err
	}
	return pricing, nil
}

// CalculateRequestCost calculates cost for a request
func (pm *ModelPricingManager) CalculateRequestCost(ctx context.Context, userID, modelID string, inputTokens, outputTokens int64) (*CostBreakdown, error) {
	pricing, err := pm.GetModelPricing(ctx, userID, modelID)
	if err != nil {
		return nil, err
	}

	userCost, minerReward := pricing.CalculateCost(inputTokens, outputTokens)
	platformFee := userCost - minerReward

	return &CostBreakdown{
		UserID:        userID,
		ModelID:       modelID,
		InputTokens:   inputTokens,
		OutputTokens:  outputTokens,
		InputPrice:    pricing.EffectiveInputPrice(),
		OutputPrice:   pricing.EffectiveOutputPrice(),
		UserCost:      userCost,
		MinerReward:   minerReward,
		PlatformFee:   platformFee,
		MinerDiscount: pricing.MinerDiscount,
	}, nil
}

// CostBreakdown represents detailed cost calculation
type CostBreakdown struct {
	UserID        string  `json:"user_id"`
	ModelID       string  `json:"model_id"`
	InputTokens   int64   `json:"input_tokens"`
	OutputTokens  int64   `json:"output_tokens"`
	InputPrice    float64 `json:"input_price"`
	OutputPrice   float64 `json:"output_price"`
	UserCost      float64 `json:"user_cost"`      // What user pays
	MinerReward   float64 `json:"miner_reward"`   // What miner earns (after discount)
	PlatformFee   float64 `json:"platform_fee"`   // Platform keeps
	MinerDiscount float64 `json:"miner_discount"` // Discount rate
}

// DeleteModelPricing deletes pricing for a model
func (pm *ModelPricingManager) DeleteModelPricing(ctx context.Context, userID, modelID string) error {
	if err := pm.db.Where("user_id = ? AND model_id = ?", userID, modelID).Delete(&ModelPricing{}).Error; err != nil {
		return err
	}

	// Remove from cache
	pm.mu.Lock()
	delete(pm.cache, pm.cacheKey(userID, modelID))
	pm.mu.Unlock()

	return nil
}

// UpdateOfficialPrices updates official prices from oracle
func (pm *ModelPricingManager) UpdateOfficialPrices(ctx context.Context, modelID string, inputPrice, outputPrice float64) error {
	return pm.db.Model(&ModelPricing{}).
		Where("model_id = ?", modelID).
		Updates(map[string]interface{}{
			"official_input_price":  inputPrice,
			"official_output_price": outputPrice,
			"updated_at":            time.Now(),
		}).Error
}

// GetDefaultPricing returns default pricing for a model
func (pm *ModelPricingManager) GetDefaultPricing(userID, modelID string) *ModelPricing {
	// Default pricing based on model type
	inputPrice := 0.001
	outputPrice := 0.002
	minerDiscount := 0.8

	switch {
	case contains(modelID, "gpt-4"):
		inputPrice = 0.03
		outputPrice = 0.06
	case contains(modelID, "gpt-3.5"):
		inputPrice = 0.0015
		outputPrice = 0.002
	case contains(modelID, "claude-3-opus"):
		inputPrice = 0.015
		outputPrice = 0.075
	case contains(modelID, "claude-3-sonnet"):
		inputPrice = 0.003
		outputPrice = 0.015
	case contains(modelID, "claude-3-haiku"):
		inputPrice = 0.00025
		outputPrice = 0.00125
	}

	return &ModelPricing{
		UserID:        userID,
		ModelID:       modelID,
		InputPrice:    inputPrice,
		OutputPrice:   outputPrice,
		MinerDiscount: minerDiscount,
		IsDefault:     true,
		Status:        "active",
	}
}

// cacheKey generates cache key
func (pm *ModelPricingManager) cacheKey(userID, modelID string) string {
	return fmt.Sprintf("%s:%s", userID, modelID)
}

func generatePricingID() string {
	return fmt.Sprintf("price_%d", time.Now().UnixNano())
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
