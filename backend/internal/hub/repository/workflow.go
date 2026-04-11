// Package repository provides workflow data access
package repository

import (
	"context"
	"time"

	"gaas-platform/backend/internal/hub/types"

	"gorm.io/gorm"
)

// WorkflowRepository provides workflow template data access
type WorkflowRepository struct {
	db *gorm.DB
}

// NewWorkflowRepository creates a new workflow repository
func NewWorkflowRepository(db *gorm.DB) *WorkflowRepository {
	return &WorkflowRepository{db: db}
}

// AutoMigrate runs database migration
func (r *WorkflowRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&types.WorkflowTemplate{}, &types.WorkflowVersion{}, &types.WorkflowExecution{})
}

// Create creates a new workflow template
func (r *WorkflowRepository) Create(ctx context.Context, workflow *types.WorkflowTemplate) error {
	return r.db.WithContext(ctx).Create(workflow).Error
}

// GetByID retrieves a workflow template by ID
func (r *WorkflowRepository) GetByID(ctx context.Context, id string) (*types.WorkflowTemplate, error) {
	var workflow types.WorkflowTemplate
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&workflow).Error
	return &workflow, err
}

// GetByName retrieves a workflow template by name
func (r *WorkflowRepository) GetByName(ctx context.Context, userID string, name string) (*types.WorkflowTemplate, error) {
	var workflow types.WorkflowTemplate
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND name = ?", userID, name).
		First(&workflow).Error
	return &workflow, err
}

// List lists workflow templates with filters
func (r *WorkflowRepository) List(ctx context.Context, userID string, category string, status string) ([]*types.WorkflowTemplate, error) {
	var workflows []*types.WorkflowTemplate
	query := r.db.WithContext(ctx)

	if userID != "" {
		query = query.Where("user_id = ? OR is_public = ?", userID, true)
	}
	if category != "" {
		query = query.Where("category = ?", category)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Order("created_at DESC").Find(&workflows).Error
	return workflows, err
}

// ListByWorkbench lists workflow templates for a workbench
func (r *WorkflowRepository) ListByWorkbench(ctx context.Context, userID string, workbenchID string) ([]*types.WorkflowTemplate, error) {
	var workflows []*types.WorkflowTemplate
	err := r.db.WithContext(ctx).
		Where("(user_id = ? OR is_public = ?) AND (workbench_id = ? OR workbench_id = '')", userID, true, workbenchID).
		Order("created_at DESC").
		Find(&workflows).Error
	return workflows, err
}

// ListPublic lists public workflow templates
func (r *WorkflowRepository) ListPublic(ctx context.Context, category string) ([]*types.WorkflowTemplate, error) {
	var workflows []*types.WorkflowTemplate
	query := r.db.WithContext(ctx).Where("is_public = ? AND status = ?", true, types.WorkflowStatusPublished)

	if category != "" {
		query = query.Where("category = ?", category)
	}

	err := query.Order("created_at DESC").Find(&workflows).Error
	return workflows, err
}

// Update updates a workflow template
func (r *WorkflowRepository) Update(ctx context.Context, workflow *types.WorkflowTemplate) error {
	workflow.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(workflow).Error
}

// UpdateStatus updates workflow status
func (r *WorkflowRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	return r.db.WithContext(ctx).
		Model(&types.WorkflowTemplate{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error
}

// UpdateVersion increments workflow version
func (r *WorkflowRepository) UpdateVersion(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&types.WorkflowTemplate{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"version":    gorm.Expr("version + 1"),
			"updated_at": time.Now(),
		}).Error
}

// Delete deletes a workflow template
func (r *WorkflowRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.WorkflowTemplate{}, "id = ?", id).Error
}

// Version Repository Methods

// CreateVersion creates a new workflow version
func (r *WorkflowRepository) CreateVersion(ctx context.Context, version *types.WorkflowVersion) error {
	return r.db.WithContext(ctx).Create(version).Error
}

// GetVersion retrieves a workflow version
func (r *WorkflowRepository) GetVersion(ctx context.Context, workflowID string, version int) (*types.WorkflowVersion, error) {
	var v types.WorkflowVersion
	err := r.db.WithContext(ctx).
		Where("workflow_id = ? AND version = ?", workflowID, version).
		First(&v).Error
	return &v, err
}

// ListVersions lists all versions of a workflow
func (r *WorkflowRepository) ListVersions(ctx context.Context, workflowID string) ([]*types.WorkflowVersion, error) {
	var versions []*types.WorkflowVersion
	err := r.db.WithContext(ctx).
		Where("workflow_id = ?", workflowID).
		Order("version DESC").
		Find(&versions).Error
	return versions, err
}

// Execution Repository Methods

// CreateExecution creates a workflow execution record
func (r *WorkflowRepository) CreateExecution(ctx context.Context, execution *types.WorkflowExecution) error {
	return r.db.WithContext(ctx).Create(execution).Error
}

// GetExecution retrieves a workflow execution
func (r *WorkflowRepository) GetExecution(ctx context.Context, id string) (*types.WorkflowExecution, error) {
	var execution types.WorkflowExecution
	err := r.db.WithContext(ctx).First(&execution, "id = ?", id).Error
	return &execution, err
}

// UpdateExecution updates a workflow execution
func (r *WorkflowRepository) UpdateExecution(ctx context.Context, execution *types.WorkflowExecution) error {
	return r.db.WithContext(ctx).Save(execution).Error
}

// ListExecutions lists workflow executions
func (r *WorkflowRepository) ListExecutions(ctx context.Context, workflowID string, userID string, limit int) ([]*types.WorkflowExecution, error) {
	if limit <= 0 {
		limit = 100
	}
	var executions []*types.WorkflowExecution
	query := r.db.WithContext(ctx)

	if workflowID != "" {
		query = query.Where("workflow_id = ?", workflowID)
	}
	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	err := query.Order("created_at DESC").Limit(limit).Find(&executions).Error
	return executions, err
}
