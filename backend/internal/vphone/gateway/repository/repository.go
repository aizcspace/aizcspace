// Package repository provides data access for vphone gateway
package repository

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/vphone/gateway/types"
	"gorm.io/gorm"
)

// InstanceRepository defines instance repository interface
type InstanceRepository interface {
	Create(ctx context.Context, instance *types.Instance) error
	GetByID(ctx context.Context, id string) (*types.Instance, error)
	ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.Instance, int64, error)
	ListActiveByUserID(ctx context.Context, userID string) ([]*types.Instance, error)
	Update(ctx context.Context, instance *types.Instance) error
	UpdateStatus(ctx context.Context, id string, status types.RentStatus) error
	CountByUserID(ctx context.Context, userID string) (int64, error)
	GetExpiredInstances(ctx context.Context) ([]*types.Instance, error)
}

// gormInstanceRepository implements InstanceRepository
type gormInstanceRepository struct {
	db *gorm.DB
}

// NewGormInstanceRepository creates a new gorm instance repository
func NewGormInstanceRepository(db *gorm.DB) InstanceRepository {
	return &gormInstanceRepository{db: db}
}

// Create creates a new instance
func (r *gormInstanceRepository) Create(ctx context.Context, instance *types.Instance) error {
	return r.db.WithContext(ctx).Create(instance).Error
}

// GetByID gets instance by ID
func (r *gormInstanceRepository) GetByID(ctx context.Context, id string) (*types.Instance, error) {
	var instance types.Instance
	if err := r.db.WithContext(ctx).First(&instance, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &instance, nil
}

// ListByUserID lists instances by user ID
func (r *gormInstanceRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.Instance, int64, error) {
	var instances []*types.Instance
	var total int64

	if err := r.db.WithContext(ctx).Model(&types.Instance{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&instances).Error; err != nil {
		return nil, 0, err
	}

	return instances, total, nil
}

// ListActiveByUserID lists active instances by user ID
func (r *gormInstanceRepository) ListActiveByUserID(ctx context.Context, userID string) ([]*types.Instance, error) {
	var instances []*types.Instance
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", userID, types.RentStatusActive).
		Find(&instances).Error; err != nil {
		return nil, err
	}
	return instances, nil
}

// Update updates instance
func (r *gormInstanceRepository) Update(ctx context.Context, instance *types.Instance) error {
	return r.db.WithContext(ctx).Save(instance).Error
}

// UpdateStatus updates instance status
func (r *gormInstanceRepository) UpdateStatus(ctx context.Context, id string, status types.RentStatus) error {
	return r.db.WithContext(ctx).
		Model(&types.Instance{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// CountByUserID counts instances by user ID
func (r *gormInstanceRepository) CountByUserID(ctx context.Context, userID string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&types.Instance{}).
		Where("user_id = ? AND status = ?", userID, types.RentStatusActive).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// GetExpiredInstances gets expired instances
func (r *gormInstanceRepository) GetExpiredInstances(ctx context.Context) ([]*types.Instance, error) {
	var instances []*types.Instance
	if err := r.db.WithContext(ctx).
		Where("status = ? AND expires_at < NOW()", types.RentStatusActive).
		Find(&instances).Error; err != nil {
		return nil, err
	}
	return instances, nil
}

// TaskRepository defines task repository interface
type TaskRepository interface {
	Create(ctx context.Context, task *types.Task) error
	GetByID(ctx context.Context, id string) (*types.Task, error)
	ListByInstanceID(ctx context.Context, instanceID string, page, pageSize int) ([]*types.Task, int64, error)
	ListByUserID(ctx context.Context, userID string, status types.TaskStatus, page, pageSize int) ([]*types.Task, int64, error)
	ListPending(ctx context.Context) ([]*types.Task, error)
	ListScheduled(ctx context.Context) ([]*types.Task, error)
	Update(ctx context.Context, task *types.Task) error
	UpdateStatus(ctx context.Context, id string, status types.TaskStatus, error string) error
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

// ListByInstanceID lists tasks by instance ID
func (r *gormTaskRepository) ListByInstanceID(ctx context.Context, instanceID string, page, pageSize int) ([]*types.Task, int64, error) {
	var tasks []*types.Task
	var total int64

	if err := r.db.WithContext(ctx).Model(&types.Task{}).Where("instance_id = ?", instanceID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).Where("instance_id = ?", instanceID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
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

// ListPending lists pending tasks
func (r *gormTaskRepository) ListPending(ctx context.Context) ([]*types.Task, error) {
	var tasks []*types.Task
	if err := r.db.WithContext(ctx).
		Where("status = ?", types.TaskStatusPending).
		Where("schedule_at IS NULL OR schedule_at <= NOW()").
		Order("created_at ASC").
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
func (r *gormTaskRepository) UpdateStatus(ctx context.Context, id string, status types.TaskStatus, errMsg string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if errMsg != "" {
		updates["error"] = errMsg
	}
	return r.db.WithContext(ctx).
		Model(&types.Task{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// BillingRepository defines billing repository interface
type BillingRepository interface {
	Create(ctx context.Context, record *types.BillingRecord) error
	ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.BillingRecord, int64, error)
	ListByInstanceID(ctx context.Context, instanceID string) ([]*types.BillingRecord, error)
	GetTotalCostByUserID(ctx context.Context, userID string) (float64, error)
	UpdateStatus(ctx context.Context, id string, status string) error
}

// gormBillingRepository implements BillingRepository
type gormBillingRepository struct {
	db *gorm.DB
}

// NewGormBillingRepository creates a new gorm billing repository
func NewGormBillingRepository(db *gorm.DB) BillingRepository {
	return &gormBillingRepository{db: db}
}

// Create creates a new billing record
func (r *gormBillingRepository) Create(ctx context.Context, record *types.BillingRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// ListByUserID lists billing records by user ID
func (r *gormBillingRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.BillingRecord, int64, error) {
	var records []*types.BillingRecord
	var total int64

	if err := r.db.WithContext(ctx).Model(&types.BillingRecord{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// ListByInstanceID lists billing records by instance ID
func (r *gormBillingRepository) ListByInstanceID(ctx context.Context, instanceID string) ([]*types.BillingRecord, error) {
	var records []*types.BillingRecord
	if err := r.db.WithContext(ctx).
		Where("instance_id = ?", instanceID).
		Order("created_at DESC").
		Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

// GetTotalCostByUserID gets total cost by user ID
func (r *gormBillingRepository) GetTotalCostByUserID(ctx context.Context, userID string) (float64, error) {
	var total float64
	if err := r.db.WithContext(ctx).
		Model(&types.BillingRecord{}).
		Where("user_id = ? AND status = ?", userID, "paid").
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// UpdateStatus updates billing record status
func (r *gormBillingRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	return r.db.WithContext(ctx).
		Model(&types.BillingRecord{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// MigrateTables migrates all gateway tables
func MigrateTables(db *gorm.DB) error {
	return db.AutoMigrate(
		&types.Instance{},
		&types.Task{},
		&types.BillingRecord{},
	)
}

// JSONB is a custom type for PostgreSQL JSONB
type JSONB map[string]interface{}

// Scan implements sql.Scanner
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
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
