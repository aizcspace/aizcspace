// Package repository provides GORM-based repository implementations for the harvester module
package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"gaas-platform/backend/internal/harvester/types"
)

// VMRepository defines the interface for VM data access
type VMRepository interface {
	Create(ctx context.Context, vm *types.VM) error
	GetByID(ctx context.Context, id string) (*types.VM, error)
	GetByName(ctx context.Context, userID, name string) (*types.VM, error)
	Update(ctx context.Context, vm *types.VM) error
	Delete(ctx context.Context, id string) error

	List(ctx context.Context, offset, limit int) ([]*types.VM, int64, error)
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*types.VM, int64, error)
	ListByStatus(ctx context.Context, status types.VMStatus, offset, limit int) ([]*types.VM, int64, error)

	UpdateStatus(ctx context.Context, id string, status types.VMStatus, message string) error
	UpdateNode(ctx context.Context, id, nodeName string) error
	UpdateIP(ctx context.Context, id, ip string) error
}

// GormVMRepository implements VMRepository using GORM
type GormVMRepository struct {
	db *gorm.DB
}

// NewGormVMRepository creates a new GORM VM repository
func NewGormVMRepository(db *gorm.DB) *GormVMRepository {
	return &GormVMRepository{db: db}
}

// Create creates a new VM
func (r *GormVMRepository) Create(ctx context.Context, vm *types.VM) error {
	return r.db.WithContext(ctx).Create(vm).Error
}

// GetByID gets a VM by ID
func (r *GormVMRepository) GetByID(ctx context.Context, id string) (*types.VM, error) {
	var vm types.VM
	err := r.db.WithContext(ctx).First(&vm, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &vm, err
}

// GetByName gets a VM by name and user ID
func (r *GormVMRepository) GetByName(ctx context.Context, userID, name string) (*types.VM, error) {
	var vm types.VM
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND name = ?", userID, name).
		First(&vm).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &vm, err
}

// Update updates a VM
func (r *GormVMRepository) Update(ctx context.Context, vm *types.VM) error {
	return r.db.WithContext(ctx).Save(vm).Error
}

// Delete deletes a VM
func (r *GormVMRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.VM{}, "id = ?", id).Error
}

// List lists all VMs with pagination
func (r *GormVMRepository) List(ctx context.Context, offset, limit int) ([]*types.VM, int64, error) {
	var vms []*types.VM
	var total int64

	query := r.db.WithContext(ctx).Model(&types.VM{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&vms).Error; err != nil {
		return nil, 0, err
	}

	return vms, total, nil
}

// ListByUser lists VMs by user
func (r *GormVMRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*types.VM, int64, error) {
	var vms []*types.VM
	var total int64

	query := r.db.WithContext(ctx).Model(&types.VM{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&vms).Error; err != nil {
		return nil, 0, err
	}

	return vms, total, nil
}

// ListByStatus lists VMs by status
func (r *GormVMRepository) ListByStatus(ctx context.Context, status types.VMStatus, offset, limit int) ([]*types.VM, int64, error) {
	var vms []*types.VM
	var total int64

	query := r.db.WithContext(ctx).Model(&types.VM{}).Where("status = ?", status)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&vms).Error; err != nil {
		return nil, 0, err
	}

	return vms, total, nil
}

// UpdateStatus updates VM status
func (r *GormVMRepository) UpdateStatus(ctx context.Context, id string, status types.VMStatus, message string) error {
	updates := map[string]interface{}{
		"status":         status,
		"status_message": message,
	}

	now := time.Now()
	switch status {
	case types.VMStatusRunning:
		updates["started_at"] = &now
	case types.VMStatusStopped, types.VMStatusDeleted:
		updates["stopped_at"] = &now
	}

	return r.db.WithContext(ctx).Model(&types.VM{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// UpdateNode updates the node assignment
func (r *GormVMRepository) UpdateNode(ctx context.Context, id, nodeName string) error {
	return r.db.WithContext(ctx).Model(&types.VM{}).
		Where("id = ?", id).
		Update("node_name", nodeName).Error
}

// UpdateIP updates the VM IP address
func (r *GormVMRepository) UpdateIP(ctx context.Context, id, ip string) error {
	return r.db.WithContext(ctx).Model(&types.VM{}).
		Where("id = ?", id).
		Update("ip", ip).Error
}

// ImageRepository defines the interface for image data access
type ImageRepository interface {
	Create(ctx context.Context, image *types.Image) error
	GetByID(ctx context.Context, id string) (*types.Image, error)
	Update(ctx context.Context, image *types.Image) error
	Delete(ctx context.Context, id string) error

	List(ctx context.Context, offset, limit int) ([]*types.Image, int64, error)
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*types.Image, int64, error)
	ListPublic(ctx context.Context, offset, limit int) ([]*types.Image, int64, error)
	ListTemplates(ctx context.Context, offset, limit int) ([]*types.Image, int64, error)

	UpdateStatus(ctx context.Context, id string, status types.ImageStatus, progress int) error
}

// GormImageRepository implements ImageRepository using GORM
type GormImageRepository struct {
	db *gorm.DB
}

// NewGormImageRepository creates a new GORM image repository
func NewGormImageRepository(db *gorm.DB) *GormImageRepository {
	return &GormImageRepository{db: db}
}

// Create creates a new image
func (r *GormImageRepository) Create(ctx context.Context, image *types.Image) error {
	return r.db.WithContext(ctx).Create(image).Error
}

// GetByID gets an image by ID
func (r *GormImageRepository) GetByID(ctx context.Context, id string) (*types.Image, error) {
	var image types.Image
	err := r.db.WithContext(ctx).First(&image, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &image, err
}

// Update updates an image
func (r *GormImageRepository) Update(ctx context.Context, image *types.Image) error {
	return r.db.WithContext(ctx).Save(image).Error
}

// Delete deletes an image
func (r *GormImageRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Image{}, "id = ?", id).Error
}

// List lists all images with pagination
func (r *GormImageRepository) List(ctx context.Context, offset, limit int) ([]*types.Image, int64, error) {
	var images []*types.Image
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Image{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&images).Error; err != nil {
		return nil, 0, err
	}

	return images, total, nil
}

// ListByUser lists images by user
func (r *GormImageRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*types.Image, int64, error) {
	var images []*types.Image
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Image{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&images).Error; err != nil {
		return nil, 0, err
	}

	return images, total, nil
}

// ListPublic lists public images
func (r *GormImageRepository) ListPublic(ctx context.Context, offset, limit int) ([]*types.Image, int64, error) {
	var images []*types.Image
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Image{}).Where("is_public = ?", true)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&images).Error; err != nil {
		return nil, 0, err
	}

	return images, total, nil
}

// ListTemplates lists template images
func (r *GormImageRepository) ListTemplates(ctx context.Context, offset, limit int) ([]*types.Image, int64, error) {
	var images []*types.Image
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Image{}).Where("is_template = ? AND status = ?", true, types.ImageStatusActive)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&images).Error; err != nil {
		return nil, 0, err
	}

	return images, total, nil
}

// UpdateStatus updates image status and progress
func (r *GormImageRepository) UpdateStatus(ctx context.Context, id string, status types.ImageStatus, progress int) error {
	updates := map[string]interface{}{
		"status":   status,
		"progress": progress,
	}

	if status == types.ImageStatusActive {
		now := time.Now()
		updates["uploaded_at"] = &now
	}

	return r.db.WithContext(ctx).Model(&types.Image{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// NetworkRepository defines the interface for network data access
type NetworkRepository interface {
	Create(ctx context.Context, network *types.Network) error
	GetByID(ctx context.Context, id string) (*types.Network, error)
	Update(ctx context.Context, network *types.Network) error
	Delete(ctx context.Context, id string) error

	List(ctx context.Context, offset, limit int) ([]*types.Network, int64, error)
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*types.Network, int64, error)
	ListActive(ctx context.Context, offset, limit int) ([]*types.Network, int64, error)
}

// GormNetworkRepository implements NetworkRepository using GORM
type GormNetworkRepository struct {
	db *gorm.DB
}

// NewGormNetworkRepository creates a new GORM network repository
func NewGormNetworkRepository(db *gorm.DB) *GormNetworkRepository {
	return &GormNetworkRepository{db: db}
}

// Create creates a new network
func (r *GormNetworkRepository) Create(ctx context.Context, network *types.Network) error {
	return r.db.WithContext(ctx).Create(network).Error
}

// GetByID gets a network by ID
func (r *GormNetworkRepository) GetByID(ctx context.Context, id string) (*types.Network, error) {
	var network types.Network
	err := r.db.WithContext(ctx).First(&network, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &network, err
}

// Update updates a network
func (r *GormNetworkRepository) Update(ctx context.Context, network *types.Network) error {
	return r.db.WithContext(ctx).Save(network).Error
}

// Delete deletes a network
func (r *GormNetworkRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Network{}, "id = ?", id).Error
}

// List lists all networks with pagination
func (r *GormNetworkRepository) List(ctx context.Context, offset, limit int) ([]*types.Network, int64, error) {
	var networks []*types.Network
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Network{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&networks).Error; err != nil {
		return nil, 0, err
	}

	return networks, total, nil
}

// ListByUser lists networks by user
func (r *GormNetworkRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*types.Network, int64, error) {
	var networks []*types.Network
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Network{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&networks).Error; err != nil {
		return nil, 0, err
	}

	return networks, total, nil
}

// ListActive lists active networks
func (r *GormNetworkRepository) ListActive(ctx context.Context, offset, limit int) ([]*types.Network, int64, error) {
	var networks []*types.Network
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Network{}).Where("is_active = ?", true)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&networks).Error; err != nil {
		return nil, 0, err
	}

	return networks, total, nil
}

// VolumeRepository defines the interface for volume data access
type VolumeRepository interface {
	Create(ctx context.Context, volume *types.Volume) error
	GetByID(ctx context.Context, id string) (*types.Volume, error)
	Update(ctx context.Context, volume *types.Volume) error
	Delete(ctx context.Context, id string) error

	List(ctx context.Context, offset, limit int) ([]*types.Volume, int64, error)
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*types.Volume, int64, error)
	ListByVM(ctx context.Context, vmID string) ([]*types.Volume, error)
	ListUnattached(ctx context.Context, userID string, offset, limit int) ([]*types.Volume, int64, error)

	Attach(ctx context.Context, volumeID, vmID, deviceName string) error
	Detach(ctx context.Context, volumeID string) error
	UpdateStatus(ctx context.Context, id string, status types.VolumeStatus) error
}

// GormVolumeRepository implements VolumeRepository using GORM
type GormVolumeRepository struct {
	db *gorm.DB
}

// NewGormVolumeRepository creates a new GORM volume repository
func NewGormVolumeRepository(db *gorm.DB) *GormVolumeRepository {
	return &GormVolumeRepository{db: db}
}

// Create creates a new volume
func (r *GormVolumeRepository) Create(ctx context.Context, volume *types.Volume) error {
	return r.db.WithContext(ctx).Create(volume).Error
}

// GetByID gets a volume by ID
func (r *GormVolumeRepository) GetByID(ctx context.Context, id string) (*types.Volume, error) {
	var volume types.Volume
	err := r.db.WithContext(ctx).First(&volume, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &volume, err
}

// Update updates a volume
func (r *GormVolumeRepository) Update(ctx context.Context, volume *types.Volume) error {
	return r.db.WithContext(ctx).Save(volume).Error
}

// Delete deletes a volume
func (r *GormVolumeRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Volume{}, "id = ?", id).Error
}

// List lists all volumes with pagination
func (r *GormVolumeRepository) List(ctx context.Context, offset, limit int) ([]*types.Volume, int64, error) {
	var volumes []*types.Volume
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Volume{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&volumes).Error; err != nil {
		return nil, 0, err
	}

	return volumes, total, nil
}

// ListByUser lists volumes by user
func (r *GormVolumeRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*types.Volume, int64, error) {
	var volumes []*types.Volume
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Volume{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&volumes).Error; err != nil {
		return nil, 0, err
	}

	return volumes, total, nil
}

// ListByVM lists volumes attached to a VM
func (r *GormVolumeRepository) ListByVM(ctx context.Context, vmID string) ([]*types.Volume, error) {
	var volumes []*types.Volume
	err := r.db.WithContext(ctx).
		Where("vm_id = ?", vmID).
		Find(&volumes).Error
	return volumes, err
}

// ListUnattached lists unattached volumes for a user
func (r *GormVolumeRepository) ListUnattached(ctx context.Context, userID string, offset, limit int) ([]*types.Volume, int64, error) {
	var volumes []*types.Volume
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Volume{}).
		Where("user_id = ? AND (vm_id = ? OR vm_id IS NULL)", userID, "")
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&volumes).Error; err != nil {
		return nil, 0, err
	}

	return volumes, total, nil
}

// Attach attaches a volume to a VM
func (r *GormVolumeRepository) Attach(ctx context.Context, volumeID, vmID, deviceName string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&types.Volume{}).
		Where("id = ?", volumeID).
		Updates(map[string]interface{}{
			"vm_id":       vmID,
			"device_name": deviceName,
			"status":      types.VolumeStatusAttaching,
			"attached_at": &now,
		}).Error
}

// Detach detaches a volume from a VM
func (r *GormVolumeRepository) Detach(ctx context.Context, volumeID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&types.Volume{}).
		Where("id = ?", volumeID).
		Updates(map[string]interface{}{
			"vm_id":       "",
			"device_name": "",
			"status":      types.VolumeStatusActive,
			"detached_at": &now,
		}).Error
}

// UpdateStatus updates volume status
func (r *GormVolumeRepository) UpdateStatus(ctx context.Context, id string, status types.VolumeStatus) error {
	return r.db.WithContext(ctx).Model(&types.Volume{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// Repository combines all repositories
type Repository struct {
	db      *gorm.DB
	VM      VMRepository
	Image   ImageRepository
	Network NetworkRepository
	Volume  VolumeRepository
}

// New creates a new repository with all GORM implementations
func New(db *gorm.DB) *Repository {
	return &Repository{
		db:      db,
		VM:      NewGormVMRepository(db),
		Image:   NewGormImageRepository(db),
		Network: NewGormNetworkRepository(db),
		Volume:  NewGormVolumeRepository(db),
	}
}

// EnsureTables creates the necessary tables if they don't exist
func (r *Repository) EnsureTables() error {
	return r.db.AutoMigrate(
		&types.VM{},
		&types.Image{},
		&types.Network{},
		&types.Volume{},
	)
}

// Transaction executes a function within a database transaction
func (r *Repository) Transaction(ctx context.Context, fn func(*Repository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		txRepo := New(tx)
		return fn(txRepo)
	})
}
