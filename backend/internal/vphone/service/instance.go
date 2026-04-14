// Package service provides business logic for vphone module
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/vphone/client"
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
	repo            repository.InstanceRepository
	containerClient client.ContainerClient
	logger          *slog.Logger
}

// NewInstanceService creates a new instance service
func NewInstanceService(repo repository.InstanceRepository, containerClient client.ContainerClient, logger *slog.Logger) InstanceService {
	if logger == nil {
		logger = slog.Default()
	}
	return &instanceService{
		repo:            repo,
		containerClient: containerClient,
		logger:          logger,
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

	if s.containerClient != nil && instance.ContainerID != "" {
		if err := s.containerClient.StopContainer(ctx, instance.ContainerID, 30); err != nil {
			s.logger.Error("failed to stop container", "instance_id", id, "container_id", instance.ContainerID, "error", err)
			// Continue to update DB status even if container stop fails
		}
	}

	now := time.Now()
	if err := s.repo.Update(ctx, &types.Instance{
		ID:        id,
		Status:    types.StatusStopped,
		StoppedAt: &now,
		UpdatedAt: time.Now(),
	}); err != nil {
		return fmt.Errorf("failed to update instance status: %w", err)
	}

	return nil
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

// asyncCreateInstance creates instance asynchronously via container API
func (s *instanceService) asyncCreateInstance(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	instance, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("failed to get instance for creation", "instance_id", id, "error", err)
		_ = s.repo.UpdateStatus(ctx, id, types.StatusError)
		return
	}
	if instance == nil {
		s.logger.Error("instance not found for creation", "instance_id", id)
		return
	}

	if s.containerClient == nil {
		s.logger.Warn("container client not configured, skipping container creation", "instance_id", id)
		now := time.Now()
		_ = s.repo.Update(ctx, &types.Instance{
			ID:        id,
			Status:    types.StatusRunning,
			StartedAt: &now,
			UpdatedAt: time.Now(),
		})
		return
	}

	// Create container
	createReq := &client.CreateContainerRequest{
		Name: fmt.Sprintf("vphone-%s", id),
		Env: map[string]string{
			"DEVICE_NAME":     instance.Name,
			"ANDROID_VERSION": instance.AndroidVersion,
			"INSTANCE_ID":     instance.ID,
			"USER_ID":         instance.UserID,
		},
		Ports: map[int]int{
			5555:  0, // ADB - auto assign host port
			6080:  0, // noVNC
			4723:  0, // Appium
		},
		Labels: map[string]string{
			"app":     "vphone",
			"user_id": instance.UserID,
		},
		Privileged: true,
	}

	if instance.CPU > 0 {
		createReq.CPU = instance.CPU
	}
	if instance.Memory > 0 {
		createReq.Memory = instance.Memory
	}

	container, err := s.containerClient.CreateContainer(ctx, createReq)
	if err != nil {
		s.logger.Error("failed to create container", "instance_id", id, "error", err)
		_ = s.repo.UpdateStatus(ctx, id, types.StatusError)
		return
	}

	// Start container
	if err := s.containerClient.StartContainer(ctx, container.ID); err != nil {
		s.logger.Error("failed to start container", "instance_id", id, "container_id", container.ID, "error", err)
		_ = s.containerClient.DeleteContainer(ctx, container.ID, true)
		_ = s.repo.UpdateStatus(ctx, id, types.StatusError)
		return
	}

	// Poll for container to be running and extract endpoint
	endpoint := ""
	for i := 0; i < 30; i++ {
		info, err := s.containerClient.InspectContainer(ctx, container.ID)
		if err != nil {
			s.logger.Warn("failed to inspect container", "instance_id", id, "error", err)
		} else if info.State.Running {
			endpoint = info.IP
			if adbBindings, ok := info.Ports["5555/tcp"]; ok && len(adbBindings) > 0 {
				if adbBindings[0].HostPort != "" {
					endpoint = fmt.Sprintf("127.0.0.1:%s", adbBindings[0].HostPort)
				}
			}
			break
		}
		time.Sleep(2 * time.Second)
	}

	now := time.Now()
	if err := s.repo.Update(ctx, &types.Instance{
		ID:          id,
		Status:      types.StatusRunning,
		ContainerID: container.ID,
		Endpoint:    endpoint,
		StartedAt:   &now,
		UpdatedAt:   time.Now(),
	}); err != nil {
		s.logger.Error("failed to update instance after container start", "instance_id", id, "error", err)
	}

	s.logger.Info("instance container created and started",
		"instance_id", id,
		"container_id", container.ID,
		"endpoint", endpoint,
	)
}

// asyncStartInstance starts instance asynchronously via container API
func (s *instanceService) asyncStartInstance(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	instance, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("failed to get instance for start", "instance_id", id, "error", err)
		_ = s.repo.UpdateStatus(ctx, id, types.StatusError)
		return
	}
	if instance == nil {
		s.logger.Error("instance not found for start", "instance_id", id)
		return
	}

	if s.containerClient == nil {
		s.logger.Warn("container client not configured, skipping container start", "instance_id", id)
		now := time.Now()
		_ = s.repo.Update(ctx, &types.Instance{
			ID:        id,
			Status:    types.StatusRunning,
			StartedAt: &now,
			UpdatedAt: time.Now(),
		})
		return
	}

	if instance.ContainerID != "" {
		if err := s.containerClient.StartContainer(ctx, instance.ContainerID); err != nil {
			s.logger.Error("failed to start existing container", "instance_id", id, "container_id", instance.ContainerID, "error", err)
			_ = s.repo.UpdateStatus(ctx, id, types.StatusError)
			return
		}
	} else {
		// No existing container, treat as create
		s.asyncCreateInstance(id)
		return
	}

	// Poll for endpoint
	endpoint := instance.Endpoint
	for i := 0; i < 15; i++ {
		info, err := s.containerClient.InspectContainer(ctx, instance.ContainerID)
		if err != nil {
			s.logger.Warn("failed to inspect container", "instance_id", id, "error", err)
		} else if info.State.Running {
			if info.IP != "" {
				endpoint = info.IP
			}
			if adbBindings, ok := info.Ports["5555/tcp"]; ok && len(adbBindings) > 0 {
				if adbBindings[0].HostPort != "" {
					endpoint = fmt.Sprintf("127.0.0.1:%s", adbBindings[0].HostPort)
				}
			}
			break
		}
		time.Sleep(2 * time.Second)
	}

	now := time.Now()
	if err := s.repo.Update(ctx, &types.Instance{
		ID:        id,
		Status:    types.StatusRunning,
		Endpoint:  endpoint,
		StartedAt: &now,
		UpdatedAt: time.Now(),
	}); err != nil {
		s.logger.Error("failed to update instance after start", "instance_id", id, "error", err)
	}

	s.logger.Info("instance container started", "instance_id", id, "endpoint", endpoint)
}

// asyncDeleteInstance deletes instance asynchronously via container API
func (s *instanceService) asyncDeleteInstance(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	instance, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error("failed to get instance for deletion", "instance_id", id, "error", err)
		_ = s.repo.Delete(ctx, id)
		return
	}
	if instance == nil {
		_ = s.repo.Delete(ctx, id)
		return
	}

	if s.containerClient != nil && instance.ContainerID != "" {
		// Stop first, then delete
		_ = s.containerClient.StopContainer(ctx, instance.ContainerID, 10)
		if err := s.containerClient.DeleteContainer(ctx, instance.ContainerID, true); err != nil {
			s.logger.Error("failed to delete container", "instance_id", id, "container_id", instance.ContainerID, "error", err)
		}
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("failed to delete instance", "instance_id", id, "error", err)
	}

	s.logger.Info("instance deleted", "instance_id", id)
}
