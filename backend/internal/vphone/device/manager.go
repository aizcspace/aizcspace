// Package device provides device management for virtual phones
package device

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/vphone/client"
	"gaas-platform/backend/internal/vphone/types"
)

// Common errors
var (
	ErrDeviceNotFound      = errors.New("device not found")
	ErrDeviceNotAvailable  = errors.New("device not available")
	ErrDeviceBusy          = errors.New("device is busy")
	ErrInvalidDeviceStatus = errors.New("invalid device status")
)

// Manager defines device manager interface
type Manager interface {
	// Device lifecycle
	RegisterDevice(ctx context.Context, device *types.Device) error
	UnregisterDevice(ctx context.Context, deviceID string) error
	GetDevice(ctx context.Context, deviceID string) (*types.Device, error)
	ListDevices(ctx context.Context, filter DeviceFilter) ([]*types.Device, error)

	// Device allocation
	AllocateDevice(ctx context.Context, requirements DeviceRequirements) (*types.Device, error)
	ReleaseDevice(ctx context.Context, deviceID string) error

	// Device status
	UpdateDeviceStatus(ctx context.Context, deviceID string, status types.DeviceStatus) error
	UpdateDeviceHealth(ctx context.Context, deviceID string, health types.DeviceHealth) error

	// Device monitoring
	StartMonitoring(ctx context.Context) error
	StopMonitoring()

	// Instance resolution
	GetSerialByInstanceID(ctx context.Context, instanceID string) (string, error)
}

// DeviceFilter represents device filter criteria
type DeviceFilter struct {
	Status    *types.DeviceStatus
	Type      *types.DeviceType
	NodeName  string
	Available bool
	CPU       int // minimum CPU cores
	Memory    int // minimum memory MB
}

// DeviceRequirements represents device allocation requirements
type DeviceRequirements struct {
	CPU        int    `json:"cpu"`        // minimum CPU cores
	Memory     int    `json:"memory"`     // minimum memory MB
	Storage    int    `json:"storage"`    // minimum storage GB
	Resolution string `json:"resolution"` // screen resolution
	NodeName   string `json:"node_name"`  // preferred node
}

// manager implements Manager interface
type manager struct {
	repo     Repository
	pool     Pool
	monitor  Monitor
	recovery Recovery
	logger   *slog.Logger

	mu      sync.RWMutex
	running bool
	stopCh  chan struct{}
}

// NewManager creates a new device manager
func NewManager(repo Repository, logger *slog.Logger) Manager {
	if logger == nil {
		logger = slog.Default()
	}

	adb := client.NewADBClient()
	pool := NewPool(repo, logger)
	recovery := NewRecovery(repo, adb, logger)
	monitor := NewMonitor(repo, recovery, adb, logger)

	return &manager{
		repo:     repo,
		pool:     pool,
		monitor:  monitor,
		recovery: recovery,
		logger:   logger,
		stopCh:   make(chan struct{}),
	}
}

// RegisterDevice registers a new device
func (m *manager) RegisterDevice(ctx context.Context, device *types.Device) error {
	if device.ID == "" {
		return errors.New("device ID is required")
	}

	// Check if device already exists
	existing, err := m.repo.GetByID(ctx, device.ID)
	if err != nil {
		return fmt.Errorf("failed to check existing device: %w", err)
	}
	if existing != nil {
		return fmt.Errorf("device %s already exists", device.ID)
	}

	// Set default values
	if device.Status == "" {
		device.Status = types.DeviceStatusAvailable
	}
	if device.Type == "" {
		device.Type = types.DeviceTypeVirtual
	}
	device.LastSeenAt = time.Now()
	device.CreatedAt = time.Now()
	device.UpdatedAt = time.Now()

	// Save to repository
	if err := m.repo.Create(ctx, device); err != nil {
		return fmt.Errorf("failed to create device: %w", err)
	}

	// Add to pool
	m.pool.AddDevice(device)

	m.logger.Info("device registered",
		"device_id", device.ID,
		"type", device.Type,
		"status", device.Status,
	)

	return nil
}

// UnregisterDevice unregisters a device
func (m *manager) UnregisterDevice(ctx context.Context, deviceID string) error {
	device, err := m.repo.GetByID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("failed to get device: %w", err)
	}
	if device == nil {
		return ErrDeviceNotFound
	}

	// Check if device is allocated
	if device.InstanceID != nil && *device.InstanceID != "" {
		return fmt.Errorf("device is allocated to instance %s", *device.InstanceID)
	}

	// Remove from pool
	m.pool.RemoveDevice(deviceID)

	// Delete from repository
	if err := m.repo.Delete(ctx, deviceID); err != nil {
		return fmt.Errorf("failed to delete device: %w", err)
	}

	m.logger.Info("device unregistered", "device_id", deviceID)

	return nil
}

// GetDevice gets device by ID
func (m *manager) GetDevice(ctx context.Context, deviceID string) (*types.Device, error) {
	device, err := m.repo.GetByID(ctx, deviceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get device: %w", err)
	}
	if device == nil {
		return nil, ErrDeviceNotFound
	}
	return device, nil
}

// ListDevices lists devices with filter
func (m *manager) ListDevices(ctx context.Context, filter DeviceFilter) ([]*types.Device, error) {
	return m.repo.List(ctx, filter)
}

// AllocateDevice allocates an available device
func (m *manager) AllocateDevice(ctx context.Context, requirements DeviceRequirements) (*types.Device, error) {
	// Try to get device from pool
	device, err := m.pool.Allocate(ctx, requirements)
	if err != nil {
		return nil, fmt.Errorf("failed to allocate device: %w", err)
	}

	// Update device status
	device.Status = types.DeviceStatusBusy
	device.UpdatedAt = time.Now()

	if err := m.repo.Update(ctx, device); err != nil {
		// Release back to pool on error
		m.pool.Release(device.ID)
		return nil, fmt.Errorf("failed to update device status: %w", err)
	}

	m.logger.Info("device allocated",
		"device_id", device.ID,
		"cpu", device.CPU,
		"memory", device.Memory,
	)

	return device, nil
}

// ReleaseDevice releases an allocated device
func (m *manager) ReleaseDevice(ctx context.Context, deviceID string) error {
	device, err := m.repo.GetByID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("failed to get device: %w", err)
	}
	if device == nil {
		return ErrDeviceNotFound
	}

	if device.Status != types.DeviceStatusBusy {
		return ErrInvalidDeviceStatus
	}

	// Clear instance ID
	device.InstanceID = nil
	device.Status = types.DeviceStatusAvailable
	device.UpdatedAt = time.Now()

	// Update repository
	if err := m.repo.Update(ctx, device); err != nil {
		return fmt.Errorf("failed to update device: %w", err)
	}

	// Release to pool
	m.pool.Release(deviceID)

	m.logger.Info("device released", "device_id", deviceID)

	return nil
}

// UpdateDeviceStatus updates device status
func (m *manager) UpdateDeviceStatus(ctx context.Context, deviceID string, status types.DeviceStatus) error {
	device, err := m.repo.GetByID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("failed to get device: %w", err)
	}
	if device == nil {
		return ErrDeviceNotFound
	}

	oldStatus := device.Status
	device.Status = status
	device.UpdatedAt = time.Now()

	if err := m.repo.Update(ctx, device); err != nil {
		return fmt.Errorf("failed to update device status: %w", err)
	}

	// Update pool
	m.pool.UpdateDeviceStatus(deviceID, status)

	m.logger.Info("device status updated",
		"device_id", deviceID,
		"old_status", oldStatus,
		"new_status", status,
	)

	return nil
}

// UpdateDeviceHealth updates device health status
func (m *manager) UpdateDeviceHealth(ctx context.Context, deviceID string, health types.DeviceHealth) error {
	device, err := m.repo.GetByID(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("failed to get device: %w", err)
	}
	if device == nil {
		return ErrDeviceNotFound
	}

	device.Health = health
	device.LastSeenAt = time.Now()
	device.UpdatedAt = time.Now()

	if err := m.repo.Update(ctx, device); err != nil {
		return fmt.Errorf("failed to update device health: %w", err)
	}

	// Check if device needs recovery
	if !health.Healthy && m.recovery != nil {
		go m.recovery.TriggerRecovery(deviceID)
	}

	return nil
}

// StartMonitoring starts device monitoring
func (m *manager) StartMonitoring(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return errors.New("monitoring already started")
	}

	if err := m.monitor.Start(ctx); err != nil {
		return fmt.Errorf("failed to start monitor: %w", err)
	}

	m.running = true
	m.logger.Info("device monitoring started")

	return nil
}

// StopMonitoring stops device monitoring
func (m *manager) StopMonitoring() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return
	}

	m.monitor.Stop()
	close(m.stopCh)
	m.running = false

	m.logger.Info("device monitoring stopped")
}

// GetSerialByInstanceID resolves a device serial from an instance ID.
func (m *manager) GetSerialByInstanceID(ctx context.Context, instanceID string) (string, error) {
	device, err := m.repo.GetByInstanceID(ctx, instanceID)
	if err != nil {
		return "", fmt.Errorf("failed to resolve device: %w", err)
	}
	if device == nil {
		return "", ErrDeviceNotFound
	}
	return device.Serial, nil
}
