// Package types provides type definitions for vphone module
package types

import "time"

// DeviceType represents device type
type DeviceType string

const (
	DeviceTypePhysical DeviceType = "physical" // Physical Android device
	DeviceTypeVirtual  DeviceType = "virtual"  // Virtual Android device (VM/Container)
)

// DeviceStatus represents device status
type DeviceStatus string

const (
	DeviceStatusAvailable   DeviceStatus = "available"   // Available for allocation
	DeviceStatusBusy        DeviceStatus = "busy"        // Allocated to an instance
	DeviceStatusMaintenance DeviceStatus = "maintenance" // Under maintenance
	DeviceStatusOffline     DeviceStatus = "offline"     // Offline/unreachable
	DeviceStatusError       DeviceStatus = "error"       // Error state
)

// Device represents a physical or virtual Android device
type Device struct {
	ID         string       `json:"id" gorm:"primaryKey"`
	Type       DeviceType   `json:"type"`
	Status     DeviceStatus `json:"status"`
	Name       string       `json:"name"`
	Serial     string       `json:"serial" gorm:"uniqueIndex"`

	// Hardware specifications
	CPU        int          `json:"cpu"`        // Number of CPU cores
	Memory     int          `json:"memory"`     // Memory in MB
	Storage    int          `json:"storage"`    // Storage in GB
	Resolution string       `json:"resolution"` // Screen resolution (e.g., "1080x1920")

	// Connection info
	ADBHost    string       `json:"adb_host"`
	ADBPort    int          `json:"adb_port"`
	StreamURL  string       `json:"stream_url"` // WebRTC/RTMP stream URL

	// K8S info (for virtual devices)
	NodeName   string       `json:"node_name"`
	PodName    string       `json:"pod_name"`
	Namespace  string       `json:"namespace"`

	// Current allocation
	InstanceID *string      `json:"instance_id,omitempty"`

	// Health status
	Health     DeviceHealth `json:"health" gorm:"embedded"`

	// Timestamps
	LastSeenAt time.Time    `json:"last_seen_at"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
}

// DeviceHealth represents device health status
type DeviceHealth struct {
	Healthy     bool      `json:"healthy"`
	CPUUsage    float64   `json:"cpu_usage"`    // CPU usage percentage
	MemoryUsage float64   `json:"memory_usage"` // Memory usage percentage
	DiskUsage   float64   `json:"disk_usage"`   // Disk usage percentage
	Temperature float64   `json:"temperature"`  // Device temperature (if available)
	Message     string    `json:"message,omitempty"`
	LastCheck   time.Time `json:"last_check"`
}

// DeviceCapabilities represents device capabilities
type DeviceCapabilities struct {
	Camera       bool     `json:"camera"`
	Microphone   bool     `json:"microphone"`
	GPS          bool     `json:"gps"`
	Sensors      []string `json:"sensors"`      // accelerometer, gyroscope, etc.
	NetworkTypes []string `json:"network_types"` // 4g, 5g, wifi
}

// DeviceStats represents device statistics
type DeviceStats struct {
	TotalUptime   int64     `json:"total_uptime"`   // Total uptime in seconds
	SessionCount  int       `json:"session_count"`  // Number of sessions
	LastSessionAt time.Time `json:"last_session_at"`
}
