// Package device provides device monitoring
package device

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"strconv"
	"strings"

	"gaas-platform/backend/internal/vphone/client"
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
	adb      *client.ADBClient
	logger   *slog.Logger

	mu       sync.RWMutex
	running  bool
	stopCh   chan struct{}
	interval time.Duration
}

// NewMonitor creates a new device monitor
func NewMonitor(repo Repository, recovery Recovery, adb *client.ADBClient, logger *slog.Logger) Monitor {
	if logger == nil {
		logger = slog.Default()
	}

	return &monitor{
		repo:     repo,
		recovery: recovery,
		adb:      adb,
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

// CheckDevice checks a single device health via ADB
func (m *monitor) CheckDevice(deviceID string) (*types.DeviceHealth, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	device, err := m.repo.GetByID(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if device == nil {
		return nil, ErrDeviceNotFound
	}

	health := &types.DeviceHealth{
		Healthy:   true,
		LastCheck: time.Now(),
	}

	serial := device.Serial
	if serial == "" {
		serial = deviceID
	}

	// Ensure network ADB connection for remote devices
	if device.ADBHost != "" && device.ADBPort > 0 {
		_ = m.adb.Connect(device.ADBHost, device.ADBPort)
	}

	// 1. Check ADB connection
	devices, err := m.adb.Devices()
	if err != nil {
		health.Healthy = false
		health.Message = "adb devices failed: " + err.Error()
		return health, nil
	}
	found := false
	for _, d := range devices {
		if d.Serial == serial {
			found = true
			if d.State != "device" {
				health.Healthy = false
				health.Message = "adb state: " + d.State
				return health, nil
			}
			break
		}
	}
	if !found {
		health.Healthy = false
		health.Message = "device not found in adb"
		return health, nil
	}

	// 2. Check screen availability
	if _, _, err := m.adb.GetScreenSize(serial); err != nil {
		health.Healthy = false
		health.Message = "screen check failed: " + err.Error()
		return health, nil
	}

	// 3. Check CPU usage via /proc/stat
	cpuUsage, err := m.getCPUUsage(ctx, serial)
	if err != nil {
		m.logger.Warn("failed to get CPU usage", "device_id", deviceID, "error", err)
	} else {
		health.CPUUsage = cpuUsage
	}

	// 4. Check memory usage via /proc/meminfo
	memUsage, err := m.getMemoryUsage(ctx, serial)
	if err != nil {
		m.logger.Warn("failed to get memory usage", "device_id", deviceID, "error", err)
	} else {
		health.MemoryUsage = memUsage
	}

	// 5. Check network connectivity
	if err := m.checkNetwork(ctx, serial); err != nil {
		health.Healthy = false
		health.Message = "network check failed: " + err.Error()
		return health, nil
	}

	return health, nil
}

func (m *monitor) getCPUUsage(ctx context.Context, serial string) (float64, error) {
	output, err := m.adb.Shell(serial, "cat /proc/stat | grep '^cpu '")
	if err != nil {
		return 0, err
	}
	fields := strings.Fields(output)
	if len(fields) < 5 {
		return 0, fmt.Errorf("unexpected /proc/stat output")
	}
	user, _ := strconv.ParseFloat(fields[1], 64)
	nice, _ := strconv.ParseFloat(fields[2], 64)
	system, _ := strconv.ParseFloat(fields[3], 64)
	idle, _ := strconv.ParseFloat(fields[4], 64)
	total := user + nice + system + idle
	if total == 0 {
		return 0, nil
	}
	return ((user + nice + system) / total) * 100, nil
}

func (m *monitor) getMemoryUsage(ctx context.Context, serial string) (float64, error) {
	output, err := m.adb.Shell(serial, "cat /proc/meminfo")
	if err != nil {
		return 0, err
	}
	var total, available float64
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				total, _ = strconv.ParseFloat(fields[1], 64)
			}
		}
		if strings.HasPrefix(line, "MemAvailable:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				available, _ = strconv.ParseFloat(fields[1], 64)
			}
		}
	}
	if total == 0 {
		return 0, fmt.Errorf("could not parse meminfo")
	}
	used := total - available
	return (used / total) * 100, nil
}

func (m *monitor) checkNetwork(ctx context.Context, serial string) error {
	_, err := m.adb.Shell(serial, "ping -c 1 -W 3 8.8.8.8")
	return err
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
