// Package repository provides GORM-based repository implementations for the harvester module
package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"gaas-platform/backend/internal/harvester/types"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	// Migrate tables
	err = db.AutoMigrate(&types.VM{}, &types.Volume{}, &types.Network{}, &types.Image{})
	if err != nil {
		t.Fatalf("failed to migrate tables: %v", err)
	}

	return db
}

func TestGormVMRepository(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormVMRepository(db)
	ctx := context.Background()

	t.Run("Create", func(t *testing.T) {
		vm := &types.VM{
			ID:        "vm-1",
			UserID:    "user-1",
			Name:      "test-vm",
			CPU:       2,
			Memory:    4096,
			DiskSize:  50,
			ImageID:   "img-1",
			Status:    types.VMStatusRunning,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		err := repo.Create(ctx, vm)
		if err != nil {
			t.Errorf("failed to create VM: %v", err)
		}
	})

	t.Run("GetByID", func(t *testing.T) {
		vm := &types.VM{
			ID:        "vm-2",
			UserID:    "user-1",
			Name:      "test-vm-2",
			CPU:       4,
			Memory:    8192,
			DiskSize:  100,
			ImageID:   "img-1",
			Status:    types.VMStatusStopped,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		repo.Create(ctx, vm)

		retrieved, err := repo.GetByID(ctx, "vm-2")
		if err != nil {
			t.Errorf("failed to get VM: %v", err)
		}
		if retrieved == nil {
			t.Error("expected VM, got nil")
			return
		}
		if retrieved.Name != "test-vm-2" {
			t.Errorf("expected name 'test-vm-2', got %s", retrieved.Name)
		}
	})

	t.Run("GetByName", func(t *testing.T) {
		vm := &types.VM{
			ID:        "vm-3",
			UserID:    "user-2",
			Name:      "unique-name",
			CPU:       2,
			Memory:    4096,
			DiskSize:  50,
			ImageID:   "img-1",
			Status:    types.VMStatusRunning,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		repo.Create(ctx, vm)

		retrieved, err := repo.GetByName(ctx, "user-2", "unique-name")
		if err != nil {
			t.Errorf("failed to get VM by name: %v", err)
		}
		if retrieved == nil {
			t.Error("expected VM, got nil")
			return
		}
		if retrieved.ID != "vm-3" {
			t.Errorf("expected ID 'vm-3', got %s", retrieved.ID)
		}
	})

	t.Run("Update", func(t *testing.T) {
		vm := &types.VM{
			ID:        "vm-4",
			UserID:    "user-1",
			Name:      "test-vm-4",
			CPU:       2,
			Memory:    4096,
			DiskSize:  50,
			ImageID:   "img-1",
			Status:    types.VMStatusRunning,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		repo.Create(ctx, vm)

		vm.Name = "updated-name"
		err := repo.Update(ctx, vm)
		if err != nil {
			t.Errorf("failed to update VM: %v", err)
		}

		retrieved, _ := repo.GetByID(ctx, "vm-4")
		if retrieved.Name != "updated-name" {
			t.Errorf("expected name 'updated-name', got %s", retrieved.Name)
		}
	})

	t.Run("ListByUser", func(t *testing.T) {
		// Create VMs for user-1
		for i := 0; i < 3; i++ {
			vm := &types.VM{
				ID:        fmt.Sprintf("vm-list-%d", i),
				UserID:    "user-1",
				Name:      fmt.Sprintf("list-vm-%d", i),
				CPU:       2,
				Memory:    4096,
				DiskSize:  50,
				ImageID:   "img-1",
				Status:    types.VMStatusRunning,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			repo.Create(ctx, vm)
		}

		vms, total, err := repo.ListByUser(ctx, "user-1", 0, 10)
		if err != nil {
			t.Errorf("failed to list VMs: %v", err)
		}
		if total < 3 {
			t.Errorf("expected at least 3 VMs, got %d", total)
		}
		if len(vms) < 3 {
			t.Errorf("expected at least 3 VMs in list, got %d", len(vms))
		}
	})

	t.Run("ListByStatus", func(t *testing.T) {
		// Create VMs with different statuses
		vm1 := &types.VM{
			ID:        "vm-status-1",
			UserID:    "user-1",
			Name:      "running-vm",
			CPU:       2,
			Memory:    4096,
			DiskSize:  50,
			ImageID:   "img-1",
			Status:    types.VMStatusRunning,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		repo.Create(ctx, vm1)

		vm2 := &types.VM{
			ID:        "vm-status-2",
			UserID:    "user-1",
			Name:      "stopped-vm",
			CPU:       2,
			Memory:    4096,
			DiskSize:  50,
			ImageID:   "img-1",
			Status:    types.VMStatusStopped,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		repo.Create(ctx, vm2)

		runningVMs, total, err := repo.ListByStatus(ctx, types.VMStatusRunning, 0, 10)
		if err != nil {
			t.Errorf("failed to list VMs by status: %v", err)
		}
		if total == 0 {
			t.Error("expected at least one running VM")
		}
		found := false
		for _, vm := range runningVMs {
			if vm.ID == "vm-status-1" {
				found = true
				break
			}
		}
		if !found {
			t.Error("expected to find running VM")
		}
	})

	t.Run("UpdateStatus", func(t *testing.T) {
		vm := &types.VM{
			ID:        "vm-status-update",
			UserID:    "user-1",
			Name:      "status-update-vm",
			CPU:       2,
			Memory:    4096,
			DiskSize:  50,
			ImageID:   "img-1",
			Status:    types.VMStatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		repo.Create(ctx, vm)

		err := repo.UpdateStatus(ctx, "vm-status-update", types.VMStatusRunning, "VM started")
		if err != nil {
			t.Errorf("failed to update VM status: %v", err)
		}

		updated, _ := repo.GetByID(ctx, "vm-status-update")
		if updated.Status != types.VMStatusRunning {
			t.Errorf("expected status %s, got %s", types.VMStatusRunning, updated.Status)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		vm := &types.VM{
			ID:        "vm-delete",
			UserID:    "user-1",
			Name:      "delete-vm",
			CPU:       2,
			Memory:    4096,
			DiskSize:  50,
			ImageID:   "img-1",
			Status:    types.VMStatusRunning,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		repo.Create(ctx, vm)

		err := repo.Delete(ctx, "vm-delete")
		if err != nil {
			t.Errorf("failed to delete VM: %v", err)
		}

		deleted, _ := repo.GetByID(ctx, "vm-delete")
		if deleted != nil {
			t.Error("expected nil after deletion")
		}
	})
}

func TestGormVolumeRepository(t *testing.T) {
	db := setupTestDB(t)
	repo := NewGormVolumeRepository(db)
	ctx := context.Background()

	t.Run("Create", func(t *testing.T) {
		volume := &types.Volume{
			ID:           "vol-1",
			UserID:       "user-1",
			Name:         "test-volume",
			Size:         100,
			StorageClass: "longhorn",
			Status:       types.VolumeStatusActive,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		err := repo.Create(ctx, volume)
		if err != nil {
			t.Errorf("failed to create volume: %v", err)
		}
	})

	t.Run("AttachDetach", func(t *testing.T) {
		volume := &types.Volume{
			ID:           "vol-2",
			UserID:       "user-1",
			Name:         "attach-test",
			Size:         50,
			StorageClass: "longhorn",
			Status:       types.VolumeStatusActive,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		repo.Create(ctx, volume)

		// Attach
		err := repo.Attach(ctx, "vol-2", "vm-1", "/dev/vdb")
		if err != nil {
			t.Errorf("failed to attach volume: %v", err)
		}

		attached, _ := repo.GetByID(ctx, "vol-2")
		if attached.VMID != "vm-1" {
			t.Errorf("expected VMID 'vm-1', got %s", attached.VMID)
		}
		if attached.DeviceName != "/dev/vdb" {
			t.Errorf("expected device name '/dev/vdb', got %s", attached.DeviceName)
		}

		// Detach
		err = repo.Detach(ctx, "vol-2")
		if err != nil {
			t.Errorf("failed to detach volume: %v", err)
		}

		detached, _ := repo.GetByID(ctx, "vol-2")
		if detached.VMID != "" {
			t.Errorf("expected empty VMID, got %s", detached.VMID)
		}
	})

	t.Run("ListByVM", func(t *testing.T) {
		// Create volumes attached to same VM
		for i := 0; i < 3; i++ {
			volume := &types.Volume{
				ID:           fmt.Sprintf("vol-vm-%d", i),
				UserID:       "user-1",
				Name:         fmt.Sprintf("attached-%d", i),
				Size:         50,
				StorageClass: "longhorn",
				VMID:         "vm-list-test",
				DeviceName:   fmt.Sprintf("/dev/vd%c", 'b'+i),
				Status:       types.VolumeStatusAttached,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}
			repo.Create(ctx, volume)
		}

		volumes, err := repo.ListByVM(ctx, "vm-list-test")
		if err != nil {
			t.Errorf("failed to list volumes by VM: %v", err)
		}
		if len(volumes) != 3 {
			t.Errorf("expected 3 volumes, got %d", len(volumes))
		}
	})

	t.Run("ListUnattached", func(t *testing.T) {
		// Create unattached volumes
		for i := 0; i < 2; i++ {
			volume := &types.Volume{
				ID:           fmt.Sprintf("vol-unattached-%d", i),
				UserID:       "user-1",
				Name:         fmt.Sprintf("unattached-%d", i),
				Size:         50,
				StorageClass: "longhorn",
				Status:       types.VolumeStatusActive,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}
			repo.Create(ctx, volume)
		}

		volumes, total, err := repo.ListUnattached(ctx, "user-1", 0, 10)
		if err != nil {
			t.Errorf("failed to list unattached volumes: %v", err)
		}
		if total < 2 {
			t.Errorf("expected at least 2 unattached volumes, got %d", total)
		}
		if len(volumes) < 2 {
			t.Errorf("expected at least 2 unattached volumes in list, got %d", len(volumes))
		}
	})
}

func TestRepository(t *testing.T) {
	db := setupTestDB(t)
	repo := New(db)
	ctx := context.Background()

	t.Run("EnsureTables", func(t *testing.T) {
		err := repo.EnsureTables()
		if err != nil {
			t.Errorf("failed to ensure tables: %v", err)
		}
	})

	t.Run("Transaction", func(t *testing.T) {
		err := repo.Transaction(ctx, func(txRepo *Repository) error {
			// Create VM in transaction
			vm := &types.VM{
				ID:        "vm-tx",
				UserID:    "user-1",
				Name:      "tx-vm",
				CPU:       2,
				Memory:    4096,
				DiskSize:  50,
				ImageID:   "img-1",
				Status:    types.VMStatusRunning,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			return txRepo.VM.Create(ctx, vm)
		})
		if err != nil {
			t.Errorf("failed to execute transaction: %v", err)
		}

		// Verify VM was created
		vm, _ := repo.VM.GetByID(ctx, "vm-tx")
		if vm == nil {
			t.Error("expected VM to be created")
		}
	})
}
