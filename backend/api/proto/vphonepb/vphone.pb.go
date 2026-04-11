// Code generated manually for VPhone service

package vphonepb

import (
	"google.golang.org/protobuf/types/known/timestamppb"
)

// DeviceStatus 设备状态
type DeviceStatus int32

const (
	DeviceStatus_DEVICE_STATUS_UNSPECIFIED DeviceStatus = 0
	DeviceStatus_DEVICE_STATUS_ONLINE      DeviceStatus = 1
	DeviceStatus_DEVICE_STATUS_OFFLINE     DeviceStatus = 2
	DeviceStatus_DEVICE_STATUS_BUSY        DeviceStatus = 3
	DeviceStatus_DEVICE_STATUS_IDLE        DeviceStatus = 4
	DeviceStatus_DEVICE_STATUS_ERROR       DeviceStatus = 5
)

// WorkbenchType 工作台类型
type WorkbenchType int32

const (
	WorkbenchType_WORKBENCH_TYPE_UNSPECIFIED WorkbenchType = 0
	WorkbenchType_WORKBENCH_TYPE_DEV         WorkbenchType = 1
	WorkbenchType_WORKBENCH_TYPE_VIDEO       WorkbenchType = 2
	WorkbenchType_WORKBENCH_TYPE_QUANT       WorkbenchType = 3
	WorkbenchType_WORKBENCH_TYPE_ECOMMERCE   WorkbenchType = 4
)

// TaskStatus 任务状态
type TaskStatus int32

const (
	TaskStatus_TASK_STATUS_UNSPECIFIED TaskStatus = 0
	TaskStatus_TASK_STATUS_PENDING     TaskStatus = 1
	TaskStatus_TASK_STATUS_QUEUED      TaskStatus = 2
	TaskStatus_TASK_STATUS_EXECUTING   TaskStatus = 3
	TaskStatus_TASK_STATUS_COMPLETED   TaskStatus = 4
	TaskStatus_TASK_STATUS_FAILED      TaskStatus = 5
	TaskStatus_TASK_STATUS_CANCELLED   TaskStatus = 6
)

// TaskType 任务类型
type TaskType int32

const (
	TaskType_TASK_TYPE_UNSPECIFIED TaskType = 0
	TaskType_TASK_TYPE_AUTO_GLM    TaskType = 1
	TaskType_TASK_TYPE_CONTROL     TaskType = 2
)

// InputType 输入类型
type InputType int32

const (
	InputType_INPUT_TYPE_UNSPECIFIED InputType = 0
	InputType_INPUT_TYPE_TAP         InputType = 1
	InputType_INPUT_TYPE_SWIPE       InputType = 2
	InputType_INPUT_TYPE_TEXT        InputType = 3
	InputType_INPUT_TYPE_KEY         InputType = 4
)

// EventType 事件类型
type EventType int32

const (
	EventType_EVENT_TYPE_UNSPECIFIED        EventType = 0
	EventType_EVENT_TYPE_DEVICE_CONNECTED   EventType = 1
	EventType_EVENT_TYPE_DEVICE_DISCONNECTED EventType = 2
	EventType_EVENT_TYPE_DEVICE_STATUS_CHANGED EventType = 3
	EventType_EVENT_TYPE_TASK_CREATED       EventType = 4
	EventType_EVENT_TYPE_TASK_QUEUED        EventType = 5
	EventType_EVENT_TYPE_TASK_STARTED       EventType = 6
	EventType_EVENT_TYPE_TASK_COMPLETED     EventType = 7
	EventType_EVENT_TYPE_TASK_FAILED        EventType = 8
	EventType_EVENT_TYPE_TASK_CANCELLED     EventType = 9
	EventType_EVENT_TYPE_SCREEN_FRAME       EventType = 10
)

// Device 设备
type Device struct {
	ID               string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Name             string                 `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	Serial           string                 `protobuf:"bytes,3,opt,name=serial,proto3" json:"serial,omitempty"`
	AgentID          string                 `protobuf:"bytes,4,opt,name=agent_id,json=agentId,proto3" json:"agent_id,omitempty"`
	Status           DeviceStatus           `protobuf:"varint,5,opt,name=status,proto3,enum=vphone.DeviceStatus" json:"status,omitempty"`
	Model            string                 `protobuf:"bytes,6,opt,name=model,proto3" json:"model,omitempty"`
	AndroidVersion   string                 `protobuf:"bytes,7,opt,name=android_version,json=androidVersion,proto3" json:"android_version,omitempty"`
	Resolution       string                 `protobuf:"bytes,8,opt,name=resolution,proto3" json:"resolution,omitempty"`
	AdbHost          string                 `protobuf:"bytes,9,opt,name=adb_host,json=adbHost,proto3" json:"adb_host,omitempty"`
	AdbPort          int32                  `protobuf:"varint,10,opt,name=adb_port,json=adbPort,proto3" json:"adb_port,omitempty"`
	BoundWorkbenches []WorkbenchType        `protobuf:"varint,11,rep,packed,name=bound_workbenches,json=boundWorkbenches,proto3,enum=vphone.WorkbenchType" json:"bound_workbenches,omitempty"`
	CurrentWorkbench WorkbenchType          `protobuf:"varint,12,opt,name=current_workbench,json=currentWorkbench,proto3,enum=vphone.WorkbenchType" json:"current_workbench,omitempty"`
	CurrentUserID    string                 `protobuf:"bytes,13,opt,name=current_user_id,json=currentUserId,proto3" json:"current_user_id,omitempty"`
	CurrentTaskID    string                 `protobuf:"bytes,14,opt,name=current_task_id,json=currentTaskId,proto3" json:"current_task_id,omitempty"`
	CreatedAt        *timestamppb.Timestamp `protobuf:"bytes,15,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt        *timestamppb.Timestamp `protobuf:"bytes,16,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`
}

func (x *Device) GetID() string { return x.ID }
func (x *Device) GetName() string { return x.Name }
func (x *Device) GetSerial() string { return x.Serial }
func (x *Device) GetAgentID() string { return x.AgentID }
func (x *Device) GetStatus() DeviceStatus { return x.Status }
func (x *Device) GetModel() string { return x.Model }
func (x *Device) GetAndroidVersion() string { return x.AndroidVersion }
func (x *Device) GetResolution() string { return x.Resolution }
func (x *Device) GetAdbHost() string { return x.AdbHost }
func (x *Device) GetAdbPort() int32 { return x.AdbPort }
func (x *Device) GetBoundWorkbenches() []WorkbenchType { return x.BoundWorkbenches }
func (x *Device) GetCurrentWorkbench() WorkbenchType { return x.CurrentWorkbench }
func (x *Device) GetCurrentUserID() string { return x.CurrentUserID }
func (x *Device) GetCurrentTaskID() string { return x.CurrentTaskID }
func (x *Device) GetCreatedAt() *timestamppb.Timestamp { return x.CreatedAt }
func (x *Device) GetUpdatedAt() *timestamppb.Timestamp { return x.UpdatedAt }

// CreateDeviceRequest 创建设备请求
type CreateDeviceRequest struct {
	Name             string          `protobuf:"bytes,1,opt,name=name,proto3" json:"name,omitempty"`
	Model            string          `protobuf:"bytes,2,opt,name=model,proto3" json:"model,omitempty"`
	AgentID          string          `protobuf:"bytes,3,opt,name=agent_id,json=agentId,proto3" json:"agent_id,omitempty"`
	SerialNumber     string          `protobuf:"bytes,4,opt,name=serial_number,json=serialNumber,proto3" json:"serial_number,omitempty"`
	Resolution       string          `protobuf:"bytes,5,opt,name=resolution,proto3" json:"resolution,omitempty"`
	AndroidVersion   string          `protobuf:"bytes,6,opt,name=android_version,json=androidVersion,proto3" json:"android_version,omitempty"`
	BoundWorkbenches []WorkbenchType `protobuf:"varint,7,rep,packed,name=bound_workbenches,json=boundWorkbenches,proto3,enum=vphone.WorkbenchType" json:"bound_workbenches,omitempty"`
}

func (x *CreateDeviceRequest) GetName() string { return x.Name }
func (x *CreateDeviceRequest) GetModel() string { return x.Model }
func (x *CreateDeviceRequest) GetAgentID() string { return x.AgentID }
func (x *CreateDeviceRequest) GetSerialNumber() string { return x.SerialNumber }
func (x *CreateDeviceRequest) GetResolution() string { return x.Resolution }
func (x *CreateDeviceRequest) GetAndroidVersion() string { return x.AndroidVersion }
func (x *CreateDeviceRequest) GetBoundWorkbenches() []WorkbenchType { return x.BoundWorkbenches }

// GetDeviceRequest 获取设备请求
type GetDeviceRequest struct {
	DeviceID string `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
}

func (x *GetDeviceRequest) GetDeviceID() string { return x.DeviceID }

// ListDevicesRequest 列出设备请求
type ListDevicesRequest struct {
	AgentID   string       `protobuf:"bytes,1,opt,name=agent_id,json=agentId,proto3" json:"agent_id,omitempty"`
	Status    DeviceStatus `protobuf:"varint,2,opt,name=status,proto3,enum=vphone.DeviceStatus" json:"status,omitempty"`
	Workbench WorkbenchType `protobuf:"varint,3,opt,name=workbench,proto3,enum=vphone.WorkbenchType" json:"workbench,omitempty"`
	Limit     int32        `protobuf:"varint,4,opt,name=limit,proto3" json:"limit,omitempty"`
	Offset    int32        `protobuf:"varint,5,opt,name=offset,proto3" json:"offset,omitempty"`
}

func (x *ListDevicesRequest) GetAgentID() string { return x.AgentID }
func (x *ListDevicesRequest) GetStatus() DeviceStatus { return x.Status }
func (x *ListDevicesRequest) GetWorkbench() WorkbenchType { return x.Workbench }
func (x *ListDevicesRequest) GetLimit() int32 { return x.Limit }
func (x *ListDevicesRequest) GetOffset() int32 { return x.Offset }

// ListDevicesResponse 列出设备响应
type ListDevicesResponse struct {
	Devices []*Device `protobuf:"bytes,1,rep,name=devices,proto3" json:"devices,omitempty"`
	Total   int32     `protobuf:"varint,2,opt,name=total,proto3" json:"total,omitempty"`
}

func (x *ListDevicesResponse) GetDevices() []*Device { return x.Devices }
func (x *ListDevicesResponse) GetTotal() int32 { return x.Total }

// UpdateDeviceRequest 更新设备请求
type UpdateDeviceRequest struct {
	DeviceID       string `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	Name           string `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	Model          string `protobuf:"bytes,3,opt,name=model,proto3" json:"model,omitempty"`
	AgentID        string `protobuf:"bytes,4,opt,name=agent_id,json=agentId,proto3" json:"agent_id,omitempty"`
	Resolution     string `protobuf:"bytes,5,opt,name=resolution,proto3" json:"resolution,omitempty"`
	AndroidVersion string `protobuf:"bytes,6,opt,name=android_version,json=androidVersion,proto3" json:"android_version,omitempty"`
}

func (x *UpdateDeviceRequest) GetDeviceID() string { return x.DeviceID }
func (x *UpdateDeviceRequest) GetName() string { return x.Name }
func (x *UpdateDeviceRequest) GetModel() string { return x.Model }
func (x *UpdateDeviceRequest) GetAgentID() string { return x.AgentID }
func (x *UpdateDeviceRequest) GetResolution() string { return x.Resolution }
func (x *UpdateDeviceRequest) GetAndroidVersion() string { return x.AndroidVersion }

// DeleteDeviceRequest 删除设备请求
type DeleteDeviceRequest struct {
	DeviceID string `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
}

func (x *DeleteDeviceRequest) GetDeviceID() string { return x.DeviceID }

// UpdateDeviceStatusRequest 更新设备状态请求
type UpdateDeviceStatusRequest struct {
	DeviceID string       `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	Status   DeviceStatus `protobuf:"varint,2,opt,name=status,proto3,enum=vphone.DeviceStatus" json:"status,omitempty"`
}

func (x *UpdateDeviceStatusRequest) GetDeviceID() string { return x.DeviceID }
func (x *UpdateDeviceStatusRequest) GetStatus() DeviceStatus { return x.Status }

// Task 任务
type Task struct {
	ID          string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	DeviceID    string                 `protobuf:"bytes,2,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	WorkbenchID WorkbenchType          `protobuf:"varint,3,opt,name=workbench_id,json=workbenchId,proto3,enum=vphone.WorkbenchType" json:"workbench_id,omitempty"`
	UserID      string                 `protobuf:"bytes,4,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	Type        TaskType               `protobuf:"varint,5,opt,name=type,proto3,enum=vphone.TaskType" json:"type,omitempty"`
	Instruction string                 `protobuf:"bytes,6,opt,name=instruction,proto3" json:"instruction,omitempty"`
	Priority    int32                  `protobuf:"varint,7,opt,name=priority,proto3" json:"priority,omitempty"`
	Status      TaskStatus             `protobuf:"varint,8,opt,name=status,proto3,enum=vphone.TaskStatus" json:"status,omitempty"`
	Result      string                 `protobuf:"bytes,9,opt,name=result,proto3" json:"result,omitempty"`
	Error       string                 `protobuf:"bytes,10,opt,name=error,proto3" json:"error,omitempty"`
	Screenshot  string                 `protobuf:"bytes,11,opt,name=screenshot,proto3" json:"screenshot,omitempty"`
	Timeout     int32                  `protobuf:"varint,12,opt,name=timeout,proto3" json:"timeout,omitempty"`
	CreatedAt   *timestamppb.Timestamp `protobuf:"bytes,13,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	QueuedAt    *timestamppb.Timestamp `protobuf:"bytes,14,opt,name=queued_at,json=queuedAt,proto3" json:"queued_at,omitempty"`
	StartedAt   *timestamppb.Timestamp `protobuf:"bytes,15,opt,name=started_at,json=startedAt,proto3" json:"started_at,omitempty"`
	CompletedAt *timestamppb.Timestamp `protobuf:"bytes,16,opt,name=completed_at,json=completedAt,proto3" json:"completed_at,omitempty"`
}

func (x *Task) GetID() string { return x.ID }
func (x *Task) GetDeviceID() string { return x.DeviceID }
func (x *Task) GetWorkbenchID() WorkbenchType { return x.WorkbenchID }
func (x *Task) GetUserID() string { return x.UserID }
func (x *Task) GetType() TaskType { return x.Type }
func (x *Task) GetInstruction() string { return x.Instruction }
func (x *Task) GetPriority() int32 { return x.Priority }
func (x *Task) GetStatus() TaskStatus { return x.Status }
func (x *Task) GetResult() string { return x.Result }
func (x *Task) GetError() string { return x.Error }
func (x *Task) GetScreenshot() string { return x.Screenshot }
func (x *Task) GetTimeout() int32 { return x.Timeout }
func (x *Task) GetCreatedAt() *timestamppb.Timestamp { return x.CreatedAt }
func (x *Task) GetQueuedAt() *timestamppb.Timestamp { return x.QueuedAt }
func (x *Task) GetStartedAt() *timestamppb.Timestamp { return x.StartedAt }
func (x *Task) GetCompletedAt() *timestamppb.Timestamp { return x.CompletedAt }

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	DeviceID    string        `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	WorkbenchID WorkbenchType `protobuf:"varint,2,opt,name=workbench_id,json=workbenchId,proto3,enum=vphone.WorkbenchType" json:"workbench_id,omitempty"`
	UserID      string        `protobuf:"bytes,3,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	Type        TaskType      `protobuf:"varint,4,opt,name=type,proto3,enum=vphone.TaskType" json:"type,omitempty"`
	Instruction string        `protobuf:"bytes,5,opt,name=instruction,proto3" json:"instruction,omitempty"`
	Timeout     int32         `protobuf:"varint,6,opt,name=timeout,proto3" json:"timeout,omitempty"`
	Priority    int32         `protobuf:"varint,7,opt,name=priority,proto3" json:"priority,omitempty"`
}

func (x *CreateTaskRequest) GetDeviceID() string { return x.DeviceID }
func (x *CreateTaskRequest) GetWorkbenchID() WorkbenchType { return x.WorkbenchID }
func (x *CreateTaskRequest) GetUserID() string { return x.UserID }
func (x *CreateTaskRequest) GetType() TaskType { return x.Type }
func (x *CreateTaskRequest) GetInstruction() string { return x.Instruction }
func (x *CreateTaskRequest) GetTimeout() int32 { return x.Timeout }
func (x *CreateTaskRequest) GetPriority() int32 { return x.Priority }

// GetTaskRequest 获取任务请求
type GetTaskRequest struct {
	TaskID string `protobuf:"bytes,1,opt,name=task_id,json=taskId,proto3" json:"task_id,omitempty"`
}

func (x *GetTaskRequest) GetTaskID() string { return x.TaskID }

// ListTasksRequest 列出任务请求
type ListTasksRequest struct {
	DeviceID    string     `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	WorkbenchID WorkbenchType `protobuf:"varint,2,opt,name=workbench_id,json=workbenchId,proto3,enum=vphone.WorkbenchType" json:"workbench_id,omitempty"`
	UserID      string     `protobuf:"bytes,3,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	Status      TaskStatus `protobuf:"varint,4,opt,name=status,proto3,enum=vphone.TaskStatus" json:"status,omitempty"`
	Limit       int32      `protobuf:"varint,5,opt,name=limit,proto3" json:"limit,omitempty"`
	Offset      int32      `protobuf:"varint,6,opt,name=offset,proto3" json:"offset,omitempty"`
}

func (x *ListTasksRequest) GetDeviceID() string { return x.DeviceID }
func (x *ListTasksRequest) GetWorkbenchID() WorkbenchType { return x.WorkbenchID }
func (x *ListTasksRequest) GetUserID() string { return x.UserID }
func (x *ListTasksRequest) GetStatus() TaskStatus { return x.Status }
func (x *ListTasksRequest) GetLimit() int32 { return x.Limit }
func (x *ListTasksRequest) GetOffset() int32 { return x.Offset }

// ListTasksResponse 列出任务响应
type ListTasksResponse struct {
	Tasks []*Task `protobuf:"bytes,1,rep,name=tasks,proto3" json:"tasks,omitempty"`
	Total int32   `protobuf:"varint,2,opt,name=total,proto3" json:"total,omitempty"`
}

func (x *ListTasksResponse) GetTasks() []*Task { return x.Tasks }
func (x *ListTasksResponse) GetTotal() int32 { return x.Total }

// CancelTaskRequest 取消任务请求
type CancelTaskRequest struct {
	TaskID string `protobuf:"bytes,1,opt,name=task_id,json=taskId,proto3" json:"task_id,omitempty"`
}

func (x *CancelTaskRequest) GetTaskID() string { return x.TaskID }

// GetQueueStatusRequest 获取队列状态请求
type GetQueueStatusRequest struct {
	DeviceID    string        `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	WorkbenchID WorkbenchType `protobuf:"varint,2,opt,name=workbench_id,json=workbenchId,proto3,enum=vphone.WorkbenchType" json:"workbench_id,omitempty"`
}

func (x *GetQueueStatusRequest) GetDeviceID() string { return x.DeviceID }
func (x *GetQueueStatusRequest) GetWorkbenchID() WorkbenchType { return x.WorkbenchID }

// QueueStatus 队列状态
type QueueStatus struct {
	Pending   int32 `protobuf:"varint,1,opt,name=pending,proto3" json:"pending,omitempty"`
	Executing int32 `protobuf:"varint,2,opt,name=executing,proto3" json:"executing,omitempty"`
	Completed int32 `protobuf:"varint,3,opt,name=completed,proto3" json:"completed,omitempty"`
}

func (x *QueueStatus) GetPending() int32 { return x.Pending }
func (x *QueueStatus) GetExecuting() int32 { return x.Executing }
func (x *QueueStatus) GetCompleted() int32 { return x.Completed }

// StreamScreenRequest 屏幕流请求
type StreamScreenRequest struct {
	DeviceID string `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	Quality  string `protobuf:"bytes,2,opt,name=quality,proto3" json:"quality,omitempty"`
	Fps      int32  `protobuf:"varint,3,opt,name=fps,proto3" json:"fps,omitempty"`
}

func (x *StreamScreenRequest) GetDeviceID() string { return x.DeviceID }
func (x *StreamScreenRequest) GetQuality() string { return x.Quality }
func (x *StreamScreenRequest) GetFps() int32 { return x.Fps }

// ScreenFrame 屏幕帧
type ScreenFrame struct {
	Data      []byte `protobuf:"bytes,1,opt,name=data,proto3" json:"data,omitempty"`
	Timestamp int64  `protobuf:"varint,2,opt,name=timestamp,proto3" json:"timestamp,omitempty"`
	Width     int32  `protobuf:"varint,3,opt,name=width,proto3" json:"width,omitempty"`
	Height    int32  `protobuf:"varint,4,opt,name=height,proto3" json:"height,omitempty"`
}

func (x *ScreenFrame) GetData() []byte { return x.Data }
func (x *ScreenFrame) GetTimestamp() int64 { return x.Timestamp }
func (x *ScreenFrame) GetWidth() int32 { return x.Width }
func (x *ScreenFrame) GetHeight() int32 { return x.Height }

// SendInputRequest 发送输入请求
type SendInputRequest struct {
	DeviceID string    `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	Type     InputType `protobuf:"varint,2,opt,name=type,proto3,enum=vphone.InputType" json:"type,omitempty"`
	X        int32     `protobuf:"varint,3,opt,name=x,proto3" json:"x,omitempty"`
	Y        int32     `protobuf:"varint,4,opt,name=y,proto3" json:"y,omitempty"`
	X2       int32     `protobuf:"varint,5,opt,name=x2,proto3" json:"x2,omitempty"`
	Y2       int32     `protobuf:"varint,6,opt,name=y2,proto3" json:"y2,omitempty"`
	Text     string    `protobuf:"bytes,7,opt,name=text,proto3" json:"text,omitempty"`
	Keycode  int32     `protobuf:"varint,8,opt,name=keycode,proto3" json:"keycode,omitempty"`
	Duration int32     `protobuf:"varint,9,opt,name=duration,proto3" json:"duration,omitempty"`
}

func (x *SendInputRequest) GetDeviceID() string { return x.DeviceID }
func (x *SendInputRequest) GetType() InputType { return x.Type }
func (x *SendInputRequest) GetX() int32 { return x.X }
func (x *SendInputRequest) GetY() int32 { return x.Y }
func (x *SendInputRequest) GetX2() int32 { return x.X2 }
func (x *SendInputRequest) GetY2() int32 { return x.Y2 }
func (x *SendInputRequest) GetText() string { return x.Text }
func (x *SendInputRequest) GetKeycode() int32 { return x.Keycode }
func (x *SendInputRequest) GetDuration() int32 { return x.Duration }

// GetDeviceWorkbenchesRequest 获取设备工作台请求
type GetDeviceWorkbenchesRequest struct {
	DeviceID string `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
}

func (x *GetDeviceWorkbenchesRequest) GetDeviceID() string { return x.DeviceID }

// WorkbenchesResponse 工作台响应
type WorkbenchesResponse struct {
	DeviceID         string          `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	BoundWorkbenches []WorkbenchType `protobuf:"varint,2,rep,packed,name=bound_workbenches,json=boundWorkbenches,proto3,enum=vphone.WorkbenchType" json:"bound_workbenches,omitempty"`
	CurrentWorkbench WorkbenchType   `protobuf:"varint,3,opt,name=current_workbench,json=currentWorkbench,proto3,enum=vphone.WorkbenchType" json:"current_workbench,omitempty"`
}

func (x *WorkbenchesResponse) GetDeviceID() string { return x.DeviceID }
func (x *WorkbenchesResponse) GetBoundWorkbenches() []WorkbenchType { return x.BoundWorkbenches }
func (x *WorkbenchesResponse) GetCurrentWorkbench() WorkbenchType { return x.CurrentWorkbench }

// UpdateDeviceWorkbenchesRequest 更新设备工作台请求
type UpdateDeviceWorkbenchesRequest struct {
	DeviceID         string          `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	BoundWorkbenches []WorkbenchType `protobuf:"varint,2,rep,packed,name=bound_workbenches,json=boundWorkbenches,proto3,enum=vphone.WorkbenchType" json:"bound_workbenches,omitempty"`
}

func (x *UpdateDeviceWorkbenchesRequest) GetDeviceID() string { return x.DeviceID }
func (x *UpdateDeviceWorkbenchesRequest) GetBoundWorkbenches() []WorkbenchType { return x.BoundWorkbenches }

// SubscribeEventsRequest 订阅事件请求
type SubscribeEventsRequest struct {
	DeviceID string `protobuf:"bytes,1,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	TaskID   string `protobuf:"bytes,2,opt,name=task_id,json=taskId,proto3" json:"task_id,omitempty"`
}

func (x *SubscribeEventsRequest) GetDeviceID() string { return x.DeviceID }
func (x *SubscribeEventsRequest) GetTaskID() string { return x.TaskID }

// VPhoneEvent VPhone事件
type VPhoneEvent struct {
	ID        string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Type      EventType              `protobuf:"varint,2,opt,name=type,proto3,enum=vphone.EventType" json:"type,omitempty"`
	DeviceID  string                 `protobuf:"bytes,3,opt,name=device_id,json=deviceId,proto3" json:"device_id,omitempty"`
	TaskID    string                 `protobuf:"bytes,4,opt,name=task_id,json=taskId,proto3" json:"task_id,omitempty"`
	AgentID   string                 `protobuf:"bytes,5,opt,name=agent_id,json=agentId,proto3" json:"agent_id,omitempty"`
	Payload   []byte                 `protobuf:"bytes,6,opt,name=payload,proto3" json:"payload,omitempty"`
	Timestamp *timestamppb.Timestamp `protobuf:"bytes,7,opt,name=timestamp,proto3" json:"timestamp,omitempty"`
}

func (x *VPhoneEvent) GetID() string { return x.ID }
func (x *VPhoneEvent) GetType() EventType { return x.Type }
func (x *VPhoneEvent) GetDeviceID() string { return x.DeviceID }
func (x *VPhoneEvent) GetTaskID() string { return x.TaskID }
func (x *VPhoneEvent) GetAgentID() string { return x.AgentID }
func (x *VPhoneEvent) GetPayload() []byte { return x.Payload }
func (x *VPhoneEvent) GetTimestamp() *timestamppb.Timestamp { return x.Timestamp }

var (
	File_vphone_proto = "vphone.proto"
)
