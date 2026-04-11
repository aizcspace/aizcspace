package grpc

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"gaas-platform/backend/api/proto/vphonepb"
	"gaas-platform/backend/internal/vphone/pkg/device"
	"gaas-platform/backend/internal/vphone/pkg/models"
	"gaas-platform/backend/internal/vphone/pkg/scheduler"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

// Server VPhone gRPC服务器实现
type Server struct {
	vphonepb.UnimplementedVPhoneServiceServer

	deviceStore    device.Store
	taskStore      scheduler.TaskStore
	scheduler      *scheduler.Scheduler
	logger         *slog.Logger
	eventSubs      map[string][]chan *vphonepb.VPhoneEvent
	db             *gorm.DB
	js             nats.JetStreamContext
}

// NewServer 创建VPhone gRPC服务器
func NewServer(db *gorm.DB, js nats.JetStreamContext, sched *scheduler.Scheduler, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		deviceStore: nil, // 暂时不使用
		taskStore:   nil, // 暂时不使用
		scheduler:   sched,
		logger:      logger,
		eventSubs:   make(map[string][]chan *vphonepb.VPhoneEvent),
		db:          db,
		js:          js,
	}
}

// ========== 设备管理 ==========

// CreateDevice 创建设备
func (s *Server) CreateDevice(ctx context.Context, req *vphonepb.CreateDeviceRequest) (*vphonepb.Device, error) {
	s.logger.Info("gRPC CreateDevice", "name", req.GetName())

	d := &models.Device{
		ID:             generateDeviceID(),
		Name:           req.GetName(),
		Model:          req.GetModel(),
		AgentID:        req.GetAgentID(),
		Serial:         req.GetSerialNumber(),
		Resolution:     req.GetResolution(),
		AndroidVersion: req.GetAndroidVersion(),
		Status:         models.DeviceStatusOffline,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 转换工作台类型
	for _, wb := range req.GetBoundWorkbenches() {
		d.BoundWorkbenches = append(d.BoundWorkbenches, models.WorkbenchType(workbenchTypeToString(wb)))
	}

	if err := s.deviceStore.Create(ctx, d); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create device: %v", err)
	}

	return s.toProtoDevice(d), nil
}

// GetDevice 获取设备
func (s *Server) GetDevice(ctx context.Context, req *vphonepb.GetDeviceRequest) (*vphonepb.Device, error) {
	d, err := s.deviceStore.GetByID(ctx, req.GetDeviceID())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get device: %v", err)
	}
	if d == nil {
		return nil, status.Errorf(codes.NotFound, "device not found")
	}
	return s.toProtoDevice(d), nil
}

// ListDevices 列出设备
func (s *Server) ListDevices(ctx context.Context, req *vphonepb.ListDevicesRequest) (*vphonepb.ListDevicesResponse, error) {
	filter := &device.ListFilter{
		AgentID: req.GetAgentID(),
		Limit:   int(req.GetLimit()),
		Offset:  int(req.GetOffset()),
	}

	if req.GetStatus() != vphonepb.DeviceStatus_DEVICE_STATUS_UNSPECIFIED {
		filter.Status = models.DeviceStatus(deviceStatusToString(req.GetStatus()))
	}

	devices, err := s.deviceStore.List(ctx, filter)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list devices: %v", err)
	}

	var protoDevices []*vphonepb.Device
	for _, d := range devices {
		protoDevices = append(protoDevices, s.toProtoDevice(&d))
	}

	total, _ := s.deviceStore.Count(ctx, filter)

	return &vphonepb.ListDevicesResponse{
		Devices: protoDevices,
		Total:   int32(total),
	}, nil
}

// UpdateDevice 更新设备
func (s *Server) UpdateDevice(ctx context.Context, req *vphonepb.UpdateDeviceRequest) (*vphonepb.Device, error) {
	d, err := s.deviceStore.GetByID(ctx, req.GetDeviceID())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get device: %v", err)
	}
	if d == nil {
		return nil, status.Errorf(codes.NotFound, "device not found")
	}

	if req.GetName() != "" {
		d.Name = req.GetName()
	}
	if req.GetModel() != "" {
		d.Model = req.GetModel()
	}
	if req.GetAgentID() != "" {
		d.AgentID = req.GetAgentID()
	}
	if req.GetResolution() != "" {
		d.Resolution = req.GetResolution()
	}
	if req.GetAndroidVersion() != "" {
		d.AndroidVersion = req.GetAndroidVersion()
	}
	d.UpdatedAt = time.Now()

	if err := s.deviceStore.Update(ctx, d); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update device: %v", err)
	}

	return s.toProtoDevice(d), nil
}

// DeleteDevice 删除设备
func (s *Server) DeleteDevice(ctx context.Context, req *vphonepb.DeleteDeviceRequest) (*emptypb.Empty, error) {
	if err := s.deviceStore.Delete(ctx, req.GetDeviceID()); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete device: %v", err)
	}
	return &emptypb.Empty{}, nil
}

// UpdateDeviceStatus 更新设备状态
func (s *Server) UpdateDeviceStatus(ctx context.Context, req *vphonepb.UpdateDeviceStatusRequest) (*vphonepb.Device, error) {
	deviceStatus := models.DeviceStatus(deviceStatusToString(req.GetStatus()))
	if err := s.deviceStore.UpdateStatus(ctx, req.GetDeviceID(), deviceStatus); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update device status: %v", err)
	}

	d, err := s.deviceStore.GetByID(ctx, req.GetDeviceID())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get device: %v", err)
	}

	return s.toProtoDevice(d), nil
}

// ========== 任务管理 ==========

// CreateTask 创建任务
func (s *Server) CreateTask(ctx context.Context, req *vphonepb.CreateTaskRequest) (*vphonepb.Task, error) {
	task := &models.Task{
		ID:          generateTaskID(),
		DeviceID:    req.GetDeviceID(),
		WorkbenchID: models.WorkbenchType(workbenchTypeToString(req.GetWorkbenchID())),
		UserID:      req.GetUserID(),
		Type:        models.TaskType(taskTypeToString(req.GetType())),
		Instruction: req.GetInstruction(),
		Timeout:     int(req.GetTimeout()),
		Priority:    int(req.GetPriority()),
		Status:      models.TaskStatusPending,
		CreatedAt:   time.Now(),
	}

	if task.Timeout == 0 {
		task.Timeout = 300 // 默认5分钟
	}

	if err := s.scheduler.SubmitTask(ctx, task); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to submit task: %v", err)
	}

	return s.toProtoTask(task), nil
}

// GetTask 获取任务
func (s *Server) GetTask(ctx context.Context, req *vphonepb.GetTaskRequest) (*vphonepb.Task, error) {
	task, err := s.taskStore.GetByID(ctx, req.GetTaskID())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get task: %v", err)
	}
	if task == nil {
		return nil, status.Errorf(codes.NotFound, "task not found")
	}
	return s.toProtoTask(task), nil
}

// ListTasks 列出任务
func (s *Server) ListTasks(ctx context.Context, req *vphonepb.ListTasksRequest) (*vphonepb.ListTasksResponse, error) {
	filter := &scheduler.TaskListFilter{
		DeviceID: req.GetDeviceID(),
		UserID:   req.GetUserID(),
		Limit:    int(req.GetLimit()),
		Offset:   int(req.GetOffset()),
	}

	if req.GetWorkbenchID() != vphonepb.WorkbenchType_WORKBENCH_TYPE_UNSPECIFIED {
		filter.WorkbenchID = models.WorkbenchType(workbenchTypeToString(req.GetWorkbenchID()))
	}

	if req.GetStatus() != vphonepb.TaskStatus_TASK_STATUS_UNSPECIFIED {
		filter.Status = models.TaskStatus(taskStatusToString(req.GetStatus()))
	}

	tasks, err := s.taskStore.List(ctx, filter)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list tasks: %v", err)
	}

	var protoTasks []*vphonepb.Task
	for _, t := range tasks {
		protoTasks = append(protoTasks, s.toProtoTask(&t))
	}

	return &vphonepb.ListTasksResponse{
		Tasks: protoTasks,
		Total: int32(len(protoTasks)),
	}, nil
}

// CancelTask 取消任务
func (s *Server) CancelTask(ctx context.Context, req *vphonepb.CancelTaskRequest) (*vphonepb.Task, error) {
	task, err := s.taskStore.GetByID(ctx, req.GetTaskID())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get task: %v", err)
	}
	if task == nil {
		return nil, status.Errorf(codes.NotFound, "task not found")
	}

	if task.Status != models.TaskStatusPending && task.Status != models.TaskStatusQueued {
		return nil, status.Errorf(codes.FailedPrecondition, "can only cancel pending or queued tasks")
	}

	now := time.Now()
	task.Status = models.TaskStatusCancelled
	task.CompletedAt = &now

	if err := s.taskStore.Update(ctx, task); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to cancel task: %v", err)
	}

	return s.toProtoTask(task), nil
}

// GetQueueStatus 获取队列状态
func (s *Server) GetQueueStatus(ctx context.Context, req *vphonepb.GetQueueStatusRequest) (*vphonepb.QueueStatus, error) {
	workbench := models.WorkbenchType(workbenchTypeToString(req.GetWorkbenchID()))
	if req.GetWorkbenchID() == vphonepb.WorkbenchType_WORKBENCH_TYPE_UNSPECIFIED {
		workbench = models.WorkbenchTypeDev
	}

	queueStatus, err := s.scheduler.GetQueueStatus(ctx, req.GetDeviceID(), workbench)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get queue status: %v", err)
	}

	return &vphonepb.QueueStatus{
		Pending:   int32(queueStatus.Pending),
		Executing: int32(queueStatus.Executing),
		Completed: int32(queueStatus.Completed),
	}, nil
}

// ========== 屏幕流 ==========

// StreamScreen 屏幕流（模拟实现）
func (s *Server) StreamScreen(req *vphonepb.StreamScreenRequest, stream vphonepb.VPhoneService_StreamScreenServer) error {
	// 这是一个模拟实现，实际应该连接到VPhone Agent获取屏幕流
	s.logger.Info("StreamScreen started", "device_id", req.GetDeviceID())

	ticker := time.NewTicker(100 * time.Millisecond) // 10 FPS
	defer ticker.Stop()

	frameCount := 0
	for {
		select {
		case <-stream.Context().Done():
			s.logger.Info("StreamScreen stopped", "device_id", req.GetDeviceID(), "frames", frameCount)
			return nil
		case <-ticker.C:
			// 模拟发送屏幕帧
			frame := &vphonepb.ScreenFrame{
				Data:      []byte("mock_frame_data"),
				Timestamp: time.Now().Unix(),
				Width:     1080,
				Height:    1920,
			}
			if err := stream.Send(frame); err != nil {
				s.logger.Error("Failed to send frame", "error", err)
				return err
			}
			frameCount++
		}
	}
}

// SendInput 发送输入
func (s *Server) SendInput(ctx context.Context, req *vphonepb.SendInputRequest) (*emptypb.Empty, error) {
	s.logger.Info("SendInput", "device_id", req.GetDeviceID(), "type", req.GetType())
	// 实际实现应该通过NATS发送到VPhone Agent执行
	return &emptypb.Empty{}, nil
}

// ========== 工作台管理 ==========

// GetDeviceWorkbenches 获取设备工作台
func (s *Server) GetDeviceWorkbenches(ctx context.Context, req *vphonepb.GetDeviceWorkbenchesRequest) (*vphonepb.WorkbenchesResponse, error) {
	d, err := s.deviceStore.GetByID(ctx, req.GetDeviceID())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get device: %v", err)
	}
	if d == nil {
		return nil, status.Errorf(codes.NotFound, "device not found")
	}

	var boundWbs []vphonepb.WorkbenchType
	for _, wb := range d.BoundWorkbenches {
		boundWbs = append(boundWbs, workbenchTypeToProto(wb))
	}

	return &vphonepb.WorkbenchesResponse{
		DeviceID:         d.ID,
		BoundWorkbenches: boundWbs,
		CurrentWorkbench: workbenchTypeToProto(*d.CurrentWorkbench),
	}, nil
}

// UpdateDeviceWorkbenches 更新设备工作台
func (s *Server) UpdateDeviceWorkbenches(ctx context.Context, req *vphonepb.UpdateDeviceWorkbenchesRequest) (*vphonepb.Device, error) {
	d, err := s.deviceStore.GetByID(ctx, req.GetDeviceID())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get device: %v", err)
	}
	if d == nil {
		return nil, status.Errorf(codes.NotFound, "device not found")
	}

	var boundWbs []models.WorkbenchType
	for _, wb := range req.GetBoundWorkbenches() {
		boundWbs = append(boundWbs, models.WorkbenchType(workbenchTypeToString(wb)))
	}
	d.BoundWorkbenches = boundWbs
	d.UpdatedAt = time.Now()

	if err := s.deviceStore.Update(ctx, d); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update device: %v", err)
	}

	return s.toProtoDevice(d), nil
}

// ========== 事件订阅 ==========

// SubscribeEvents 订阅事件（模拟实现）
func (s *Server) SubscribeEvents(req *vphonepb.SubscribeEventsRequest, stream vphonepb.VPhoneService_SubscribeEventsServer) error {
	s.logger.Info("SubscribeEvents started", "device_id", req.GetDeviceID())

	// 创建事件通道
	eventCh := make(chan *vphonepb.VPhoneEvent, 100)
	defer close(eventCh)

	// 模拟发送事件
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stream.Context().Done():
			s.logger.Info("SubscribeEvents stopped")
			return nil
		case event := <-eventCh:
			if err := stream.Send(event); err != nil {
				return err
			}
		case <-ticker.C:
			// 发送心跳事件
			event := &vphonepb.VPhoneEvent{
				ID:        generateEventID(),
				Type:      vphonepb.EventType_EVENT_TYPE_DEVICE_STATUS_CHANGED,
				DeviceID:  req.GetDeviceID(),
				Timestamp: timestamppb.Now(),
			}
			if err := stream.Send(event); err != nil {
				return err
			}
		}
	}
}

// ========== 辅助方法 ==========

func (s *Server) toProtoDevice(d *models.Device) *vphonepb.Device {
	var boundWbs []vphonepb.WorkbenchType
	for _, wb := range d.BoundWorkbenches {
		boundWbs = append(boundWbs, workbenchTypeToProto(wb))
	}

	protoDevice := &vphonepb.Device{
		ID:               d.ID,
		Name:             d.Name,
		Serial:           d.Serial,
		AgentID:          d.AgentID,
		Status:           deviceStatusToProto(d.Status),
		Model:            d.Model,
		AndroidVersion:   d.AndroidVersion,
		Resolution:       d.Resolution,
		AdbHost:          d.AdbHost,
		AdbPort:          int32(d.AdbPort),
		BoundWorkbenches: boundWbs,
		CurrentUserID:    "",
		CurrentTaskID:    "",
		CreatedAt:        timestamppb.New(d.CreatedAt),
		UpdatedAt:        timestamppb.New(d.UpdatedAt),
	}

	if d.CurrentWorkbench != nil {
		protoDevice.CurrentWorkbench = workbenchTypeToProto(*d.CurrentWorkbench)
	}
	if d.CurrentUserID != nil {
		protoDevice.CurrentUserID = *d.CurrentUserID
	}
	if d.CurrentTaskID != nil {
		protoDevice.CurrentTaskID = *d.CurrentTaskID
	}

	return protoDevice
}

func (s *Server) toProtoTask(t *models.Task) *vphonepb.Task {
	protoTask := &vphonepb.Task{
		ID:          t.ID,
		DeviceID:    t.DeviceID,
		WorkbenchID: workbenchTypeToProto(t.WorkbenchID),
		UserID:      t.UserID,
		Type:        taskTypeToProto(t.Type),
		Instruction: t.Instruction,
		Priority:    int32(t.Priority),
		Status:      taskStatusToProto(t.Status),
		Timeout:     int32(t.Timeout),
		CreatedAt:   timestamppb.New(t.CreatedAt),
	}

	if t.Result != nil {
		protoTask.Result = *t.Result
	}
	if t.Error != nil {
		protoTask.Error = *t.Error
	}
	if t.Screenshot != nil {
		protoTask.Screenshot = *t.Screenshot
	}
	if t.QueuedAt != nil {
		protoTask.QueuedAt = timestamppb.New(*t.QueuedAt)
	}
	if t.StartedAt != nil {
		protoTask.StartedAt = timestamppb.New(*t.StartedAt)
	}
	if t.CompletedAt != nil {
		protoTask.CompletedAt = timestamppb.New(*t.CompletedAt)
	}

	return protoTask
}

func generateDeviceID() string {
	return fmt.Sprintf("dev_%d", time.Now().UnixNano())
}

func generateTaskID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}

func generateEventID() string {
	return fmt.Sprintf("evt_%d", time.Now().UnixNano())
}

// workbenchTypeToProto 将 models.WorkbenchType 转换为 vphonepb.WorkbenchType
func workbenchTypeToProto(wb models.WorkbenchType) vphonepb.WorkbenchType {
	switch wb {
	case models.WorkbenchTypeDev:
		return vphonepb.WorkbenchType_WORKBENCH_TYPE_DEV
	case models.WorkbenchTypeVideo:
		return vphonepb.WorkbenchType_WORKBENCH_TYPE_VIDEO
	case models.WorkbenchTypeQuant:
		return vphonepb.WorkbenchType_WORKBENCH_TYPE_QUANT
	case models.WorkbenchTypeEcommerce:
		return vphonepb.WorkbenchType_WORKBENCH_TYPE_ECOMMERCE
	default:
		return vphonepb.WorkbenchType_WORKBENCH_TYPE_UNSPECIFIED
	}
}

// deviceStatusToProto 将 models.DeviceStatus 转换为 vphonepb.DeviceStatus  
func deviceStatusToProto(s models.DeviceStatus) vphonepb.DeviceStatus {
	switch s {
	case models.DeviceStatusOnline:
		return vphonepb.DeviceStatus_DEVICE_STATUS_ONLINE
	case models.DeviceStatusOffline:
		return vphonepb.DeviceStatus_DEVICE_STATUS_OFFLINE
	case models.DeviceStatusBusy:
		return vphonepb.DeviceStatus_DEVICE_STATUS_BUSY
	case models.DeviceStatusIdle:
		return vphonepb.DeviceStatus_DEVICE_STATUS_IDLE
	case models.DeviceStatusError:
		return vphonepb.DeviceStatus_DEVICE_STATUS_ERROR
	default:
		return vphonepb.DeviceStatus_DEVICE_STATUS_UNSPECIFIED
	}
}

// taskStatusToProto 将 models.TaskStatus 转换为 vphonepb.TaskStatus
func taskStatusToProto(s models.TaskStatus) vphonepb.TaskStatus {
	switch s {
	case models.TaskStatusPending:
		return vphonepb.TaskStatus_TASK_STATUS_PENDING
	case models.TaskStatusQueued:
		return vphonepb.TaskStatus_TASK_STATUS_QUEUED
	case models.TaskStatusExecuting:
		return vphonepb.TaskStatus_TASK_STATUS_EXECUTING
	case models.TaskStatusCompleted:
		return vphonepb.TaskStatus_TASK_STATUS_COMPLETED
	case models.TaskStatusFailed:
		return vphonepb.TaskStatus_TASK_STATUS_FAILED
	case models.TaskStatusCancelled:
		return vphonepb.TaskStatus_TASK_STATUS_CANCELLED
	default:
		return vphonepb.TaskStatus_TASK_STATUS_UNSPECIFIED
	}
}

// taskTypeToProto 将 models.TaskType 转换为 vphonepb.TaskType
func taskTypeToProto(t models.TaskType) vphonepb.TaskType {
	switch t {
	case models.TaskTypeAutoGLM:
		return vphonepb.TaskType_TASK_TYPE_AUTO_GLM
	case models.TaskTypeControl:
		return vphonepb.TaskType_TASK_TYPE_CONTROL
	default:
		return vphonepb.TaskType_TASK_TYPE_UNSPECIFIED
	}
}



// 类型转换辅助函数
func workbenchTypeToString(wb vphonepb.WorkbenchType) string {
	switch wb {
	case vphonepb.WorkbenchType_WORKBENCH_TYPE_DEV:
		return "dev"
	case vphonepb.WorkbenchType_WORKBENCH_TYPE_VIDEO:
		return "video"
	case vphonepb.WorkbenchType_WORKBENCH_TYPE_QUANT:
		return "quant"
	case vphonepb.WorkbenchType_WORKBENCH_TYPE_ECOMMERCE:
		return "ecommerce"
	default:
		return ""
	}
}

func deviceStatusToString(s vphonepb.DeviceStatus) string {
	switch s {
	case vphonepb.DeviceStatus_DEVICE_STATUS_ONLINE:
		return "online"
	case vphonepb.DeviceStatus_DEVICE_STATUS_OFFLINE:
		return "offline"
	case vphonepb.DeviceStatus_DEVICE_STATUS_BUSY:
		return "busy"
	case vphonepb.DeviceStatus_DEVICE_STATUS_IDLE:
		return "idle"
	case vphonepb.DeviceStatus_DEVICE_STATUS_ERROR:
		return "error"
	default:
		return ""
	}
}

func taskStatusToString(s vphonepb.TaskStatus) string {
	switch s {
	case vphonepb.TaskStatus_TASK_STATUS_PENDING:
		return "pending"
	case vphonepb.TaskStatus_TASK_STATUS_QUEUED:
		return "queued"
	case vphonepb.TaskStatus_TASK_STATUS_EXECUTING:
		return "executing"
	case vphonepb.TaskStatus_TASK_STATUS_COMPLETED:
		return "completed"
	case vphonepb.TaskStatus_TASK_STATUS_FAILED:
		return "failed"
	case vphonepb.TaskStatus_TASK_STATUS_CANCELLED:
		return "cancelled"
	default:
		return ""
	}
}

func taskTypeToString(t vphonepb.TaskType) string {
	switch t {
	case vphonepb.TaskType_TASK_TYPE_AUTO_GLM:
		return "autoglm"
	case vphonepb.TaskType_TASK_TYPE_CONTROL:
		return "control"
	default:
		return ""
	}
}

// ========== HTTP Handler 方法 ==========

// ListDevicesHandler HTTP GET /api/v1/vphone/devices
func (s *Server) ListDevicesHandler(c *gin.Context) {
	ctx := c.Request.Context()

	req := &vphonepb.ListDevicesRequest{
		AgentID: c.Query("agent_id"),
		Limit:   100,
		Offset:  0,
	}

	resp, err := s.ListDevices(ctx, req)
	if err != nil {
		s.logger.Error("ListDevices failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// CreateDeviceHandler HTTP POST /api/v1/vphone/devices
func (s *Server) CreateDeviceHandler(c *gin.Context) {
	ctx := c.Request.Context()

	var req vphonepb.CreateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := s.CreateDevice(ctx, &req)
	if err != nil {
		s.logger.Error("CreateDevice failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// GetDeviceHandler HTTP GET /api/v1/vphone/devices/:id
func (s *Server) GetDeviceHandler(c *gin.Context) {
	ctx := c.Request.Context()
	deviceID := c.Param("id")

	req := &vphonepb.GetDeviceRequest{DeviceID: deviceID}
	resp, err := s.GetDevice(ctx, req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
			return
		}
		s.logger.Error("GetDevice failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// UpdateDeviceHandler HTTP PUT /api/v1/vphone/devices/:id
func (s *Server) UpdateDeviceHandler(c *gin.Context) {
	ctx := c.Request.Context()
	deviceID := c.Param("id")

	var req vphonepb.UpdateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.DeviceID = deviceID

	resp, err := s.UpdateDevice(ctx, &req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
			return
		}
		s.logger.Error("UpdateDevice failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// DeleteDeviceHandler HTTP DELETE /api/v1/vphone/devices/:id
func (s *Server) DeleteDeviceHandler(c *gin.Context) {
	ctx := c.Request.Context()
	deviceID := c.Param("id")

	req := &vphonepb.DeleteDeviceRequest{DeviceID: deviceID}
	_, err := s.DeleteDevice(ctx, req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
			return
		}
		s.logger.Error("DeleteDevice failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// UpdateDeviceStatusHandler HTTP PATCH /api/v1/vphone/devices/:id/status
func (s *Server) UpdateDeviceStatusHandler(c *gin.Context) {
	ctx := c.Request.Context()
	deviceID := c.Param("id")

	var req vphonepb.UpdateDeviceStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.DeviceID = deviceID

	resp, err := s.UpdateDeviceStatus(ctx, &req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
			return
		}
		s.logger.Error("UpdateDeviceStatus failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetDeviceWorkbenchesHandler HTTP GET /api/v1/vphone/devices/:id/workbenches
func (s *Server) GetDeviceWorkbenchesHandler(c *gin.Context) {
	ctx := c.Request.Context()
	deviceID := c.Param("id")

	req := &vphonepb.GetDeviceWorkbenchesRequest{DeviceID: deviceID}
	resp, err := s.GetDeviceWorkbenches(ctx, req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
			return
		}
		s.logger.Error("GetDeviceWorkbenches failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// UpdateDeviceWorkbenchesHandler HTTP PUT /api/v1/vphone/devices/:id/workbenches
func (s *Server) UpdateDeviceWorkbenchesHandler(c *gin.Context) {
	ctx := c.Request.Context()
	deviceID := c.Param("id")

	var req vphonepb.UpdateDeviceWorkbenchesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.DeviceID = deviceID

	resp, err := s.UpdateDeviceWorkbenches(ctx, &req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
			return
		}
		s.logger.Error("UpdateDeviceWorkbenches failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ListTasksHandler HTTP GET /api/v1/vphone/tasks
func (s *Server) ListTasksHandler(c *gin.Context) {
	ctx := c.Request.Context()

	req := &vphonepb.ListTasksRequest{
		DeviceID: c.Query("device_id"),
		UserID:   c.Query("user_id"),
		Limit:    100,
		Offset:   0,
	}

	resp, err := s.ListTasks(ctx, req)
	if err != nil {
		s.logger.Error("ListTasks failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// CreateTaskHandler HTTP POST /api/v1/vphone/tasks
func (s *Server) CreateTaskHandler(c *gin.Context) {
	ctx := c.Request.Context()

	var req vphonepb.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := s.CreateTask(ctx, &req)
	if err != nil {
		s.logger.Error("CreateTask failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// GetTaskHandler HTTP GET /api/v1/vphone/tasks/:id
func (s *Server) GetTaskHandler(c *gin.Context) {
	ctx := c.Request.Context()
	taskID := c.Param("id")

	req := &vphonepb.GetTaskRequest{TaskID: taskID}
	resp, err := s.GetTask(ctx, req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		s.logger.Error("GetTask failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// CancelTaskHandler HTTP PATCH /api/v1/vphone/tasks/:id/cancel
func (s *Server) CancelTaskHandler(c *gin.Context) {
	ctx := c.Request.Context()
	taskID := c.Param("id")

	req := &vphonepb.CancelTaskRequest{TaskID: taskID}
	resp, err := s.CancelTask(ctx, req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		if status.Code(err) == codes.FailedPrecondition {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		s.logger.Error("CancelTask failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetQueueStatusHandler HTTP GET /api/v1/vphone/queue/status
func (s *Server) GetQueueStatusHandler(c *gin.Context) {
	ctx := c.Request.Context()

	req := &vphonepb.GetQueueStatusRequest{
		DeviceID: c.Query("device_id"),
	}

	resp, err := s.GetQueueStatus(ctx, req)
	if err != nil {
		s.logger.Error("GetQueueStatus failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// StreamScreenHandler HTTP WebSocket /api/v1/vphone/devices/:id/stream
func (s *Server) StreamScreenHandler(c *gin.Context) {
	deviceID := c.Param("id")

	// 升级 WebSocket 连接
	// 实际实现需要使用 gorilla/websocket 或其他 WebSocket 库
	s.logger.Info("StreamScreen WebSocket request", "device_id", deviceID)

	c.JSON(http.StatusNotImplemented, gin.H{"error": "WebSocket streaming not yet implemented"})
}

// SendInputHandler HTTP POST /api/v1/vphone/devices/:id/input
func (s *Server) SendInputHandler(c *gin.Context) {
	ctx := c.Request.Context()
	deviceID := c.Param("id")

	var req vphonepb.SendInputRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.DeviceID = deviceID

	_, err := s.SendInput(ctx, &req)
	if err != nil {
		s.logger.Error("SendInput failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
