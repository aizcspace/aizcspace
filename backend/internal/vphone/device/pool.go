// Package device provides device pool management
package device

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/vphone/types"
)

// Pool defines device pool interface
type Pool interface {
	AddDevice(device *types.Device)
	RemoveDevice(deviceID string)
	GetDevice(deviceID string) (*types.Device, bool)
	Allocate(ctx context.Context, requirements DeviceRequirements) (*types.Device, error)
	Release(deviceID string)
	UpdateDeviceStatus(deviceID string, status types.DeviceStatus)
	GetAvailableCount() int
	GetBusyCount() int
}

// pool implements Pool interface
type pool struct {
	repo   Repository
	logger *slog.Logger

	mu        sync.RWMutex
	devices   map[string]*types.Device
	available map[string]*types.Device
	busy      map[string]*types.Device
}

// NewPool creates a new device pool
func NewPool(repo Repository, logger *slog.Logger) Pool {
	if logger == nil {
		logger = slog.Default()
	}

	p := &pool{
		repo:      repo,
		logger:    logger,
		devices:   make(map[string]*types.Device),
		available: make(map[string]*types.Device),
		busy:      make(map[string]*types.Device),
	}

	// Load existing devices
	go p.loadDevices()

	return p
}

// loadDevices loads devices from repository
func (p *pool) loadDevices() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	devices, err := p.repo.List(ctx, DeviceFilter{})
	if err != nil {
		p.logger.Error("failed to load devices", "error", err)
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	for _, device := range devices {
		p.devices[device.ID] = device
		if device.Status == types.DeviceStatusAvailable {
			p.available[device.ID] = device
		} else if device.Status == types.DeviceStatusBusy {
			p.busy[device.ID] = device
		}
	}

	p.logger.Info("device pool loaded", "total", len(p.devices), "available", len(p.available), "busy", len(p.busy))
}

// AddDevice adds a device to the pool
func (p *pool) AddDevice(device *types.Device) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.devices[device.ID] = device
	if device.Status == types.DeviceStatusAvailable {
		p.available[device.ID] = device
	}
}

// RemoveDevice removes a device from the pool
func (p *pool) RemoveDevice(deviceID string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	delete(p.devices, deviceID)
	delete(p.available, deviceID)
	delete(p.busy, deviceID)
}

// GetDevice gets a device from the pool
func (p *pool) GetDevice(deviceID string) (*types.Device, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	device, ok := p.devices[deviceID]
	return device, ok
}

// Allocate allocates an available device
func (p *pool) Allocate(ctx context.Context, requirements DeviceRequirements) (*types.Device, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Find suitable device
	for _, device := range p.available {
		if p.matchesRequirements(device, requirements) {
			// Move from available to busy
			delete(p.available, device.ID)
			p.busy[device.ID] = device

			return device, nil
		}
	}

	return nil, ErrNoAvailableDevice
}

// matchesRequirements checks if device matches requirements
func (p *pool) matchesRequirements(device *types.Device, requirements DeviceRequirements) bool {
	if requirements.CPU > 0 && device.CPU < requirements.CPU {
		return false
	}
	if requirements.Memory > 0 && device.Memory < requirements.Memory {
		return false
	}
	if requirements.Storage > 0 && device.Storage < requirements.Storage {
		return false
	}
	if requirements.Resolution != "" && device.Resolution != requirements.Resolution {
		return false
	}
	if requirements.NodeName != "" && device.NodeName != requirements.NodeName {
		return false
	}
	return true
}

// Release releases a device back to the pool
func (p *pool) Release(deviceID string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if device, ok := p.busy[deviceID]; ok {
		delete(p.busy, deviceID)
		device.Status = types.DeviceStatusAvailable
		p.available[deviceID] = device
	}
}

// UpdateDeviceStatus updates device status in the pool
func (p *pool) UpdateDeviceStatus(deviceID string, status types.DeviceStatus) {
	p.mu.Lock()
	defer p.mu.Unlock()

	device, ok := p.devices[deviceID]
	if !ok {
		return
	}

	device.Status = status

	// Update pool maps based on status
	delete(p.available, deviceID)
	delete(p.busy, deviceID)

	switch status {
	case types.DeviceStatusAvailable:
		p.available[deviceID] = device
	case types.DeviceStatusBusy:
		p.busy[deviceID] = device
	}
}

// GetAvailableCount returns the number of available devices
func (p *pool) GetAvailableCount() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.available)
}

// GetBusyCount returns the number of busy devices
func (p *pool) GetBusyCount() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.busy)
}

// Common errors
var (
	ErrNoAvailableDevice = errors.New("no available device")
)
