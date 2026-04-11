// Package service provides business logic for miner module
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/miner/repository"
	"gaas-platform/backend/internal/miner/types"
	"github.com/google/uuid"
)

// MinerService defines miner service interface
type MinerService interface {
	RegisterMiner(ctx context.Context, req *RegisterMinerRequest) (*types.Miner, error)
	GetMiner(ctx context.Context, id string) (*types.Miner, error)
	ListMiners(ctx context.Context, userID string, page, pageSize int) ([]*types.Miner, int64, error)
	ListOnlineMiners(ctx context.Context, page, pageSize int) ([]*types.Miner, int64, error)
	UpdateMinerStatus(ctx context.Context, id string, status types.MinerStatus) error
	Heartbeat(ctx context.Context, id string, stats *types.MinerStats) error
	DeleteMiner(ctx context.Context, id string) error
	GetStats(ctx context.Context, userID string) (*MinerStatsResponse, error)
}

// RegisterMinerRequest represents register miner request
type RegisterMinerRequest struct {
	UserID   string `json:"user_id"`
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`
	PublicIP string `json:"public_ip"`
	Region   string `json:"region"`
}

// MinerStatsResponse represents miner statistics response
type MinerStatsResponse struct {
	TotalMiners   int     `json:"total_miners"`
	OnlineMiners  int     `json:"online_miners"`
	TotalEarnings float64 `json:"total_earnings"`
	TotalTasks    int64   `json:"total_tasks"`
	ActiveTasks   int     `json:"active_tasks"`
}

// minerService implements MinerService
type minerService struct {
	repo   repository.MinerRepository
	logger *slog.Logger
}

// NewMinerService creates a new miner service
func NewMinerService(repo repository.MinerRepository, logger *slog.Logger) MinerService {
	if logger == nil {
		logger = slog.Default()
	}
	return &minerService{
		repo:   repo,
		logger: logger,
	}
}

// RegisterMiner registers a new miner
func (s *minerService) RegisterMiner(ctx context.Context, req *RegisterMinerRequest) (*types.Miner, error) {
	miner := &types.Miner{
		ID:          uuid.New().String(),
		UserID:      req.UserID,
		Name:        req.Name,
		Status:      types.StatusOffline,
		Endpoint:    req.Endpoint,
		PublicIP:    req.PublicIP,
		Region:      req.Region,
		Hardware:    types.JSONB{},
		Stats:       types.JSONB{},
		Earnings:    0,
		TotalTasks:  0,
		SuccessRate: 1.0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Create(ctx, miner); err != nil {
		return nil, fmt.Errorf("failed to create miner: %w", err)
	}

	s.logger.Info("miner registered",
		"miner_id", miner.ID,
		"user_id", miner.UserID,
		"name", miner.Name,
	)

	return miner, nil
}

// GetMiner gets miner by ID
func (s *minerService) GetMiner(ctx context.Context, id string) (*types.Miner, error) {
	miner, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if miner == nil {
		return nil, errors.New("miner not found")
	}
	return miner, nil
}

// ListMiners lists miners by user ID
func (s *minerService) ListMiners(ctx context.Context, userID string, page, pageSize int) ([]*types.Miner, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.ListByUserID(ctx, userID, page, pageSize)
}

// ListOnlineMiners lists online miners
func (s *minerService) ListOnlineMiners(ctx context.Context, page, pageSize int) ([]*types.Miner, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.ListOnlineMiners(ctx, page, pageSize)
}

// UpdateMinerStatus updates miner status
func (s *minerService) UpdateMinerStatus(ctx context.Context, id string, status types.MinerStatus) error {
	miner, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if miner == nil {
		return errors.New("miner not found")
	}

	return s.repo.UpdateStatus(ctx, id, status)
}

// Heartbeat updates miner heartbeat
func (s *minerService) Heartbeat(ctx context.Context, id string, stats *types.MinerStats) error {
	miner, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if miner == nil {
		return errors.New("miner not found")
	}

	now := time.Now()
	miner.LastHeartbeat = &now
	miner.UpdatedAt = now

	if stats != nil {
		miner.Stats = types.JSONB{
			"cpu_usage":     stats.CPUUsage,
			"memory_usage":  stats.MemoryUsage,
			"gpu_usage":     stats.GPUUsage,
			"active_tasks":  stats.ActiveTasks,
			"queued_tasks":  stats.QueuedTasks,
			"uptime_hours":  stats.UptimeHours,
		}
	}

	return s.repo.Update(ctx, miner)
}

// DeleteMiner deletes a miner
func (s *minerService) DeleteMiner(ctx context.Context, id string) error {
	miner, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if miner == nil {
		return errors.New("miner not found")
	}

	return s.repo.Delete(ctx, id)
}

// GetStats gets miner statistics
func (s *minerService) GetStats(ctx context.Context, userID string) (*MinerStatsResponse, error) {
	miners, _, err := s.repo.ListByUserID(ctx, userID, 1, 1000)
	if err != nil {
		return nil, err
	}

	stats := &MinerStatsResponse{}
	for _, miner := range miners {
		stats.TotalMiners++
		if miner.Status == types.StatusOnline || miner.Status == types.StatusMining {
			stats.OnlineMiners++
		}
		stats.TotalEarnings += miner.Earnings
		stats.TotalTasks += miner.TotalTasks
		if active, ok := miner.Stats["active_tasks"].(float64); ok {
			stats.ActiveTasks += int(active)
		}
	}

	return stats, nil
}
