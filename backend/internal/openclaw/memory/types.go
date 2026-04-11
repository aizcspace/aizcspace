// Package memory provides unified memory management for OpenClaw and workbenches
// All workbench memory is stored centrally and synced to user's OpenClaw
package memory

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// Memory represents a unified memory entry
type Memory struct {
	ID        string     `json:"id" gorm:"primaryKey;type:uuid"`
	UserID    string     `json:"user_id" gorm:"index;not null"`
	Source    string     `json:"source"`              // "aizc", "financial", "video", "ecommerce", "marketing"
	SourceID  string     `json:"source_id"`          // Workbench instance ID
	Type      MemoryType `json:"type" gorm:"index"`   // session, context, preference, skill
	Key       string     `json:"key" gorm:"index"`   // Memory key
	Value     string     `json:"value" gorm:"type:text"`
	Metadata  JSONB      `json:"metadata" gorm:"type:jsonb"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// MemoryType is defined in layered_memory.go
// This file just uses it since they're in the same package

// JSONB is a custom type for JSONB columns
type JSONB map[string]interface{}

// Value implements the driver.Valuer interface for database storage
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface for database retrieval
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// Multi-tenant Memory Architecture
// ===============================
// - Each user has isolated memory space (user_id index)
// - Workbench memories are stored per-user
// - OpenClaw memories shared across user's devices
// - All operations require user_id for isolation
