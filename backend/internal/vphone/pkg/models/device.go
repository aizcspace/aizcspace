package models

import (
	"time"
)

// DeviceStatus 设备状态
type DeviceStatus string

const (
	DeviceStatusOnline  DeviceStatus = "online"
	DeviceStatusOffline DeviceStatus = "offline"
	DeviceStatusBusy    DeviceStatus = "busy"
	DeviceStatusIdle    DeviceStatus = "idle"
	DeviceStatusError   DeviceStatus = "error"
)

// WorkbenchType 工作台类型
type WorkbenchType string

const (
	WorkbenchTypeDev       WorkbenchType = "dev"
	WorkbenchTypeVideo     WorkbenchType = "video"
	WorkbenchTypeQuant     WorkbenchType = "quant"
	WorkbenchTypeEcommerce WorkbenchType = "ecommerce"
)

// Device 虚拟手机设备模型
type Device struct {
	ID               string          `json:"id" db:"id"`
	Name             string          `json:"name" db:"name"`
	Serial           string          `json:"serial" db:"serial"`
	AgentID          string          `json:"agent_id" db:"agent_id"`
	Status           DeviceStatus    `json:"status" db:"status"`
	Model            string          `json:"model" db:"model"`
	AndroidVersion   string          `json:"android_version" db:"android_version"`
	Resolution       string          `json:"resolution" db:"resolution"`
	AdbHost          string          `json:"adb_host" db:"adb_host"`
	AdbPort          int             `json:"adb_port" db:"adb_port"`
	BoundWorkbenches []WorkbenchType `json:"bound_workbenches" db:"bound_workbenches"`
	CurrentWorkbench *WorkbenchType  `json:"current_workbench,omitempty" db:"current_workbench"`
	CurrentUserID    *string         `json:"current_user_id,omitempty" db:"current_user_id"`
	CurrentTaskID    *string         `json:"current_task_id,omitempty" db:"current_task_id"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at" db:"updated_at"`
}

// QueueStatus 队列状态
type QueueStatus struct {
	Pending   int `json:"pending"`
	Executing int `json:"executing"`
	Completed int `json:"completed"`
}

// DeviceWithQueues 带队列信息的设备
type DeviceWithQueues struct {
	Device
	WorkbenchQueues map[WorkbenchType]QueueStatus `json:"workbench_queues"`
}

// TableName 返回表名
func (Device) TableName() string {
	return "vphone_devices"
}
