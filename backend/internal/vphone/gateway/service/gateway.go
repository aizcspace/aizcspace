// Package service provides business logic for vphone gateway
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/vphone/gateway/repository"
	"gaas-platform/backend/internal/vphone/gateway/types"
	"github.com/google/uuid"
)

// Common errors
var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrQuotaExceeded       = errors.New("quota exceeded")
	ErrInstanceNotFound    = errors.New("instance not found")
	ErrInstanceNotActive   = errors.New("instance not active")
	ErrNoAvailableInstance = errors.New("no available instance")
	ErrTaskNotFound        = errors.New("task not found")
)

// WalletService defines wallet service interface
type WalletService interface {
	GetBalance(ctx context.Context, userID string) (float64, error)
	Hold(ctx context.Context, userID string, amount float64) error
	Deduct(ctx context.Context, userID string, amount float64, reason string) error
	ReleaseHold(ctx context.Context, userID string, amount float64) error
}

// GatewayService provides vphone gateway service
type GatewayService struct {
	instanceRepo repository.InstanceRepository
	taskRepo     repository.TaskRepository
	billingRepo  repository.BillingRepository
	walletSvc    WalletService
	config       *Config
	logger       *slog.Logger
}

// Config represents gateway config
type Config struct {
	HourlyRate          float64
	DailyRate           float64
	MonthlyRate         float64
	AppSetupRate        float64
	AIRate              float64
	MaxInstancesPerUser int
	AvailableApps       []string
	AutoRenewThreshold  int // hours before expiry to auto-renew
}

// DefaultConfig returns default config
func DefaultConfig() *Config {
	return &Config{
		HourlyRate:          0.5,  // AIZC per hour
		DailyRate:           10,   // AIZC per day
		MonthlyRate:         200,  // AIZC per month
		AppSetupRate:        1,    // AIZC per app
		AIRate:              2,    // AIZC per hour for AI
		MaxInstancesPerUser: 100,
		AvailableApps: []string{
			"taobao", "jd", "pdd",
			"douyin", "kuaishou", "xiaohongshu", "weibo", "wechat",
		},
		AutoRenewThreshold: 24,
	}
}

// NewGatewayService creates a new gateway service
func NewGatewayService(
	instanceRepo repository.InstanceRepository,
	taskRepo repository.TaskRepository,
	billingRepo repository.BillingRepository,
	walletSvc WalletService,
	config *Config,
	logger *slog.Logger,
) *GatewayService {
	if config == nil {
		config = DefaultConfig()
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &GatewayService{
		instanceRepo: instanceRepo,
		taskRepo:     taskRepo,
		billingRepo:  billingRepo,
		walletSvc:    walletSvc,
		config:       config,
		logger:       logger,
	}
}

// RentInstances rents virtual phone instances
func (s *GatewayService) RentInstances(ctx context.Context, req *types.RentRequest) ([]*types.Instance, error) {
	// 1. Calculate cost
	cost := s.CalculateRentCost(req)

	// 2. Check user balance
	if s.walletSvc != nil {
		balance, err := s.walletSvc.GetBalance(ctx, req.UserID)
		if err != nil {
			return nil, fmt.Errorf("failed to get balance: %w", err)
		}
		if balance < cost.TotalCost {
			return nil, ErrInsufficientBalance
		}
	}

	// 3. Check quota
	if err := s.checkQuota(ctx, req.UserID, req.Count); err != nil {
		return nil, err
	}

	// 4. Allocate instances from pool
	instances := make([]*types.Instance, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		instance := &types.Instance{
			ID:           uuid.New().String(),
			UserID:       req.UserID,
			Name:         fmt.Sprintf("VPhone-%d", i+1),
			Status:       types.RentStatusActive,
			Scenario:     req.Scenario,
			Apps:         types.JSONB{"apps": req.Apps},
			DeviceType:   "android",
			AndroidVer:   "12",
			RentedAt:     time.Now(),
			ExpiresAt:    time.Now().Add(time.Duration(req.Duration) * time.Hour),
			AutoRenew:    req.AutoRenew,
			EnableAI:     req.EnableAI,
			HourlyRate:   s.config.HourlyRate,
			TotalCost:    0,
			Config:       types.JSONB{"requirements": req.Requirements},
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		if err := s.instanceRepo.Create(ctx, instance); err != nil {
			return nil, fmt.Errorf("failed to create instance: %w", err)
		}

		instances = append(instances, instance)

		// Create billing record
		billingRecord := &types.BillingRecord{
			ID:         uuid.New().String(),
			UserID:     req.UserID,
			InstanceID: instance.ID,
			Type:       "rent",
			Amount:     cost.BaseCost / float64(req.Count),
			Hours:      float64(req.Duration),
			Status:     "pending",
			CreatedAt:  time.Now(),
		}
		if err := s.billingRepo.Create(ctx, billingRecord); err != nil {
			s.logger.Error("failed to create billing record", "error", err)
		}
	}

	// 5. Hold funds from wallet
	if s.walletSvc != nil {
		if err := s.walletSvc.Hold(ctx, req.UserID, cost.TotalCost); err != nil {
			return nil, fmt.Errorf("failed to hold funds: %w", err)
		}
	}

	s.logger.Info("instances rented",
		"user_id", req.UserID,
		"count", req.Count,
		"total_cost", cost.TotalCost,
	)

	return instances, nil
}

// ReleaseInstances releases instances
func (s *GatewayService) ReleaseInstances(ctx context.Context, userID string, instanceIDs []string) error {
	for _, id := range instanceIDs {
		instance, err := s.instanceRepo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if instance == nil {
			continue
		}
		if instance.UserID != userID {
			return errors.New("unauthorized")
		}

		now := time.Now()
		instance.Status = types.RentStatusReleased
		instance.ReleasedAt = &now

		if err := s.instanceRepo.Update(ctx, instance); err != nil {
			return err
		}

		// Calculate final cost
		duration := now.Sub(instance.RentedAt)
		hours := duration.Hours()
		finalCost := hours * instance.HourlyRate

		// Deduct from wallet
		if s.walletSvc != nil {
			if err := s.walletSvc.Deduct(ctx, userID, finalCost, "vphone_rent"); err != nil {
				s.logger.Error("failed to deduct", "error", err)
			}
		}

		s.logger.Info("instance released",
			"instance_id", id,
			"hours", hours,
			"cost", finalCost,
		)
	}

	return nil
}

// GetInstances gets instances by user ID
func (s *GatewayService) GetInstances(ctx context.Context, userID string, page, pageSize int) ([]*types.Instance, int64, error) {
	return s.instanceRepo.ListByUserID(ctx, userID, page, pageSize)
}

// GetInstance gets instance by ID
func (s *GatewayService) GetInstance(ctx context.Context, userID, instanceID string) (*types.Instance, error) {
	instance, err := s.instanceRepo.GetByID(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	if instance == nil {
		return nil, ErrInstanceNotFound
	}
	if instance.UserID != userID {
		return nil, errors.New("unauthorized")
	}
	return instance, nil
}

// RenewInstance renews an instance
func (s *GatewayService) RenewInstance(ctx context.Context, userID, instanceID string, hours int) error {
	instance, err := s.instanceRepo.GetByID(ctx, instanceID)
	if err != nil {
		return err
	}
	if instance == nil {
		return ErrInstanceNotFound
	}
	if instance.UserID != userID {
		return errors.New("unauthorized")
	}
	if instance.Status != types.RentStatusActive {
		return ErrInstanceNotActive
	}

	// Calculate renewal cost
	cost := float64(hours) * instance.HourlyRate

	// Check balance
	if s.walletSvc != nil {
		balance, err := s.walletSvc.GetBalance(ctx, userID)
		if err != nil {
			return err
		}
		if balance < cost {
			return ErrInsufficientBalance
		}
	}

	// Extend expiry
	instance.ExpiresAt = instance.ExpiresAt.Add(time.Duration(hours) * time.Hour)
	if err := s.instanceRepo.Update(ctx, instance); err != nil {
		return err
	}

	// Deduct cost
	if s.walletSvc != nil {
		if err := s.walletSvc.Deduct(ctx, userID, cost, "vphone_renew"); err != nil {
			return err
		}
	}

	return nil
}

// CalculateRentCost calculates rent cost
func (s *GatewayService) CalculateRentCost(req *types.RentRequest) *types.Cost {
	// Base cost = count × duration × hourly rate
	baseCost := float64(req.Count) * float64(req.Duration) * s.config.HourlyRate

	// App setup cost
	appCost := float64(len(req.Apps)) * s.config.AppSetupRate * float64(req.Count)

	// AI service cost
	aiCost := 0.0
	if req.EnableAI {
		aiCost = float64(req.Duration) * s.config.AIRate * float64(req.Count)
	}

	return &types.Cost{
		BaseCost:  baseCost,
		AppCost:   appCost,
		AICost:    aiCost,
		TotalCost: baseCost + appCost + aiCost,
	}
}

// checkQuota checks user quota
func (s *GatewayService) checkQuota(ctx context.Context, userID string, count int) error {
	current, err := s.instanceRepo.CountByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if current+int64(count) > int64(s.config.MaxInstancesPerUser) {
		return ErrQuotaExceeded
	}
	return nil
}

// AutoRenew auto-renews instances approaching expiry
func (s *GatewayService) AutoRenew(ctx context.Context) error {
	// Get instances expiring soon
	instances, err := s.instanceRepo.GetExpiredInstances(ctx)
	if err != nil {
		return err
	}

	for _, instance := range instances {
		if !instance.AutoRenew {
			continue
		}

		// Check balance
		if s.walletSvc != nil {
			balance, err := s.walletSvc.GetBalance(ctx, instance.UserID)
			if err != nil {
				s.logger.Error("failed to get balance", "error", err)
				continue
			}

			renewCost := 1.0 // 1 hour
			if balance < renewCost {
				s.logger.Warn("insufficient balance for auto-renew",
					"instance_id", instance.ID,
					"user_id", instance.UserID,
				)
				continue
			}

			// Deduct and extend
			if err := s.walletSvc.Deduct(ctx, instance.UserID, renewCost, "vphone_auto_renew"); err != nil {
				s.logger.Error("failed to deduct for auto-renew", "error", err)
				continue
			}
		}

		instance.ExpiresAt = instance.ExpiresAt.Add(1 * time.Hour)
		if err := s.instanceRepo.Update(ctx, instance); err != nil {
			s.logger.Error("failed to update instance", "error", err)
		}
	}

	return nil
}

// CleanupExpired cleans up expired instances
func (s *GatewayService) CleanupExpired(ctx context.Context) error {
	instances, err := s.instanceRepo.GetExpiredInstances(ctx)
	if err != nil {
		return err
	}

	for _, instance := range instances {
		instance.Status = types.RentStatusExpired
		if err := s.instanceRepo.Update(ctx, instance); err != nil {
			s.logger.Error("failed to update expired instance", "error", err)
		}
	}

	return nil
}
