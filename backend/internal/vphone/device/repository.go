// Package device provides device repository interface and implementations
package device

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/vphone/types"
	"gorm.io/gorm"
)

// Repository defines device repository interface
type Repository interface {
	Create(ctx context.Context, device *types.Device) error
	GetByID(ctx context.Context, id string) (*types.Device, error)
	GetBySerial(ctx context.Context, serial string) (*types.Device, error)
	GetByInstanceID(ctx context.Context, instanceID string) (*types.Device, error)
	List(ctx context.Context, filter DeviceFilter) ([]*types.Device, error)
	Update(ctx context.Context, device *types.Device) error
	Delete(ctx context.Context, id string) error
	CountByStatus(ctx context.Context, status types.DeviceStatus) (int64, error)
}

// GormRepository implements Repository with GORM
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates a new GORM device repository
func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}

// Create creates a new device
func (r *GormRepository) Create(ctx context.Context, device *types.Device) error {
	return r.db.WithContext(ctx).Create(device).Error
}

// GetByID gets device by ID
func (r *GormRepository) GetByID(ctx context.Context, id string) (*types.Device, error) {
	var device types.Device
	if err := r.db.WithContext(ctx).First(&device, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &device, nil
}

// GetBySerial gets device by serial number
func (r *GormRepository) GetBySerial(ctx context.Context, serial string) (*types.Device, error) {
	var device types.Device
	if err := r.db.WithContext(ctx).First(&device, "serial = ?", serial).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &device, nil
}

// GetByInstanceID gets device by instance ID
func (r *GormRepository) GetByInstanceID(ctx context.Context, instanceID string) (*types.Device, error) {
	var device types.Device
	if err := r.db.WithContext(ctx).First(&device, "instance_id = ?", instanceID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &device, nil
}

// List lists devices with filter
func (r *GormRepository) List(ctx context.Context, filter DeviceFilter) ([]*types.Device, error) {
	var devices []*types.Device
	query := r.db.WithContext(ctx).Model(&types.Device{})

	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.Type != nil {
		query = query.Where("type = ?", *filter.Type)
	}
	if filter.NodeName != "" {
		query = query.Where("node_name = ?", filter.NodeName)
	}
	if filter.Available {
		query = query.Where("status = ? AND (instance_id IS NULL OR instance_id = '')", types.DeviceStatusAvailable)
	}
	if filter.CPU > 0 {
		query = query.Where("cpu >= ?", filter.CPU)
	}
	if filter.Memory > 0 {
		query = query.Where("memory >= ?", filter.Memory)
	}

	if err := query.Find(&devices).Error; err != nil {
		return nil, err
	}

	return devices, nil
}

// Update updates a device
func (r *GormRepository) Update(ctx context.Context, device *types.Device) error {
	return r.db.WithContext(ctx).Save(device).Error
}

// Delete deletes a device
func (r *GormRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Device{}, "id = ?", id).Error
}

// CountByStatus counts devices by status
func (r *GormRepository) CountByStatus(ctx context.Context, status types.DeviceStatus) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&types.Device{}).Where("status = ?", status).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}
