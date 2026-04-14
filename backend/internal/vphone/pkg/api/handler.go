package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"gaas-platform/backend/internal/vphone/pkg/device"
	"gaas-platform/backend/internal/vphone/pkg/models"
	"gaas-platform/backend/internal/vphone/pkg/scheduler"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// Handler HTTP请求处理器
type Handler struct {
	gateway *Gateway
	logger  *slog.Logger
}

// NewHandler 创建处理器
func NewHandler(gateway *Gateway, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		gateway: gateway,
		logger:  logger,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(router *mux.Router) {
	// 设备管理
	router.HandleFunc("/api/v1/devices", h.ListDevices).Methods("GET")
	router.HandleFunc("/api/v1/devices", h.CreateDevice).Methods("POST")
	router.HandleFunc("/api/v1/devices/{id}", h.GetDevice).Methods("GET")
	router.HandleFunc("/api/v1/devices/{id}", h.UpdateDevice).Methods("PUT")
	router.HandleFunc("/api/v1/devices/{id}", h.DeleteDevice).Methods("DELETE")
	router.HandleFunc("/api/v1/devices/{id}/status", h.UpdateDeviceStatus).Methods("PUT")
	router.HandleFunc("/api/v1/devices/{id}/workbenches", h.GetDeviceWorkbenches).Methods("GET")
	router.HandleFunc("/api/v1/devices/{id}/workbenches", h.UpdateDeviceWorkbenches).Methods("PUT")

	// 任务管理
	router.HandleFunc("/api/v1/tasks", h.ListTasks).Methods("GET")
	router.HandleFunc("/api/v1/tasks", h.CreateTask).Methods("POST")
	router.HandleFunc("/api/v1/tasks/{id}", h.GetTask).Methods("GET")
	router.HandleFunc("/api/v1/tasks/{id}/cancel", h.CancelTask).Methods("POST")
	router.HandleFunc("/api/v1/devices/{id}/queue", h.GetDeviceQueue).Methods("GET")

	// 用户设置
	router.HandleFunc("/api/v1/users/{userId}/settings", h.GetUserSettings).Methods("GET")
	router.HandleFunc("/api/v1/users/{userId}/settings", h.UpdateUserSettings).Methods("PUT")

	// 屏幕流 (WebSocket)
	router.HandleFunc("/ws/v1/devices/{id}/screen", h.HandleScreenStream)

	// 健康检查
	router.HandleFunc("/health", h.HealthCheck).Methods("GET")
}

// DeviceListResponse 设备列表响应
type DeviceListResponse struct {
	Devices []models.Device `json:"devices"`
	Total   int             `json:"total"`
}

// ListDevices 获取设备列表
func (h *Handler) ListDevices(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// 解析查询参数
	filter := &device.ListFilter{}

	if agentID := r.URL.Query().Get("agent_id"); agentID != "" {
		filter.AgentID = agentID
	}
	if status := r.URL.Query().Get("status"); status != "" {
		filter.Status = models.DeviceStatus(status)
	}
	if workbench := r.URL.Query().Get("workbench"); workbench != "" {
		filter.Workbench = models.WorkbenchType(workbench)
	}
	if limit := r.URL.Query().Get("limit"); limit != "" {
		filter.Limit, _ = strconv.Atoi(limit)
	}
	if offset := r.URL.Query().Get("offset"); offset != "" {
		filter.Offset, _ = strconv.Atoi(offset)
	}

	devices, err := h.gateway.DeviceStore.List(ctx, filter)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to list devices", err)
		return
	}

	total, _ := h.gateway.DeviceStore.Count(ctx, filter)

	h.respondJSON(w, http.StatusOK, DeviceListResponse{
		Devices: devices,
		Total:   total,
	})
}

// CreateDeviceRequest 创建设备请求
type CreateDeviceRequest struct {
	Name           string                  `json:"name"`
	Model          string                  `json:"model"`
	AgentID        string                  `json:"agent_id"`
	SerialNumber   string                  `json:"serial_number"`
	Resolution     string                  `json:"resolution"`
	AndroidVersion string                  `json:"android_version"`
	BoundWorkbenches []models.WorkbenchType `json:"bound_workbenches,omitempty"`
}

// CreateDevice 创建设备
func (h *Handler) CreateDevice(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// 验证必填字段
	if req.Name == "" || req.SerialNumber == "" {
		h.respondError(w, http.StatusBadRequest, "Name and serial_number are required", nil)
		return
	}

	// 创建设备
	d := &models.Device{
		ID:             generateDeviceID(),
		Name:           req.Name,
		Model:          req.Model,
		Status:         models.DeviceStatusOffline,
		AgentID:        req.AgentID,
		Serial:         req.SerialNumber,
		Resolution:     req.Resolution,
		AndroidVersion: req.AndroidVersion,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 设置绑定的工作台
	if len(req.BoundWorkbenches) > 0 {
		d.BoundWorkbenches = req.BoundWorkbenches
	} else {
		// 默认绑定所有工作台
		d.BoundWorkbenches = []models.WorkbenchType{
			models.WorkbenchTypeDev,
			models.WorkbenchTypeVideo,
			models.WorkbenchTypeQuant,
			models.WorkbenchTypeEcommerce,
		}
	}

	if err := h.gateway.DeviceStore.Create(ctx, d); err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to create device", err)
		return
	}

	h.logger.Info("Device created", "device_id", d.ID, "name", d.Name)
	h.respondJSON(w, http.StatusCreated, d)
}

// GetDevice 获取设备详情
func (h *Handler) GetDevice(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	deviceID := vars["id"]

	d, err := h.gateway.DeviceStore.GetByID(ctx, deviceID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to get device", err)
		return
	}

	if d == nil {
		h.respondError(w, http.StatusNotFound, "Device not found", nil)
		return
	}

	h.respondJSON(w, http.StatusOK, d)
}

// UpdateDeviceRequest 更新设备请求
type UpdateDeviceRequest struct {
	Name           string   `json:"name,omitempty"`
	Model          string   `json:"model,omitempty"`
	AgentID        string   `json:"agent_id,omitempty"`
	Resolution     string   `json:"resolution,omitempty"`
	AndroidVersion string   `json:"android_version,omitempty"`
}

// UpdateDevice 更新设备
func (h *Handler) UpdateDevice(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	deviceID := vars["id"]

	d, err := h.gateway.DeviceStore.GetByID(ctx, deviceID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to get device", err)
		return
	}

	if d == nil {
		h.respondError(w, http.StatusNotFound, "Device not found", nil)
		return
	}

	var req UpdateDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// 更新字段
	if req.Name != "" {
		d.Name = req.Name
	}
	if req.Model != "" {
		d.Model = req.Model
	}
	if req.AgentID != "" {
		d.AgentID = req.AgentID
	}
	if req.Resolution != "" {
		d.Resolution = req.Resolution
	}
	if req.AndroidVersion != "" {
		d.AndroidVersion = req.AndroidVersion
	}

	d.UpdatedAt = time.Now()

	if err := h.gateway.DeviceStore.Update(ctx, d); err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to update device", err)
		return
	}

	h.logger.Info("Device updated", "device_id", d.ID)
	h.respondJSON(w, http.StatusOK, d)
}

// DeleteDevice 删除设备
func (h *Handler) DeleteDevice(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	deviceID := vars["id"]

	if err := h.gateway.DeviceStore.Delete(ctx, deviceID); err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to delete device", err)
		return
	}

	h.logger.Info("Device deleted", "device_id", deviceID)
	h.respondJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// UpdateDeviceStatusRequest 更新设备状态请求
type UpdateDeviceStatusRequest struct {
	Status models.DeviceStatus `json:"status"`
}

// UpdateDeviceStatus 更新设备状态
func (h *Handler) UpdateDeviceStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	deviceID := vars["id"]

	var req UpdateDeviceStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := h.gateway.DeviceStore.UpdateStatus(ctx, deviceID, req.Status); err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to update device status", err)
		return
	}

	// 发布设备状态变更事件
	event := &models.Event{
		ID:        generateEventID(),
		Type:      models.EventTypeDeviceStatusChanged,
		DeviceID:  deviceID,
		Timestamp: time.Now(),
		Payload:   mustMarshal(map[string]interface{}{"status": req.Status}),
	}
	h.gateway.Bus.Publish(ctx, fmt.Sprintf("vphone.device.%s.status_changed", deviceID), event)

	h.logger.Info("Device status updated", "device_id", deviceID, "status", req.Status)
	h.respondJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

// GetDeviceWorkbenches 获取设备绑定的工作台
func (h *Handler) GetDeviceWorkbenches(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	deviceID := vars["id"]

	d, err := h.gateway.DeviceStore.GetByID(ctx, deviceID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to get device", err)
		return
	}

	if d == nil {
		h.respondError(w, http.StatusNotFound, "Device not found", nil)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"device_id":         deviceID,
		"bound_workbenches": d.BoundWorkbenches,
		"current_workbench": d.CurrentWorkbench,
	})
}

// UpdateDeviceWorkbenchesRequest 更新设备工作台绑定请求
type UpdateDeviceWorkbenchesRequest struct {
	BoundWorkbenches []models.WorkbenchType `json:"bound_workbenches"`
}

// UpdateDeviceWorkbenches 更新设备工作台绑定
func (h *Handler) UpdateDeviceWorkbenches(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	deviceID := vars["id"]

	d, err := h.gateway.DeviceStore.GetByID(ctx, deviceID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to get device", err)
		return
	}

	if d == nil {
		h.respondError(w, http.StatusNotFound, "Device not found", nil)
		return
	}

	var req UpdateDeviceWorkbenchesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	d.BoundWorkbenches = req.BoundWorkbenches
	d.UpdatedAt = time.Now()

	if err := h.gateway.DeviceStore.Update(ctx, d); err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to update device", err)
		return
	}

	h.logger.Info("Device workbenches updated", "device_id", deviceID, "workbenches", req.BoundWorkbenches)
	h.respondJSON(w, http.StatusOK, d)
}

// TaskListResponse 任务列表响应
type TaskListResponse struct {
	Tasks []models.Task `json:"tasks"`
	Total int           `json:"total"`
}

// ListTasks 获取任务列表
func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	filter := &scheduler.TaskListFilter{}

	if deviceID := r.URL.Query().Get("device_id"); deviceID != "" {
		filter.DeviceID = deviceID
	}
	if workbench := r.URL.Query().Get("workbench"); workbench != "" {
		filter.WorkbenchID = models.WorkbenchType(workbench)
	}
	if userID := r.URL.Query().Get("user_id"); userID != "" {
		filter.UserID = userID
	}
	if status := r.URL.Query().Get("status"); status != "" {
		filter.Status = models.TaskStatus(status)
	}
	if limit := r.URL.Query().Get("limit"); limit != "" {
		filter.Limit, _ = strconv.Atoi(limit)
	}
	if offset := r.URL.Query().Get("offset"); offset != "" {
		filter.Offset, _ = strconv.Atoi(offset)
	}

	tasks, err := h.gateway.TaskStore.List(ctx, filter)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to list tasks", err)
		return
	}

	h.respondJSON(w, http.StatusOK, TaskListResponse{
		Tasks: tasks,
		Total: len(tasks),
	})
}

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	DeviceID    string                `json:"device_id"`
	WorkbenchID models.WorkbenchType  `json:"workbench_id"`
	UserID      string                `json:"user_id"`
	Type        models.TaskType       `json:"type"`
	Instruction string                `json:"instruction"`
	Timeout     int                   `json:"timeout,omitempty"`
	Priority    int                   `json:"priority,omitempty"`
}

// CreateTask 创建任务
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// 验证必填字段
	if req.DeviceID == "" || req.UserID == "" || req.Instruction == "" {
		h.respondError(w, http.StatusBadRequest, "device_id, user_id and instruction are required", nil)
		return
	}

	// 获取用户设置以确定默认超时
	settings, _ := h.gateway.SettingsStore.GetByUserID(ctx, req.UserID)
	defaultTimeout := 300 // 5分钟默认
	if settings != nil {
		if timeout, ok := settings.Execution.WorkbenchTimeouts[string(req.WorkbenchID)]; ok {
			defaultTimeout = timeout
		}
	}

	if req.Timeout == 0 {
		req.Timeout = defaultTimeout
	}

	// 创建任务
	task := &models.Task{
		ID:          generateTaskID(),
		DeviceID:    req.DeviceID,
		WorkbenchID: req.WorkbenchID,
		UserID:      req.UserID,
		Type:        req.Type,
		Instruction: req.Instruction,
		Status:      models.TaskStatusPending,
		Timeout:     req.Timeout,
		Priority:    req.Priority,
		CreatedAt:   time.Now(),
	}

	// 提交任务到调度器
	if err := h.gateway.Scheduler.SubmitTask(ctx, task); err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to submit task", err)
		return
	}

	h.logger.Info("Task created", "task_id", task.ID, "device_id", task.DeviceID, "workbench", task.WorkbenchID)
	h.respondJSON(w, http.StatusCreated, task)
}

// GetTask 获取任务详情
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	taskID := vars["id"]

	task, err := h.gateway.TaskStore.GetByID(ctx, taskID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to get task", err)
		return
	}

	if task == nil {
		h.respondError(w, http.StatusNotFound, "Task not found", nil)
		return
	}

	h.respondJSON(w, http.StatusOK, task)
}

// CancelTask 取消任务
func (h *Handler) CancelTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	taskID := vars["id"]

	task, err := h.gateway.TaskStore.GetByID(ctx, taskID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to get task", err)
		return
	}

	if task == nil {
		h.respondError(w, http.StatusNotFound, "Task not found", nil)
		return
	}

	// 只能取消待执行或排队中的任务
	if task.Status != models.TaskStatusPending && task.Status != models.TaskStatusQueued {
		h.respondError(w, http.StatusBadRequest, "Can only cancel pending or queued tasks", nil)
		return
	}

	now := time.Now()
	task.Status = models.TaskStatusCancelled
	task.CompletedAt = &now

	if err := h.gateway.TaskStore.Update(ctx, task); err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to cancel task", err)
		return
	}

	// 发布任务取消事件
	event := &models.Event{
		ID:        generateEventID(),
		Type:      models.EventTypeTaskCancelled,
		TaskID:    taskID,
		DeviceID:  task.DeviceID,
		Timestamp: time.Now(),
		Payload:   mustMarshal(map[string]interface{}{"reason": "user_cancelled"}),
	}
	h.gateway.Bus.Publish(ctx, fmt.Sprintf("vphone.task.%s.cancelled", taskID), event)

	h.logger.Info("Task cancelled", "task_id", taskID)
	h.respondJSON(w, http.StatusOK, task)
}

// GetDeviceQueue 获取设备任务队列状态
func (h *Handler) GetDeviceQueue(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	deviceID := vars["id"]

	workbench := r.URL.Query().Get("workbench")
	if workbench == "" {
		workbench = string(models.WorkbenchTypeDev)
	}

	status, err := h.gateway.Scheduler.GetQueueStatus(ctx, deviceID, models.WorkbenchType(workbench))
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to get queue status", err)
		return
	}

	h.respondJSON(w, http.StatusOK, status)
}

// GetUserSettings 获取用户设置
func (h *Handler) GetUserSettings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	userID := vars["userId"]

	settings, err := h.gateway.SettingsStore.GetByUserID(ctx, userID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to get settings", err)
		return
	}

	h.respondJSON(w, http.StatusOK, settings)
}

// UpdateUserSettingsRequest 更新用户设置请求
type UpdateUserSettingsRequest struct {
	Execution    *models.ExecutionSettings    `json:"execution,omitempty"`
	Notification *models.NotificationSettings `json:"notification,omitempty"`
	Streaming    *models.StreamingSettings    `json:"streaming,omitempty"`
}

// UpdateUserSettings 更新用户设置
func (h *Handler) UpdateUserSettings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	userID := vars["userId"]

	settings, err := h.gateway.SettingsStore.GetByUserID(ctx, userID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to get settings", err)
		return
	}

	var req UpdateUserSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// 更新设置
	if req.Execution != nil {
		if req.Execution.DefaultTimeout > 0 {
			settings.Execution.DefaultTimeout = req.Execution.DefaultTimeout
		}
		if req.Execution.MaxRetries >= 0 {
			settings.Execution.MaxRetries = req.Execution.MaxRetries
		}
		settings.Execution.AutoRetry = req.Execution.AutoRetry
		if req.Execution.WorkbenchTimeouts != nil {
			for k, v := range req.Execution.WorkbenchTimeouts {
				settings.Execution.WorkbenchTimeouts[k] = v
			}
		}
	}
	if req.Notification != nil {
		settings.Notification.OnTaskCompleted = req.Notification.OnTaskCompleted
		settings.Notification.OnTaskFailed = req.Notification.OnTaskFailed
		settings.Notification.OnDeviceOffline = req.Notification.OnDeviceOffline
		settings.Notification.IncludeScreenshot = req.Notification.IncludeScreenshot
		if req.Notification.Channels != nil {
			settings.Notification.Channels = req.Notification.Channels
		}
	}
	if req.Streaming != nil {
		if req.Streaming.DefaultQuality > 0 {
			settings.Streaming.DefaultQuality = req.Streaming.DefaultQuality
		}
		if req.Streaming.DefaultFPS > 0 {
			settings.Streaming.DefaultFPS = req.Streaming.DefaultFPS
		}
		settings.Streaming.AutoAdjustQuality = req.Streaming.AutoAdjustQuality
		settings.Streaming.BandwidthLimit = req.Streaming.BandwidthLimit
	}

	settings.UpdatedAt = time.Now()

	if err := h.gateway.SettingsStore.Save(ctx, settings); err != nil {
		h.respondError(w, http.StatusInternalServerError, "Failed to save settings", err)
		return
	}

	h.logger.Info("User settings updated", "user_id", userID)
	h.respondJSON(w, http.StatusOK, settings)
}

// WebSocket upgrader
var upgrader = websocket.Upgrader{
	CheckOrigin:     checkOrigin,
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// checkOrigin validates WebSocket origin for security.
// Allows same-origin requests, requests without Origin header (native clients),
// and origins listed in ALLOWED_WS_ORIGINS environment variable.
func checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}

	// Same-origin check
	if origin == "http://"+r.Host || origin == "https://"+r.Host {
		return true
	}

	// Environment variable override
	allowed := os.Getenv("ALLOWED_WS_ORIGINS")
	if allowed == "" {
		return false
	}
	for _, o := range strings.Split(allowed, ",") {
		if strings.TrimSpace(o) == origin {
			return true
		}
	}
	return false
}

// HandleScreenStream 处理屏幕流WebSocket
func (h *Handler) HandleScreenStream(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	deviceID := vars["id"]

	// 检查设备是否存在
	ctx := r.Context()
	d, err := h.gateway.DeviceStore.GetByID(ctx, deviceID)
	if err != nil || d == nil {
		h.respondError(w, http.StatusNotFound, "Device not found", nil)
		return
	}

	// 升级HTTP连接为WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error("Failed to upgrade WebSocket", "error", err)
		return
	}
	defer conn.Close()

	h.logger.Info("Screen stream WebSocket connected", "device_id", deviceID)

	// 订阅设备屏幕流事件
	// 实际实现中，这里会从VPhone Agent接收MJPEG帧并转发给WebSocket客户端
	subject := fmt.Sprintf("vphone.device.%s.screen", deviceID)
	sub, err := h.gateway.Bus.Subscribe(subject, func(event *models.Event) error {
		// 发送屏幕帧到WebSocket客户端
		if err := conn.WriteMessage(websocket.BinaryMessage, event.Payload); err != nil {
			h.logger.Error("Failed to write WebSocket message", "error", err)
			return err
		}
		return nil
	})

	if err != nil {
		h.logger.Error("Failed to subscribe to screen stream", "error", err)
		return
	}
	defer sub.Unsubscribe()

	// 保持连接直到客户端断开
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			h.logger.Info("Screen stream WebSocket disconnected", "device_id", deviceID)
			break
		}
	}
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"version":   "v1.0.0",
	})
}

// 辅助函数

func (h *Handler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) respondError(w http.ResponseWriter, status int, message string, err error) {
	response := map[string]interface{}{
		"error":   message,
		"status":  status,
	}
	if err != nil {
		response["details"] = err.Error()
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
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

func mustMarshal(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}
