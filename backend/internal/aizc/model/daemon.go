// Package model provides GORM models for AIZC module
package model

import (
	"time"

	"gorm.io/gorm"
)

// DaemonStatus represents the operational status of a daemon
type DaemonStatus string

const (
	// DaemonStatusOnline indicates the daemon is connected and available
	DaemonStatusOnline DaemonStatus = "online"
	// DaemonStatusOffline indicates the daemon has not sent a heartbeat recently
	DaemonStatusOffline DaemonStatus = "offline"
	// DaemonStatusBusy indicates the daemon is currently executing a task
	DaemonStatusBusy DaemonStatus = "busy"
)

// Daemon represents a registered AIZC daemon in the database
type Daemon struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	DaemonID      string         `gorm:"uniqueIndex;size:64;not null" json:"daemon_id"`
	UserID        string         `gorm:"index;size:64;not null" json:"user_id"`
	Hostname      string         `gorm:"size:128" json:"hostname"`
	OS            string         `gorm:"size:64" json:"os"`
	Version       string         `gorm:"size:64" json:"version"`
	IP            string         `gorm:"size:64" json:"ip"`
	Workdir       string         `gorm:"size:256" json:"workdir"`
	Status        DaemonStatus   `gorm:"index;size:32;default:'online'" json:"status"`
	Capabilities  string         `gorm:"type:text" json:"capabilities"` // comma-separated
	LastHeartbeat time.Time      `json:"last_heartbeat"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName returns the table name for the Daemon model
func (Daemon) TableName() string {
	return "aizc_daemons"
}

// IsOnline returns true if the daemon is considered online
func (d *Daemon) IsOnline(heartbeatTimeout time.Duration) bool {
	return d.Status != DaemonStatusOffline && time.Since(d.LastHeartbeat) < heartbeatTimeout
}

// GetCapabilities returns the capabilities as a slice
func (d *Daemon) GetCapabilities() []string {
	if d.Capabilities == "" {
		return nil
	}
	return splitCapabilities(d.Capabilities)
}

// SetCapabilities stores the capabilities as a comma-separated string
func (d *Daemon) SetCapabilities(caps []string) {
	d.Capabilities = joinCapabilities(caps)
}

// splitCapabilities splits a comma-separated string into a slice
func splitCapabilities(s string) []string {
	if s == "" {
		return nil
	}
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			if start < i {
				result = append(result, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		result = append(result, s[start:])
	}
	return result
}

// joinCapabilities joins a slice into a comma-separated string
func joinCapabilities(caps []string) string {
	if len(caps) == 0 {
		return ""
	}
	result := caps[0]
	for i := 1; i < len(caps); i++ {
		result += "," + caps[i]
	}
	return result
}
