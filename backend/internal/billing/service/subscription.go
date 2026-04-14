// Package service provides subscription business logic
package service

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"gaas-platform/backend/internal/billing/repository"

	"github.com/google/uuid"
)

// PODTier represents the tier of POD configuration
type PODTier string

const (
	PODTierBasic    PODTier = "basic"    // 2核4G50G - $0.5/小时
	PODTierStandard PODTier = "standard" // 4核8G100G - $1.0/小时
	PODTierAdvanced PODTier = "advanced" // 8核16G200G - $2.0/小时
	PODTierGPU      PODTier = "gpu"      // 4核8G100G+V100 - $5.0/小时
)

// SubscriptionStatus represents the status of a subscription
type SubscriptionStatus string

const (
	SubscriptionStatusActive    SubscriptionStatus = "active"
	SubscriptionStatusPending   SubscriptionStatus = "pending"
	SubscriptionStatusExpired   SubscriptionStatus = "expired"
	SubscriptionStatusCancelled SubscriptionStatus = "cancelled"
	SubscriptionStatusSuspended SubscriptionStatus = "suspended"
)

// Subscription represents a workbench subscription
type Subscription struct {
	ID               string             `json:"id" db:"id"`
	UserID           string             `json:"user_id" db:"user_id"`
	ProjectID        string             `json:"project_id" db:"project_id"`
	WorkbenchType    string             `json:"workbench_type" db:"workbench_type"`
	PODTier          PODTier            `json:"pod_tier" db:"pod_tier"`
	Status           SubscriptionStatus `json:"status" db:"status"`
	StakedAmount     float64            `json:"staked_amount" db:"staked_amount"`     // AIZC质押数量
	StakedUSDValue   float64            `json:"staked_usd_value" db:"staked_usd_value"` // 质押的美元价值
	MonthlyFee       float64            `json:"monthly_fee" db:"monthly_fee"`         // 月订阅费(AIZC)
	BillingCycle     string             `json:"billing_cycle" db:"billing_cycle"`     // monthly/yearly
	CurrentPeriodEnd time.Time          `json:"current_period_end" db:"current_period_end"`
	CreatedAt        time.Time          `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at" db:"updated_at"`
}

// PODConfig represents POD configuration for each tier
type PODConfig struct {
	Tier      PODTier `json:"tier"`
	CPU       int     `json:"cpu"`
	Memory    int     `json:"memory"`    // GB
	Storage   int     `json:"storage"`   // GB
	GPU       string  `json:"gpu"`       // GPU型号或空
	PriceUSD  float64 `json:"price_usd"` // 每小时美元价格
}

// SubscriptionService provides subscription management
type SubscriptionService struct {
	repo          repository.BillingRepository
	pricingSvc    *PricingService
	subscriptions map[string]*Subscription // in-memory store by ID
	mu            sync.RWMutex
}

// PricingService handles pricing calculations
type PricingService struct {
	// Exchange rate service
	aizcToUSDRate float64
}

// NewPricingService creates a new pricing service
func NewPricingService() *PricingService {
	rate := 1.0 // 1 AIZC = 1 USD default
	if envRate := os.Getenv("AIZC_TO_USD_RATE"); envRate != "" {
		if parsed, err := strconv.ParseFloat(envRate, 64); err == nil && parsed > 0 {
			rate = parsed
		}
	}
	return &PricingService{
		aizcToUSDRate: rate,
	}
}

// GetPODConfigs returns all available POD configurations
func (s *PricingService) GetPODConfigs() []PODConfig {
	return []PODConfig{
		{Tier: PODTierBasic, CPU: 2, Memory: 4, Storage: 50, GPU: "", PriceUSD: 0.5},
		{Tier: PODTierStandard, CPU: 4, Memory: 8, Storage: 100, GPU: "", PriceUSD: 1.0},
		{Tier: PODTierAdvanced, CPU: 8, Memory: 16, Storage: 200, GPU: "", PriceUSD: 2.0},
		{Tier: PODTierGPU, CPU: 4, Memory: 8, Storage: 100, GPU: "V100", PriceUSD: 5.0},
	}
}

// GetPODConfig returns POD config by tier
func (s *PricingService) GetPODConfig(tier PODTier) (*PODConfig, error) {
	configs := s.GetPODConfigs()
	for _, c := range configs {
		if c.Tier == tier {
			return &c, nil
		}
	}
	return nil, fmt.Errorf("invalid POD tier: %s", tier)
}

// CalculateMonthlyFee calculates monthly subscription fee in AIZC
func (s *PricingService) CalculateMonthlyFee(tier PODTier) (float64, error) {
	config, err := s.GetPODConfig(tier)
	if err != nil {
		return 0, err
	}
	// Monthly fee = hourly price * 24 hours * 30 days
	monthlyUSD := config.PriceUSD * 24 * 30
	// Convert to AIZC
	monthlyAIZC := monthlyUSD / s.aizcToUSDRate
	return monthlyAIZC, nil
}

// CalculateRequiredStake calculates required AIZC stake amount
func (s *PricingService) CalculateRequiredStake() (float64, error) {
	// Required stake = 100 USD worth of AIZC
	requiredUSD := 100.0
	requiredAIZC := requiredUSD / s.aizcToUSDRate
	return requiredAIZC, nil
}

// NewSubscriptionService creates a new subscription service
func NewSubscriptionService(repo repository.BillingRepository) *SubscriptionService {
	return &SubscriptionService{
		repo:          repo,
		pricingSvc:    NewPricingService(),
		subscriptions: make(map[string]*Subscription),
	}
}

// CreateSubscriptionRequest represents a request to create subscription
type CreateSubscriptionRequest struct {
	UserID        string  `json:"user_id" binding:"required"`
	ProjectID     string  `json:"project_id" binding:"required"`
	WorkbenchType string  `json:"workbench_type" binding:"required"`
	PODTier       PODTier `json:"pod_tier" binding:"required"`
	BillingCycle  string  `json:"billing_cycle" binding:"required,oneof=monthly yearly"`
}

// CreateSubscription creates a new workbench subscription
func (s *SubscriptionService) CreateSubscription(ctx context.Context, req *CreateSubscriptionRequest) (*Subscription, error) {
	// Calculate fees
	monthlyFee, err := s.pricingSvc.CalculateMonthlyFee(req.PODTier)
	if err != nil {
		return nil, err
	}

	requiredStake, err := s.pricingSvc.CalculateRequiredStake()
	if err != nil {
		return nil, err
	}

	// Adjust for yearly billing (10% discount)
	if req.BillingCycle == "yearly" {
		monthlyFee = monthlyFee * 12 * 0.9 / 12
	}

	sub := &Subscription{
		ID:               uuid.New().String(),
		UserID:           req.UserID,
		ProjectID:        req.ProjectID,
		WorkbenchType:    req.WorkbenchType,
		PODTier:          req.PODTier,
		Status:           SubscriptionStatusPending,
		StakedAmount:     0, // Will be set after staking
		StakedUSDValue:   0,
		MonthlyFee:       monthlyFee,
		BillingCycle:     req.BillingCycle,
		CurrentPeriodEnd: time.Now().Add(30 * 24 * time.Hour),
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	s.mu.Lock()
	s.subscriptions[sub.ID] = sub
	s.mu.Unlock()

	_ = requiredStake

	return sub, nil
}

// StakeForSubscription stakes AIZC for a subscription
func (s *SubscriptionService) StakeForSubscription(ctx context.Context, subscriptionID string, amount float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sub, ok := s.subscriptions[subscriptionID]
	if !ok {
		return fmt.Errorf("subscription not found")
	}

	requiredStake, err := s.pricingSvc.CalculateRequiredStake()
	if err != nil {
		return err
	}

	if amount < requiredStake {
		return fmt.Errorf("stake amount %.2f AIZC is below required %.2f AIZC", amount, requiredStake)
	}

	sub.StakedAmount = amount
	sub.StakedUSDValue = amount * s.pricingSvc.aizcToUSDRate
	sub.Status = SubscriptionStatusActive
	sub.UpdatedAt = time.Now()

	return nil
}

// RenewSubscription renews a subscription
func (s *SubscriptionService) RenewSubscription(ctx context.Context, subscriptionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sub, ok := s.subscriptions[subscriptionID]
	if !ok {
		return fmt.Errorf("subscription not found")
	}

	if sub.Status != SubscriptionStatusActive {
		return fmt.Errorf("subscription is not active")
	}

	// Extend period by 30 days
	sub.CurrentPeriodEnd = sub.CurrentPeriodEnd.Add(30 * 24 * time.Hour)
	sub.UpdatedAt = time.Now()

	return nil
}

// CancelSubscription cancels a subscription
func (s *SubscriptionService) CancelSubscription(ctx context.Context, subscriptionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sub, ok := s.subscriptions[subscriptionID]
	if !ok {
		return fmt.Errorf("subscription not found")
	}

	sub.Status = SubscriptionStatusCancelled
	sub.StakedAmount = 0
	sub.StakedUSDValue = 0
	sub.UpdatedAt = time.Now()

	return nil
}

// UpgradeSubscription upgrades subscription to a higher tier
func (s *SubscriptionService) UpgradeSubscription(ctx context.Context, subscriptionID string, newTier PODTier) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sub, ok := s.subscriptions[subscriptionID]
	if !ok {
		return fmt.Errorf("subscription not found")
	}

	if sub.PODTier == newTier {
		return fmt.Errorf("new tier is the same as current tier")
	}

	newFee, err := s.pricingSvc.CalculateMonthlyFee(newTier)
	if err != nil {
		return err
	}

	if sub.BillingCycle == "yearly" {
		newFee = newFee * 12 * 0.9 / 12
	}

	if newFee < sub.MonthlyFee {
		return fmt.Errorf("downgrades are not supported via upgrade")
	}

	sub.PODTier = newTier
	sub.MonthlyFee = newFee
	sub.UpdatedAt = time.Now()

	return nil
}

// GetSubscription retrieves a subscription by ID
func (s *SubscriptionService) GetSubscription(ctx context.Context, subscriptionID string) (*Subscription, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sub, ok := s.subscriptions[subscriptionID]
	if !ok {
		return nil, fmt.Errorf("subscription not found")
	}
	return sub, nil
}

// ListUserSubscriptions lists all subscriptions for a user
func (s *SubscriptionService) ListUserSubscriptions(ctx context.Context, userID string) ([]*Subscription, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*Subscription
	for _, sub := range s.subscriptions {
		if sub.UserID == userID {
			result = append(result, sub)
		}
	}
	return result, nil
}

// CheckStakingRatio checks if staking ratio is healthy
func (s *SubscriptionService) CheckStakingRatio(subscription *Subscription) (ratio float64, isHealthy bool) {
	if subscription.StakedUSDValue == 0 {
		return 0, false
	}
	// Calculate current staking ratio
	// This would check current AIZC price vs staked amount
	return 100.0, true // Placeholder
}

// AutoRenewal processes auto-renewal for expiring subscriptions
func (s *SubscriptionService) AutoRenewal(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	window := now.Add(7 * 24 * time.Hour)

	for _, sub := range s.subscriptions {
		if sub.Status != SubscriptionStatusActive {
			continue
		}

		// Check if subscription expires within the next 7 days
		if sub.CurrentPeriodEnd.After(window) || sub.CurrentPeriodEnd.Before(now) {
			continue
		}

		// Attempt renewal by extending the period
		sub.CurrentPeriodEnd = sub.CurrentPeriodEnd.Add(30 * 24 * time.Hour)
		sub.UpdatedAt = now
	}

	return nil
}
