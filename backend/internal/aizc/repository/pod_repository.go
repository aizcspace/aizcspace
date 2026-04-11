// Package repository provides data access layer for AIZC module
package repository

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/aizc/model"

	"gorm.io/gorm"
)

// PodRepository defines the interface for Pod data access
type PodRepository interface {
	Create(ctx context.Context, pod *model.Pod) error
	GetByID(ctx context.Context, id uint) (*model.Pod, error)
	GetByUserID(ctx context.Context, userID string) (*model.Pod, error)
	GetByPodName(ctx context.Context, podName string) (*model.Pod, error)
	Update(ctx context.Context, pod *model.Pod) error
	UpdateStatus(ctx context.Context, podName string, status model.PodStatus) error
	Delete(ctx context.Context, podName string) error
	List(ctx context.Context, offset, limit int) ([]*model.Pod, error)
	Count(ctx context.Context) (int64, error)
}

// podRepository implements PodRepository
type podRepository struct {
	db *gorm.DB
}

// NewPodRepository creates a new PodRepository
func NewPodRepository(db *gorm.DB) PodRepository {
	return &podRepository{db: db}
}

// Create creates a new pod record
func (r *podRepository) Create(ctx context.Context, pod *model.Pod) error {
	return r.db.WithContext(ctx).Create(pod).Error
}

// GetByID retrieves a pod by its ID
func (r *podRepository) GetByID(ctx context.Context, id uint) (*model.Pod, error) {
	var pod model.Pod
	if err := r.db.WithContext(ctx).First(&pod, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("pod not found: %d", id)
		}
		return nil, err
	}
	return &pod, nil
}

// GetByUserID retrieves a pod by user ID
func (r *podRepository) GetByUserID(ctx context.Context, userID string) (*model.Pod, error) {
	var pod model.Pod
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&pod).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("pod not found for user: %s", userID)
		}
		return nil, err
	}
	return &pod, nil
}

// GetByPodName retrieves a pod by its name
func (r *podRepository) GetByPodName(ctx context.Context, podName string) (*model.Pod, error) {
	var pod model.Pod
	if err := r.db.WithContext(ctx).Where("pod_name = ?", podName).First(&pod).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("pod not found: %s", podName)
		}
		return nil, err
	}
	return &pod, nil
}

// Update updates a pod record
func (r *podRepository) Update(ctx context.Context, pod *model.Pod) error {
	return r.db.WithContext(ctx).Save(pod).Error
}

// UpdateStatus updates the status of a pod
func (r *podRepository) UpdateStatus(ctx context.Context, podName string, status model.PodStatus) error {
	return r.db.WithContext(ctx).
		Model(&model.Pod{}).
		Where("pod_name = ?", podName).
		Update("status", status).Error
}

// Delete soft deletes a pod record
func (r *podRepository) Delete(ctx context.Context, podName string) error {
	return r.db.WithContext(ctx).Where("pod_name = ?", podName).Delete(&model.Pod{}).Error
}

// List retrieves a list of pods with pagination
func (r *podRepository) List(ctx context.Context, offset, limit int) ([]*model.Pod, error) {
	var pods []*model.Pod
	if err := r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&pods).Error; err != nil {
		return nil, err
	}
	return pods, nil
}

// Count returns the total number of pods
func (r *podRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Pod{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}
