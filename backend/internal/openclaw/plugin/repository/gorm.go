// Package repository provides data access for OpenClaw plugin module
package repository

import (
	"context"
	"errors"
	"time"

	"gaas-platform/backend/internal/openclaw/plugin"
	"gorm.io/gorm"
)

// PluginRepository defines plugin data access interface
type PluginRepository interface {
	// Plugin lifecycle
	Create(ctx context.Context, p *plugin.OpenClawPlugin) error
	GetByID(ctx context.Context, id string) (*plugin.OpenClawPlugin, error)
	GetByUserID(ctx context.Context, userID string, page, pageSize int) ([]*plugin.OpenClawPlugin, int64, error)
	Update(ctx context.Context, p *plugin.OpenClawPlugin) error
	UpdateStatus(ctx context.Context, id string, status plugin.PluginStatus) error
	UpdateHeartbeat(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error

	// Connection management
	ListByStatus(ctx context.Context, status plugin.PluginStatus, page, pageSize int) ([]*plugin.OpenClawPlugin, int64, error)
	ListByRole(ctx context.Context, role plugin.PluginRole, page, pageSize int) ([]*plugin.OpenClawPlugin, int64, error)
	ListActive(ctx context.Context, page, pageSize int) ([]*plugin.OpenClawPlugin, int64, error)
	ListDisconnectedSince(ctx context.Context, since time.Time) ([]*plugin.OpenClawPlugin, error)

	// Statistics
	CountByUserID(ctx context.Context, userID string) (int64, error)
	CountByStatus(ctx context.Context, status plugin.PluginStatus) (int64, error)
}

// TaskRepository defines task data access interface
type TaskRepository interface {
	// Task lifecycle
	Create(ctx context.Context, task *plugin.Task) error
	GetByID(ctx context.Context, id string) (*plugin.Task, error)
	Update(ctx context.Context, task *plugin.Task) error
	UpdateStatus(ctx context.Context, id string, status plugin.TaskStatus) error
	UpdateResult(ctx context.Context, id string, result plugin.JSONB, errorMsg string) error
	Delete(ctx context.Context, id string) error

	// Task queries
	ListByPluginID(ctx context.Context, pluginID string, page, pageSize int) ([]*plugin.Task, int64, error)
	ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*plugin.Task, int64, error)
	ListByStatus(ctx context.Context, status plugin.TaskStatus, page, pageSize int) ([]*plugin.Task, int64, error)
	ListPending(ctx context.Context, limit int) ([]*plugin.Task, error)
	ListRunning(ctx context.Context, pluginID string) ([]*plugin.Task, error)

	// Task assignment
	AssignTask(ctx context.Context, taskID, pluginID string) error
	UnassignTask(ctx context.Context, taskID string) error

	// Statistics
	CountByPluginID(ctx context.Context, pluginID string) (int64, error)
	CountByUserID(ctx context.Context, userID string) (int64, error)
	CountByStatus(ctx context.Context, status plugin.TaskStatus) (int64, error)
}

// GormPluginRepository implements PluginRepository with GORM
type GormPluginRepository struct {
	db *gorm.DB
}

// NewGormPluginRepository creates a new plugin repository
func NewGormPluginRepository(db *gorm.DB) *GormPluginRepository {
	return &GormPluginRepository{db: db}
}

// Create creates a new plugin
func (r *GormPluginRepository) Create(ctx context.Context, p *plugin.OpenClawPlugin) error {
	return r.db.WithContext(ctx).Create(p).Error
}

// GetByID gets plugin by ID
func (r *GormPluginRepository) GetByID(ctx context.Context, id string) (*plugin.OpenClawPlugin, error) {
	var p plugin.OpenClawPlugin
	if err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

// GetByUserID gets plugins by user ID with pagination
func (r *GormPluginRepository) GetByUserID(ctx context.Context, userID string, page, pageSize int) ([]*plugin.OpenClawPlugin, int64, error) {
	var plugins []*plugin.OpenClawPlugin
	var total int64

	query := r.db.WithContext(ctx).Model(&plugin.OpenClawPlugin{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&plugins).Error; err != nil {
		return nil, 0, err
	}

	return plugins, total, nil
}

// Update updates a plugin
func (r *GormPluginRepository) Update(ctx context.Context, p *plugin.OpenClawPlugin) error {
	return r.db.WithContext(ctx).Save(p).Error
}

// UpdateStatus updates plugin status
func (r *GormPluginRepository) UpdateStatus(ctx context.Context, id string, status plugin.PluginStatus) error {
	updates := map[string]interface{}{
		"status": status,
	}

	// Update connected/disconnected timestamps
	if status == plugin.StatusConnected {
		updates["connected_at"] = time.Now()
	} else if status == plugin.StatusDisconnected {
		updates["disconnected_at"] = time.Now()
	}

	return r.db.WithContext(ctx).
		Model(&plugin.OpenClawPlugin{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// UpdateHeartbeat updates plugin heartbeat
func (r *GormPluginRepository) UpdateHeartbeat(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&plugin.OpenClawPlugin{}).
		Where("id = ?", id).
		Update("last_heartbeat", time.Now()).Error
}

// Delete deletes a plugin
func (r *GormPluginRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&plugin.OpenClawPlugin{}, "id = ?", id).Error
}

// ListByStatus lists plugins by status
func (r *GormPluginRepository) ListByStatus(ctx context.Context, status plugin.PluginStatus, page, pageSize int) ([]*plugin.OpenClawPlugin, int64, error) {
	var plugins []*plugin.OpenClawPlugin
	var total int64

	query := r.db.WithContext(ctx).Model(&plugin.OpenClawPlugin{}).Where("status = ?", status)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("last_heartbeat DESC").Offset(offset).Limit(pageSize).Find(&plugins).Error; err != nil {
		return nil, 0, err
	}

	return plugins, total, nil
}

// ListByRole lists plugins by role
func (r *GormPluginRepository) ListByRole(ctx context.Context, role plugin.PluginRole, page, pageSize int) ([]*plugin.OpenClawPlugin, int64, error) {
	var plugins []*plugin.OpenClawPlugin
	var total int64

	query := r.db.WithContext(ctx).Model(&plugin.OpenClawPlugin{}).Where("role = ?", role)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&plugins).Error; err != nil {
		return nil, 0, err
	}

	return plugins, total, nil
}

// ListActive lists active plugins
func (r *GormPluginRepository) ListActive(ctx context.Context, page, pageSize int) ([]*plugin.OpenClawPlugin, int64, error) {
	var plugins []*plugin.OpenClawPlugin
	var total int64

	query := r.db.WithContext(ctx).Model(&plugin.OpenClawPlugin{}).
		Where("status IN ?", []plugin.PluginStatus{plugin.StatusConnected, plugin.StatusConnecting})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("last_heartbeat DESC").Offset(offset).Limit(pageSize).Find(&plugins).Error; err != nil {
		return nil, 0, err
	}

	return plugins, total, nil
}

// ListDisconnectedSince lists plugins disconnected since a given time
func (r *GormPluginRepository) ListDisconnectedSince(ctx context.Context, since time.Time) ([]*plugin.OpenClawPlugin, error) {
	var plugins []*plugin.OpenClawPlugin
	if err := r.db.WithContext(ctx).
		Where("status = ? AND last_heartbeat < ?", plugin.StatusConnected, since).
		Find(&plugins).Error; err != nil {
		return nil, err
	}
	return plugins, nil
}

// CountByUserID counts plugins by user ID
func (r *GormPluginRepository) CountByUserID(ctx context.Context, userID string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&plugin.OpenClawPlugin{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// CountByStatus counts plugins by status
func (r *GormPluginRepository) CountByStatus(ctx context.Context, status plugin.PluginStatus) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&plugin.OpenClawPlugin{}).Where("status = ?", status).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// GormTaskRepository implements TaskRepository with GORM
type GormTaskRepository struct {
	db *gorm.DB
}

// NewGormTaskRepository creates a new task repository
func NewGormTaskRepository(db *gorm.DB) *GormTaskRepository {
	return &GormTaskRepository{db: db}
}

// Create creates a new task
func (r *GormTaskRepository) Create(ctx context.Context, task *plugin.Task) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// GetByID gets task by ID
func (r *GormTaskRepository) GetByID(ctx context.Context, id string) (*plugin.Task, error) {
	var task plugin.Task
	if err := r.db.WithContext(ctx).First(&task, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &task, nil
}

// Update updates a task
func (r *GormTaskRepository) Update(ctx context.Context, task *plugin.Task) error {
	return r.db.WithContext(ctx).Save(task).Error
}

// UpdateStatus updates task status
func (r *GormTaskRepository) UpdateStatus(ctx context.Context, id string, status plugin.TaskStatus) error {
	updates := map[string]interface{}{
		"status": status,
	}

	// Update timestamps based on status
	now := time.Now()
	switch status {
	case plugin.TaskStatusRunning:
		updates["started_at"] = now
	case plugin.TaskStatusCompleted, plugin.TaskStatusFailed, plugin.TaskStatusTimeout:
		updates["completed_at"] = now
	}

	return r.db.WithContext(ctx).
		Model(&plugin.Task{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// UpdateResult updates task result
func (r *GormTaskRepository) UpdateResult(ctx context.Context, id string, result plugin.JSONB, errorMsg string) error {
	updates := map[string]interface{}{
		"result":        result,
		"error_message": errorMsg,
	}
	return r.db.WithContext(ctx).
		Model(&plugin.Task{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// Delete deletes a task
func (r *GormTaskRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&plugin.Task{}, "id = ?", id).Error
}

// ListByPluginID lists tasks by plugin ID
func (r *GormTaskRepository) ListByPluginID(ctx context.Context, pluginID string, page, pageSize int) ([]*plugin.Task, int64, error) {
	var tasks []*plugin.Task
	var total int64

	query := r.db.WithContext(ctx).Model(&plugin.Task{}).Where("plugin_id = ?", pluginID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// ListByUserID lists tasks by user ID
func (r *GormTaskRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*plugin.Task, int64, error) {
	var tasks []*plugin.Task
	var total int64

	query := r.db.WithContext(ctx).Model(&plugin.Task{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// ListByStatus lists tasks by status
func (r *GormTaskRepository) ListByStatus(ctx context.Context, status plugin.TaskStatus, page, pageSize int) ([]*plugin.Task, int64, error) {
	var tasks []*plugin.Task
	var total int64

	query := r.db.WithContext(ctx).Model(&plugin.Task{}).Where("status = ?", status)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// ListPending lists pending tasks
func (r *GormTaskRepository) ListPending(ctx context.Context, limit int) ([]*plugin.Task, error) {
	var tasks []*plugin.Task
	if err := r.db.WithContext(ctx).
		Where("status = ?", plugin.TaskStatusPending).
		Order("priority DESC, created_at ASC").
		Limit(limit).
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// ListRunning lists running tasks for a plugin
func (r *GormTaskRepository) ListRunning(ctx context.Context, pluginID string) ([]*plugin.Task, error) {
	var tasks []*plugin.Task
	if err := r.db.WithContext(ctx).
		Where("plugin_id = ? AND status = ?", pluginID, plugin.TaskStatusRunning).
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// AssignTask assigns a task to a plugin
func (r *GormTaskRepository) AssignTask(ctx context.Context, taskID, pluginID string) error {
	return r.db.WithContext(ctx).
		Model(&plugin.Task{}).
		Where("id = ?", taskID).
		Updates(map[string]interface{}{
			"plugin_id": pluginID,
			"status":    plugin.TaskStatusAssigned,
		}).Error
}

// UnassignTask unassigns a task from a plugin
func (r *GormTaskRepository) UnassignTask(ctx context.Context, taskID string) error {
	return r.db.WithContext(ctx).
		Model(&plugin.Task{}).
		Where("id = ?", taskID).
		Updates(map[string]interface{}{
			"plugin_id": "",
			"status":    plugin.TaskStatusPending,
		}).Error
}

// CountByPluginID counts tasks by plugin ID
func (r *GormTaskRepository) CountByPluginID(ctx context.Context, pluginID string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&plugin.Task{}).Where("plugin_id = ?", pluginID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// CountByUserID counts tasks by user ID
func (r *GormTaskRepository) CountByUserID(ctx context.Context, userID string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&plugin.Task{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// CountByStatus counts tasks by status
func (r *GormTaskRepository) CountByStatus(ctx context.Context, status plugin.TaskStatus) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&plugin.Task{}).Where("status = ?", status).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// Repository combines all repositories
type Repository struct {
	db     *gorm.DB
	Plugin PluginRepository
	Task   TaskRepository
}

// New creates a new repository with GORM implementations
func New(db *gorm.DB) *Repository {
	return &Repository{
		db:     db,
		Plugin: NewGormPluginRepository(db),
		Task:   NewGormTaskRepository(db),
	}
}

// EnsureTables creates the necessary tables if they don't exist
func (r *Repository) EnsureTables() error {
	return r.db.AutoMigrate(&plugin.OpenClawPlugin{}, &plugin.Task{})
}

// Transaction executes a function within a database transaction
func (r *Repository) Transaction(ctx context.Context, fn func(*Repository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		txRepo := &Repository{
			db:     tx,
			Plugin: NewGormPluginRepository(tx),
			Task:   NewGormTaskRepository(tx),
		}
		return fn(txRepo)
	})
}
