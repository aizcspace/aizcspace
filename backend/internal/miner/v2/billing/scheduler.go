// Package billing provides subscription billing and auto-deduction for miner v2
package billing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
)

// SubscriptionStatus represents the status of a subscription
type SubscriptionStatus string

const (
	SubscriptionActive    SubscriptionStatus = "active"
	SubscriptionSuspended SubscriptionStatus = "suspended"
	SubscriptionCancelled SubscriptionStatus = "cancelled"
	SubscriptionExpired   SubscriptionStatus = "expired"
)

// DeductionStatus represents the status of a deduction
type DeductionStatus string

const (
	DeductionPending   DeductionStatus = "pending"
	DeductionSuccess   DeductionStatus = "success"
	DeductionFailed    DeductionStatus = "failed"
	DeductionRetrying  DeductionStatus = "retrying"
)

// PodResources represents pod resource configuration
type PodResources struct {
	CPU     int `json:"cpu" gorm:"default:2"`           // CPU cores
	Memory  int `json:"memory" gorm:"default:4"`        // Memory GB
	Storage int `json:"storage" gorm:"default:50"`      // Storage GB
	IPCount int `json:"ip_count" gorm:"default:1"`      // Residential IP count
}

// ResourceUsage represents current resource usage
type ResourceUsage struct {
	CPUUsed     int `json:"cpu_used" gorm:"default:0"`
	MemoryUsed  int `json:"memory_used" gorm:"default:0"`
	StorageUsed int `json:"storage_used" gorm:"default:0"`
	IPUsed      int `json:"ip_used" gorm:"default:0"`
}

// Subscription represents a miner's subscription with Pod resources
type Subscription struct {
	ID              string             `json:"id" gorm:"primaryKey"`
	MinerID         string             `json:"miner_id" gorm:"index;not null;uniqueIndex"`
	PlanID          string             `json:"plan_id" gorm:"not null"` // basic, pro, enterprise, custom
	Status          SubscriptionStatus `json:"status" gorm:"index;default:'active'"`

	// Billing cycle
	BillingCycle    string    `json:"billing_cycle" gorm:"default:'monthly'"` // monthly, yearly
	StartDate       time.Time `json:"start_date"`
	NextBillingDate time.Time `json:"next_billing_date" gorm:"index"`
	EndDate         *time.Time `json:"end_date"`

	// Pod Resources (new model - replaces MaxVMs/MaxAccounts)
	Resources PodResources `json:"resources" gorm:"embedded;embeddedPrefix:res_"`
	Usage     ResourceUsage `json:"usage" gorm:"embedded;embeddedPrefix:usage_"`

	// Pricing - calculated based on resources
	MonthlyFee      int64     `json:"monthly_fee"` // in cents, calculated from resources
	DiscountPercent float64   `json:"discount_percent"` // 0-100

	// Payment method
	PaymentMethodID string    `json:"payment_method_id"`
	WalletAddress   string    `json:"wallet_address"`

	// Auto-deduction settings
	AutoDeductEnabled bool `json:"auto_deduct_enabled" gorm:"default:true"`
	RetryAttempts     int  `json:"retry_attempts" gorm:"default:0"`
	MaxRetryAttempts  int  `json:"max_retry_attempts" gorm:"default:3"`

	// Grace period for failed payments
	GracePeriodDays   int       `json:"grace_period_days" gorm:"default:3"`
	GracePeriodEnd    *time.Time `json:"grace_period_end"`

	// Timestamps
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	LastDeductionAt   *time.Time `json:"last_deduction_at"`
}

// DeductionRecord represents a billing deduction record
type DeductionRecord struct {
	ID              string          `json:"id" gorm:"primaryKey"`
	SubscriptionID  string          `json:"subscription_id" gorm:"index"`
	MinerID         string          `json:"miner_id" gorm:"index"`
	Amount          int64           `json:"amount"` // in cents
	Status          DeductionStatus `json:"status"`
	ErrorMessage    string          `json:"error_message"`
	RetryCount      int             `json:"retry_count"`
	ScheduledAt     time.Time       `json:"scheduled_at"`
	ExecutedAt      *time.Time      `json:"executed_at"`
	CreatedAt       time.Time       `json:"created_at"`
}

// BillingPlan represents a subscription plan with Pod resources
type BillingPlan struct {
	ID              string    `json:"id" gorm:"primaryKey"`
	Name            string    `json:"name" gorm:"not null"`
	Description     string    `json:"description"`
	MonthlyFee      int64     `json:"monthly_fee"` // in cents
	YearlyFee       int64     `json:"yearly_fee"`  // in cents (with discount)
	Features        []string  `json:"features" gorm:"type:text[]"`

	// Pod Resources (new model)
	Resources PodResources `json:"resources" gorm:"embedded;embeddedPrefix:res_"`

	// Support level
	SupportLevel    string    `json:"support_level"` // basic, priority, enterprise
	IsCustom        bool      `json:"is_custom" gorm:"default:false"` // Allow custom resource configuration
	IsActive        bool      `json:"is_active" gorm:"default:true"`
	CreatedAt       time.Time `json:"created_at"`
}

// Scheduler manages subscription billing and auto-deduction
type Scheduler struct {
	db       *gorm.DB
	logger   *slog.Logger
	config   *SchedulerConfig

	mu       sync.RWMutex

	// Sub-components
	calculator    *Calculator
	deductor      *AutoDeductor
	notifier      Notifier

	stopCh chan struct{}
}

// SchedulerConfig holds scheduler configuration
type SchedulerConfig struct {
	DeductionCheckInterval time.Duration
	RetryInterval          time.Duration
	GracePeriodDays        int
}

// Notifier interface for sending notifications
type Notifier interface {
	SendDeductionSuccess(minerID string, amount int64, date time.Time) error
	SendDeductionFailed(minerID string, amount int64, reason string, retryDate time.Time) error
	SendSubscriptionSuspended(minerID string, reason string) error
	SendGracePeriodWarning(minerID string, daysRemaining int) error
}

// PaymentService interface for payment processing
type PaymentService interface {
	Charge(walletAddress string, amount int64) error
	GetBalance(walletAddress string) (int64, error)
}

// NewScheduler creates a new billing scheduler
func NewScheduler(cfg *SchedulerConfig, db *gorm.DB, logger *slog.Logger, payment PaymentService, notifier Notifier) (*Scheduler, error) {
	if cfg.DeductionCheckInterval == 0 {
		cfg.DeductionCheckInterval = 1 * time.Hour
	}
	if cfg.RetryInterval == 0 {
		cfg.RetryInterval = 24 * time.Hour
	}
	if cfg.GracePeriodDays == 0 {
		cfg.GracePeriodDays = 3
	}

	s := &Scheduler{
		db:         db,
		logger:     logger,
		config:     cfg,
		calculator: NewCalculator(),
		deductor:   NewAutoDeductor(payment),
		notifier:   notifier,
		stopCh:     make(chan struct{}),
	}

	return s, nil
}

// CreateSubscription creates a new subscription for a miner with Pod resources
func (s *Scheduler) CreateSubscription(ctx context.Context, minerID, planID string, cycle string, walletAddress string, customResources *PodResources) (*Subscription, error) {
	// Check if subscription already exists
	var existing Subscription
	if err := s.db.Where("miner_id = ?", minerID).First(&existing).Error; err == nil {
		return nil, errors.New("miner already has an active subscription")
	}

	// Get plan details
	var plan BillingPlan
	if err := s.db.Where("id = ? AND is_active = ?", planID, true).First(&plan).Error; err != nil {
		return nil, fmt.Errorf("invalid or inactive billing plan: %w", err)
	}

	// Determine resources - use custom if provided and plan allows it
	resources := plan.Resources
	if customResources != nil && plan.IsCustom {
		resources = *customResources
	}

	// Calculate monthly fee based on resources
	monthlyFee := s.calculator.CalculatePodResourcesFee(resources)
	if cycle == "yearly" {
		// Apply yearly discount (e.g., 2 months free)
		monthlyFee = plan.YearlyFee / 12
	}

	now := time.Now()
	nextBilling := now.AddDate(0, 1, 0) // Next month

	sub := &Subscription{
		ID:                generateID(),
		MinerID:           minerID,
		PlanID:            planID,
		Status:            SubscriptionActive,
		BillingCycle:      cycle,
		StartDate:         now,
		NextBillingDate:   nextBilling,
		Resources:         resources,
		Usage:             ResourceUsage{}, // Initialize empty usage
		MonthlyFee:        monthlyFee,
		DiscountPercent:   0,
		WalletAddress:     walletAddress,
		AutoDeductEnabled: true,
		RetryAttempts:     0,
		MaxRetryAttempts:  3,
		GracePeriodDays:   s.config.GracePeriodDays,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.db.Create(sub).Error; err != nil {
		return nil, fmt.Errorf("failed to create subscription: %w", err)
	}

	s.logger.Info("subscription created",
		"miner_id", minerID,
		"plan_id", planID,
		"cycle", cycle,
		"cpu", resources.CPU,
		"memory", resources.Memory,
		"storage", resources.Storage,
		"ip_count", resources.IPCount,
		"monthly_fee", monthlyFee)
	return sub, nil
}

// GetSubscription returns a miner's subscription
func (s *Scheduler) GetSubscription(minerID string) (*Subscription, error) {
	var sub Subscription
	if err := s.db.Where("miner_id = ?", minerID).First(&sub).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("subscription not found")
		}
		return nil, err
	}
	return &sub, nil
}

// GetBillingPlans returns all active billing plans
func (s *Scheduler) GetBillingPlans() ([]BillingPlan, error) {
	var plans []BillingPlan
	if err := s.db.Where("is_active = ?", true).Find(&plans).Error; err != nil {
		return nil, err
	}
	return plans, nil
}

// CancelSubscription cancels a miner's subscription
func (s *Scheduler) CancelSubscription(ctx context.Context, minerID string) error {
	var sub Subscription
	if err := s.db.Where("miner_id = ?", minerID).First(&sub).Error; err != nil {
		return err
	}

	if sub.Status != SubscriptionActive {
		return errors.New("subscription is not active")
	}

	now := time.Now()
	sub.Status = SubscriptionCancelled
	sub.EndDate = &now
	sub.UpdatedAt = now

	if err := s.db.Save(&sub).Error; err != nil {
		return fmt.Errorf("failed to cancel subscription: %w", err)
	}

	s.logger.Info("subscription cancelled", "miner_id", minerID)
	return nil
}

// CalculateMonthlyFee calculates the monthly fee including any adjustments
func (s *Scheduler) CalculateMonthlyFee(sub *Subscription) int64 {
	return s.calculator.CalculateMonthlyFee(sub)
}

// ProcessDeduction processes a single deduction
func (s *Scheduler) ProcessDeduction(ctx context.Context, record *DeductionRecord) error {
	// Get subscription
	var sub Subscription
	if err := s.db.Where("id = ?", record.SubscriptionID).First(&sub).Error; err != nil {
		return fmt.Errorf("subscription not found: %w", err)
	}

	// Update status to processing
	record.Status = DeductionPending
	now := time.Now()
	record.ExecutedAt = &now
	s.db.Save(record)

	// Attempt deduction
	err := s.deductor.Deduct(sub.WalletAddress, record.Amount)

	if err == nil {
		// Success
		record.Status = DeductionSuccess
		record.ErrorMessage = ""
		s.db.Save(record)

		// Update subscription
		sub.LastDeductionAt = &now
		sub.NextBillingDate = sub.NextBillingDate.AddDate(0, 1, 0)
		sub.RetryAttempts = 0
		sub.GracePeriodEnd = nil
		s.db.Save(&sub)

		// Send notification
		if s.notifier != nil {
			s.notifier.SendDeductionSuccess(sub.MinerID, record.Amount, now)
		}

		s.logger.Info("deduction successful", "miner_id", sub.MinerID, "amount", record.Amount)
		return nil
	}

	// Failed
	record.Status = DeductionFailed
	record.ErrorMessage = err.Error()
	record.RetryCount++
	s.db.Save(record)

	// Update subscription retry count
	sub.RetryAttempts = record.RetryCount

	// Check if max retries reached
	if record.RetryCount >= sub.MaxRetryAttempts {
		// Start grace period or suspend
		if sub.GracePeriodEnd == nil {
			graceEnd := now.AddDate(0, 0, sub.GracePeriodDays)
			sub.GracePeriodEnd = &graceEnd
			s.logger.Warn("grace period started", "miner_id", sub.MinerID, "ends", graceEnd)

			// Send warning
			if s.notifier != nil {
				s.notifier.SendDeductionFailed(sub.MinerID, record.Amount, err.Error(), now.Add(s.config.RetryInterval))
			}
		} else if now.After(*sub.GracePeriodEnd) {
			// Grace period expired, suspend subscription
			sub.Status = SubscriptionSuspended
			s.logger.Error("subscription suspended", "miner_id", sub.MinerID, "reason", "payment failed")

			if s.notifier != nil {
				s.notifier.SendSubscriptionSuspended(sub.MinerID, "payment failed after grace period")
			}
		}
	} else {
		// Schedule retry
		record.Status = DeductionRetrying
		s.db.Save(record)

		// Send notification
		if s.notifier != nil {
			s.notifier.SendDeductionFailed(sub.MinerID, record.Amount, err.Error(), now.Add(s.config.RetryInterval))
		}
	}

	s.db.Save(&sub)
	return err
}

// ScheduleDeduction schedules a deduction for a subscription
func (s *Scheduler) ScheduleDeduction(sub *Subscription) (*DeductionRecord, error) {
	amount := s.CalculateMonthlyFee(sub)

	record := &DeductionRecord{
		ID:             generateID(),
		SubscriptionID: sub.ID,
		MinerID:        sub.MinerID,
		Amount:         amount,
		Status:         DeductionPending,
		ScheduledAt:    sub.NextBillingDate,
		CreatedAt:      time.Now(),
	}

	if err := s.db.Create(record).Error; err != nil {
		return nil, fmt.Errorf("failed to schedule deduction: %w", err)
	}

	s.logger.Info("deduction scheduled", "miner_id", sub.MinerID, "amount", amount, "date", sub.NextBillingDate)
	return record, nil
}

// GetDeductionHistory returns deduction history for a miner
func (s *Scheduler) GetDeductionHistory(minerID string, limit int) ([]DeductionRecord, error) {
	var records []DeductionRecord
	err := s.db.Where("miner_id = ?", minerID).
		Order("created_at DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

// Start starts the billing scheduler background jobs
func (s *Scheduler) Start() error {
	// Start deduction check loop
	ticker := time.NewTicker(s.config.DeductionCheckInterval)
	go func() {
		for {
			select {
			case <-ticker.C:
				s.processScheduledDeductions()
				s.processRetryDeductions()
				s.checkGracePeriods()
			case <-s.stopCh:
				ticker.Stop()
				return
			}
		}
	}()

	s.logger.Info("billing scheduler started", "interval", s.config.DeductionCheckInterval)
	return nil
}

// Stop stops the billing scheduler
func (s *Scheduler) Stop() {
	close(s.stopCh)
}

// processScheduledDeductions processes deductions that are due
func (s *Scheduler) processScheduledDeductions() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	now := time.Now()

	var records []DeductionRecord
	if err := s.db.Where("status = ? AND scheduled_at <= ?", DeductionPending, now).Find(&records).Error; err != nil {
		s.logger.Error("failed to fetch scheduled deductions", "error", err)
		return
	}

	for _, record := range records {
		if err := s.ProcessDeduction(ctx, &record); err != nil {
			s.logger.Error("deduction processing failed", "record_id", record.ID, "error", err)
		}
	}
}

// processRetryDeductions processes deductions that need retry
func (s *Scheduler) processRetryDeductions() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	now := time.Now()
	retryThreshold := now.Add(-s.config.RetryInterval)

	var records []DeductionRecord
	if err := s.db.Where("status = ? AND executed_at <= ?", DeductionRetrying, retryThreshold).Find(&records).Error; err != nil {
		s.logger.Error("failed to fetch retry deductions", "error", err)
		return
	}

	for _, record := range records {
		if err := s.ProcessDeduction(ctx, &record); err != nil {
			s.logger.Error("deduction retry failed", "record_id", record.ID, "error", err)
		}
	}
}

// checkGracePeriods checks and handles grace period expirations
func (s *Scheduler) checkGracePeriods() {
	now := time.Now()

	var subs []Subscription
	if err := s.db.Where("status = ? AND grace_period_end IS NOT NULL AND grace_period_end <= ?",
		SubscriptionActive, now).Find(&subs).Error; err != nil {
		s.logger.Error("failed to fetch grace period subscriptions", "error", err)
		return
	}

	for _, sub := range subs {
		sub.Status = SubscriptionSuspended
		s.db.Save(&sub)

		s.logger.Error("subscription suspended - grace period expired", "miner_id", sub.MinerID)

		if s.notifier != nil {
			s.notifier.SendSubscriptionSuspended(sub.MinerID, "grace period expired")
		}
	}
}

// generateID generates a unique ID
func generateID() string {
	return fmt.Sprintf("sub-%d-%s", time.Now().Unix(), randomString(8))
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
