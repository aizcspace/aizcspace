// Package types provides type definitions for the harvester module
package types

import (
	"time"
)

// ImageStatus represents the status of a VM image
type ImageStatus string

const (
	ImageStatusPending    ImageStatus = "pending"
	ImageStatusUploading  ImageStatus = "uploading"
	ImageStatusActive     ImageStatus = "active"
	ImageStatusFailed     ImageStatus = "failed"
	ImageStatusDeleting   ImageStatus = "deleting"
)

// ImageType represents the type of image
type ImageType string

const (
	ImageTypeISO      ImageType = "iso"
	ImageTypeQCOW2    ImageType = "qcow2"
	ImageTypeRaw      ImageType = "raw"
)

// Image represents a VM image/template
type Image struct {
	ID          string `json:"id" gorm:"primaryKey"`
	UserID      string `json:"user_id" gorm:"index"`
	Name        string `json:"name"`
	Description string `json:"description"`

	// Image details
	Type        ImageType `json:"type"`
	OS          string    `json:"os"`           // ubuntu, centos, windows, etc.
	OSVersion   string    `json:"os_version"`   // 22.04, 9, etc.

	// Source
	URL         string `json:"url,omitempty"`          // Remote URL
	StorageClass string `json:"storage_class"`         // longhorn, etc.
	PVCName     string `json:"pvc_name,omitempty"`     // K8s PVC name

	// Size
	Size        int64  `json:"size"`           // Size in bytes
	VirtualSize int64  `json:"virtual_size"`   // Virtual size in bytes

	// Status
	Status      ImageStatus `json:"status"`
	Progress    int         `json:"progress"`   // Upload progress 0-100

	// Visibility
	IsPublic    bool     `json:"is_public"`
	IsTemplate  bool     `json:"is_template"`
	Tags        []string `json:"tags" gorm:"type:text[]"`

	// Timestamps
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	UploadedAt  *time.Time `json:"uploaded_at,omitempty"`
}

// TableName returns the table name for Image
func (Image) TableName() string {
	return "images"
}

// IsActive checks if the image is active
func (i *Image) IsActive() bool {
	return i.Status == ImageStatusActive
}
