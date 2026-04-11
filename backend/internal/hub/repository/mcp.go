// Package repository provides MCP data access
package repository

import (
	"context"
	"time"

	"gaas-platform/backend/internal/hub/types"

	"gorm.io/gorm"
)

// IMCPRepository defines MCP repository interface
type IMCPRepository interface {
	AutoMigrate() error
	Create(ctx context.Context, mcp *types.MCPConfig) error
	GetByID(ctx context.Context, id string) (*types.MCPConfig, error)
	List(ctx context.Context, userID string, workbenchID string) ([]*types.MCPConfig, error)
	ListByType(ctx context.Context, mcpType string) ([]*types.MCPConfig, error)
	ListByStatus(ctx context.Context, status string) ([]*types.MCPConfig, error)
	ListActive(ctx context.Context) ([]*types.MCPConfig, error)
	Update(ctx context.Context, mcp *types.MCPConfig) error
	UpdateStatus(ctx context.Context, id string, status string) error
	UpdateHealthStatus(ctx context.Context, id string, healthStatus types.JSONB) error
	Delete(ctx context.Context, id string) error
	CountByUser(ctx context.Context, userID string) (int64, error)
	CreateHealthCheck(ctx context.Context, check *types.MCPHealthCheck) error
	GetLatestHealthCheck(ctx context.Context, mcpID string) (*types.MCPHealthCheck, error)
	ListHealthChecks(ctx context.Context, mcpID string, limit int) ([]*types.MCPHealthCheck, error)
}

// MCPRepository provides MCP server data access
type MCPRepository struct {
	db *gorm.DB
}

// NewMCPRepository creates a new MCP repository
func NewMCPRepository(db *gorm.DB) IMCPRepository {
	return &MCPRepository{db: db}
}

// AutoMigrate runs database migration
func (r *MCPRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&types.MCPConfig{}, &types.MCPHealthCheck{})
}

// Create creates a new MCP server config
func (r *MCPRepository) Create(ctx context.Context, mcp *types.MCPConfig) error {
	return r.db.WithContext(ctx).Create(mcp).Error
}

// GetByID retrieves an MCP config by ID
func (r *MCPRepository) GetByID(ctx context.Context, id string) (*types.MCPConfig, error) {
	var mcp types.MCPConfig
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&mcp).Error
	return &mcp, err
}

// List lists MCP configs with filters
func (r *MCPRepository) List(ctx context.Context, userID string, workbenchID string) ([]*types.MCPConfig, error) {
	var mcps []*types.MCPConfig
	query := r.db.WithContext(ctx)

	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}
	if workbenchID != "" {
		query = query.Where("workbench_id = ? OR workbench_id = ''", workbenchID)
	}

	err := query.Order("created_at DESC").Find(&mcps).Error
	return mcps, err
}

// ListByType lists MCP configs by type
func (r *MCPRepository) ListByType(ctx context.Context, mcpType string) ([]*types.MCPConfig, error) {
	var mcps []*types.MCPConfig
	err := r.db.WithContext(ctx).
		Where("type = ?", mcpType).
		Order("created_at DESC").
		Find(&mcps).Error
	return mcps, err
}

// ListByStatus lists MCP configs by status
func (r *MCPRepository) ListByStatus(ctx context.Context, status string) ([]*types.MCPConfig, error) {
	var mcps []*types.MCPConfig
	err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Order("created_at DESC").
		Find(&mcps).Error
	return mcps, err
}

// ListActive lists all active MCP configs
func (r *MCPRepository) ListActive(ctx context.Context) ([]*types.MCPConfig, error) {
	var mcps []*types.MCPConfig
	err := r.db.WithContext(ctx).
		Where("status = ?", types.MCPStatusActive).
		Order("created_at DESC").
		Find(&mcps).Error
	return mcps, err
}

// Update updates an MCP config
func (r *MCPRepository) Update(ctx context.Context, mcp *types.MCPConfig) error {
	mcp.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(mcp).Error
}

// UpdateStatus updates MCP status
func (r *MCPRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	return r.db.WithContext(ctx).
		Model(&types.MCPConfig{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error
}

// UpdateHealthStatus updates MCP health status
func (r *MCPRepository) UpdateHealthStatus(ctx context.Context, id string, healthStatus types.JSONB) error {
	return r.db.WithContext(ctx).
		Model(&types.MCPConfig{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"health_status": healthStatus,
			"updated_at":    time.Now(),
		}).Error
}

// Delete deletes an MCP config
func (r *MCPRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.MCPConfig{}, "id = ?", id).Error
}

// CountByUser counts MCP configs by user
func (r *MCPRepository) CountByUser(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&types.MCPConfig{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}

// HealthCheck Repository Methods

// CreateHealthCheck creates a health check record
func (r *MCPRepository) CreateHealthCheck(ctx context.Context, check *types.MCPHealthCheck) error {
	return r.db.WithContext(ctx).Create(check).Error
}

// GetLatestHealthCheck gets the latest health check for an MCP
func (r *MCPRepository) GetLatestHealthCheck(ctx context.Context, mcpID string) (*types.MCPHealthCheck, error) {
	var check types.MCPHealthCheck
	err := r.db.WithContext(ctx).
		Where("mcp_id = ?", mcpID).
		Order("created_at DESC").
		First(&check).Error
	return &check, err
}

// ListHealthChecks lists health check history
func (r *MCPRepository) ListHealthChecks(ctx context.Context, mcpID string, limit int) ([]*types.MCPHealthCheck, error) {
	if limit <= 0 {
		limit = 100
	}
	var checks []*types.MCPHealthCheck
	err := r.db.WithContext(ctx).
		Where("mcp_id = ?", mcpID).
		Order("created_at DESC").
		Limit(limit).
		Find(&checks).Error
	return checks, err
}
