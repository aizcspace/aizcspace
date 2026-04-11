// Package repository provides data access for OpenClaw pod allocation
package repository

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/openclaw/pod/types"
	"gorm.io/gorm"
)

// PodRepository defines pod repository interface
type PodRepository interface {
	Create(ctx context.Context, pod *types.Pod) error
	GetByID(ctx context.Context, id string) (*types.Pod, error)
	GetActivePodByUserID(ctx context.Context, userID string) (*types.Pod, error)
	ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.Pod, int64, error)
	ListByStatus(ctx context.Context, status types.PodStatus) ([]*types.Pod, error)
	ListExpiredPods(ctx context.Context, before time.Time) ([]*types.Pod, error)
	Update(ctx context.Context, pod *types.Pod) error
	UpdateStatus(ctx context.Context, id string, status types.PodStatus) error
	UpdateHealth(ctx context.Context, id string, health string) error
	UpdateResourceUsage(ctx context.Context, id string, cpu, mem float64, storage string) error
	UpdateLastActivity(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
}

// WorkspaceRepository defines workspace repository interface
type WorkspaceRepository interface {
	Create(ctx context.Context, workspace *types.Workspace) error
	GetByID(ctx context.Context, id string) (*types.Workspace, error)
	GetByPodIDAndType(ctx context.Context, podID string, wsType types.WorkspaceType) (*types.Workspace, error)
	ListByPodID(ctx context.Context, podID string) ([]*types.Workspace, error)
	Update(ctx context.Context, workspace *types.Workspace) error
	UpdateStatus(ctx context.Context, id string, status types.WorkspaceStatus) error
	UpdateTaskCount(ctx context.Context, id string, delta int) error
	Delete(ctx context.Context, id string) error
	DeleteByPodID(ctx context.Context, podID string) error
}

// TaskRepository defines task repository interface
type TaskRepository interface {
	Create(ctx context.Context, task *types.Task) error
	GetByID(ctx context.Context, id string) (*types.Task, error)
	ListByUserID(ctx context.Context, userID string, status types.TaskStatus, page, pageSize int) ([]*types.Task, int64, error)
	ListByPodID(ctx context.Context, podID string) ([]*types.Task, error)
	ListByWorkspaceID(ctx context.Context, workspaceID string) ([]*types.Task, error)
	ListPending(ctx context.Context) ([]*types.Task, error)
	ListRunning(ctx context.Context) ([]*types.Task, error)
	ListScheduled(ctx context.Context) ([]*types.Task, error)
	Update(ctx context.Context, task *types.Task) error
	UpdateStatus(ctx context.Context, id string, status types.TaskStatus, errorMsg string) error
	Delete(ctx context.Context, id string) error
}

// gormPodRepository implements PodRepository
type gormPodRepository struct {
	db *gorm.DB
}

// NewGormPodRepository creates a new gorm pod repository
func NewGormPodRepository(db *gorm.DB) PodRepository {
	return &gormPodRepository{db: db}
}

// Create creates a new pod
func (r *gormPodRepository) Create(ctx context.Context, pod *types.Pod) error {
	return r.db.WithContext(ctx).Create(pod).Error
}

// GetByID gets pod by ID
func (r *gormPodRepository) GetByID(ctx context.Context, id string) (*types.Pod, error) {
	var pod types.Pod
	if err := r.db.WithContext(ctx).First(&pod, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &pod, nil
}

// GetActivePodByUserID gets active pod by user ID
func (r *gormPodRepository) GetActivePodByUserID(ctx context.Context, userID string) (*types.Pod, error) {
	var pod types.Pod
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND status IN ?", userID, []types.PodStatus{
			types.PodStatusPending,
			types.PodStatusCreating,
			types.PodStatusRunning,
			types.PodStatusActive,
		}).
		First(&pod).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &pod, nil
}

// ListByUserID lists pods by user ID
func (r *gormPodRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.Pod, int64, error) {
	var pods []*types.Pod
	var total int64

	if err := r.db.WithContext(ctx).Model(&types.Pod{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&pods).Error; err != nil {
		return nil, 0, err
	}

	return pods, total, nil
}

// ListByStatus lists pods by status
func (r *gormPodRepository) ListByStatus(ctx context.Context, status types.PodStatus) ([]*types.Pod, error) {
	var pods []*types.Pod
	if err := r.db.WithContext(ctx).Where("status = ?", status).Find(&pods).Error; err != nil {
		return nil, err
	}
	return pods, nil
}

// ListExpiredPods lists expired pods
func (r *gormPodRepository) ListExpiredPods(ctx context.Context, before time.Time) ([]*types.Pod, error) {
	var pods []*types.Pod
	if err := r.db.WithContext(ctx).
		Where("status IN ? AND expires_at < ?", []types.PodStatus{
			types.PodStatusRunning,
			types.PodStatusActive,
		}, before).
		Find(&pods).Error; err != nil {
		return nil, err
	}
	return pods, nil
}

// Update updates pod
func (r *gormPodRepository) Update(ctx context.Context, pod *types.Pod) error {
	return r.db.WithContext(ctx).Save(pod).Error
}

// UpdateStatus updates pod status
func (r *gormPodRepository) UpdateStatus(ctx context.Context, id string, status types.PodStatus) error {
	return r.db.WithContext(ctx).
		Model(&types.Pod{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// UpdateHealth updates pod health
func (r *gormPodRepository) UpdateHealth(ctx context.Context, id string, health string) error {
	return r.db.WithContext(ctx).
		Model(&types.Pod{}).
		Where("id = ?", id).
		Update("health", health).Error
}

// UpdateResourceUsage updates pod resource usage
func (r *gormPodRepository) UpdateResourceUsage(ctx context.Context, id string, cpu, mem float64, storage string) error {
	updates := map[string]interface{}{
		"resource_usage_cpu": cpu,
		"resource_usage_mem": mem,
		"storage_used":       storage,
	}
	return r.db.WithContext(ctx).
		Model(&types.Pod{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// UpdateLastActivity updates pod last activity time
func (r *gormPodRepository) UpdateLastActivity(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&types.Pod{}).
		Where("id = ?", id).
		Update("last_activity", time.Now()).Error
}

// Delete deletes pod
func (r *gormPodRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Pod{}, "id = ?", id).Error
}

// gormWorkspaceRepository implements WorkspaceRepository
type gormWorkspaceRepository struct {
	db *gorm.DB
}

// NewGormWorkspaceRepository creates a new gorm workspace repository
func NewGormWorkspaceRepository(db *gorm.DB) WorkspaceRepository {
	return &gormWorkspaceRepository{db: db}
}

// Create creates a new workspace
func (r *gormWorkspaceRepository) Create(ctx context.Context, workspace *types.Workspace) error {
	return r.db.WithContext(ctx).Create(workspace).Error
}

// GetByID gets workspace by ID
func (r *gormWorkspaceRepository) GetByID(ctx context.Context, id string) (*types.Workspace, error) {
	var ws types.Workspace
	if err := r.db.WithContext(ctx).First(&ws, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &ws, nil
}

// GetByPodIDAndType gets workspace by pod ID and type
func (r *gormWorkspaceRepository) GetByPodIDAndType(ctx context.Context, podID string, wsType types.WorkspaceType) (*types.Workspace, error) {
	var ws types.Workspace
	if err := r.db.WithContext(ctx).
		Where("pod_id = ? AND type = ?", podID, wsType).
		First(&ws).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &ws, nil
}

// ListByPodID lists workspaces by pod ID
func (r *gormWorkspaceRepository) ListByPodID(ctx context.Context, podID string) ([]*types.Workspace, error) {
	var workspaces []*types.Workspace
	if err := r.db.WithContext(ctx).
		Where("pod_id = ?", podID).
		Find(&workspaces).Error; err != nil {
		return nil, err
	}
	return workspaces, nil
}

// Update updates workspace
func (r *gormWorkspaceRepository) Update(ctx context.Context, workspace *types.Workspace) error {
	return r.db.WithContext(ctx).Save(workspace).Error
}

// UpdateStatus updates workspace status
func (r *gormWorkspaceRepository) UpdateStatus(ctx context.Context, id string, status types.WorkspaceStatus) error {
	return r.db.WithContext(ctx).
		Model(&types.Workspace{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// UpdateTaskCount updates workspace task count
func (r *gormWorkspaceRepository) UpdateTaskCount(ctx context.Context, id string, delta int) error {
	return r.db.WithContext(ctx).
		Model(&types.Workspace{}).
		Where("id = ?", id).
		Update("task_count", gorm.Expr("task_count + ?", delta)).Error
}

// Delete deletes workspace
func (r *gormWorkspaceRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Workspace{}, "id = ?", id).Error
}

// DeleteByPodID deletes workspaces by pod ID
func (r *gormWorkspaceRepository) DeleteByPodID(ctx context.Context, podID string) error {
	return r.db.WithContext(ctx).
		Where("pod_id = ?", podID).
		Delete(&types.Workspace{}).Error
}

// gormTaskRepository implements TaskRepository
type gormTaskRepository struct {
	db *gorm.DB
}

// NewGormTaskRepository creates a new gorm task repository
func NewGormTaskRepository(db *gorm.DB) TaskRepository {
	return &gormTaskRepository{db: db}
}

// Create creates a new task
func (r *gormTaskRepository) Create(ctx context.Context, task *types.Task) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// GetByID gets task by ID
func (r *gormTaskRepository) GetByID(ctx context.Context, id string) (*types.Task, error) {
	var task types.Task
	if err := r.db.WithContext(ctx).First(&task, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &task, nil
}

// ListByUserID lists tasks by user ID
func (r *gormTaskRepository) ListByUserID(ctx context.Context, userID string, status types.TaskStatus, page, pageSize int) ([]*types.Task, int64, error) {
	var tasks []*types.Task
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Task{}).Where("user_id = ?", userID)
	if status != "" {
		db = db.Where("status = ?", status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// ListByPodID lists tasks by pod ID
func (r *gormTaskRepository) ListByPodID(ctx context.Context, podID string) ([]*types.Task, error) {
	var tasks []*types.Task
	if err := r.db.WithContext(ctx).
		Where("pod_id = ?", podID).
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// ListByWorkspaceID lists tasks by workspace ID
func (r *gormTaskRepository) ListByWorkspaceID(ctx context.Context, workspaceID string) ([]*types.Task, error) {
	var tasks []*types.Task
	if err := r.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// ListPending lists pending tasks
func (r *gormTaskRepository) ListPending(ctx context.Context) ([]*types.Task, error) {
	var tasks []*types.Task
	if err := r.db.WithContext(ctx).
		Where("status = ? AND (schedule_at IS NULL OR schedule_at <= NOW())", types.TaskStatusPending).
		Order("created_at ASC").
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// ListRunning lists running tasks
func (r *gormTaskRepository) ListRunning(ctx context.Context) ([]*types.Task, error) {
	var tasks []*types.Task
	if err := r.db.WithContext(ctx).
		Where("status = ?", types.TaskStatusRunning).
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// ListScheduled lists scheduled tasks
func (r *gormTaskRepository) ListScheduled(ctx context.Context) ([]*types.Task, error) {
	var tasks []*types.Task
	if err := r.db.WithContext(ctx).
		Where("status = ? AND schedule_at > NOW()", types.TaskStatusPending).
		Order("schedule_at ASC").
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// Update updates task
func (r *gormTaskRepository) Update(ctx context.Context, task *types.Task) error {
	return r.db.WithContext(ctx).Save(task).Error
}

// UpdateStatus updates task status
func (r *gormTaskRepository) UpdateStatus(ctx context.Context, id string, status types.TaskStatus, errorMsg string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if errorMsg != "" {
		updates["error"] = errorMsg
	}
	return r.db.WithContext(ctx).
		Model(&types.Task{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// Delete deletes task
func (r *gormTaskRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Task{}, "id = ?", id).Error
}

// MigrateTables migrates all OpenClaw pod tables
func MigrateTables(db *gorm.DB) error {
	return db.AutoMigrate(
		&types.Pod{},
		&types.Workspace{},
		&types.Task{},
	)
}

// JSONBScan implements sql.Scanner for JSONB
type JSONBScan struct {
	Value *types.JSONB
}

// Scan implements sql.Scanner
func (j *JSONBScan) Scan(value interface{}) error {
	if value == nil {
		*j.Value = nil
		return nil
	}
	switch value.(type) {
	case []byte:
		return nil
	case string:
		return nil
	default:
		return fmt.Errorf("cannot scan type %T into JSONB", value)
	}
}
