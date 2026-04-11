// Package deployment provides agent deployment repository
package deployment

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Repository provides data access for agent deployments
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new deployment repository
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// AutoMigrate runs database migration
func (r *Repository) AutoMigrate() error {
	return r.db.AutoMigrate(&AgentDeployment{}, &DeploymentEvent{})
}

// Create creates a new deployment
func (r *Repository) Create(ctx context.Context, deployment *AgentDeployment) error {
	return r.db.WithContext(ctx).Create(deployment).Error
}

// GetByID retrieves a deployment by ID
func (r *Repository) GetByID(ctx context.Context, id string) (*AgentDeployment, error) {
	var deployment AgentDeployment
	err := r.db.WithContext(ctx).
		Where("id = ? AND is_deleted = ?", id, false).
		First(&deployment).Error
	return &deployment, err
}

// GetByName retrieves a deployment by name (for same user/workspace)
func (r *Repository) GetByName(ctx context.Context, name string, userID string, workspaceID string) (*AgentDeployment, error) {
	var deployment AgentDeployment
	query := r.db.WithContext(ctx).
		Where("name = ? AND user_id = ? AND is_deleted = ?", name, userID, false)

	if workspaceID != "" {
		query = query.Where("workspace_id = ?", workspaceID)
	}

	err := query.First(&deployment).Error
	return &deployment, err
}

// Update updates a deployment
func (r *Repository) Update(ctx context.Context, deployment *AgentDeployment) error {
	deployment.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(deployment).Error
}

// Delete soft deletes a deployment
func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&AgentDeployment{}).
		Where("id = ?", id).
		Update("is_deleted", true).Error
}

// HardDelete permanently deletes a deployment
func (r *Repository) HardDelete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&AgentDeployment{}).Error
}

// List lists deployments with filters
func (r *Repository) List(ctx context.Context, req *ListDeploymentsRequest) ([]AgentDeployment, int64, error) {
	query := r.db.WithContext(ctx).
		Model(&AgentDeployment{}).
		Where("is_deleted = ? AND is_active = ?", false, true)

	// Apply filters
	if req.UserID != "" {
		query = query.Where("user_id = ?", req.UserID)
	}
	if req.WorkspaceID != "" {
		query = query.Where("workspace_id = ?", req.WorkspaceID)
	}
	if req.Workbench != "" {
		query = query.Where("workbench = ?", req.Workbench)
	}
	if req.AgentID != "" {
		query = query.Where("agent_id = ?", req.AgentID)
	}
	if req.AgentType != "" {
		query = query.Where("agent_type = ?", req.AgentType)
	}
	if req.TargetType != "" {
		query = query.Where("target_type = ?", req.TargetType)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}

	// Count total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Pagination
	offset := (req.Page - 1) * req.PageSize
	if offset < 0 {
		offset = 0
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	var deployments []AgentDeployment
	err := query.
		Order("created_at DESC").
		Offset(offset).
		Limit(req.PageSize).
		Find(&deployments).Error

	return deployments, total, err
}

// ListByUser lists deployments by user
func (r *Repository) ListByUser(ctx context.Context, userID string, limit int) ([]AgentDeployment, error) {
	if limit <= 0 {
		limit = 20
	}

	var deployments []AgentDeployment
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_deleted = ? AND is_active = ?", userID, false, true).
		Order("created_at DESC").
		Limit(limit).
		Find(&deployments).Error

	return deployments, err
}

// ListByWorkspace lists deployments by workspace
func (r *Repository) ListByWorkspace(ctx context.Context, workspaceID string, limit int) ([]AgentDeployment, error) {
	if limit <= 0 {
		limit = 20
	}

	var deployments []AgentDeployment
	err := r.db.WithContext(ctx).
		Where("workspace_id = ? AND is_deleted = ? AND is_active = ?", workspaceID, false, true).
		Order("created_at DESC").
		Limit(limit).
		Find(&deployments).Error

	return deployments, err
}

// ListByAgent lists deployments for an agent
func (r *Repository) ListByAgent(ctx context.Context, agentID string, limit int) ([]AgentDeployment, error) {
	if limit <= 0 {
		limit = 20
	}

	var deployments []AgentDeployment
	err := r.db.WithContext(ctx).
		Where("agent_id = ? AND is_deleted = ? AND is_active = ?", agentID, false, true).
		Order("created_at DESC").
		Limit(limit).
		Find(&deployments).Error

	return deployments, err
}

// ListByStatus lists deployments by status
func (r *Repository) ListByStatus(ctx context.Context, status DeploymentStatus, limit int) ([]AgentDeployment, error) {
	if limit <= 0 {
		limit = 100
	}

	var deployments []AgentDeployment
	err := r.db.WithContext(ctx).
		Where("status = ? AND is_deleted = ? AND is_active = ?", status, false, true).
		Order("created_at ASC").
		Limit(limit).
		Find(&deployments).Error

	return deployments, err
}

// UpdateStatus updates deployment status
func (r *Repository) UpdateStatus(ctx context.Context, deploymentID string, status DeploymentStatus, message string) error {
	updates := map[string]interface{}{
		"status":         status,
		"status_message": message,
		"updated_at":     time.Now(),
	}

	return r.db.WithContext(ctx).
		Model(&AgentDeployment{}).
		Where("id = ?", deploymentID).
		Updates(updates).Error
}

// UpdateRuntimeInfo updates deployment runtime info
func (r *Repository) UpdateRuntimeInfo(ctx context.Context, deploymentID string, runtimeInfo RuntimeInfo) error {
	return r.db.WithContext(ctx).
		Model(&AgentDeployment{}).
		Where("id = ?", deploymentID).
		Update("runtime_info", runtimeInfo).Error
}

// CreateEvent creates a deployment event
func (r *Repository) CreateEvent(ctx context.Context, event *DeploymentEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

// GetEvents retrieves deployment events
func (r *Repository) GetEvents(ctx context.Context, deploymentID string, limit int) ([]DeploymentEvent, error) {
	if limit <= 0 {
		limit = 100
	}

	var events []DeploymentEvent
	err := r.db.WithContext(ctx).
		Where("deployment_id = ?", deploymentID).
		Order("created_at DESC").
		Limit(limit).
		Find(&events).Error

	return events, err
}

// GetEventsByType retrieves deployment events by type
func (r *Repository) GetEventsByType(ctx context.Context, deploymentID string, eventType DeploymentEventType, limit int) ([]DeploymentEvent, error) {
	if limit <= 0 {
		limit = 100
	}

	var events []DeploymentEvent
	err := r.db.WithContext(ctx).
		Where("deployment_id = ? AND event_type = ?", deploymentID, eventType).
		Order("created_at DESC").
		Limit(limit).
		Find(&events).Error

	return events, err
}

// CountByStatus counts deployments by status
func (r *Repository) CountByStatus(ctx context.Context, userID string) (map[DeploymentStatus]int64, error) {
	var results []struct {
		Status DeploymentStatus
		Count  int64
	}

	query := r.db.WithContext(ctx).
		Model(&AgentDeployment{}).
		Select("status, COUNT(*) as count").
		Where("is_deleted = ? AND is_active = ?", false, true)

	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	err := query.Group("status").Scan(&results).Error
	if err != nil {
		return nil, err
	}

	statusCount := make(map[DeploymentStatus]int64)
	for _, r := range results {
		statusCount[r.Status] = r.Count
	}

	return statusCount, nil
}

// GetRunningDeployments gets running deployments that need health checks
func (r *Repository) GetRunningDeployments(ctx context.Context, limit int) ([]AgentDeployment, error) {
	if limit <= 0 {
		limit = 100
	}

	var deployments []AgentDeployment
	err := r.db.WithContext(ctx).
		Where("status = ? AND is_deleted = ? AND is_active = ?", DeploymentStatusRunning, false, true).
		Where("health_check->>'enabled' = 'true'").
		Order("updated_at ASC").
		Limit(limit).
		Find(&deployments).Error

	return deployments, err
}

// GetStaleDeployments gets deployments that haven't been updated recently
func (r *Repository) GetStaleDeployments(ctx context.Context, staleDuration time.Duration, limit int) ([]AgentDeployment, error) {
	if limit <= 0 {
		limit = 100
	}

	cutoffTime := time.Now().Add(-staleDuration)

	var deployments []AgentDeployment
	err := r.db.WithContext(ctx).
		Where("status IN ? AND is_deleted = ? AND is_active = ?",
			[]DeploymentStatus{DeploymentStatusPending, DeploymentStatusScheduling, DeploymentStatusCreating},
			false, true).
		Where("updated_at < ?", cutoffTime).
		Order("updated_at ASC").
		Limit(limit).
		Find(&deployments).Error

	return deployments, err
}
