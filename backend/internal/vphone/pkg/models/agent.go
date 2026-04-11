package models

import (
	"time"
)

// AgentStatus Agent状态
type AgentStatus string

const (
	AgentStatusOnline  AgentStatus = "online"
	AgentStatusOffline AgentStatus = "offline"
	AgentStatusBusy    AgentStatus = "busy"
)

// Agent VPhone Agent模型
type Agent struct {
	ID             string      `json:"id" db:"id"`
	Host           string      `json:"host" db:"host"`
	Port           int         `json:"port" db:"port"`
	Status         AgentStatus `json:"status" db:"status"`
	DeviceCount    int         `json:"device_count" db:"device_count"`
	OnlineDevices  int         `json:"online_devices" db:"online_devices"`
	BusyDevices    int         `json:"busy_devices" db:"busy_devices"`
	LoadPercent    int         `json:"load_percent" db:"load_percent"`
	LastHeartbeat  *time.Time  `json:"last_heartbeat,omitempty" db:"last_heartbeat"`
	Version        string      `json:"version" db:"version"`
	Capabilities   []string    `json:"capabilities" db:"capabilities"`
	CreatedAt      time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at" db:"updated_at"`
}

// AgentStats 集群统计
type AgentStats struct {
	TotalAgents   int `json:"total_agents"`
	TotalDevices  int `json:"total_devices"`
	OnlineDevices int `json:"online_devices"`
	BusyDevices   int `json:"busy_devices"`
	OfflineAgents int `json:"offline_agents"`
}

// TableName 返回表名
func (Agent) TableName() string {
	return "vphone_agents"
}
