// Package service provides business logic for the harvester module
package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/harvester/client"
	"gaas-platform/backend/internal/harvester/repository"
	"gaas-platform/backend/internal/harvester/types"
)

// VolumeService provides storage volume management
type VolumeService struct {
	repo      repository.VolumeRepository
	vmRepo    repository.VMRepository
	k8sClient *client.K8sClient
	logger    *slog.Logger
}

// NewVolumeService creates a new volume service
func NewVolumeService(repo repository.VolumeRepository, vmRepo repository.VMRepository, k8sClient *client.K8sClient, logger *slog.Logger) *VolumeService {
	if logger == nil {
		logger = slog.Default()
	}
	return &VolumeService{
		repo:      repo,
		vmRepo:    vmRepo,
		k8sClient: k8sClient,
		logger:    logger,
	}
}

// CreateVolumeRequest represents a request to create a volume
type CreateVolumeRequest struct {
	UserID        string `json:"user_id" binding:"required"`
	Name          string `json:"name" binding:"required"`
	Description   string `json:"description"`
	Size          int64  `json:"size" binding:"required,min=1"` // GB
	StorageClass  string `json:"storage_class"` // longhorn, etc.
	SourceImageID string `json:"source_image_id,omitempty"`
}

// CreateVolume creates a new storage volume
func (s *VolumeService) CreateVolume(ctx context.Context, req *CreateVolumeRequest) (*types.Volume, error) {
	s.logger.Info("creating volume", "name", req.Name, "size", req.Size, "user", req.UserID)

	// Set default storage class if not specified
	storageClass := req.StorageClass
	if storageClass == "" {
		storageClass = "longhorn"
	}

	// Create volume record
	volume := &types.Volume{
		ID:            generateVolumeID(),
		UserID:        req.UserID,
		Name:          req.Name,
		Description:   req.Description,
		Size:          req.Size,
		StorageClass:  storageClass,
		SourceImageID: req.SourceImageID,
		Status:        types.VolumeStatusPending,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Save to database
	if err := s.repo.Create(ctx, volume); err != nil {
		return nil, fmt.Errorf("failed to create volume record: %w", err)
	}

	// Create volume in K8s asynchronously
	go s.createVolumeInK8s(volume)

	s.logger.Info("volume created", "id", volume.ID, "name", volume.Name)
	return volume, nil
}

// createVolumeInK8s creates the volume in Kubernetes
func (s *VolumeService) createVolumeInK8s(volume *types.Volume) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Update status to creating
	if err := s.repo.UpdateStatus(ctx, volume.ID, types.VolumeStatusCreating); err != nil {
		s.logger.Error("failed to update volume status", "id", volume.ID, "error", err)
		return
	}

	if s.k8sClient == nil {
		s.logger.Debug("no K8s client configured, skipping volume creation in K8s", "id", volume.ID)
		return
	}

	// Create PVC in K8s
	if err := s.k8sClient.CreateVolume(ctx, volume); err != nil {
		s.logger.Error("failed to create volume in K8s", "id", volume.ID, "error", err)
		s.repo.UpdateStatus(ctx, volume.ID, types.VolumeStatusError)
		return
	}

	// Update status to active
	if err := s.repo.UpdateStatus(ctx, volume.ID, types.VolumeStatusActive); err != nil {
		s.logger.Error("failed to update volume status", "id", volume.ID, "error", err)
		return
	}

	s.logger.Info("volume created in K8s", "id", volume.ID)
}

// DeleteVolume deletes a volume
func (s *VolumeService) DeleteVolume(ctx context.Context, volumeID string) error {
	s.logger.Info("deleting volume", "id", volumeID)

	volume, err := s.repo.GetByID(ctx, volumeID)
	if err != nil {
		return fmt.Errorf("failed to get volume: %w", err)
	}
	if volume == nil {
		return fmt.Errorf("volume not found")
	}

	// Check if volume is attached
	if volume.IsAttached() {
		return fmt.Errorf("volume is attached to VM %s, detach first", volume.VMID)
	}

	// Update status
	if err := s.repo.UpdateStatus(ctx, volumeID, types.VolumeStatusDeleting); err != nil {
		return fmt.Errorf("failed to update volume status: %w", err)
	}

	// Delete from K8s
	if s.k8sClient != nil {
		if err := s.k8sClient.DeleteVolume(ctx, volumeID); err != nil {
			s.repo.UpdateStatus(ctx, volumeID, types.VolumeStatusError)
			return fmt.Errorf("failed to delete volume: %w", err)
		}
	}

	// Delete from database
	if err := s.repo.Delete(ctx, volumeID); err != nil {
		return fmt.Errorf("failed to delete volume record: %w", err)
	}

	s.logger.Info("volume deleted", "id", volumeID)
	return nil
}

// AttachVolumeRequest represents a request to attach a volume to a VM
type AttachVolumeRequest struct {
	VolumeID   string `json:"volume_id" binding:"required"`
	VMID       string `json:"vm_id" binding:"required"`
	DeviceName string `json:"device_name"` // e.g., /dev/vdb
}

// AttachVolume attaches a volume to a VM
func (s *VolumeService) AttachVolume(ctx context.Context, req *AttachVolumeRequest) error {
	s.logger.Info("attaching volume", "volume", req.VolumeID, "vm", req.VMID)

	volume, err := s.repo.GetByID(ctx, req.VolumeID)
	if err != nil {
		return fmt.Errorf("failed to get volume: %w", err)
	}
	if volume == nil {
		return fmt.Errorf("volume not found")
	}

	if !volume.CanAttach() {
		return fmt.Errorf("volume cannot be attached, current status: %s", volume.Status)
	}

	vm, err := s.vmRepo.GetByID(ctx, req.VMID)
	if err != nil {
		return fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return fmt.Errorf("VM not found")
	}

	// Generate device name if not provided
	deviceName := req.DeviceName
	if deviceName == "" {
		deviceName = s.generateDeviceName(ctx, req.VMID)
	}

	// Update database
	if err := s.repo.Attach(ctx, req.VolumeID, req.VMID, deviceName); err != nil {
		return fmt.Errorf("failed to update volume attachment: %w", err)
	}

	// Attach in K8s
	if s.k8sClient != nil {
		if err := s.k8sClient.AttachVolume(ctx, req.VolumeID, req.VMID, vm.Namespace, deviceName); err != nil {
			// Rollback
			s.repo.Detach(ctx, req.VolumeID)
			return fmt.Errorf("failed to attach volume in K8s: %w", err)
		}
	}

	s.logger.Info("volume attached", "volume", req.VolumeID, "vm", req.VMID)
	return nil
}

// DetachVolume detaches a volume from a VM
func (s *VolumeService) DetachVolume(ctx context.Context, volumeID string) error {
	s.logger.Info("detaching volume", "id", volumeID)

	volume, err := s.repo.GetByID(ctx, volumeID)
	if err != nil {
		return fmt.Errorf("failed to get volume: %w", err)
	}
	if volume == nil {
		return fmt.Errorf("volume not found")
	}

	if !volume.CanDetach() {
		return fmt.Errorf("volume cannot be detached, current status: %s", volume.Status)
	}

	vm, err := s.vmRepo.GetByID(ctx, volume.VMID)
	if err != nil {
		return fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return fmt.Errorf("VM not found")
	}

	// Detach in K8s
	if s.k8sClient != nil {
		if err := s.k8sClient.DetachVolume(ctx, volumeID, volume.VMID, vm.Namespace); err != nil {
			return fmt.Errorf("failed to detach volume in K8s: %w", err)
		}
	}

	// Update database
	if err := s.repo.Detach(ctx, volumeID); err != nil {
		return fmt.Errorf("failed to update volume detachment: %w", err)
	}

	s.logger.Info("volume detached", "id", volumeID)
	return nil
}

// ResizeVolumeRequest represents a request to resize a volume
type ResizeVolumeRequest struct {
	VolumeID string `json:"volume_id" binding:"required"`
	NewSize  int64  `json:"new_size" binding:"required,min=1"` // GB
}

// ResizeVolume resizes a volume
func (s *VolumeService) ResizeVolume(ctx context.Context, req *ResizeVolumeRequest) error {
	s.logger.Info("resizing volume", "id", req.VolumeID, "newSize", req.NewSize)

	volume, err := s.repo.GetByID(ctx, req.VolumeID)
	if err != nil {
		return fmt.Errorf("failed to get volume: %w", err)
	}
	if volume == nil {
		return fmt.Errorf("volume not found")
	}

	if req.NewSize < volume.Size {
		return fmt.Errorf("cannot shrink volume")
	}

	if req.NewSize == volume.Size {
		return nil // No change needed
	}

	// Volume must be detached to resize
	if volume.IsAttached() {
		return fmt.Errorf("volume must be detached before resizing")
	}

	// Resize in K8s
	if s.k8sClient != nil {
		if err := s.k8sClient.ResizeVolume(ctx, req.VolumeID, req.NewSize); err != nil {
			return fmt.Errorf("failed to resize volume in K8s: %w", err)
		}
	}

	// Update database
	volume.Size = req.NewSize
	volume.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, volume); err != nil {
		return fmt.Errorf("failed to update volume record: %w", err)
	}

	s.logger.Info("volume resized", "id", req.VolumeID, "newSize", req.NewSize)
	return nil
}

// GetVolume gets a volume by ID
func (s *VolumeService) GetVolume(ctx context.Context, volumeID string) (*types.Volume, error) {
	return s.repo.GetByID(ctx, volumeID)
}

// ListVolumes lists all volumes with pagination
func (s *VolumeService) ListVolumes(ctx context.Context, offset, limit int) ([]*types.Volume, int64, error) {
	return s.repo.List(ctx, offset, limit)
}

// ListVolumesByUser lists volumes by user
func (s *VolumeService) ListVolumesByUser(ctx context.Context, userID string, offset, limit int) ([]*types.Volume, int64, error) {
	return s.repo.ListByUser(ctx, userID, offset, limit)
}

// ListVolumesByVM lists volumes attached to a VM
func (s *VolumeService) ListVolumesByVM(ctx context.Context, vmID string) ([]*types.Volume, error) {
	return s.repo.ListByVM(ctx, vmID)
}

// ListUnattachedVolumes lists unattached volumes for a user
func (s *VolumeService) ListUnattachedVolumes(ctx context.Context, userID string, offset, limit int) ([]*types.Volume, int64, error) {
	return s.repo.ListUnattached(ctx, userID, offset, limit)
}

// UpdateVolume updates volume metadata
func (s *VolumeService) UpdateVolume(ctx context.Context, volumeID string, updates map[string]interface{}) error {
	s.logger.Info("updating volume", "id", volumeID)

	volume, err := s.repo.GetByID(ctx, volumeID)
	if err != nil {
		return fmt.Errorf("failed to get volume: %w", err)
	}
	if volume == nil {
		return fmt.Errorf("volume not found")
	}

	// Apply updates
	if name, ok := updates["name"].(string); ok {
		volume.Name = name
	}
	if desc, ok := updates["description"].(string); ok {
		volume.Description = desc
	}

	volume.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, volume); err != nil {
		return fmt.Errorf("failed to update volume: %w", err)
	}

	s.logger.Info("volume updated", "id", volumeID)
	return nil
}

// generateDeviceName generates a device name for volume attachment
func (s *VolumeService) generateDeviceName(ctx context.Context, vmID string) string {
	// Get existing volumes for this VM
	volumes, err := s.repo.ListByVM(ctx, vmID)
	if err != nil {
		return "/dev/vdb"
	}

	// Find next available device name
	usedLetters := make(map[byte]bool)
	for _, vol := range volumes {
		if len(vol.DeviceName) > 0 {
			// Extract letter from /dev/vdX
			lastChar := vol.DeviceName[len(vol.DeviceName)-1]
			usedLetters[lastChar] = true
		}
	}

	// Find first available letter (b-z)
	for c := byte('b'); c <= 'z'; c++ {
		if !usedLetters[c] {
			return fmt.Sprintf("/dev/vd%c", c)
		}
	}

	return "/dev/vdb" // Fallback
}

// generateVolumeID generates a unique volume ID
func generateVolumeID() string {
	return fmt.Sprintf("vol-%d", time.Now().UnixNano())
}

// VolumeBackupService provides volume backup management
type VolumeBackupService struct {
	repo      repository.VolumeRepository
	k8sClient *client.K8sClient
	logger    *slog.Logger
}

// NewVolumeBackupService creates a new volume backup service
func NewVolumeBackupService(repo repository.VolumeRepository, k8sClient *client.K8sClient, logger *slog.Logger) *VolumeBackupService {
	if logger == nil {
		logger = slog.Default()
	}
	return &VolumeBackupService{
		repo:      repo,
		k8sClient: k8sClient,
		logger:    logger,
	}
}

// VolumeBackup represents a volume backup
type VolumeBackup struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	VolumeID    string    `json:"volume_id" gorm:"index"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Size        int64     `json:"size"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// CreateBackupRequest represents a request to create a backup
type CreateBackupRequest struct {
	VolumeID    string `json:"volume_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

// CreateBackup creates a backup of a volume
func (s *VolumeBackupService) CreateBackup(ctx context.Context, req *CreateBackupRequest) (*VolumeBackup, error) {
	s.logger.Info("creating backup", "volume", req.VolumeID, "name", req.Name)

	volume, err := s.repo.GetByID(ctx, req.VolumeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get volume: %w", err)
	}
	if volume == nil {
		return nil, fmt.Errorf("volume not found")
	}

	backup := &VolumeBackup{
		ID:          generateBackupID(),
		VolumeID:    req.VolumeID,
		Name:        req.Name,
		Description: req.Description,
		Size:        volume.Size,
		Status:      "creating",
		CreatedAt:   time.Now(),
	}

	// Create backup in K8s
	if s.k8sClient != nil {
		if err := s.k8sClient.CreateVolumeBackup(ctx, req.VolumeID, backup.ID); err != nil {
			return nil, fmt.Errorf("failed to create backup: %w", err)
		}
	}

	backup.Status = "completed"
	now := time.Now()
	backup.CompletedAt = &now

	s.logger.Info("backup created", "id", backup.ID, "volume", req.VolumeID)
	return backup, nil
}

// RestoreBackup restores a volume from a backup
func (s *VolumeBackupService) RestoreBackup(ctx context.Context, backupID, targetVolumeID string) error {
	s.logger.Info("restoring backup", "backup", backupID, "target", targetVolumeID)

	volume, err := s.repo.GetByID(ctx, targetVolumeID)
	if err != nil {
		return fmt.Errorf("failed to get volume: %w", err)
	}
	if volume == nil {
		return fmt.Errorf("volume not found")
	}

	if volume.IsAttached() {
		return fmt.Errorf("volume must be detached before restore")
	}

	// Restore in K8s
	if s.k8sClient != nil {
		if err := s.k8sClient.RestoreVolumeBackup(ctx, backupID, targetVolumeID); err != nil {
			return fmt.Errorf("failed to restore backup: %w", err)
		}
	}

	s.logger.Info("backup restored", "backup", backupID, "target", targetVolumeID)
	return nil
}

// DeleteBackup deletes a backup
func (s *VolumeBackupService) DeleteBackup(ctx context.Context, backupID string) error {
	s.logger.Info("deleting backup", "id", backupID)

	// Delete from K8s
	if s.k8sClient != nil {
		if err := s.k8sClient.DeleteVolumeBackup(ctx, backupID); err != nil {
			return fmt.Errorf("failed to delete backup: %w", err)
		}
	}

	s.logger.Info("backup deleted", "id", backupID)
	return nil
}

// generateBackupID generates a unique backup ID
func generateBackupID() string {
	return fmt.Sprintf("backup-%d", time.Now().UnixNano())
}

// StorageClassService provides storage class management
type StorageClassService struct {
	k8sClient *client.K8sClient
	logger    *slog.Logger
}

// NewStorageClassService creates a new storage class service
func NewStorageClassService(k8sClient *client.K8sClient, logger *slog.Logger) *StorageClassService {
	if logger == nil {
		logger = slog.Default()
	}
	return &StorageClassService{
		k8sClient: k8sClient,
		logger:    logger,
	}
}

// StorageClass represents a storage class
type StorageClass struct {
	Name                 string            `json:"name"`
	Provisioner          string            `json:"provisioner"`
	Parameters           map[string]string `json:"parameters"`
	ReclaimPolicy        string            `json:"reclaim_policy"`
	AllowVolumeExpansion bool              `json:"allow_volume_expansion"`
	VolumeBindingMode    string            `json:"volume_binding_mode"`
	IsDefault            bool              `json:"is_default"`
}

// ListStorageClasses lists all storage classes
func (s *StorageClassService) ListStorageClasses(ctx context.Context) ([]*StorageClass, error) {
	s.logger.Info("listing storage classes")

	classes, err := s.k8sClient.ListStorageClasses(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list storage classes: %w", err)
	}

	var result []*StorageClass
	for _, sc := range classes {
		result = append(result, &StorageClass{
			Name:                 sc.Name,
			Provisioner:          sc.Provisioner,
			Parameters:           sc.Parameters,
			ReclaimPolicy:        sc.ReclaimPolicy,
			AllowVolumeExpansion: sc.AllowVolumeExpansion,
			VolumeBindingMode:    sc.VolumeBindingMode,
			IsDefault:            sc.IsDefault,
		})
	}

	return result, nil
}

// GetStorageClass gets a storage class by name
func (s *StorageClassService) GetStorageClass(ctx context.Context, name string) (*StorageClass, error) {
	s.logger.Info("getting storage class", "name", name)

	sc, err := s.k8sClient.GetStorageClass(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get storage class: %w", err)
	}

	return &StorageClass{
		Name:                 sc.Name,
		Provisioner:          sc.Provisioner,
		Parameters:           sc.Parameters,
		ReclaimPolicy:        sc.ReclaimPolicy,
		AllowVolumeExpansion: sc.AllowVolumeExpansion,
		VolumeBindingMode:    sc.VolumeBindingMode,
		IsDefault:            sc.IsDefault,
	}, nil
}

// VolumeServiceCombined combines all volume-related services
type VolumeServiceCombined struct {
	Volume       *VolumeService
	Backup       *VolumeBackupService
	StorageClass *StorageClassService
}

// NewVolumeServiceCombined creates a new combined volume service
func NewVolumeServiceCombined(repo *repository.Repository, k8sClient *client.K8sClient, logger *slog.Logger) *VolumeServiceCombined {
	return &VolumeServiceCombined{
		Volume:       NewVolumeService(repo.Volume, repo.VM, k8sClient, logger),
		Backup:       NewVolumeBackupService(repo.Volume, k8sClient, logger),
		StorageClass: NewStorageClassService(k8sClient, logger),
	}
}
