// Package types provides domain types for the notifications module
package types

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationTypeInfo    NotificationType = "info"
	NotificationTypeWarning NotificationType = "warning"
	NotificationTypeSuccess NotificationType = "success"
	NotificationTypeError   NotificationType = "error"
	NotificationTypeSystem  NotificationType = "system"
	NotificationTypeBilling NotificationType = "billing"
	NotificationTypeProject NotificationType = "project"
	NotificationTypeSecurity NotificationType = "security"
)

// NotificationPriority represents the priority level
type NotificationPriority string

const (
	NotificationPriorityLow    NotificationPriority = "low"
	NotificationPriorityNormal NotificationPriority = "normal"
	NotificationPriorityHigh   NotificationPriority = "high"
	NotificationPriorityUrgent NotificationPriority = "urgent"
)

// JSONMap is a JSONB-compatible map type for PostgreSQL
type JSONMap map[string]interface{}

// Value implements the driver.Valuer interface for database storage
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return "{}", nil
	}
	b, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan implements the sql.Scanner interface for database reading
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONMap)
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}
	return json.Unmarshal(bytes, j)
}

// Notification represents a user notification
type Notification struct {
	ID        string               `json:"id" gorm:"primaryKey;type:varchar(64)"`
	UserID    string               `json:"user_id" gorm:"type:varchar(64);not null;index"`
	Type      NotificationType     `json:"type" gorm:"type:varchar(32);not null;default:'info'"`
	Title     string               `json:"title" gorm:"type:varchar(256);not null"`
	Content   string               `json:"content" gorm:"type:text;not null"`
	Read      bool                 `json:"read" gorm:"default:false;index"`
	Priority  NotificationPriority `json:"priority" gorm:"type:varchar(16);default:'normal'"`
	Category  string               `json:"category" gorm:"type:varchar(64);default:'system'"`
	ActionURL string               `json:"action_url,omitempty" gorm:"type:varchar(512)"`
	Data      JSONMap              `json:"data" gorm:"type:jsonb;default:'{}'"`
	CreatedAt time.Time            `json:"created_at" gorm:"autoCreateTime"`
	ReadAt    *time.Time           `json:"read_at,omitempty"`
}

// TableName returns the GORM table name
func (Notification) TableName() string {
	return "notifications"
}

// CreateNotificationRequest represents the request to create a notification
type CreateNotificationRequest struct {
	UserID    string               `json:"user_id" binding:"required"`
	Type      NotificationType     `json:"type" binding:"required"`
	Title     string               `json:"title" binding:"required,max=256"`
	Content   string               `json:"content" binding:"required"`
	Priority  NotificationPriority `json:"priority"`
	Category  string               `json:"category"`
	ActionURL string               `json:"action_url"`
	Data      JSONMap              `json:"data"`
}

// ListNotificationsRequest represents the query parameters for listing notifications
type ListNotificationsRequest struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
	Read     *bool  `form:"read"`
	Type     string `form:"type"`
	Category string `form:"category"`
	Priority string `form:"priority"`
}

// NotificationStats represents notification statistics for a user
type NotificationStats struct {
	TotalCount  int64 `json:"total_count"`
	UnreadCount int64 `json:"unread_count"`
	TodayCount  int64 `json:"today_count"`
	UrgentCount int64 `json:"urgent_count"`
}
