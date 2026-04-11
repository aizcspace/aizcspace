package models

import (
	"encoding/json"
	"time"
)

// EventType 事件类型
type EventType string

const (
	// 设备事件
	EventTypeDeviceConnected      EventType = "device.connected"
	EventTypeDeviceDisconnected   EventType = "device.disconnected"
	EventTypeDeviceStatusChange   EventType = "device.status_change"
	EventTypeDeviceStatusChanged  EventType = "device.status_changed"

	// 任务事件
	EventTypeTaskCreated   EventType = "task.created"
	EventTypeTaskQueued    EventType = "task.queued"
	EventTypeTaskStarted   EventType = "task.started"
	EventTypeTaskCompleted EventType = "task.completed"
	EventTypeTaskFailed    EventType = "task.failed"
	EventTypeTaskCancelled EventType = "task.cancelled"
	EventTypeTaskLog       EventType = "task.log"

	// Agent事件
	EventTypeAgentJoined    EventType = "agent.joined"
	EventTypeAgentLeft      EventType = "agent.left"
	EventTypeAgentHeartbeat EventType = "agent.heartbeat"

	// 流事件
	EventTypeStreamFrame EventType = "stream.frame"
	EventTypeStreamInput EventType = "stream.input"
)

// Event 事件结构
type Event struct {
	ID        string          `json:"id"`
	Type      EventType       `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
	AgentID   string          `json:"agent_id,omitempty"`
	DeviceID  string          `json:"device_id,omitempty"`
	TaskID    string          `json:"task_id,omitempty"`
}

// DeviceEventPayload 设备事件负载
type DeviceEventPayload struct {
	DeviceID  string       `json:"device_id"`
	AgentID   string       `json:"agent_id"`
	Status    DeviceStatus `json:"status,omitempty"`
	OldStatus DeviceStatus `json:"old_status,omitempty"`
}

// TaskEventPayload 任务事件负载
type TaskEventPayload struct {
	TaskID      string     `json:"task_id"`
	DeviceID    string     `json:"device_id"`
	WorkbenchID string     `json:"workbench_id"`
	UserID      string     `json:"user_id"`
	Status      TaskStatus `json:"status,omitempty"`
	Result      *string    `json:"result,omitempty"`
	Error       *string    `json:"error,omitempty"`
}

// AgentEventPayload Agent事件负载
type AgentEventPayload struct {
	AgentID     string `json:"agent_id"`
	DeviceCount int    `json:"device_count"`
	Version     string `json:"version"`
}
