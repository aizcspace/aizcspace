// Package device provides device auto-recovery
package device

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/vphone/client"
	"gaas-platform/backend/internal/vphone/types"
)

// Recovery defines device recovery interface
type Recovery interface {
	TriggerRecovery(deviceID string)
	IsRecovering(deviceID string) bool
}

// recovery implements Recovery interface
type recovery struct {
	repo   Repository
	adb    *client.ADBClient
	logger *slog.Logger

	mu         sync.RWMutex
	recovering map[string]bool
}

// NewRecovery creates a new device recovery manager
func NewRecovery(repo Repository, adb *client.ADBClient, logger *slog.Logger) Recovery {
	if logger == nil {
		logger = slog.Default()
	}

	return &recovery{
		repo:       repo,
		adb:        adb,
		logger:     logger,
		recovering: make(map[string]bool),
	}
}

// TriggerRecovery triggers recovery for a device
func (r *recovery) TriggerRecovery(deviceID string) {
	r.mu.Lock()
	if r.recovering[deviceID] {
		r.mu.Unlock()
		r.logger.Info("recovery already in progress", "device_id", deviceID)
		return
	}
	r.recovering[deviceID] = true
	r.mu.Unlock()

	go r.doRecovery(deviceID)
}

// IsRecovering checks if a device is being recovered
func (r *recovery) IsRecovering(deviceID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.recovering[deviceID]
}

// doRecovery performs device recovery with retries
func (r *recovery) doRecovery(deviceID string) {
	defer func() {
		r.mu.Lock()
		delete(r.recovering, deviceID)
		r.mu.Unlock()
	}()

	r.logger.Info("starting device recovery", "device_id", deviceID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Get device info
	device, err := r.repo.GetByID(ctx, deviceID)
	if err != nil {
		r.logger.Error("failed to get device for recovery", "device_id", deviceID, "error", err)
		return
	}
	if device == nil {
		r.logger.Warn("device not found for recovery", "device_id", deviceID)
		return
	}

	serial := device.Serial
	if serial == "" {
		serial = deviceID
	}

	maxRetries := 3
	recovered := false

	for attempt := 1; attempt <= maxRetries; attempt++ {
		r.logger.Info("recovery attempt", "device_id", deviceID, "attempt", attempt)

		// Step 1: reconnect ADB for network devices
		if device.ADBHost != "" && device.ADBPort > 0 {
			if err := r.adb.Disconnect(device.ADBHost, device.ADBPort); err != nil {
				r.logger.Warn("adb disconnect failed", "device_id", deviceID, "error", err)
			}
			time.Sleep(1 * time.Second)
			if err := r.adb.Connect(device.ADBHost, device.ADBPort); err != nil {
				r.logger.Warn("adb connect failed", "device_id", deviceID, "error", err)
			} else {
				time.Sleep(2 * time.Second)
				devices, err := r.adb.Devices()
				if err == nil {
					for _, d := range devices {
						if d.Serial == serial && d.State == "device" {
							recovered = true
							break
						}
					}
				}
			}
		}

		// Step 2: restart ADB server
		if !recovered && r.adb != nil {
			_, _ = r.adb.Shell(serial, "adb kill-server")
			time.Sleep(2 * time.Second)
			_, _ = r.adb.Shell(serial, "adb start-server")
			time.Sleep(2 * time.Second)
			devices, err := r.adb.Devices()
			if err == nil {
				for _, d := range devices {
					if d.Serial == serial && d.State == "device" {
						recovered = true
						break
					}
				}
			}
		}

		// Step 3: restart Android container/VM for virtual devices
		if !recovered && device.Type == types.DeviceTypeVirtual {
			// Try soft restart via activity manager
			_, _ = r.adb.Shell(serial, "am restart")
			time.Sleep(10 * time.Second)
			devices, err := r.adb.Devices()
			if err == nil {
				for _, d := range devices {
					if d.Serial == serial && d.State == "device" {
						recovered = true
						break
					}
				}
			}
		}

		// Step 4: reboot physical devices
		if !recovered && device.Type == types.DeviceTypePhysical {
			_, _ = r.adb.Shell(serial, "reboot")
			time.Sleep(30 * time.Second)
			devices, err := r.adb.Devices()
			if err == nil {
				for _, d := range devices {
					if d.Serial == serial && d.State == "device" {
						recovered = true
						break
					}
				}
			}
		}

		if recovered {
			break
		}
		time.Sleep(5 * time.Second)
	}

	if recovered {
		device.Status = types.DeviceStatusAvailable
		device.Health = types.DeviceHealth{Healthy: true, LastCheck: time.Now()}
		device.LastSeenAt = time.Now()
		device.UpdatedAt = time.Now()
		if err := r.repo.Update(ctx, device); err != nil {
			r.logger.Error("failed to update device after recovery", "device_id", deviceID, "error", err)
		}
		r.logger.Info("device recovery succeeded", "device_id", deviceID)
	} else {
		device.Status = types.DeviceStatusError
		device.Health = types.DeviceHealth{Healthy: false, Message: "recovery failed after max retries", LastCheck: time.Now()}
		device.UpdatedAt = time.Now()
		if err := r.repo.Update(ctx, device); err != nil {
			r.logger.Error("failed to mark device as error", "device_id", deviceID, "error", err)
		}
		r.logger.Error("device recovery failed after max retries", "device_id", deviceID)
	}
}
