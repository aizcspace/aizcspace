// Package service provides billing service
package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/vphone/gateway/repository"
	"gaas-platform/backend/internal/vphone/gateway/types"
	"github.com/google/uuid"
)

// BillingService provides billing service
type BillingService struct {
	repo      repository.BillingRepository
	walletSvc WalletService
	config    *Config
	logger    *slog.Logger
}

// NewBillingService creates a new billing service
func NewBillingService(
	repo repository.BillingRepository,
	walletSvc WalletService,
	config *Config,
	logger *slog.Logger,
) *BillingService {
	if config == nil {
		config = DefaultConfig()
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &BillingService{
		repo:      repo,
		walletSvc: walletSvc,
		config:    config,
		logger:    logger,
	}
}

// CreateBillingRecord creates a billing record
func (s *BillingService) CreateBillingRecord(ctx context.Context, userID, instanceID, recordType string, amount, hours float64) (*types.BillingRecord, error) {
	record := &types.BillingRecord{
		ID:         uuid.New().String(),
		UserID:     userID,
		InstanceID: instanceID,
		Type:       recordType,
		Amount:     amount,
		Hours:      hours,
		Status:     "pending",
		CreatedAt:  time.Now(),
	}

	if err := s.repo.Create(ctx, record); err != nil {
		return nil, fmt.Errorf("failed to create billing record: %w", err)
	}

	return record, nil
}

// ProcessBilling processes billing for an instance
func (s *BillingService) ProcessBilling(ctx context.Context, instance *types.Instance) error {
	// Calculate usage
	var duration time.Duration
	if instance.ReleasedAt != nil {
		duration = instance.ReleasedAt.Sub(instance.RentedAt)
	} else {
		duration = time.Since(instance.RentedAt)
	}

	hours := duration.Hours()
	amount := hours * instance.HourlyRate

	// Create billing record
	record, err := s.CreateBillingRecord(ctx, instance.UserID, instance.ID, "rent", amount, hours)
	if err != nil {
		return err
	}

	// Deduct from wallet
	if s.walletSvc != nil {
		if err := s.walletSvc.Deduct(ctx, instance.UserID, amount, "vphone_billing"); err != nil {
			record.Status = "failed"
			s.repo.UpdateStatus(ctx, record.ID, "failed")
			return fmt.Errorf("failed to deduct: %w", err)
		}
	}

	// Mark as paid
	record.Status = "paid"
	now := time.Now()
	record.PaidAt = &now
	if err := s.repo.UpdateStatus(ctx, record.ID, "paid"); err != nil {
		s.logger.Error("failed to update billing status", "error", err)
	}

	s.logger.Info("billing processed",
		"instance_id", instance.ID,
		"hours", hours,
		"amount", amount,
	)

	return nil
}

// GetBillingRecords gets billing records by user ID
func (s *BillingService) GetBillingRecords(ctx context.Context, userID string, page, pageSize int) ([]*types.BillingRecord, int64, error) {
	return s.repo.ListByUserID(ctx, userID, page, pageSize)
}

// GetInstanceBilling gets billing records for an instance
func (s *BillingService) GetInstanceBilling(ctx context.Context, userID, instanceID string) ([]*types.BillingRecord, error) {
	// Verify ownership
	records, err := s.repo.ListByInstanceID(ctx, instanceID)
	if err != nil {
		return nil, err
	}

	if len(records) > 0 && records[0].UserID != userID {
		return nil, fmt.Errorf("unauthorized")
	}

	return records, nil
}

// GetTotalCost gets total cost for a user
func (s *BillingService) GetTotalCost(ctx context.Context, userID string) (float64, error) {
	return s.repo.GetTotalCostByUserID(ctx, userID)
}

// GetBillingPlans gets available billing plans
func (s *BillingService) GetBillingPlans() []BillingPlan {
	return []BillingPlan{
		{
			ID:          "hourly",
			Name:        "按小时计费",
			Duration:    1,
			Price:       s.config.HourlyRate,
			Description: fmt.Sprintf("%.2f AIZC/小时", s.config.HourlyRate),
		},
		{
			ID:          "daily",
			Name:        "日卡",
			Duration:    24,
			Price:       s.config.DailyRate,
			Description: fmt.Sprintf("%.2f AIZC/天", s.config.DailyRate),
		},
		{
			ID:          "monthly",
			Name:        "月卡",
			Duration:    24 * 30,
			Price:       s.config.MonthlyRate,
			Description: fmt.Sprintf("%.2f AIZC/月", s.config.MonthlyRate),
		},
	}
}

// BillingPlan represents a billing plan
type BillingPlan struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Duration    int     `json:"duration"` // hours
	Price       float64 `json:"price"`    // AIZC
	Description string  `json:"description"`
}

// GetAppPricing gets app setup pricing
func (s *BillingService) GetAppPricing() []AppPricing {
	apps := []struct {
		Name string
		Desc string
	}{
		{"taobao", "淘宝"},
		{"jd", "京东"},
		{"pdd", "拼多多"},
		{"douyin", "抖音"},
		{"kuaishou", "快手"},
		{"xiaohongshu", "小红书"},
		{"weibo", "微博"},
		{"wechat", "微信"},
	}

	pricing := make([]AppPricing, 0, len(apps))
	for _, app := range apps {
		pricing = append(pricing, AppPricing{
			Name:        app.Name,
			DisplayName: app.Desc,
			Price:       s.config.AppSetupRate,
		})
	}

	return pricing
}

// AppPricing represents app pricing
type AppPricing struct {
	Name        string  `json:"name"`
	DisplayName string  `json:"display_name"`
	Price       float64 `json:"price"`
}

// GetAIPricing gets AI service pricing
func (s *BillingService) GetAIPricing() AIPricing {
	return AIPricing{
		Enabled:     true,
		HourlyRate:  s.config.AIRate,
		Description: fmt.Sprintf("%.2f AIZC/小时", s.config.AIRate),
	}
}

// AIPricing represents AI pricing
type AIPricing struct {
	Enabled     bool    `json:"enabled"`
	HourlyRate  float64 `json:"hourly_rate"`
	Description string  `json:"description"`
}

// GenerateInvoice generates an invoice for a user
func (s *BillingService) GenerateInvoice(ctx context.Context, userID string, startDate, endDate time.Time) (*Invoice, error) {
	records, _, err := s.repo.ListByUserID(ctx, userID, 1, 1000)
	if err != nil {
		return nil, err
	}

	// Filter by date range
	var filteredRecords []*types.BillingRecord
	var totalAmount float64

	for _, record := range records {
		if record.CreatedAt.After(startDate) && record.CreatedAt.Before(endDate) {
			filteredRecords = append(filteredRecords, record)
			totalAmount += record.Amount
		}
	}

	return &Invoice{
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
		Records:     filteredRecords,
		TotalAmount: totalAmount,
		RecordCount: int64(len(filteredRecords)),
		GeneratedAt: time.Now(),
	}, nil
}

// Invoice represents an invoice
type Invoice struct {
	UserID      string                 `json:"user_id"`
	StartDate   time.Time              `json:"start_date"`
	EndDate     time.Time              `json:"end_date"`
	Records     []*types.BillingRecord `json:"records"`
	TotalAmount float64                `json:"total_amount"`
	RecordCount int64                  `json:"record_count"`
	GeneratedAt time.Time              `json:"generated_at"`
}
