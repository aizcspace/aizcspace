// Package storage provides repository implementations for workflow data access.
package storage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	// ErrWorkflowNotFound is returned when a workflow is not found
	ErrWorkflowNotFound = errors.New("workflow not found")
	// ErrWorkflowVersionNotFound is returned when a workflow version is not found
	ErrWorkflowVersionNotFound = errors.New("workflow version not found")
	// ErrWorkflowRunNotFound is returned when a workflow run is not found
	ErrWorkflowRunNotFound = errors.New("workflow run not found")
	// ErrNodeRunNotFound is returned when a node run is not found
	ErrNodeRunNotFound = errors.New("node run not found")
	// ErrTemplateNotFound is returned when a template is not found
	ErrTemplateNotFound = errors.New("template not found")
	// ErrDuplicateWorkflow is returned when a workflow with the same name exists
	ErrDuplicateWorkflow = errors.New("workflow with this name already exists")
	// ErrInvalidWorkflowStatus is returned when workflow status is invalid for the operation
	ErrInvalidWorkflowStatus = errors.New("invalid workflow status")
)

// WorkflowRepository defines the interface for workflow data access
type WorkflowRepository interface {
	// Create creates a new workflow
	Create(ctx context.Context, workflow *Workflow) error
	// GetByID retrieves a workflow by ID
	GetByID(ctx context.Context, id string) (*Workflow, error)
	// GetByIDWithVersions retrieves a workflow by ID with its versions
	GetByIDWithVersions(ctx context.Context, id string) (*Workflow, error)
	// Update updates a workflow
	Update(ctx context.Context, workflow *Workflow) error
	// Delete soft deletes a workflow
	Delete(ctx context.Context, id string) error
	// List retrieves a list of workflows with pagination and filtering
	List(ctx context.Context, filter WorkflowFilter) ([]*Workflow, int64, error)
	// Publish publishes a workflow (changes status from draft to active)
	Publish(ctx context.Context, id string) error
	// Archive archives a workflow
	Archive(ctx context.Context, id string) error
	// IncrementVersion increments the workflow version
	IncrementVersion(ctx context.Context, id string) error
	// Clone creates a copy of a workflow
	Clone(ctx context.Context, id string, newName string, ownerID string) (*Workflow, error)
}

// WorkflowVersionRepository defines the interface for workflow version data access
type WorkflowVersionRepository interface {
	// Create creates a new workflow version
	Create(ctx context.Context, version *WorkflowVersion) error
	// GetByID retrieves a version by ID
	GetByID(ctx context.Context, id string) (*WorkflowVersion, error)
	// GetByWorkflowAndVersion retrieves a specific version of a workflow
	GetByWorkflowAndVersion(ctx context.Context, workflowID string, version int) (*WorkflowVersion, error)
	// ListByWorkflow retrieves all versions of a workflow
	ListByWorkflow(ctx context.Context, workflowID string) ([]*WorkflowVersion, error)
	// GetLatest retrieves the latest version of a workflow
	GetLatest(ctx context.Context, workflowID string) (*WorkflowVersion, error)
	// Delete deletes a specific version
	Delete(ctx context.Context, id string) error
}

// WorkflowRunRepository defines the interface for workflow run data access
type WorkflowRunRepository interface {
	// Create creates a new workflow run
	Create(ctx context.Context, run *WorkflowRun) error
	// GetByID retrieves a run by ID
	GetByID(ctx context.Context, id string) (*WorkflowRun, error)
	// GetByIDWithNodes retrieves a run by ID with its node runs
	GetByIDWithNodes(ctx context.Context, id string) (*WorkflowRun, error)
	// Update updates a workflow run
	Update(ctx context.Context, run *WorkflowRun) error
	// UpdateStatus updates only the status of a workflow run
	UpdateStatus(ctx context.Context, id string, status WorkflowRunStatus) error
	// List retrieves a list of workflow runs with pagination and filtering
	List(ctx context.Context, filter RunFilter) ([]*WorkflowRun, int64, error)
	// ListByWorkflow retrieves runs for a specific workflow
	ListByWorkflow(ctx context.Context, workflowID string, page, pageSize int) ([]*WorkflowRun, int64, error)
	// Cancel cancels a running workflow
	Cancel(ctx context.Context, id string) error
}

// NodeRunRepository defines the interface for node run data access
type NodeRunRepository interface {
	// Create creates a new node run
	Create(ctx context.Context, nodeRun *NodeRun) error
	// CreateBatch creates multiple node runs in batch
	CreateBatch(ctx context.Context, nodeRuns []*NodeRun) error
	// GetByID retrieves a node run by ID
	GetByID(ctx context.Context, id string) (*NodeRun, error)
	// Update updates a node run
	Update(ctx context.Context, nodeRun *NodeRun) error
	// UpdateStatus updates only the status of a node run
	UpdateStatus(ctx context.Context, id string, status NodeRunStatus) error
	// ListByRun retrieves node runs for a specific workflow run
	ListByRun(ctx context.Context, runID string) ([]*NodeRun, error)
	// GetByNodeID retrieves a node run by run ID and node ID
	GetByNodeID(ctx context.Context, runID, nodeID string) (*NodeRun, error)
	// IncrementRetry increments the retry count of a node run
	IncrementRetry(ctx context.Context, id string) error
}

// WorkflowTemplateRepository defines the interface for workflow template data access
type WorkflowTemplateRepository interface {
	// Create creates a new template
	Create(ctx context.Context, template *WorkflowTemplate) error
	// GetByID retrieves a template by ID
	GetByID(ctx context.Context, id string) (*WorkflowTemplate, error)
	// Update updates a template
	Update(ctx context.Context, template *WorkflowTemplate) error
	// Delete soft deletes a template
	Delete(ctx context.Context, id string) error
	// List retrieves a list of templates with pagination and filtering
	List(ctx context.Context, filter TemplateFilter) ([]*WorkflowTemplate, int64, error)
	// ListBuiltin retrieves built-in templates
	ListBuiltin(ctx context.Context, category string) ([]*WorkflowTemplate, error)
	// IncrementUsage increments the usage count of a template
	IncrementUsage(ctx context.Context, id string) error
}

// WorkflowScheduleRepository defines the interface for workflow schedule data access
type WorkflowScheduleRepository interface {
	// Create creates a new schedule
	Create(ctx context.Context, schedule *WorkflowSchedule) error
	// GetByID retrieves a schedule by ID
	GetByID(ctx context.Context, id string) (*WorkflowSchedule, error)
	// Update updates a schedule
	Update(ctx context.Context, schedule *WorkflowSchedule) error
	// Delete soft deletes a schedule
	Delete(ctx context.Context, id string) error
	// List retrieves a list of schedules
	List(ctx context.Context, filter ScheduleFilter) ([]*WorkflowSchedule, int64, error)
	// ListActive retrieves all active schedules
	ListActive(ctx context.Context) ([]*WorkflowSchedule, error)
	// UpdateLastRun updates the last run time and run count
	UpdateLastRun(ctx context.Context, id string, lastRunAt, nextRunAt time.Time) error
}

// WorkflowWebhookRepository defines the interface for workflow webhook data access
type WorkflowWebhookRepository interface {
	// Create creates a new webhook
	Create(ctx context.Context, webhook *WorkflowWebhook) error
	// GetByID retrieves a webhook by ID
	GetByID(ctx context.Context, id string) (*WorkflowWebhook, error)
	// GetByWorkflow retrieves webhooks for a workflow
	GetByWorkflow(ctx context.Context, workflowID string) ([]*WorkflowWebhook, error)
	// Update updates a webhook
	Update(ctx context.Context, webhook *WorkflowWebhook) error
	// Delete soft deletes a webhook
	Delete(ctx context.Context, id string) error
	// IncrementRunCount increments the run count
	IncrementRunCount(ctx context.Context, id string) error
}

// Filter types

// WorkflowFilter defines filters for listing workflows
type WorkflowFilter struct {
	OwnerID    string
	Status     WorkflowStatus
	Category   string
	IsPublic   *bool
	Search     string
	Tags       []string
	Page       int
	PageSize   int
	SortBy     string
	SortOrder  string
}

// RunFilter defines filters for listing workflow runs
type RunFilter struct {
	WorkflowID string
	Status     WorkflowRunStatus
	CreatedBy  string
	StartTime  *time.Time
	EndTime    *time.Time
	Page       int
	PageSize   int
	SortBy     string
	SortOrder  string
}

// TemplateFilter defines filters for listing templates
type TemplateFilter struct {
	Category   string
	IsBuiltin  *bool
	IsPublic   *bool
	Search     string
	Tags       []string
	Page       int
	PageSize   int
	SortBy     string
	SortOrder  string
}

// ScheduleFilter defines filters for listing schedules
type ScheduleFilter struct {
	WorkflowID string
	IsActive   *bool
	Page       int
	PageSize   int
}

// gormWorkflowRepository implements WorkflowRepository using GORM
type gormWorkflowRepository struct {
	db *gorm.DB
}

// NewWorkflowRepository creates a new GORM-based workflow repository
func NewWorkflowRepository(db *gorm.DB) WorkflowRepository {
	return &gormWorkflowRepository{db: db}
}

func (r *gormWorkflowRepository) Create(ctx context.Context, workflow *Workflow) error {
	return r.db.WithContext(ctx).Create(workflow).Error
}

func (r *gormWorkflowRepository) GetByID(ctx context.Context, id string) (*Workflow, error) {
	var workflow Workflow
	if err := r.db.WithContext(ctx).First(&workflow, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWorkflowNotFound
		}
		return nil, err
	}
	return &workflow, nil
}

func (r *gormWorkflowRepository) GetByIDWithVersions(ctx context.Context, id string) (*Workflow, error) {
	var workflow Workflow
	if err := r.db.WithContext(ctx).Preload("Versions").First(&workflow, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWorkflowNotFound
		}
		return nil, err
	}
	return &workflow, nil
}

func (r *gormWorkflowRepository) Update(ctx context.Context, workflow *Workflow) error {
	workflow.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(workflow).Error
}

func (r *gormWorkflowRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&Workflow{}, "id = ?", id).Error
}

func (r *gormWorkflowRepository) List(ctx context.Context, filter WorkflowFilter) ([]*Workflow, int64, error) {
	var workflows []*Workflow
	var total int64

	query := r.db.WithContext(ctx).Model(&Workflow{})

	// Apply filters
	if filter.OwnerID != "" {
		query = query.Where("owner_id = ?", filter.OwnerID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.IsPublic != nil {
		query = query.Where("is_public = ?", *filter.IsPublic)
	}
	if filter.Search != "" {
		searchPattern := fmt.Sprintf("%%%s%%", filter.Search)
		query = query.Where("name ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Apply sorting
	sortBy := filter.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}
	sortOrder := filter.SortOrder
	if sortOrder == "" {
		sortOrder = "desc"
	}

	offset := (page - 1) * pageSize
	if err := query.Order(fmt.Sprintf("%s %s", sortBy, sortOrder)).Limit(pageSize).Offset(offset).Find(&workflows).Error; err != nil {
		return nil, 0, err
	}

	return workflows, total, nil
}

func (r *gormWorkflowRepository) Publish(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Model(&Workflow{}).Where("id = ? AND status = ?", id, WorkflowStatusDraft).Updates(map[string]interface{}{
		"status":     WorkflowStatusActive,
		"updated_at": time.Now(),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrInvalidWorkflowStatus
	}
	return nil
}

func (r *gormWorkflowRepository) Archive(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&Workflow{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":     WorkflowStatusArchived,
		"updated_at": time.Now(),
	}).Error
}

func (r *gormWorkflowRepository) IncrementVersion(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&Workflow{}).Where("id = ?", id).Updates(map[string]interface{}{
		"version":    gorm.Expr("version + 1"),
		"updated_at": time.Now(),
	}).Error
}

func (r *gormWorkflowRepository) Clone(ctx context.Context, id string, newName string, ownerID string) (*Workflow, error) {
	// Get the original workflow
	original, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Create a new workflow with copied data
	cloned := &Workflow{
		Name:        newName,
		Description: original.Description,
		Version:     1,
		Nodes:       original.Nodes,
		Edges:       original.Edges,
		Variables:   original.Variables,
		Settings:    original.Settings,
		OwnerID:     ownerID,
		Status:      WorkflowStatusDraft,
		Tags:        original.Tags,
		Category:    original.Category,
		IsPublic:    false,
	}

	if err := r.Create(ctx, cloned); err != nil {
		return nil, err
	}

	return cloned, nil
}

// gormWorkflowVersionRepository implements WorkflowVersionRepository using GORM
type gormWorkflowVersionRepository struct {
	db *gorm.DB
}

// NewWorkflowVersionRepository creates a new GORM-based workflow version repository
func NewWorkflowVersionRepository(db *gorm.DB) WorkflowVersionRepository {
	return &gormWorkflowVersionRepository{db: db}
}

func (r *gormWorkflowVersionRepository) Create(ctx context.Context, version *WorkflowVersion) error {
	return r.db.WithContext(ctx).Create(version).Error
}

func (r *gormWorkflowVersionRepository) GetByID(ctx context.Context, id string) (*WorkflowVersion, error) {
	var version WorkflowVersion
	if err := r.db.WithContext(ctx).First(&version, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWorkflowVersionNotFound
		}
		return nil, err
	}
	return &version, nil
}

func (r *gormWorkflowVersionRepository) GetByWorkflowAndVersion(ctx context.Context, workflowID string, version int) (*WorkflowVersion, error) {
	var v WorkflowVersion
	if err := r.db.WithContext(ctx).Where("workflow_id = ? AND version = ?", workflowID, version).First(&v).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWorkflowVersionNotFound
		}
		return nil, err
	}
	return &v, nil
}

func (r *gormWorkflowVersionRepository) ListByWorkflow(ctx context.Context, workflowID string) ([]*WorkflowVersion, error) {
	var versions []*WorkflowVersion
	if err := r.db.WithContext(ctx).Where("workflow_id = ?", workflowID).Order("version DESC").Find(&versions).Error; err != nil {
		return nil, err
	}
	return versions, nil
}

func (r *gormWorkflowVersionRepository) GetLatest(ctx context.Context, workflowID string) (*WorkflowVersion, error) {
	var version WorkflowVersion
	if err := r.db.WithContext(ctx).Where("workflow_id = ?", workflowID).Order("version DESC").First(&version).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWorkflowVersionNotFound
		}
		return nil, err
	}
	return &version, nil
}

func (r *gormWorkflowVersionRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&WorkflowVersion{}, "id = ?", id).Error
}

// gormWorkflowRunRepository implements WorkflowRunRepository using GORM
type gormWorkflowRunRepository struct {
	db *gorm.DB
}

// NewWorkflowRunRepository creates a new GORM-based workflow run repository
func NewWorkflowRunRepository(db *gorm.DB) WorkflowRunRepository {
	return &gormWorkflowRunRepository{db: db}
}

func (r *gormWorkflowRunRepository) Create(ctx context.Context, run *WorkflowRun) error {
	return r.db.WithContext(ctx).Create(run).Error
}

func (r *gormWorkflowRunRepository) GetByID(ctx context.Context, id string) (*WorkflowRun, error) {
	var run WorkflowRun
	if err := r.db.WithContext(ctx).First(&run, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWorkflowRunNotFound
		}
		return nil, err
	}
	return &run, nil
}

func (r *gormWorkflowRunRepository) GetByIDWithNodes(ctx context.Context, id string) (*WorkflowRun, error) {
	var run WorkflowRun
	if err := r.db.WithContext(ctx).Preload("NodeRuns").First(&run, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWorkflowRunNotFound
		}
		return nil, err
	}
	return &run, nil
}

func (r *gormWorkflowRunRepository) Update(ctx context.Context, run *WorkflowRun) error {
	run.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(run).Error
}

func (r *gormWorkflowRunRepository) UpdateStatus(ctx context.Context, id string, status WorkflowRunStatus) error {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	// Auto-set timestamps based on status
	now := time.Now()
	switch status {
	case WorkflowRunStatusRunning:
		updates["started_at"] = &now
	case WorkflowRunStatusCompleted, WorkflowRunStatusFailed, WorkflowRunStatusCancelled:
		updates["completed_at"] = &now
	}

	return r.db.WithContext(ctx).Model(&WorkflowRun{}).Where("id = ?", id).Updates(updates).Error
}

func (r *gormWorkflowRunRepository) List(ctx context.Context, filter RunFilter) ([]*WorkflowRun, int64, error) {
	var runs []*WorkflowRun
	var total int64

	query := r.db.WithContext(ctx).Model(&WorkflowRun{})

	// Apply filters
	if filter.WorkflowID != "" {
		query = query.Where("workflow_id = ?", filter.WorkflowID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.CreatedBy != "" {
		query = query.Where("created_by = ?", filter.CreatedBy)
	}
	if filter.StartTime != nil {
		query = query.Where("created_at >= ?", *filter.StartTime)
	}
	if filter.EndTime != nil {
		query = query.Where("created_at <= ?", *filter.EndTime)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Apply sorting
	sortBy := filter.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}
	sortOrder := filter.SortOrder
	if sortOrder == "" {
		sortOrder = "desc"
	}

	offset := (page - 1) * pageSize
	if err := query.Order(fmt.Sprintf("%s %s", sortBy, sortOrder)).Limit(pageSize).Offset(offset).Find(&runs).Error; err != nil {
		return nil, 0, err
	}

	return runs, total, nil
}

func (r *gormWorkflowRunRepository) ListByWorkflow(ctx context.Context, workflowID string, page, pageSize int) ([]*WorkflowRun, int64, error) {
	filter := RunFilter{
		WorkflowID: workflowID,
		Page:       page,
		PageSize:   pageSize,
	}
	return r.List(ctx, filter)
}

func (r *gormWorkflowRunRepository) Cancel(ctx context.Context, id string) error {
	return r.UpdateStatus(ctx, id, WorkflowRunStatusCancelled)
}

// gormNodeRunRepository implements NodeRunRepository using GORM
type gormNodeRunRepository struct {
	db *gorm.DB
}

// NewNodeRunRepository creates a new GORM-based node run repository
func NewNodeRunRepository(db *gorm.DB) NodeRunRepository {
	return &gormNodeRunRepository{db: db}
}

func (r *gormNodeRunRepository) Create(ctx context.Context, nodeRun *NodeRun) error {
	return r.db.WithContext(ctx).Create(nodeRun).Error
}

func (r *gormNodeRunRepository) CreateBatch(ctx context.Context, nodeRuns []*NodeRun) error {
	return r.db.WithContext(ctx).CreateInBatches(nodeRuns, 100).Error
}

func (r *gormNodeRunRepository) GetByID(ctx context.Context, id string) (*NodeRun, error) {
	var nodeRun NodeRun
	if err := r.db.WithContext(ctx).First(&nodeRun, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNodeRunNotFound
		}
		return nil, err
	}
	return &nodeRun, nil
}

func (r *gormNodeRunRepository) Update(ctx context.Context, nodeRun *NodeRun) error {
	nodeRun.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(nodeRun).Error
}

func (r *gormNodeRunRepository) UpdateStatus(ctx context.Context, id string, status NodeRunStatus) error {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	// Auto-set timestamps based on status
	now := time.Now()
	switch status {
	case NodeRunStatusRunning:
		updates["started_at"] = &now
	case NodeRunStatusCompleted, NodeRunStatusFailed, NodeRunStatusSkipped, NodeRunStatusCancelled:
		updates["completed_at"] = &now
	}

	return r.db.WithContext(ctx).Model(&NodeRun{}).Where("id = ?", id).Updates(updates).Error
}

func (r *gormNodeRunRepository) ListByRun(ctx context.Context, runID string) ([]*NodeRun, error) {
	var nodeRuns []*NodeRun
	if err := r.db.WithContext(ctx).Where("run_id = ?", runID).Order("execution_order ASC").Find(&nodeRuns).Error; err != nil {
		return nil, err
	}
	return nodeRuns, nil
}

func (r *gormNodeRunRepository) GetByNodeID(ctx context.Context, runID, nodeID string) (*NodeRun, error) {
	var nodeRun NodeRun
	if err := r.db.WithContext(ctx).Where("run_id = ? AND node_id = ?", runID, nodeID).First(&nodeRun).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNodeRunNotFound
		}
		return nil, err
	}
	return &nodeRun, nil
}

func (r *gormNodeRunRepository) IncrementRetry(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&NodeRun{}).Where("id = ?", id).Updates(map[string]interface{}{
		"retry_count": gorm.Expr("retry_count + 1"),
		"updated_at":  time.Now(),
	}).Error
}

// gormWorkflowTemplateRepository implements WorkflowTemplateRepository using GORM
type gormWorkflowTemplateRepository struct {
	db *gorm.DB
}

// NewWorkflowTemplateRepository creates a new GORM-based template repository
func NewWorkflowTemplateRepository(db *gorm.DB) WorkflowTemplateRepository {
	return &gormWorkflowTemplateRepository{db: db}
}

func (r *gormWorkflowTemplateRepository) Create(ctx context.Context, template *WorkflowTemplate) error {
	return r.db.WithContext(ctx).Create(template).Error
}

func (r *gormWorkflowTemplateRepository) GetByID(ctx context.Context, id string) (*WorkflowTemplate, error) {
	var template WorkflowTemplate
	if err := r.db.WithContext(ctx).First(&template, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTemplateNotFound
		}
		return nil, err
	}
	return &template, nil
}

func (r *gormWorkflowTemplateRepository) Update(ctx context.Context, template *WorkflowTemplate) error {
	template.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(template).Error
}

func (r *gormWorkflowTemplateRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&WorkflowTemplate{}, "id = ?", id).Error
}

func (r *gormWorkflowTemplateRepository) List(ctx context.Context, filter TemplateFilter) ([]*WorkflowTemplate, int64, error) {
	var templates []*WorkflowTemplate
	var total int64

	query := r.db.WithContext(ctx).Model(&WorkflowTemplate{})

	// Apply filters
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.IsBuiltin != nil {
		query = query.Where("is_builtin = ?", *filter.IsBuiltin)
	}
	if filter.IsPublic != nil {
		query = query.Where("is_public = ?", *filter.IsPublic)
	}
	if filter.Search != "" {
		searchPattern := fmt.Sprintf("%%%s%%", filter.Search)
		query = query.Where("name ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Apply sorting
	sortBy := filter.SortBy
	if sortBy == "" {
		sortBy = "usage_count"
	}
	sortOrder := filter.SortOrder
	if sortOrder == "" {
		sortOrder = "desc"
	}

	offset := (page - 1) * pageSize
	if err := query.Order(fmt.Sprintf("%s %s", sortBy, sortOrder)).Limit(pageSize).Offset(offset).Find(&templates).Error; err != nil {
		return nil, 0, err
	}

	return templates, total, nil
}

func (r *gormWorkflowTemplateRepository) ListBuiltin(ctx context.Context, category string) ([]*WorkflowTemplate, error) {
	var templates []*WorkflowTemplate
	query := r.db.WithContext(ctx).Where("is_builtin = ?", true)
	if category != "" {
		query = query.Where("category = ?", category)
	}
	if err := query.Order("usage_count DESC").Find(&templates).Error; err != nil {
		return nil, err
	}
	return templates, nil
}

func (r *gormWorkflowTemplateRepository) IncrementUsage(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&WorkflowTemplate{}).Where("id = ?", id).Updates(map[string]interface{}{
		"usage_count": gorm.Expr("usage_count + 1"),
		"updated_at":  time.Now(),
	}).Error
}

// gormWorkflowScheduleRepository implements WorkflowScheduleRepository using GORM
type gormWorkflowScheduleRepository struct {
	db *gorm.DB
}

// NewWorkflowScheduleRepository creates a new GORM-based schedule repository
func NewWorkflowScheduleRepository(db *gorm.DB) WorkflowScheduleRepository {
	return &gormWorkflowScheduleRepository{db: db}
}

func (r *gormWorkflowScheduleRepository) Create(ctx context.Context, schedule *WorkflowSchedule) error {
	return r.db.WithContext(ctx).Create(schedule).Error
}

func (r *gormWorkflowScheduleRepository) GetByID(ctx context.Context, id string) (*WorkflowSchedule, error) {
	var schedule WorkflowSchedule
	if err := r.db.WithContext(ctx).First(&schedule, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("schedule not found")
		}
		return nil, err
	}
	return &schedule, nil
}

func (r *gormWorkflowScheduleRepository) Update(ctx context.Context, schedule *WorkflowSchedule) error {
	schedule.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(schedule).Error
}

func (r *gormWorkflowScheduleRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&WorkflowSchedule{}, "id = ?", id).Error
}

func (r *gormWorkflowScheduleRepository) List(ctx context.Context, filter ScheduleFilter) ([]*WorkflowSchedule, int64, error) {
	var schedules []*WorkflowSchedule
	var total int64

	query := r.db.WithContext(ctx).Model(&WorkflowSchedule{})

	if filter.WorkflowID != "" {
		query = query.Where("workflow_id = ?", filter.WorkflowID)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&schedules).Error; err != nil {
		return nil, 0, err
	}

	return schedules, total, nil
}

func (r *gormWorkflowScheduleRepository) ListActive(ctx context.Context) ([]*WorkflowSchedule, error) {
	var schedules []*WorkflowSchedule
	if err := r.db.WithContext(ctx).Where("is_active = ?", true).Find(&schedules).Error; err != nil {
		return nil, err
	}
	return schedules, nil
}

func (r *gormWorkflowScheduleRepository) UpdateLastRun(ctx context.Context, id string, lastRunAt, nextRunAt time.Time) error {
	return r.db.WithContext(ctx).Model(&WorkflowSchedule{}).Where("id = ?", id).Updates(map[string]interface{}{
		"last_run_at": lastRunAt,
		"next_run_at": nextRunAt,
		"run_count":   gorm.Expr("run_count + 1"),
		"updated_at":  time.Now(),
	}).Error
}

// gormWorkflowWebhookRepository implements WorkflowWebhookRepository using GORM
type gormWorkflowWebhookRepository struct {
	db *gorm.DB
}

// NewWorkflowWebhookRepository creates a new GORM-based webhook repository
func NewWorkflowWebhookRepository(db *gorm.DB) WorkflowWebhookRepository {
	return &gormWorkflowWebhookRepository{db: db}
}

func (r *gormWorkflowWebhookRepository) Create(ctx context.Context, webhook *WorkflowWebhook) error {
	return r.db.WithContext(ctx).Create(webhook).Error
}

func (r *gormWorkflowWebhookRepository) GetByID(ctx context.Context, id string) (*WorkflowWebhook, error) {
	var webhook WorkflowWebhook
	if err := r.db.WithContext(ctx).First(&webhook, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("webhook not found")
		}
		return nil, err
	}
	return &webhook, nil
}

func (r *gormWorkflowWebhookRepository) GetByWorkflow(ctx context.Context, workflowID string) ([]*WorkflowWebhook, error) {
	var webhooks []*WorkflowWebhook
	if err := r.db.WithContext(ctx).Where("workflow_id = ?", workflowID).Find(&webhooks).Error; err != nil {
		return nil, err
	}
	return webhooks, nil
}

func (r *gormWorkflowWebhookRepository) Update(ctx context.Context, webhook *WorkflowWebhook) error {
	webhook.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(webhook).Error
}

func (r *gormWorkflowWebhookRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&WorkflowWebhook{}, "id = ?", id).Error
}

func (r *gormWorkflowWebhookRepository) IncrementRunCount(ctx context.Context, id string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&WorkflowWebhook{}).Where("id = ?", id).Updates(map[string]interface{}{
		"run_count":   gorm.Expr("run_count + 1"),
		"last_run_at": &now,
		"updated_at":  time.Now(),
	}).Error
}

// Repository is a collection of all workflow repositories
type Repository struct {
	db              *gorm.DB
	Workflow        WorkflowRepository
	WorkflowVersion WorkflowVersionRepository
	WorkflowRun     WorkflowRunRepository
	NodeRun         NodeRunRepository
	Template        WorkflowTemplateRepository
	Schedule        WorkflowScheduleRepository
	Webhook         WorkflowWebhookRepository
}

// NewRepository creates a new Repository with all workflow repositories
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db:              db,
		Workflow:        NewWorkflowRepository(db),
		WorkflowVersion: NewWorkflowVersionRepository(db),
		WorkflowRun:     NewWorkflowRunRepository(db),
		NodeRun:         NewNodeRunRepository(db),
		Template:        NewWorkflowTemplateRepository(db),
		Schedule:        NewWorkflowScheduleRepository(db),
		Webhook:         NewWorkflowWebhookRepository(db),
	}
}

// Transaction executes a function within a database transaction
func (r *Repository) Transaction(ctx context.Context, fn func(*gorm.DB) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(tx)
	})
}

// WithTransaction returns a new Repository using the provided transaction
func (r *Repository) WithTransaction(tx *gorm.DB) *Repository {
	return &Repository{
		db:              tx,
		Workflow:        NewWorkflowRepository(tx),
		WorkflowVersion: NewWorkflowVersionRepository(tx),
		WorkflowRun:     NewWorkflowRunRepository(tx),
		NodeRun:         NewNodeRunRepository(tx),
		Template:        NewWorkflowTemplateRepository(tx),
		Schedule:        NewWorkflowScheduleRepository(tx),
		Webhook:         NewWorkflowWebhookRepository(tx),
	}
}

// Ensure db field is accessible
func init() {
	// This is a placeholder to ensure the Repository struct has a db field
	// In actual implementation, you would add a db field to the Repository struct
}

// Add db field to Repository struct
// db *gorm.DB

// Update NewRepository to store db
// func NewRepository(db *gorm.DB) *Repository {
//     return &Repository{
//         db:              db,
//         Workflow:        NewWorkflowRepository(db),
//         ...
//     }
// }

// For now, let's update the Repository struct properly
type RepositoryV2 struct {
	db              *gorm.DB
	Workflow        WorkflowRepository
	WorkflowVersion WorkflowVersionRepository
	WorkflowRun     WorkflowRunRepository
	NodeRun         NodeRunRepository
	Template        WorkflowTemplateRepository
	Schedule        WorkflowScheduleRepository
	Webhook         WorkflowWebhookRepository
}

// NewRepositoryV2 creates a new RepositoryV2 with all workflow repositories
func NewRepositoryV2(db *gorm.DB) *RepositoryV2 {
	return &RepositoryV2{
		db:              db,
		Workflow:        NewWorkflowRepository(db),
		WorkflowVersion: NewWorkflowVersionRepository(db),
		WorkflowRun:     NewWorkflowRunRepository(db),
		NodeRun:         NewNodeRunRepository(db),
		Template:        NewWorkflowTemplateRepository(db),
		Schedule:        NewWorkflowScheduleRepository(db),
		Webhook:         NewWorkflowWebhookRepository(db),
	}
}

// Transaction executes a function within a database transaction
func (r *RepositoryV2) Transaction(ctx context.Context, fn func(*gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(tx)
	})
}

// WithTransaction returns a new Repository using the provided transaction
func (r *RepositoryV2) WithTransaction(tx *gorm.DB) *RepositoryV2 {
	return &RepositoryV2{
		db:              tx,
		Workflow:        NewWorkflowRepository(tx),
		WorkflowVersion: NewWorkflowVersionRepository(tx),
		WorkflowRun:     NewWorkflowRunRepository(tx),
		NodeRun:         NewNodeRunRepository(tx),
		Template:        NewWorkflowTemplateRepository(tx),
		Schedule:        NewWorkflowScheduleRepository(tx),
		Webhook:         NewWorkflowWebhookRepository(tx),
	}
}

// DB returns the underlying database connection
func (r *RepositoryV2) DB() *gorm.DB {
	return r.db
}

// OptimisticLock performs an optimistic lock update
func OptimisticLock(db *gorm.DB, model interface{}, versionField string) *gorm.DB {
	return db.Clauses(clause.Locking{Strength: "UPDATE"})
}
