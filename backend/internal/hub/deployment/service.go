// Package deployment provides agent deployment service
package deployment

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Service provides deployment business logic
type Service struct {
	repo             *Repository
	harvestController DeploymentController
	k8sController    DeploymentController
	edgeController   DeploymentController
}

// NewService creates a new deployment service
func NewService(
	repo *Repository,
	harvestController DeploymentController,
	k8sController DeploymentController,
	edgeController DeploymentController,
) *Service {
	return &Service{
		repo:             repo,
		harvestController: harvestController,
		k8sController:    k8sController,
		edgeController:   edgeController,
	}
}

// CreateDeployment creates a new deployment
func (s *Service) CreateDeployment(ctx context.Context, req *CreateDeploymentRequest, userID string) (*AgentDeployment, error) {
	// Check if deployment with same name exists
	existing, _ := s.repo.GetByName(ctx, req.Name, userID, req.WorkspaceID)
	if existing != nil {
		return nil, fmt.Errorf("deployment with name '%s' already exists", req.Name)
	}

	// Validate target type
	controller := s.getController(req.TargetType)
	if controller == nil {
		return nil, fmt.Errorf("unsupported deployment target: %s", req.TargetType)
	}

	// Create deployment record
	deployment := &AgentDeployment{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		Version:     req.Version,

		AgentID:     req.AgentID,
		AgentType:   req.AgentType,
		AgentConfig: req.AgentConfig,

		TargetType:   req.TargetType,
		TargetNodeID: req.TargetNodeID,
		TargetRegion: req.TargetRegion,

		Resources:     req.Resources,
		EnvVars:       req.EnvVars,
		NetworkConfig: req.NetworkConfig,
		StorageConfig: req.StorageConfig,
		HealthCheck:   req.HealthCheck,

		UserID:      userID,
		WorkspaceID: req.WorkspaceID,
		Workbench:   req.Workbench,

		Status:      DeploymentStatusPending,
		Tags:        req.Tags,
		IsActive:    true,
		IsDeleted:   false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Set scheduled time
	if req.ScheduledAt != nil {
		deployment.ScheduledAt = req.ScheduledAt
		deployment.Status = DeploymentStatusPending
	}

	if err := s.repo.Create(ctx, deployment); err != nil {
		return nil, fmt.Errorf("failed to create deployment: %w", err)
	}

	// Create event
	s.createEvent(ctx, deployment.ID, DeploymentEventCreated, "Deployment created", nil)

	// Auto-start if not scheduled
	if deployment.ScheduledAt == nil {
		go func() {
			bgCtx := context.Background()
			if err := s.StartDeployment(bgCtx, deployment.ID, userID); err != nil {
				// Log error but don't fail the creation
				fmt.Printf("Failed to auto-start deployment %s: %v\n", deployment.ID, err)
			}
		}()
	}

	return deployment, nil
}

// GetDeployment retrieves a deployment by ID
func (s *Service) GetDeployment(ctx context.Context, deploymentID string, userID string) (*AgentDeployment, error) {
	deployment, err := s.repo.GetByID(ctx, deploymentID)
	if err != nil {
		return nil, fmt.Errorf("deployment not found: %w", err)
	}

	// Check ownership
	if deployment.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	return deployment, nil
}

// UpdateDeployment updates a deployment
func (s *Service) UpdateDeployment(ctx context.Context, deploymentID string, req *UpdateDeploymentRequest, userID string) (*AgentDeployment, error) {
	deployment, err := s.repo.GetByID(ctx, deploymentID)
	if err != nil {
		return nil, fmt.Errorf("deployment not found: %w", err)
	}

	// Check ownership
	if deployment.UserID != userID {
		return nil, fmt.Errorf("only owner can update deployment")
	}

	// Cannot update running deployments
	if deployment.Status == DeploymentStatusRunning {
		return nil, fmt.Errorf("cannot update running deployment, please stop it first")
	}

	// Update fields
	if req.Name != nil {
		deployment.Name = *req.Name
	}
	if req.Description != nil {
		deployment.Description = *req.Description
	}
	if req.Version != nil {
		deployment.Version = *req.Version
	}
	if req.AgentConfig != nil {
		deployment.AgentConfig = req.AgentConfig
	}
	if req.Resources != nil {
		deployment.Resources = *req.Resources
	}
	if req.EnvVars != nil {
		deployment.EnvVars = req.EnvVars
	}
	if req.NetworkConfig != nil {
		deployment.NetworkConfig = *req.NetworkConfig
	}
	if req.StorageConfig != nil {
		deployment.StorageConfig = *req.StorageConfig
	}
	if req.HealthCheck != nil {
		deployment.HealthCheck = *req.HealthCheck
	}
	if req.Tags != nil {
		deployment.Tags = req.Tags
	}

	deployment.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, deployment); err != nil {
		return nil, fmt.Errorf("failed to update deployment: %w", err)
	}

	return deployment, nil
}

// DeleteDeployment deletes a deployment
func (s *Service) DeleteDeployment(ctx context.Context, deploymentID string, userID string, force bool) error {
	deployment, err := s.repo.GetByID(ctx, deploymentID)
	if err != nil {
		return fmt.Errorf("deployment not found: %w", err)
	}

	// Check ownership
	if deployment.UserID != userID {
		return fmt.Errorf("only owner can delete deployment")
	}

	// Stop if running
	if deployment.Status == DeploymentStatusRunning {
		if err := s.StopDeployment(ctx, deploymentID, userID, force); err != nil {
			if !force {
				return fmt.Errorf("failed to stop deployment: %w", err)
			}
		}
	}

	// Delete resources
	controller := s.getController(deployment.TargetType)
	if controller != nil {
		if err := controller.Delete(ctx, deployment); err != nil {
			return fmt.Errorf("failed to delete deployment resources: %w", err)
		}
	}

	// Soft delete
	if err := s.repo.Delete(ctx, deploymentID); err != nil {
		return fmt.Errorf("failed to delete deployment: %w", err)
	}

	// Create event
	s.createEvent(ctx, deploymentID, DeploymentEventDeleted, "Deployment deleted", nil)

	return nil
}

// StartDeployment starts a deployment
func (s *Service) StartDeployment(ctx context.Context, deploymentID string, userID string) error {
	deployment, err := s.repo.GetByID(ctx, deploymentID)
	if err != nil {
		return fmt.Errorf("deployment not found: %w", err)
	}

	// Check ownership
	if deployment.UserID != userID {
		return fmt.Errorf("permission denied")
	}

	// Check current status
	if deployment.Status == DeploymentStatusRunning {
		return fmt.Errorf("deployment is already running")
	}

	if deployment.Status == DeploymentStatusStarting {
		return fmt.Errorf("deployment is already starting")
	}

	// Get controller
	controller := s.getController(deployment.TargetType)
	if controller == nil {
		return fmt.Errorf("unsupported deployment target: %s", deployment.TargetType)
	}

	// Update status to starting
	if err := s.repo.UpdateStatus(ctx, deploymentID, DeploymentStatusStarting, "Starting deployment"); err != nil {
		return err
	}

	// Start deployment
	if err := controller.Start(ctx, deployment); err != nil {
		s.repo.UpdateStatus(ctx, deploymentID, DeploymentStatusFailed, fmt.Sprintf("Failed to start: %v", err))
		s.createEvent(ctx, deploymentID, DeploymentEventFailed, fmt.Sprintf("Failed to start: %v", err), nil)
		return fmt.Errorf("failed to start deployment: %w", err)
	}

	// Update status to running
	now := time.Now()
	deployment.Status = DeploymentStatusRunning
	deployment.StartedAt = &now
	deployment.RuntimeInfo.StartedAt = &now
	if err := s.repo.Update(ctx, deployment); err != nil {
		return err
	}

	// Create event
	s.createEvent(ctx, deploymentID, DeploymentEventStarted, "Deployment started", nil)

	return nil
}

// StopDeployment stops a deployment
func (s *Service) StopDeployment(ctx context.Context, deploymentID string, userID string, force bool) error {
	deployment, err := s.repo.GetByID(ctx, deploymentID)
	if err != nil {
		return fmt.Errorf("deployment not found: %w", err)
	}

	// Check ownership
	if deployment.UserID != userID {
		return fmt.Errorf("permission denied")
	}

	// Check current status
	if deployment.Status == DeploymentStatusStopped {
		return fmt.Errorf("deployment is already stopped")
	}

	if deployment.Status == DeploymentStatusStopping {
		return fmt.Errorf("deployment is already stopping")
	}

	// Get controller
	controller := s.getController(deployment.TargetType)
	if controller == nil {
		return fmt.Errorf("unsupported deployment target: %s", deployment.TargetType)
	}

	// Update status to stopping
	if err := s.repo.UpdateStatus(ctx, deploymentID, DeploymentStatusStopping, "Stopping deployment"); err != nil {
		return err
	}

	// Stop deployment
	if err := controller.Stop(ctx, deployment, force); err != nil {
		return fmt.Errorf("failed to stop deployment: %w", err)
	}

	// Update status to stopped
	now := time.Now()
	deployment.Status = DeploymentStatusStopped
	deployment.StoppedAt = &now
	if err := s.repo.Update(ctx, deployment); err != nil {
		return err
	}

	// Create event
	s.createEvent(ctx, deploymentID, DeploymentEventStopped, "Deployment stopped", nil)

	return nil
}

// RestartDeployment restarts a deployment
func (s *Service) RestartDeployment(ctx context.Context, deploymentID string, userID string, force bool) error {
	// Stop first
	if err := s.StopDeployment(ctx, deploymentID, userID, force); err != nil {
		return err
	}

	// Update status to restarting
	if err := s.repo.UpdateStatus(ctx, deploymentID, DeploymentStatusRestarting, "Restarting deployment"); err != nil {
		return err
	}

	// Wait a moment for graceful shutdown
	time.Sleep(2 * time.Second)

	// Start again
	return s.StartDeployment(ctx, deploymentID, userID)
}

// ListDeployments lists deployments
func (s *Service) ListDeployments(ctx context.Context, req *ListDeploymentsRequest) (*ListDeploymentsResponse, error) {
	deployments, total, err := s.repo.List(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list deployments: %w", err)
	}

	return &ListDeploymentsResponse{
		Total: total,
		Page:  req.Page,
		Items: deployments,
	}, nil
}

// GetDeploymentEvents gets deployment events
func (s *Service) GetDeploymentEvents(ctx context.Context, deploymentID string, userID string, limit int) ([]DeploymentEvent, error) {
	// Verify ownership
	deployment, err := s.repo.GetByID(ctx, deploymentID)
	if err != nil {
		return nil, fmt.Errorf("deployment not found: %w", err)
	}
	if deployment.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	return s.repo.GetEvents(ctx, deploymentID, limit)
}

// GetDeploymentLogs gets deployment logs
func (s *Service) GetDeploymentLogs(ctx context.Context, deploymentID string, userID string, lines int) (*GetLogsResponse, error) {
	// Verify ownership
	deployment, err := s.repo.GetByID(ctx, deploymentID)
	if err != nil {
		return nil, fmt.Errorf("deployment not found: %w", err)
	}
	if deployment.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	// Get controller
	controller := s.getController(deployment.TargetType)
	if controller == nil {
		return nil, fmt.Errorf("unsupported deployment target: %s", deployment.TargetType)
	}

	logs, err := controller.GetLogs(ctx, deployment, lines)
	if err != nil {
		return nil, fmt.Errorf("failed to get logs: %w", err)
	}

	return &GetLogsResponse{
		DeploymentID: deploymentID,
		Logs:         logs,
	}, nil
}

// GetDeploymentMetrics gets deployment metrics
func (s *Service) GetDeploymentMetrics(ctx context.Context, deploymentID string, userID string) (*GetMetricsResponse, error) {
	// Verify ownership
	deployment, err := s.repo.GetByID(ctx, deploymentID)
	if err != nil {
		return nil, fmt.Errorf("deployment not found: %w", err)
	}
	if deployment.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	// Get controller
	controller := s.getController(deployment.TargetType)
	if controller == nil {
		return nil, fmt.Errorf("unsupported deployment target: %s", deployment.TargetType)
	}

	metrics, err := controller.GetMetrics(ctx, deployment)
	if err != nil {
		return nil, fmt.Errorf("failed to get metrics: %w", err)
	}

	return &GetMetricsResponse{
		DeploymentID: deploymentID,
		Metrics:      metrics,
		Timestamp:    time.Now(),
	}, nil
}

// GetAvailableNodes gets available nodes for deployment
func (s *Service) GetAvailableNodes(ctx context.Context, targetType DeploymentTarget, region string) ([]NodeInfo, error) {
	controller := s.getController(targetType)
	if controller == nil {
		return nil, fmt.Errorf("unsupported deployment target: %s", targetType)
	}

	return controller.GetNodes(ctx, region)
}

// SyncDeploymentStatus syncs deployment status from the underlying platform
func (s *Service) SyncDeploymentStatus(ctx context.Context, deploymentID string) error {
	deployment, err := s.repo.GetByID(ctx, deploymentID)
	if err != nil {
		return fmt.Errorf("deployment not found: %w", err)
	}

	// Skip if deployment is not in a running state
	if deployment.Status != DeploymentStatusRunning &&
		deployment.Status != DeploymentStatusStarting {
		return nil
	}

	// Get controller
	controller := s.getController(deployment.TargetType)
	if controller == nil {
		return nil
	}

	// Get status from controller
	status, runtimeInfo, err := controller.GetStatus(ctx, deployment)
	if err != nil {
		return fmt.Errorf("failed to get deployment status: %w", err)
	}

	// Update if status changed
	if status != deployment.Status {
		if err := s.repo.UpdateStatus(ctx, deploymentID, status, "Status synced from controller"); err != nil {
			return err
		}
	}

	// Update runtime info
	if runtimeInfo != nil {
		deployment.RuntimeInfo = *runtimeInfo
		if err := s.repo.Update(ctx, deployment); err != nil {
			return err
		}
	}

	return nil
}

// getController returns the appropriate controller for the target type
func (s *Service) getController(targetType DeploymentTarget) DeploymentController {
	switch targetType {
	case DeploymentTargetHarvest:
		return s.harvestController
	case DeploymentTargetK8s:
		return s.k8sController
	case DeploymentTargetEdge:
		return s.edgeController
	default:
		return nil
	}
}

// createEvent creates a deployment event
func (s *Service) createEvent(ctx context.Context, deploymentID string, eventType DeploymentEventType, message string, metadata JSONB) {
	event := &DeploymentEvent{
		ID:           uuid.New().String(),
		DeploymentID: deploymentID,
		EventType:    eventType,
		Message:      message,
		Metadata:     metadata,
		CreatedAt:    time.Now(),
	}

	// Don't fail if event creation fails
	if err := s.repo.CreateEvent(ctx, event); err != nil {
		fmt.Printf("Failed to create event: %v\n", err)
	}
}

// DeploymentController defines the interface for deployment controllers
type DeploymentController interface {
	// Start starts a deployment
	Start(ctx context.Context, deployment *AgentDeployment) error

	// Stop stops a deployment
	Stop(ctx context.Context, deployment *AgentDeployment, force bool) error

	// Delete deletes a deployment
	Delete(ctx context.Context, deployment *AgentDeployment) error

	// GetStatus gets the status of a deployment
	GetStatus(ctx context.Context, deployment *AgentDeployment) (DeploymentStatus, *RuntimeInfo, error)

	// GetLogs gets logs from a deployment
	GetLogs(ctx context.Context, deployment *AgentDeployment, lines int) ([]DeploymentLog, error)

	// GetMetrics gets metrics from a deployment
	GetMetrics(ctx context.Context, deployment *AgentDeployment) (map[string]interface{}, error)

	// GetNodes gets available nodes for deployment
	GetNodes(ctx context.Context, region string) ([]NodeInfo, error)
}
