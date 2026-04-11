// Package types provides type definitions for the harvester module
package types

import (
	"time"
)

// VolumeStatus represents the status of a storage volume
type VolumeStatus string

const (
	VolumeStatusPending     VolumeStatus = "pending"
	VolumeStatusCreating    VolumeStatus = "creating"
	VolumeStatusActive      VolumeStatus = "active"
	VolumeStatusAttaching   VolumeStatus = "attaching"
	VolumeStatusAttached    VolumeStatus = "attached"
	VolumeStatusDetaching   VolumeStatus = "detaching"
	VolumeStatusDeleting    VolumeStatus = "deleting"
	VolumeStatusDeleted     VolumeStatus = "deleted"
	VolumeStatusError       VolumeStatus = "error"
)

// Volume represents a storage volume
type Volume struct {
	ID          string `json:"id" gorm:"primaryKey"`
	UserID      string `json:"user_id" gorm:"index;not null"`
	Name        string `json:"name"`
	Description string `json:"description"`

	// Volume details
	Size        int64  `json:"size"`         // Size in GB
	StorageClass string `json:"storage_class"` // longhorn, etc.

	// Attachment
	VMID        string `json:"vm_id,omitempty" gorm:"index"`
	DeviceName  string `json:"device_name,omitempty"` // e.g., /dev/vdb

	// Source
	SourceImageID string `json:"source_image_id,omitempty"`

	// Status
	Status      VolumeStatus `json:"status"`

	// Timestamps
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	AttachedAt  *time.Time `json:"attached_at,omitempty"`
	DetachedAt  *time.Time `json:"detached_at,omitempty"`
}

// TableName returns the table name for Volume
func (Volume) TableName() string {
	return "volumes"
}

// IsAttached checks if the volume is attached to a VM
func (v *Volume) IsAttached() bool {
	return v.Status == VolumeStatusAttached && v.VMID != ""
}

// CanAttach checks if the volume can be attached
func (v *Volume) CanAttach() bool {
	return v.Status == VolumeStatusActive && v.VMID == ""
}

// CanDetach checks if the volume can be detached
func (v *Volume) CanDetach() bool {
	return v.Status == VolumeStatusAttached && v.VMID != ""
}
