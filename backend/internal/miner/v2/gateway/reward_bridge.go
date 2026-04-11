// Package gateway provides integration between gateway usage and reward system
package gateway

import (
	"context"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/miner/v2/reward"
)

// RewardBridge connects gateway usage tracking with reward calculation
type RewardBridge struct {
	usageTracker  *UsageTracker
	rewardService *reward.Service
	logger        *slog.Logger
}

// NewRewardBridge creates a new reward bridge
func NewRewardBridge(usage *UsageTracker, reward *reward.Service, logger *slog.Logger) *RewardBridge {
	return &RewardBridge{
		usageTracker:  usage,
		rewardService: reward,
		logger:        logger,
	}
}

// ProcessUsage processes usage and calculates rewards
func (b *RewardBridge) ProcessUsage(ctx context.Context, record *UsageRecord) error {
	// Calculate cost based on official pricing
	cost := b.calculateCost(record.Model, record.TotalTokens)

	// Update record with calculated cost
	record.Cost = cost

	// Record the usage
	if err := b.usageTracker.RecordUsage(ctx, record); err != nil {
		return err
	}

	// Calculate reward (80% to miner, 20% platform fee)
	reward, platformFee, err := b.rewardService.CalculateReward(ctx, record.MinerID, &reward.ModelUsage{
		Model:  record.Model,
		Tokens: record.TotalTokens,
	})
	if err != nil {
		b.logger.Error("failed to calculate reward", "error", err)
		return err
	}

	// Issue reward with 30-day lock
	if reward > 0 {
		if err := b.rewardService.IssueReward(ctx, record.MinerID, reward); err != nil {
			b.logger.Error("failed to issue reward", "error", err)
			return err
		}
	}

	b.logger.Info("usage processed and reward issued",
		"miner_id", record.MinerID,
		"model", record.Model,
		"tokens", record.TotalTokens,
		"cost", cost,
		"reward", reward,
		"platform_fee", platformFee,
	)

	return nil
}

// calculateCost calculates the cost for a model usage
func (b *RewardBridge) calculateCost(model string, tokens int64) int64 {
	// Official pricing (per 1M tokens)
	prices := map[string]float64{
		"gpt-4":           30.0,
		"gpt-4-turbo":     10.0,
		"gpt-3.5-turbo":   2.0,
		"claude-3-opus":   15.0,
		"claude-3-sonnet": 3.0,
		"claude-3-haiku":  0.25,
		"gemini-pro":      1.25,
		"gemini-ultra":    10.0,
	}

	price, ok := prices[model]
	if !ok {
		price = 10.0 // default price
	}

	// Calculate cost in cents
	cost := int64(price * float64(tokens) / 1_000_000 * 100)
	return cost
}

// StartRewardProcessing starts a background job to process pending usage
func (b *RewardBridge) StartRewardProcessing(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			// Process any pending rewards (e.g., unlock expired locks)
			if err := b.rewardService.UnlockExpiredRewards(); err != nil {
				b.logger.Error("failed to unlock expired rewards", "error", err)
			}
		}
	}()
}
