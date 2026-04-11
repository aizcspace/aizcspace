// Package device provides device monitoring
package device

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/vphone/types"
)

// Monitor defines device monitor interface
type Monitor interface {
	Start(ctx context.Context) error
	Stop()
	CheckDevice(deviceID string) (*types.DeviceHealth, error)
}

// monitor implements Monitor interface
type monitor struct {
	repo     Repository
	recovery Recovery
	logger   *slog.Logger

	mu       sync.RWMutex
	running  bool
	stopCh   chan struct{}
	interval time.Duration
}

// NewMonitor creates a new device monitor
func NewMonitor(repo Repository, recovery Recovery, logger *slog.Logger) Monitor {
	if logger == nil {
		logger = slog.Default()
	}

	return &monitor{
		repo:     repo,
		recovery: recovery,
		logger:   logger,
		stopCh:   make(chan struct{}),
		interval: 30 * time.Second, // Check every 30 seconds
	}
}

// Start starts the monitor
func (m *monitor) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return nil
	}

	m.running = true
	go m.run(ctx)

	return nil
}

// Stop stops the monitor
func (m *monitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return
	}

	close(m.stopCh)
	m.running = false
}

// run runs the monitoring loop
func (m *monitor) run(ctx context.Context) {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	// Do initial check
	m.checkAllDevices(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.checkAllDevices(ctx)
		}
	}
}

// checkAllDevices checks all devices
func (m *monitor) checkAllDevices(ctx context.Context) {
	devices, err := m.repo.List(ctx, DeviceFilter{})
	if err != nil {
		m.logger.Error("failed to list devices for monitoring", "error", err)
		return
	}

	for _, device := range devices {
		select {
		case <-ctx.Done():
			return
		case <-m.stopCh:
			return
		default:
		}

		health, err := m.CheckDevice(device.ID)
		if err != nil {
			m.logger.Error("failed to check device", "device_id", device.ID, "error", err)
			continue
		}

		// Update device health
		if err := m.updateDeviceHealth(ctx, device.ID, *health); err != nil {
			m.logger.Error("failed to update device health", "device_id", device.ID, "error", err)
		}
	}
}

// CheckDevice checks a single device health
func (m *monitor) CheckDevice(deviceID string) (*types.DeviceHealth, error) {
	// TODO: Implement actual health check
	// This should:
	// 1. Check ADB connection
	// 2. Check screen availability
	// 3. Check resource usage (CPU, memory)
	// 4. Check network connectivity

	// For now, return healthy status
	health := &types.DeviceHealth{
		Healthy:     true,
		CPUUsage:    0,
		MemoryUsage: 0,
		DiskUsage:   0,
		LastCheck:   time.Now(),
	}

	return health, nil
}

// updateDeviceHealth updates device health in repository
func (m *monitor) updateDeviceHealth(ctx context.Context, deviceID string, health types.DeviceHealth) error {
	device, err := m.repo.GetByID(ctx, deviceID)
	if err != nil {
		return err
	}
	if device == nil {
		return ErrDeviceNotFound
	}

	device.Health = health
	device.LastSeenAt = time.Now()

	if err := m.repo.Update(ctx, device); err != nil {
		return err
	}

	// Trigger recovery if device is unhealthy
	if !health.Healthy && m.recovery != nil {
		go m.recovery.TriggerRecovery(deviceID)
	}

	return nil
}
