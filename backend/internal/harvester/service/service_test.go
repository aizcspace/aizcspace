// Package service provides business logic for the harvester module
package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"gaas-platform/backend/internal/harvester/types"
)

// MockVMRepository is a mock implementation of VMRepository
type MockVMRepository struct {
	vms map[string]*types.VM
}

func NewMockVMRepository() *MockVMRepository {
	return &MockVMRepository{
		vms: make(map[string]*types.VM),
	}
}

func (r *MockVMRepository) Create(ctx context.Context, vm *types.VM) error {
	r.vms[vm.ID] = vm
	return nil
}

func (r *MockVMRepository) GetByID(ctx context.Context, id string) (*types.VM, error) {
	return r.vms[id], nil
}

func (r *MockVMRepository) GetByName(ctx context.Context, userID, name string) (*types.VM, error) {
	for _, vm := range r.vms {
		if vm.UserID == userID && vm.Name == name {
			return vm, nil
		}
	}
	return nil, nil
}

func (r *MockVMRepository) Update(ctx context.Context, vm *types.VM) error {
	r.vms[vm.ID] = vm
	return nil
}

func (r *MockVMRepository) Delete(ctx context.Context, id string) error {
	delete(r.vms, id)
	return nil
}

func (r *MockVMRepository) List(ctx context.Context, offset, limit int) ([]*types.VM, int64, error) {
	var result []*types.VM
	for _, vm := range r.vms {
		result = append(result, vm)
	}
	return result, int64(len(result)), nil
}

func (r *MockVMRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*types.VM, int64, error) {
	var result []*types.VM
	for _, vm := range r.vms {
		if vm.UserID == userID {
			result = append(result, vm)
		}
	}
	return result, int64(len(result)), nil
}

func (r *MockVMRepository) ListByStatus(ctx context.Context, status types.VMStatus, offset, limit int) ([]*types.VM, int64, error) {
	var result []*types.VM
	for _, vm := range r.vms {
		if vm.Status == status {
			result = append(result, vm)
		}
	}
	return result, int64(len(result)), nil
}

func (r *MockVMRepository) UpdateStatus(ctx context.Context, id string, status types.VMStatus, message string) error {
	if vm, ok := r.vms[id]; ok {
		vm.Status = status
		vm.StatusMessage = message
	}
	return nil
}

func (r *MockVMRepository) UpdateNode(ctx context.Context, id, nodeName string) error {
	if vm, ok := r.vms[id]; ok {
		vm.NodeName = nodeName
	}
	return nil
}

func (r *MockVMRepository) UpdateIP(ctx context.Context, id, ip string) error {
	if vm, ok := r.vms[id]; ok {
		vm.IP = ip
	}
	return nil
}

// MockVolumeRepository is a mock implementation of VolumeRepository
type MockVolumeRepository struct {
	volumes map[string]*types.Volume
}

func NewMockVolumeRepository() *MockVolumeRepository {
	return &MockVolumeRepository{
		volumes: make(map[string]*types.Volume),
	}
}

func (r *MockVolumeRepository) Create(ctx context.Context, volume *types.Volume) error {
	r.volumes[volume.ID] = volume
	return nil
}

func (r *MockVolumeRepository) GetByID(ctx context.Context, id string) (*types.Volume, error) {
	return r.volumes[id], nil
}

func (r *MockVolumeRepository) Update(ctx context.Context, volume *types.Volume) error {
	r.volumes[volume.ID] = volume
	return nil
}

func (r *MockVolumeRepository) Delete(ctx context.Context, id string) error {
	delete(r.volumes, id)
	return nil
}

func (r *MockVolumeRepository) List(ctx context.Context, offset, limit int) ([]*types.Volume, int64, error) {
	var result []*types.Volume
	for _, vol := range r.volumes {
		result = append(result, vol)
	}
	return result, int64(len(result)), nil
}

func (r *MockVolumeRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*types.Volume, int64, error) {
	var result []*types.Volume
	for _, vol := range r.volumes {
		if vol.UserID == userID {
			result = append(result, vol)
		}
	}
	return result, int64(len(result)), nil
}

func (r *MockVolumeRepository) ListByVM(ctx context.Context, vmID string) ([]*types.Volume, error) {
	var result []*types.Volume
	for _, vol := range r.volumes {
		if vol.VMID == vmID {
			result = append(result, vol)
		}
	}
	return result, nil
}

func (r *MockVolumeRepository) ListUnattached(ctx context.Context, userID string, offset, limit int) ([]*types.Volume, int64, error) {
	var result []*types.Volume
	for _, vol := range r.volumes {
		if vol.UserID == userID && vol.VMID == "" {
			result = append(result, vol)
		}
	}
	return result, int64(len(result)), nil
}

func (r *MockVolumeRepository) Attach(ctx context.Context, volumeID, vmID, deviceName string) error {
	if vol, ok := r.volumes[volumeID]; ok {
		vol.VMID = vmID
		vol.DeviceName = deviceName
		vol.Status = types.VolumeStatusAttached
	}
	return nil
}

func (r *MockVolumeRepository) Detach(ctx context.Context, volumeID string) error {
	if vol, ok := r.volumes[volumeID]; ok {
		vol.VMID = ""
		vol.DeviceName = ""
		vol.Status = types.VolumeStatusActive
	}
	return nil
}

func (r *MockVolumeRepository) UpdateStatus(ctx context.Context, id string, status types.VolumeStatus) error {
	if vol, ok := r.volumes[id]; ok {
		vol.Status = status
	}
	return nil
}

func TestCreateVM(t *testing.T) {
	repo := NewMockVMRepository()
	volumeRepo := NewMockVolumeRepository()
	service := NewVMService(repo, volumeRepo, nil, nil)

	req := &CreateVMRequest{
		UserID:    "user-1",
		Name:      "test-vm",
		CPU:       2,
		Memory:    4096,
		DiskSize:  50,
		ImageID:   "img-1",
		NetworkID: "net-1",
	}

	vm, err := service.CreateVM(context.Background(), req)
	if err != nil {
		t.Fatalf("failed to create VM: %v", err)
	}

	if vm.Name != req.Name {
		t.Errorf("expected name %s, got %s", req.Name, vm.Name)
	}

	if vm.CPU != req.CPU {
		t.Errorf("expected CPU %d, got %d", req.CPU, vm.CPU)
	}

	if vm.Status != types.VMStatusPending {
		t.Errorf("expected status %s, got %s", types.VMStatusPending, vm.Status)
	}
}

func TestGetVM(t *testing.T) {
	repo := NewMockVMRepository()
	volumeRepo := NewMockVolumeRepository()
	service := NewVMService(repo, volumeRepo, nil, nil)

	// Create a VM
	vm := &types.VM{
		ID:        "vm-1",
		UserID:    "user-1",
		Name:      "test-vm",
		CPU:       2,
		Memory:    4096,
		Status:    types.VMStatusRunning,
		CreatedAt: time.Now(),
	}
	repo.Create(context.Background(), vm)

	// Get the VM
	retrieved, err := service.GetVM(context.Background(), "vm-1")
	if err != nil {
		t.Fatalf("failed to get VM: %v", err)
	}

	if retrieved == nil {
		t.Fatal("expected VM, got nil")
	}

	if retrieved.Name != vm.Name {
		t.Errorf("expected name %s, got %s", vm.Name, retrieved.Name)
	}
}

func TestListVMsByUser(t *testing.T) {
	repo := NewMockVMRepository()
	volumeRepo := NewMockVolumeRepository()
	service := NewVMService(repo, volumeRepo, nil, nil)

	// Create VMs for different users
	for i := 0; i < 3; i++ {
		vm := &types.VM{
			ID:        fmt.Sprintf("vm-%d", i),
			UserID:    "user-1",
			Name:      fmt.Sprintf("vm-%d", i),
			Status:    types.VMStatusRunning,
			CreatedAt: time.Now(),
		}
		repo.Create(context.Background(), vm)
	}

	vm2 := &types.VM{
		ID:        "vm-4",
		UserID:    "user-2",
		Name:      "vm-4",
		Status:    types.VMStatusRunning,
		CreatedAt: time.Now(),
	}
	repo.Create(context.Background(), vm2)

	// List VMs for user-1
	vms, total, err := service.ListVMsByUser(context.Background(), "user-1", 0, 10)
	if err != nil {
		t.Fatalf("failed to list VMs: %v", err)
	}

	if total != 3 {
		t.Errorf("expected 3 VMs, got %d", total)
	}

	if len(vms) != 3 {
		t.Errorf("expected 3 VMs in list, got %d", len(vms))
	}
}

func TestUpdateVM(t *testing.T) {
	repo := NewMockVMRepository()
	volumeRepo := NewMockVolumeRepository()
	service := NewVMService(repo, volumeRepo, nil, nil)

	// Create a VM
	vm := &types.VM{
		ID:        "vm-1",
		UserID:    "user-1",
		Name:      "test-vm",
		Status:    types.VMStatusRunning,
		CreatedAt: time.Now(),
	}
	repo.Create(context.Background(), vm)

	// Update the VM
	updates := map[string]interface{}{
		"name": "updated-vm",
	}

	err := service.UpdateVM(context.Background(), "vm-1", updates)
	if err != nil {
		t.Fatalf("failed to update VM: %v", err)
	}

	// Verify update
	updated, _ := repo.GetByID(context.Background(), "vm-1")
	if updated.Name != "updated-vm" {
		t.Errorf("expected name 'updated-vm', got %s", updated.Name)
	}
}

func TestCreateVolume(t *testing.T) {
	repo := NewMockVolumeRepository()
	vmRepo := NewMockVMRepository()
	service := NewVolumeService(repo, vmRepo, nil, nil)

	req := &CreateVolumeRequest{
		UserID:       "user-1",
		Name:         "test-volume",
		Size:         100,
		StorageClass: "longhorn",
	}

	volume, err := service.CreateVolume(context.Background(), req)
	if err != nil {
		t.Fatalf("failed to create volume: %v", err)
	}

	if volume.Name != req.Name {
		t.Errorf("expected name %s, got %s", req.Name, volume.Name)
	}

	if volume.Size != req.Size {
		t.Errorf("expected size %d, got %d", req.Size, volume.Size)
	}

	if volume.Status != types.VolumeStatusPending {
		t.Errorf("expected status %s, got %s", types.VolumeStatusPending, volume.Status)
	}
}

func TestAttachVolume(t *testing.T) {
	repo := NewMockVolumeRepository()
	vmRepo := NewMockVMRepository()
	service := NewVolumeService(repo, vmRepo, nil, nil)

	// Create a volume
	volume := &types.Volume{
		ID:           "vol-1",
		UserID:       "user-1",
		Name:         "test-volume",
		Size:         100,
		Status:       types.VolumeStatusActive,
		CreatedAt:    time.Now(),
	}
	repo.Create(context.Background(), volume)

	// Create a VM
	vm := &types.VM{
		ID:        "vm-1",
		UserID:    "user-1",
		Name:      "test-vm",
		Status:    types.VMStatusRunning,
		CreatedAt: time.Now(),
	}
	vmRepo.Create(context.Background(), vm)

	// Attach volume
	req := &AttachVolumeRequest{
		VolumeID:   "vol-1",
		VMID:       "vm-1",
		DeviceName: "/dev/vdb",
	}

	err := service.AttachVolume(context.Background(), req)
	if err != nil {
		t.Fatalf("failed to attach volume: %v", err)
	}

	// Verify attachment
	attached, _ := repo.GetByID(context.Background(), "vol-1")
	if attached.VMID != "vm-1" {
		t.Errorf("expected VMID 'vm-1', got %s", attached.VMID)
	}

	if attached.DeviceName != "/dev/vdb" {
		t.Errorf("expected device name '/dev/vdb', got %s", attached.DeviceName)
	}
}

func TestDetachVolume(t *testing.T) {
	repo := NewMockVolumeRepository()
	vmRepo := NewMockVMRepository()
	service := NewVolumeService(repo, vmRepo, nil, nil)

	// Create an attached volume
	volume := &types.Volume{
		ID:           "vol-1",
		UserID:       "user-1",
		Name:         "test-volume",
		Size:         100,
		VMID:         "vm-1",
		DeviceName:   "/dev/vdb",
		Status:       types.VolumeStatusAttached,
		CreatedAt:    time.Now(),
	}
	repo.Create(context.Background(), volume)

	// Create a VM
	vm := &types.VM{
		ID:        "vm-1",
		UserID:    "user-1",
		Name:      "test-vm",
		Status:    types.VMStatusRunning,
		CreatedAt: time.Now(),
	}
	vmRepo.Create(context.Background(), vm)

	// Detach volume
	err := service.DetachVolume(context.Background(), "vol-1")
	if err != nil {
		t.Fatalf("failed to detach volume: %v", err)
	}

	// Verify detachment
	detached, _ := repo.GetByID(context.Background(), "vol-1")
	if detached.VMID != "" {
		t.Errorf("expected empty VMID, got %s", detached.VMID)
	}

	if detached.Status != types.VolumeStatusActive {
		t.Errorf("expected status %s, got %s", types.VolumeStatusActive, detached.Status)
	}
}

func TestVMStatusTransitions(t *testing.T) {
	tests := []struct {
		name          string
		currentStatus types.VMStatus
		canStart      bool
		canStop       bool
	}{
		{
			name:          "running VM can be stopped but not started",
			currentStatus: types.VMStatusRunning,
			canStart:      false,
			canStop:       true,
		},
		{
			name:          "stopped VM can be started but not stopped",
			currentStatus: types.VMStatusStopped,
			canStart:      true,
			canStop:       false,
		},
		{
			name:          "paused VM can be started but not stopped",
			currentStatus: types.VMStatusPaused,
			canStart:      true,
			canStop:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vm := &types.VM{
				ID:     "vm-1",
				Status: tt.currentStatus,
			}

			if vm.CanStart() != tt.canStart {
				t.Errorf("CanStart() = %v, want %v", vm.CanStart(), tt.canStart)
			}

			if vm.CanStop() != tt.canStop {
				t.Errorf("CanStop() = %v, want %v", vm.CanStop(), tt.canStop)
			}
		})
	}
}

func TestVolumeStatusTransitions(t *testing.T) {
	tests := []struct {
		name         string
		currentStatus types.VolumeStatus
		vmID         string
		canAttach    bool
		canDetach    bool
	}{
		{
			name:         "active unattached volume can be attached",
			currentStatus: types.VolumeStatusActive,
			vmID:         "",
			canAttach:    true,
			canDetach:    false,
		},
		{
			name:         "attached volume can be detached",
			currentStatus: types.VolumeStatusAttached,
			vmID:         "vm-1",
			canAttach:    false,
			canDetach:    true,
		},
		{
			name:         "active attached volume cannot be attached",
			currentStatus: types.VolumeStatusActive,
			vmID:         "vm-1",
			canAttach:    false,
			canDetach:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			volume := &types.Volume{
				ID:     "vol-1",
				Status: tt.currentStatus,
				VMID:   tt.vmID,
			}

			if volume.CanAttach() != tt.canAttach {
				t.Errorf("CanAttach() = %v, want %v", volume.CanAttach(), tt.canAttach)
			}

			if volume.CanDetach() != tt.canDetach {
				t.Errorf("CanDetach() = %v, want %v", volume.CanDetach(), tt.canDetach)
			}
		})
	}
}
