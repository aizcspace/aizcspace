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

// VMService provides VM lifecycle management
type VMService struct {
	repo       repository.VMRepository
	volumeRepo repository.VolumeRepository
	k8sClient  *client.K8sClient
	logger     *slog.Logger
}

// NewVMService creates a new VM service
func NewVMService(repo repository.VMRepository, volumeRepo repository.VolumeRepository, k8sClient *client.K8sClient, logger *slog.Logger) *VMService {
	if logger == nil {
		logger = slog.Default()
	}
	return &VMService{
		repo:       repo,
		volumeRepo: volumeRepo,
		k8sClient:  k8sClient,
		logger:     logger,
	}
}

// CreateVMRequest represents a request to create a VM
type CreateVMRequest struct {
	UserID      string   `json:"user_id" binding:"required"`
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	CPU         int      `json:"cpu" binding:"required,min=1"`
	Memory      int64    `json:"memory" binding:"required,min=512"` // MB
	DiskSize    int64    `json:"disk_size" binding:"required,min=10"` // GB
	ImageID     string   `json:"image_id" binding:"required"`
	NetworkID   string   `json:"network_id"`
	SSHKeyIDs   []string `json:"ssh_key_ids"`
	Labels      []string `json:"labels"`
	Tags        []string `json:"tags"`
}

// CreateVM creates a new virtual machine
func (s *VMService) CreateVM(ctx context.Context, req *CreateVMRequest) (*types.VM, error) {
	s.logger.Info("creating VM", "name", req.Name, "user", req.UserID)

	// Check if VM with same name exists for this user
	existing, err := s.repo.GetByName(ctx, req.UserID, req.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing VM: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("VM with name %s already exists", req.Name)
	}

	// Create VM record
	vm := &types.VM{
		ID:          generateID(),
		UserID:      req.UserID,
		Name:        req.Name,
		Description: req.Description,
		CPU:         req.CPU,
		Memory:      req.Memory,
		DiskSize:    req.DiskSize,
		ImageID:     req.ImageID,
		NetworkID:   req.NetworkID,
		SSHKeyIDs:   req.SSHKeyIDs,
		Status:      types.VMStatusPending,
		Namespace:   s.getNamespaceForUser(req.UserID),
		Labels:      req.Labels,
		Tags:        req.Tags,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Save to database
	if err := s.repo.Create(ctx, vm); err != nil {
		return nil, fmt.Errorf("failed to create VM record: %w", err)
	}

	// Create VM in K8s/KubeVirt asynchronously
	go s.createVMInK8s(vm)

	s.logger.Info("VM created", "id", vm.ID, "name", vm.Name)
	return vm, nil
}

// createVMInK8s creates the VM in Kubernetes
func (s *VMService) createVMInK8s(vm *types.VM) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Skip if no K8s client is configured
	if s.k8sClient == nil {
		s.logger.Debug("no K8s client configured, skipping VM creation in K8s", "id", vm.ID)
		return
	}

	// Update status to creating
	if err := s.repo.UpdateStatus(ctx, vm.ID, types.VMStatusCreating, "Creating VM in Kubernetes"); err != nil {
		s.logger.Error("failed to update VM status", "id", vm.ID, "error", err)
		return
	}

	// Create VM in K8s using KubeVirt
	if err := s.k8sClient.CreateVirtualMachine(ctx, vm); err != nil {
		s.logger.Error("failed to create VM in K8s", "id", vm.ID, "error", err)
		s.repo.UpdateStatus(ctx, vm.ID, types.VMStatusError, err.Error())
		return
	}

	// Update status to running
	if err := s.repo.UpdateStatus(ctx, vm.ID, types.VMStatusRunning, "VM created successfully"); err != nil {
		s.logger.Error("failed to update VM status", "id", vm.ID, "error", err)
		return
	}

	s.logger.Info("VM created in K8s", "id", vm.ID)
}

// StartVM starts a stopped VM
func (s *VMService) StartVM(ctx context.Context, vmID string) error {
	s.logger.Info("starting VM", "id", vmID)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return fmt.Errorf("VM not found")
	}

	if !vm.CanStart() {
		return fmt.Errorf("VM cannot be started from status %s", vm.Status)
	}

	// Update status
	if err := s.repo.UpdateStatus(ctx, vmID, types.VMStatusRunning, "Starting VM"); err != nil {
		return fmt.Errorf("failed to update VM status: %w", err)
	}

	// Start VM in K8s
	if err := s.k8sClient.StartVirtualMachine(ctx, vmID, vm.Namespace); err != nil {
		s.repo.UpdateStatus(ctx, vmID, vm.Status, err.Error())
		return fmt.Errorf("failed to start VM: %w", err)
	}

	s.logger.Info("VM started", "id", vmID)
	return nil
}

// StopVM stops a running VM
func (s *VMService) StopVM(ctx context.Context, vmID string, force bool) error {
	s.logger.Info("stopping VM", "id", vmID, "force", force)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return fmt.Errorf("VM not found")
	}

	if !vm.CanStop() {
		return fmt.Errorf("VM cannot be stopped from status %s", vm.Status)
	}

	// Update status
	if err := s.repo.UpdateStatus(ctx, vmID, types.VMStatusStopped, "Stopping VM"); err != nil {
		return fmt.Errorf("failed to update VM status: %w", err)
	}

	// Stop VM in K8s
	if err := s.k8sClient.StopVirtualMachine(ctx, vmID, vm.Namespace, force); err != nil {
		s.repo.UpdateStatus(ctx, vmID, vm.Status, err.Error())
		return fmt.Errorf("failed to stop VM: %w", err)
	}

	s.logger.Info("VM stopped", "id", vmID)
	return nil
}

// RestartVM restarts a VM
func (s *VMService) RestartVM(ctx context.Context, vmID string, force bool) error {
	s.logger.Info("restarting VM", "id", vmID)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return fmt.Errorf("VM not found")
	}

	// Stop first
	if vm.IsRunning() {
		if err := s.StopVM(ctx, vmID, force); err != nil {
			return fmt.Errorf("failed to stop VM for restart: %w", err)
		}
		// Wait for stop
		time.Sleep(2 * time.Second)
	}

	// Then start
	if err := s.StartVM(ctx, vmID); err != nil {
		return fmt.Errorf("failed to start VM after stop: %w", err)
	}

	s.logger.Info("VM restarted", "id", vmID)
	return nil
}

// DeleteVM deletes a VM
func (s *VMService) DeleteVM(ctx context.Context, vmID string, deleteVolumes bool) error {
	s.logger.Info("deleting VM", "id", vmID, "deleteVolumes", deleteVolumes)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return fmt.Errorf("VM not found")
	}

	// Update status
	if err := s.repo.UpdateStatus(ctx, vmID, types.VMStatusDeleting, "Deleting VM"); err != nil {
		return fmt.Errorf("failed to update VM status: %w", err)
	}

	// Delete VM in K8s
	if err := s.k8sClient.DeleteVirtualMachine(ctx, vmID, vm.Namespace); err != nil {
		s.repo.UpdateStatus(ctx, vmID, types.VMStatusError, err.Error())
		return fmt.Errorf("failed to delete VM: %w", err)
	}

	// Delete associated volumes if requested
	if deleteVolumes {
		volumes, err := s.volumeRepo.ListByVM(ctx, vmID)
		if err != nil {
			s.logger.Error("failed to list volumes for VM", "vmID", vmID, "error", err)
		} else {
			for _, vol := range volumes {
				if err := s.k8sClient.DeleteVolume(ctx, vol.ID); err != nil {
					s.logger.Error("failed to delete volume", "volumeID", vol.ID, "error", err)
				}
				if err := s.volumeRepo.Delete(ctx, vol.ID); err != nil {
					s.logger.Error("failed to delete volume record", "volumeID", vol.ID, "error", err)
				}
			}
		}
	}

	// Delete from database
	if err := s.repo.Delete(ctx, vmID); err != nil {
		return fmt.Errorf("failed to delete VM record: %w", err)
	}

	s.logger.Info("VM deleted", "id", vmID)
	return nil
}

// PauseVM pauses a running VM
func (s *VMService) PauseVM(ctx context.Context, vmID string) error {
	s.logger.Info("pausing VM", "id", vmID)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return fmt.Errorf("VM not found")
	}

	if !vm.CanStop() {
		return fmt.Errorf("VM cannot be paused from status %s", vm.Status)
	}

	// Pause VM in K8s
	if err := s.k8sClient.PauseVirtualMachine(ctx, vmID, vm.Namespace); err != nil {
		return fmt.Errorf("failed to pause VM: %w", err)
	}

	// Update status
	if err := s.repo.UpdateStatus(ctx, vmID, types.VMStatusPaused, "VM paused"); err != nil {
		return fmt.Errorf("failed to update VM status: %w", err)
	}

	s.logger.Info("VM paused", "id", vmID)
	return nil
}

// ResumeVM resumes a paused VM
func (s *VMService) ResumeVM(ctx context.Context, vmID string) error {
	s.logger.Info("resuming VM", "id", vmID)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return fmt.Errorf("VM not found")
	}

	if vm.Status != types.VMStatusPaused {
		return fmt.Errorf("VM cannot be resumed from status %s", vm.Status)
	}

	// Resume VM in K8s
	if err := s.k8sClient.ResumeVirtualMachine(ctx, vmID, vm.Namespace); err != nil {
		return fmt.Errorf("failed to resume VM: %w", err)
	}

	// Update status
	if err := s.repo.UpdateStatus(ctx, vmID, types.VMStatusRunning, "VM resumed"); err != nil {
		return fmt.Errorf("failed to update VM status: %w", err)
	}

	s.logger.Info("VM resumed", "id", vmID)
	return nil
}

// GetVM gets a VM by ID
func (s *VMService) GetVM(ctx context.Context, vmID string) (*types.VM, error) {
	return s.repo.GetByID(ctx, vmID)
}

// GetVMMetrics gets VM metrics from K8s
func (s *VMService) GetVMMetrics(ctx context.Context, vmID string) (*client.VMMetricsData, error) {
	s.logger.Info("getting VM metrics", "id", vmID)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return nil, fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return nil, fmt.Errorf("VM not found")
	}

	metrics, err := s.k8sClient.GetVMMetrics(ctx, vmID)
	if err != nil {
		return nil, fmt.Errorf("failed to get VM metrics: %w", err)
	}

	return metrics, nil
}

// ListVMs lists all VMs with pagination
func (s *VMService) ListVMs(ctx context.Context, offset, limit int) ([]*types.VM, int64, error) {
	return s.repo.List(ctx, offset, limit)
}

// ListVMsByUser lists VMs by user
func (s *VMService) ListVMsByUser(ctx context.Context, userID string, offset, limit int) ([]*types.VM, int64, error) {
	return s.repo.ListByUser(ctx, userID, offset, limit)
}

// ListVMsByStatus lists VMs by status
func (s *VMService) ListVMsByStatus(ctx context.Context, status types.VMStatus, offset, limit int) ([]*types.VM, int64, error) {
	return s.repo.ListByStatus(ctx, status, offset, limit)
}

// HarvesterStats represents harvester resource statistics
type HarvesterStats struct {
	TotalVMs     int64 `json:"total_vms"`
	RunningVMs   int64 `json:"running_vms"`
	StoppedVMs   int64 `json:"stopped_vms"`
	TotalVolumes int64 `json:"total_volumes"`
	TotalImages  int64 `json:"total_images"`
}

// GetStats gets harvester statistics
func (s *VMService) GetStats(ctx context.Context) (*HarvesterStats, error) {
	s.logger.Info("getting harvester stats")

	_, totalVMs, err := s.repo.List(ctx, 0, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to count VMs: %w", err)
	}

	_, runningVMs, err := s.repo.ListByStatus(ctx, types.VMStatusRunning, 0, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to count running VMs: %w", err)
	}

	_, stoppedVMs, err := s.repo.ListByStatus(ctx, types.VMStatusStopped, 0, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to count stopped VMs: %w", err)
	}

	_, totalVolumes, err := s.volumeRepo.List(ctx, 0, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to count volumes: %w", err)
	}

	return &HarvesterStats{
		TotalVMs:     totalVMs,
		RunningVMs:   runningVMs,
		StoppedVMs:   stoppedVMs,
		TotalVolumes: totalVolumes,
		TotalImages:  0, // Not wired yet
	}, nil
}

// UpdateVM updates VM configuration
func (s *VMService) UpdateVM(ctx context.Context, vmID string, updates map[string]interface{}) error {
	s.logger.Info("updating VM", "id", vmID)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return fmt.Errorf("VM not found")
	}

	// Apply updates
	if name, ok := updates["name"].(string); ok {
		vm.Name = name
	}
	if desc, ok := updates["description"].(string); ok {
		vm.Description = desc
	}
	if cpu, ok := updates["cpu"].(int); ok && cpu > 0 {
		vm.CPU = cpu
	}
	if memory, ok := updates["memory"].(int64); ok && memory > 0 {
		vm.Memory = memory
	}
	if labels, ok := updates["labels"].([]string); ok {
		vm.Labels = labels
	}
	if tags, ok := updates["tags"].([]string); ok {
		vm.Tags = tags
	}

	vm.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, vm); err != nil {
		return fmt.Errorf("failed to update VM: %w", err)
	}

	s.logger.Info("VM updated", "id", vmID)
	return nil
}

// ResizeVM resizes VM resources (CPU, Memory)
func (s *VMService) ResizeVM(ctx context.Context, vmID string, cpu int, memory int64) error {
	s.logger.Info("resizing VM", "id", vmID, "cpu", cpu, "memory", memory)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return fmt.Errorf("VM not found")
	}

	// VM must be stopped to resize
	if vm.IsRunning() {
		return fmt.Errorf("VM must be stopped before resizing")
	}

	// Update in K8s
	if err := s.k8sClient.ResizeVirtualMachine(ctx, vmID, vm.Namespace, cpu, memory); err != nil {
		return fmt.Errorf("failed to resize VM in K8s: %w", err)
	}

	// Update in database
	vm.CPU = cpu
	vm.Memory = memory
	vm.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, vm); err != nil {
		return fmt.Errorf("failed to update VM record: %w", err)
	}

	s.logger.Info("VM resized", "id", vmID)
	return nil
}

// getNamespaceForUser generates a namespace for a user
func (s *VMService) getNamespaceForUser(userID string) string {
	return fmt.Sprintf("user-%s", userID)
}

// generateID generates a unique ID
func generateID() string {
	return fmt.Sprintf("vm-%d", time.Now().UnixNano())
}

// SnapshotService provides VM snapshot management
type SnapshotService struct {
	repo      repository.VMRepository
	k8sClient *client.K8sClient
	logger    *slog.Logger
}

// NewSnapshotService creates a new snapshot service
func NewSnapshotService(repo repository.VMRepository, k8sClient *client.K8sClient, logger *slog.Logger) *SnapshotService {
	if logger == nil {
		logger = slog.Default()
	}
	return &SnapshotService{
		repo:      repo,
		k8sClient: k8sClient,
		logger:    logger,
	}
}

// Snapshot represents a VM snapshot
type Snapshot struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	VMID        string    `json:"vm_id" gorm:"index"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateSnapshotRequest represents a request to create a snapshot
type CreateSnapshotRequest struct {
	VMID        string `json:"vm_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

// CreateSnapshot creates a snapshot of a VM
func (s *SnapshotService) CreateSnapshot(ctx context.Context, req *CreateSnapshotRequest) (*Snapshot, error) {
	s.logger.Info("creating snapshot", "vm", req.VMID, "name", req.Name)

	vm, err := s.repo.GetByID(ctx, req.VMID)
	if err != nil {
		return nil, fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return nil, fmt.Errorf("VM not found")
	}

	snapshot := &Snapshot{
		ID:          generateSnapshotID(),
		VMID:        req.VMID,
		Name:        req.Name,
		Description: req.Description,
		Status:      "creating",
		CreatedAt:   time.Now(),
	}

	// Create snapshot in K8s
	if err := s.k8sClient.CreateVMSnapshot(ctx, vm.ID, vm.Namespace, snapshot.ID); err != nil {
		return nil, fmt.Errorf("failed to create snapshot: %w", err)
	}

	snapshot.Status = "active"
	s.logger.Info("snapshot created", "id", snapshot.ID)
	return snapshot, nil
}

// RestoreSnapshot restores a VM from a snapshot
func (s *SnapshotService) RestoreSnapshot(ctx context.Context, snapshotID string) error {
	s.logger.Info("restoring snapshot", "id", snapshotID)

	// Restore from K8s
	if err := s.k8sClient.RestoreVMSnapshot(ctx, snapshotID); err != nil {
		return fmt.Errorf("failed to restore snapshot: %w", err)
	}

	s.logger.Info("snapshot restored", "id", snapshotID)
	return nil
}

// DeleteSnapshot deletes a snapshot
func (s *SnapshotService) DeleteSnapshot(ctx context.Context, snapshotID string) error {
	s.logger.Info("deleting snapshot", "id", snapshotID)

	// Delete from K8s
	if err := s.k8sClient.DeleteVMSnapshot(ctx, snapshotID); err != nil {
		return fmt.Errorf("failed to delete snapshot: %w", err)
	}

	s.logger.Info("snapshot deleted", "id", snapshotID)
	return nil
}

// ListSnapshots lists snapshots for a VM
func (s *SnapshotService) ListSnapshots(ctx context.Context, vmID string) ([]*Snapshot, error) {
	s.logger.Info("listing snapshots", "vm", vmID)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return nil, fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return nil, fmt.Errorf("VM not found")
	}

	snapshots, err := s.k8sClient.ListVMSnapshots(ctx, vmID)
	if err != nil {
		return nil, fmt.Errorf("failed to list snapshots: %w", err)
	}

	var result []*Snapshot
	for _, snap := range snapshots {
		result = append(result, &Snapshot{
			ID:          snap.ID,
			VMID:        snap.VMID,
			Name:        snap.Name,
			Description: snap.Description,
			Status:      snap.Status,
			CreatedAt:   snap.CreatedAt,
		})
	}

	return result, nil
}

// generateSnapshotID generates a unique snapshot ID
func generateSnapshotID() string {
	return fmt.Sprintf("snap-%d", time.Now().UnixNano())
}

// MigrationService provides VM migration management
type MigrationService struct {
	repo      repository.VMRepository
	k8sClient *client.K8sClient
	logger    *slog.Logger
}

// NewMigrationService creates a new migration service
func NewMigrationService(repo repository.VMRepository, k8sClient *client.K8sClient, logger *slog.Logger) *MigrationService {
	if logger == nil {
		logger = slog.Default()
	}
	return &MigrationService{
		repo:      repo,
		k8sClient: k8sClient,
		logger:    logger,
	}
}

// MigrateVM migrates a VM to a different node
func (s *MigrationService) MigrateVM(ctx context.Context, vmID, targetNode string, live bool) error {
	s.logger.Info("migrating VM", "id", vmID, "target", targetNode, "live", live)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return fmt.Errorf("VM not found")
	}

	// Update status
	if err := s.repo.UpdateStatus(ctx, vmID, types.VMStatusMigrating, "Migrating VM"); err != nil {
		return fmt.Errorf("failed to update VM status: %w", err)
	}

	// Migrate in K8s
	if err := s.k8sClient.MigrateVirtualMachine(ctx, vmID, vm.Namespace, targetNode, live); err != nil {
		s.repo.UpdateStatus(ctx, vmID, vm.Status, err.Error())
		return fmt.Errorf("failed to migrate VM: %w", err)
	}

	// Update node assignment
	if err := s.repo.UpdateNode(ctx, vmID, targetNode); err != nil {
		s.logger.Error("failed to update VM node", "id", vmID, "error", err)
	}

	// Restore status
	if err := s.repo.UpdateStatus(ctx, vmID, types.VMStatusRunning, "Migration completed"); err != nil {
		s.logger.Error("failed to update VM status", "id", vmID, "error", err)
	}

	s.logger.Info("VM migrated", "id", vmID, "target", targetNode)
	return nil
}

// CloneVM clones a VM
func (s *MigrationService) CloneVM(ctx context.Context, vmID, newName string) (*types.VM, error) {
	s.logger.Info("cloning VM", "id", vmID, "newName", newName)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return nil, fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return nil, fmt.Errorf("VM not found")
	}

	// Create new VM record
	newVM := &types.VM{
		ID:          generateID(),
		UserID:      vm.UserID,
		Name:        newName,
		Description: fmt.Sprintf("Cloned from %s", vm.Name),
		CPU:         vm.CPU,
		Memory:      vm.Memory,
		DiskSize:    vm.DiskSize,
		ImageID:     vm.ImageID,
		NetworkID:   vm.NetworkID,
		Status:      types.VMStatusPending,
		Namespace:   vm.Namespace,
		Labels:      vm.Labels,
		Tags:        append(vm.Tags, "cloned"),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Create(ctx, newVM); err != nil {
		return nil, fmt.Errorf("failed to create cloned VM record: %w", err)
	}

	// Clone in K8s asynchronously
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()

		if err := s.k8sClient.CloneVirtualMachine(ctx, vm.ID, vm.Namespace, newVM.ID); err != nil {
			s.logger.Error("failed to clone VM in K8s", "id", newVM.ID, "error", err)
			s.repo.UpdateStatus(ctx, newVM.ID, types.VMStatusError, err.Error())
			return
		}

		s.repo.UpdateStatus(ctx, newVM.ID, types.VMStatusRunning, "VM cloned successfully")
	}()

	s.logger.Info("VM cloned", "id", newVM.ID, "source", vmID)
	return newVM, nil
}

// VNCService provides VNC remote access management
type VNCService struct {
	repo      repository.VMRepository
	k8sClient *client.K8sClient
	logger    *slog.Logger
}

// NewVNCService creates a new VNC service
func NewVNCService(repo repository.VMRepository, k8sClient *client.K8sClient, logger *slog.Logger) *VNCService {
	if logger == nil {
		logger = slog.Default()
	}
	return &VNCService{
		repo:      repo,
		k8sClient: k8sClient,
		logger:    logger,
	}
}

// VNCConnection represents a VNC connection
type VNCConnection struct {
	VMID      string `json:"vm_id"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	Token     string `json:"token"`
	WebSocket string `json:"websocket_url"`
}

// GetVNCConnection gets VNC connection details for a VM
func (s *VNCService) GetVNCConnection(ctx context.Context, vmID string) (*VNCConnection, error) {
	s.logger.Info("getting VNC connection", "id", vmID)

	vm, err := s.repo.GetByID(ctx, vmID)
	if err != nil {
		return nil, fmt.Errorf("failed to get VM: %w", err)
	}
	if vm == nil {
		return nil, fmt.Errorf("VM not found")
	}

	if !vm.IsRunning() {
		return nil, fmt.Errorf("VM must be running to access VNC")
	}

	// Get VNC connection from K8s
	conn, err := s.k8sClient.GetVNCConnection(ctx, vmID, vm.Namespace)
	if err != nil {
		return nil, fmt.Errorf("failed to get VNC connection: %w", err)
	}

	return &VNCConnection{
		VMID:      vmID,
		Host:      conn.Host,
		Port:      conn.Port,
		Token:     conn.Token,
		WebSocket: conn.WebSocket,
	}, nil
}

// Service combines all VM-related services
type Service struct {
	VM         *VMService
	Snapshot   *SnapshotService
	Migration  *MigrationService
	VNC        *VNCService
	Volume     *VolumeServiceCombined
	Network    *NetworkServiceCombined
	Image      *ImageService
}

// NewService creates a new combined service
func NewService(repo *repository.Repository, k8sClient *client.K8sClient, logger *slog.Logger) *Service {
	return &Service{
		VM:        NewVMService(repo.VM, repo.Volume, k8sClient, logger),
		Snapshot:  NewSnapshotService(repo.VM, k8sClient, logger),
		Migration: NewMigrationService(repo.VM, k8sClient, logger),
		VNC:       NewVNCService(repo.VM, k8sClient, logger),
		Volume:    NewVolumeServiceCombined(repo, k8sClient, logger),
		Network:   NewNetworkServiceCombined(repo, k8sClient, logger),
		Image:     NewImageService(repo.Image, client.NewImageClient("/var/lib/harvester/images", "http://localhost:8121", "longhorn", logger), logger),
	}
}

// ImageService provides image management
type ImageService struct {
	repo   repository.ImageRepository
	client *client.ImageClient
	logger *slog.Logger
}

// NewImageService creates a new image service
func NewImageService(repo repository.ImageRepository, client *client.ImageClient, logger *slog.Logger) *ImageService {
	if logger == nil {
		logger = slog.Default()
	}
	return &ImageService{repo: repo, client: client, logger: logger}
}

// UploadImage uploads a new image
func (s *ImageService) UploadImage(ctx context.Context, req *client.UploadImageRequest) (*types.Image, error) {
	image, err := s.client.UploadImage(ctx, req)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, image); err != nil {
		return image, fmt.Errorf("failed to save image record: %w", err)
	}
	return image, nil
}

// GetImage gets an image by ID
func (s *ImageService) GetImage(ctx context.Context, id string) (*types.Image, error) {
	return s.repo.GetByID(ctx, id)
}

// ListImages lists images by user
func (s *ImageService) ListImages(ctx context.Context, userID string, offset, limit int) ([]*types.Image, int64, error) {
	return s.repo.ListByUser(ctx, userID, offset, limit)
}

// DeleteImage deletes an image
func (s *ImageService) DeleteImage(ctx context.Context, id string) error {
	image, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get image: %w", err)
	}
	if image == nil {
		return fmt.Errorf("image not found")
	}
	if err := s.client.DeleteImage(ctx, image); err != nil {
		return fmt.Errorf("failed to delete image file: %w", err)
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete image record: %w", err)
	}
	return nil
}
