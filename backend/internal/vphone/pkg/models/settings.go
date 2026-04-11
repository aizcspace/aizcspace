package models

import (
	"time"
)

// ExecutionSettings 执行设置
type ExecutionSettings struct {
	DefaultTimeout    int                `json:"default_timeout"`
	MaxRetries        int                `json:"max_retries"`
	AutoRetry         bool               `json:"auto_retry"`
	WorkbenchTimeouts map[string]int     `json:"workbench_timeouts"`
}

// NotificationSettings 通知设置
type NotificationSettings struct {
	OnTaskCompleted   bool     `json:"on_task_completed"`
	OnTaskFailed      bool     `json:"on_task_failed"`
	OnDeviceOffline   bool     `json:"on_device_offline"`
	IncludeScreenshot bool     `json:"include_screenshot"`
	Channels          []string `json:"channels"`
}

// StreamingSettings 投屏设置
type StreamingSettings struct {
	DefaultQuality    int  `json:"default_quality"`
	DefaultFPS        int  `json:"default_fps"`
	AutoAdjustQuality bool `json:"auto_adjust_quality"`
	BandwidthLimit    int  `json:"bandwidth_limit"`
}

// Settings 用户设置
type Settings struct {
	UserID       string                 `json:"user_id" db:"user_id"`
	Execution    ExecutionSettings      `json:"execution" db:"execution"`
	Notification NotificationSettings   `json:"notification" db:"notification"`
	Streaming    StreamingSettings      `json:"streaming" db:"streaming"`
	UpdatedAt    time.Time              `json:"updated_at" db:"updated_at"`
}

// DefaultSettings 返回默认设置
func DefaultSettings(userID string) *Settings {
	return &Settings{
		UserID: userID,
		Execution: ExecutionSettings{
			DefaultTimeout: 300,
			MaxRetries:     3,
			AutoRetry:      true,
			WorkbenchTimeouts: map[string]int{
				"dev":        600,
				"video":      300,
				"quant":      120,
				"ecommerce":  180,
			},
		},
		Notification: NotificationSettings{
			OnTaskCompleted:   true,
			OnTaskFailed:      true,
			OnDeviceOffline:   true,
			IncludeScreenshot: true,
			Channels:          []string{"in_app"},
		},
		Streaming: StreamingSettings{
			DefaultQuality:    80,
			DefaultFPS:        15,
			AutoAdjustQuality: true,
			BandwidthLimit:    0,
		},
		UpdatedAt: time.Now(),
	}
}

// TableName 返回表名
func (Settings) TableName() string {
	return "vphone_settings"
}
