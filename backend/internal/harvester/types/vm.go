// Package types provides type definitions for the harvester module
package types

import (
	"time"
)

// VMStatus represents the status of a virtual machine
type VMStatus string

const (
	VMStatusPending    VMStatus = "pending"
	VMStatusCreating   VMStatus = "creating"
	VMStatusRunning    VMStatus = "running"
	VMStatusStopped    VMStatus = "stopped"
	VMStatusPaused     VMStatus = "paused"
	VMStatusMigrating  VMStatus = "migrating"
	VMStatusDeleting   VMStatus = "deleting"
	VMStatusDeleted    VMStatus = "deleted"
	VMStatusError      VMStatus = "error"
)

// VM represents a virtual machine
type VM struct {
	ID          string `json:"id" gorm:"primaryKey"`
	UserID      string `json:"user_id" gorm:"index;not null"`
	Name        string `json:"name"`
	Description string `json:"description"`

	// VM Configuration
	CPU         int    `json:"cpu"`         // Number of CPU cores
	Memory      int64  `json:"memory"`      // Memory in MB
	DiskSize    int64  `json:"disk_size"`   // Disk size in GB
	DiskType    string `json:"disk_type"`   // ssd, hdd

	// Image
	ImageID     string `json:"image_id"`
	ImageName   string `json:"image_name"`

	// Network
	NetworkID   string `json:"network_id"`
	IP          string `json:"ip"`
	MacAddress  string `json:"mac_address"`

	// SSH
	SSHKeyIDs   []string `json:"ssh_key_ids" gorm:"type:text[]"`

	// Status
	Status      VMStatus   `json:"status"`
	StatusMessage string   `json:"status_message,omitempty"`

	// Node assignment
	NodeName    string     `json:"node_name"`    // K8s node running the VM
	Namespace   string     `json:"namespace"`    // K8s namespace

	// Timestamps
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	StoppedAt   *time.Time `json:"stopped_at,omitempty"`

	// Metadata
	Labels      []string   `json:"labels" gorm:"type:text[]"`
	Tags        []string   `json:"tags" gorm:"type:text[]"`
}

// TableName returns the table name for VM
func (VM) TableName() string {
	return "vms"
}

// IsRunning checks if the VM is running
func (v *VM) IsRunning() bool {
	return v.Status == VMStatusRunning
}

// IsStopped checks if the VM is stopped
func (v *VM) IsStopped() bool {
	return v.Status == VMStatusStopped
}

// CanStart checks if the VM can be started
func (v *VM) CanStart() bool {
	return v.Status == VMStatusStopped || v.Status == VMStatusPaused
}

// CanStop checks if the VM can be stopped
func (v *VM) CanStop() bool {
	return v.Status == VMStatusRunning
}
