// Package service provides business logic for vphone module
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/vphone/repository"
	"gaas-platform/backend/internal/vphone/types"
	"github.com/google/uuid"
)

// InstanceService defines instance service interface
type InstanceService interface {
	CreateInstance(ctx context.Context, req *CreateInstanceRequest) (*types.Instance, error)
	GetInstance(ctx context.Context, id string) (*types.Instance, error)
	ListInstances(ctx context.Context, userID string, page, pageSize int) ([]*types.Instance, int64, error)
	StartInstance(ctx context.Context, id string) error
	StopInstance(ctx context.Context, id string) error
	DeleteInstance(ctx context.Context, id string) error
}

// CreateInstanceRequest represents create instance request
type CreateInstanceRequest struct {
	UserID         string `json:"user_id"`
	Name           string `json:"name"`
	DeviceType     string `json:"device_type"`
	AndroidVersion string `json:"android_version"`
	CPU            int    `json:"cpu"`
	Memory         int    `json:"memory"`
	Storage        int    `json:"storage"`
}

// instanceService implements InstanceService
type instanceService struct {
	repo   repository.InstanceRepository
	logger *slog.Logger
}

// NewInstanceService creates a new instance service
func NewInstanceService(repo repository.InstanceRepository, logger *slog.Logger) InstanceService {
	if logger == nil {
		logger = slog.Default()
	}
	return &instanceService{
		repo:   repo,
		logger: logger,
	}
}

// CreateInstance creates a new virtual phone instance
func (s *instanceService) CreateInstance(ctx context.Context, req *CreateInstanceRequest) (*types.Instance, error) {
	instance := &types.Instance{
		ID:             uuid.New().String(),
		UserID:         req.UserID,
		Name:           req.Name,
		Status:         types.StatusPending,
		DeviceType:     req.DeviceType,
		AndroidVersion: req.AndroidVersion,
		CPU:            req.CPU,
		Memory:         req.Memory,
		Storage:        req.Storage,
		Resolution:     "1080x1920",
		Config:         types.JSONB{},
		Stats:          types.JSONB{},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.repo.Create(ctx, instance); err != nil {
		return nil, fmt.Errorf("failed to create instance: %w", err)
	}

	s.logger.Info("instance created",
		"instance_id", instance.ID,
		"user_id", instance.UserID,
		"name", instance.Name,
	)

	// Async: start instance creation
	go s.asyncCreateInstance(instance.ID)

	return instance, nil
}

// GetInstance gets instance by ID
func (s *instanceService) GetInstance(ctx context.Context, id string) (*types.Instance, error) {
	instance, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if instance == nil {
		return nil, errors.New("instance not found")
	}
	return instance, nil
}

// ListInstances lists instances by user ID
func (s *instanceService) ListInstances(ctx context.Context, userID string, page, pageSize int) ([]*types.Instance, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.ListByUserID(ctx, userID, page, pageSize)
}

// StartInstance starts an instance
func (s *instanceService) StartInstance(ctx context.Context, id string) error {
	instance, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if instance == nil {
		return errors.New("instance not found")
	}

	if instance.Status != types.StatusStopped && instance.Status != types.StatusPending {
		return errors.New("instance cannot be started")
	}

	if err := s.repo.UpdateStatus(ctx, id, types.StatusCreating); err != nil {
		return err
	}

	// Async: start instance
	go s.asyncStartInstance(id)

	return nil
}

// StopInstance stops an instance
func (s *instanceService) StopInstance(ctx context.Context, id string) error {
	instance, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if instance == nil {
		return errors.New("instance not found")
	}

	if instance.Status != types.StatusRunning {
		return errors.New("instance is not running")
	}

	return s.repo.UpdateStatus(ctx, id, types.StatusStopped)
}

// DeleteInstance deletes an instance
func (s *instanceService) DeleteInstance(ctx context.Context, id string) error {
	instance, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if instance == nil {
		return errors.New("instance not found")
	}

	if err := s.repo.UpdateStatus(ctx, id, types.StatusDeleting); err != nil {
		return err
	}

	// Async: delete instance
	go s.asyncDeleteInstance(id)

	return nil
}

// asyncCreateInstance creates instance asynchronously
func (s *instanceService) asyncCreateInstance(id string) {
	// TODO: integrate with Docker/Moyunteng API
	time.Sleep(2 * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.repo.UpdateStatus(ctx, id, types.StatusRunning); err != nil {
		s.logger.Error("failed to update instance status", "instance_id", id, "error", err)
	}
}

// asyncStartInstance starts instance asynchronously
func (s *instanceService) asyncStartInstance(id string) {
	// TODO: integrate with Docker/Moyunteng API
	time.Sleep(2 * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	now := time.Now()
	if err := s.repo.Update(ctx, &types.Instance{
		ID:        id,
		Status:    types.StatusRunning,
		StartedAt: &now,
		UpdatedAt: time.Now(),
	}); err != nil {
		s.logger.Error("failed to start instance", "instance_id", id, "error", err)
	}
}

// asyncDeleteInstance deletes instance asynchronously
func (s *instanceService) asyncDeleteInstance(id string) {
	// TODO: integrate with Docker/Moyunteng API
	time.Sleep(2 * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("failed to delete instance", "instance_id", id, "error", err)
	}
}
