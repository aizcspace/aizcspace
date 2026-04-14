// Package api provides HTTP API handlers for vphone module
package api

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/vphone/ai"
	"gaas-platform/backend/internal/vphone/app"
	"gaas-platform/backend/internal/vphone/automation"
	"gaas-platform/backend/internal/vphone/client"
	"gaas-platform/backend/internal/vphone/device"
	"gaas-platform/backend/internal/vphone/service"
	"gaas-platform/backend/internal/vphone/stream"
	"gaas-platform/backend/internal/vphone/types"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// Handler handles vphone API requests
type Handler struct {
	instanceService  service.InstanceService
	deviceManager    device.Manager
	streamService    stream.WebRTCService
	automationEngine automation.Engine
	appManager       app.Manager
	aiAgent          ai.Agent
	adbClient        *client.ADBClient
}

// NewHandler creates a new vphone handler
func NewHandler(
	instanceService service.InstanceService,
	deviceManager device.Manager,
	streamService stream.WebRTCService,
	automationEngine automation.Engine,
	appManager app.Manager,
	aiAgent ai.Agent,
	adbClient *client.ADBClient,
) *Handler {
	return &Handler{
		instanceService:  instanceService,
		deviceManager:    deviceManager,
		streamService:    streamService,
		automationEngine: automationEngine,
		appManager:       appManager,
		aiAgent:          aiAgent,
		adbClient:        adbClient,
	}
}

// RegisterRoutes registers vphone routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// Instance routes
	instances := router.Group("/vphone/instances")
	{
		instances.POST("", h.CreateInstance)
		instances.GET("", h.ListInstances)
		instances.GET("/:id", h.GetInstance)
		instances.PUT("/:id", h.UpdateInstance)
		instances.DELETE("/:id", h.DeleteInstance)
		instances.POST("/:id/start", h.StartInstance)
		instances.POST("/:id/stop", h.StopInstance)
		instances.POST("/:id/restart", h.RestartInstance)

		// Stream routes
		instances.GET("/:id/stream", h.StreamScreen)

		// Control routes
		instances.POST("/:id/screenshot", h.Screenshot)
		instances.POST("/:id/click", h.Click)
		instances.POST("/:id/swipe", h.Swipe)
		instances.POST("/:id/type", h.TypeText)
		instances.POST("/:id/key", h.PressKey)

		// App routes
		instances.GET("/:id/apps", h.ListInstalledApps)
		instances.POST("/:id/apps", h.InstallApp)
		instances.DELETE("/:id/apps/:package_name", h.UninstallApp)
		instances.POST("/:id/apps/:package_name/launch", h.LaunchApp)
		instances.POST("/:id/apps/:package_name/stop", h.StopApp)
	}

	// Device routes
	devices := router.Group("/vphone/devices")
	{
		devices.POST("", h.RegisterDevice)
		devices.GET("", h.ListDevices)
		devices.GET("/:id", h.GetDevice)
		devices.DELETE("/:id", h.UnregisterDevice)
		devices.POST("/:id/allocate", h.AllocateDevice)
		devices.POST("/:id/release", h.ReleaseDevice)
	}

	// Automation routes
	automation := router.Group("/vphone/automation")
	{
		// Scripts
		automation.POST("/scripts", h.CreateScript)
		automation.GET("/scripts", h.ListScripts)
		automation.GET("/scripts/:id", h.GetScript)
		automation.DELETE("/scripts/:id", h.DeleteScript)

		// Executions
		automation.POST("/execute", h.ExecuteScript)
		automation.GET("/executions", h.ListExecutions)
		automation.GET("/executions/:id", h.GetExecution)
		automation.POST("/executions/:id/stop", h.StopExecution)
	}

	// AI routes
	ai := router.Group("/vphone/ai")
	{
		ai.POST("/tasks", h.ExecuteAITask)
		ai.POST("/vision", h.AnalyzeScreen)
		ai.POST("/natural-language", h.ExecuteNaturalLanguage)
	}

	// App store routes
	apps := router.Group("/vphone/apps")
	{
		apps.GET("", h.ListApps)
		apps.POST("", h.RegisterApp)
		apps.GET("/:id", h.GetApp)
		apps.PUT("/:id", h.UpdateApp)
		apps.DELETE("/:id", h.DeleteApp)
	}
}

// CreateInstanceRequest represents create instance request
type CreateInstanceRequest struct {
	Name           string `json:"name" binding:"required"`
	DeviceType     string `json:"device_type"`
	AndroidVersion string `json:"android_version"`
	CPU            int    `json:"cpu"`
	Memory         int    `json:"memory"`
	Storage        int    `json:"storage"`
}

// CreateInstance creates a new virtual phone instance
func (h *Handler) CreateInstance(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req CreateInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.CreateInstanceRequest{
		UserID:         userID,
		Name:           req.Name,
		DeviceType:     req.DeviceType,
		AndroidVersion: req.AndroidVersion,
		CPU:            req.CPU,
		Memory:         req.Memory,
		Storage:        req.Storage,
	}

	instance, err := h.instanceService.CreateInstance(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": instance})
}

// GetInstance gets instance by ID
func (h *Handler) GetInstance(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	instance, err := h.instanceService.GetInstance(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "instance not found" {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "instance not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": instance})
}

// ListInstances lists instances
func (h *Handler) ListInstances(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	instances, total, err := h.instanceService.ListInstances(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": instances,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// UpdateInstance updates an instance
func (h *Handler) UpdateInstance(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"code": 501, "message": "update instance not yet implemented"})
}

// DeleteInstance deletes an instance
func (h *Handler) DeleteInstance(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	if err := h.instanceService.DeleteInstance(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "instance deleted"})
}

// StartInstance starts an instance
func (h *Handler) StartInstance(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	if err := h.instanceService.StartInstance(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "instance starting"})
}

// StopInstance stops an instance
func (h *Handler) StopInstance(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	if err := h.instanceService.StopInstance(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "instance stopped"})
}

// RestartInstance restarts an instance
func (h *Handler) RestartInstance(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	// Stop then start
	if err := h.instanceService.StopInstance(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	if err := h.instanceService.StartInstance(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "instance restarting"})
}

// StreamScreen handles WebSocket screen streaming
func (h *Handler) StreamScreen(c *gin.Context) {
	instanceID := c.Param("id")
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	// Create a streaming session first
	session, err := h.streamService.CreateSession(c.Request.Context(), instanceID, stream.SDP{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	// Upgrade to WebSocket
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	defer ws.Close()

	// Start streaming
	_ = h.streamService.StartStream(session.ID)

	// Handle WebSocket
	_ = h.streamService.HandleWebSocket(session.ID, ws)

	// Clean up
	_ = h.streamService.CloseSession(session.ID)
}

// Screenshot takes a screenshot
func (h *Handler) Screenshot(c *gin.Context) {
	instanceID := c.Param("id")
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	serial, err := h.deviceManager.GetSerialByInstanceID(c.Request.Context(), instanceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	img, err := h.adbClient.Screenshot(serial)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"instance_id": instanceID,
			"image_base64": base64.StdEncoding.EncodeToString(img),
			"format":       "png",
		},
	})
}

// ClickRequest represents click request
type ClickRequest struct {
	X float64 `json:"x" binding:"required"`
	Y float64 `json:"y" binding:"required"`
}

// Click performs a click action
func (h *Handler) Click(c *gin.Context) {
	instanceID := c.Param("id")
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	var req ClickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// Create a temporary session for input
	session, err := h.streamService.CreateSession(c.Request.Context(), instanceID, stream.SDP{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	defer h.streamService.CloseSession(session.ID)

	if err := h.streamService.HandleInput(session.ID, stream.InputEvent{
		Type:      "touch",
		Action:    "down",
		X:         req.X,
		Y:         req.Y,
		Timestamp: time.Now().UnixMilli(),
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "click action performed"})
}

// SwipeRequest represents swipe request
type SwipeRequest struct {
	X1       float64 `json:"x1" binding:"required"`
	Y1       float64 `json:"y1" binding:"required"`
	X2       float64 `json:"x2" binding:"required"`
	Y2       float64 `json:"y2" binding:"required"`
	Duration int     `json:"duration"`
}

// Swipe performs a swipe action
func (h *Handler) Swipe(c *gin.Context) {
	instanceID := c.Param("id")
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	var req SwipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	session, err := h.streamService.CreateSession(c.Request.Context(), instanceID, stream.SDP{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	defer h.streamService.CloseSession(session.ID)

	if err := h.streamService.HandleInput(session.ID, stream.InputEvent{
		Type:      "swipe",
		Action:    "move",
		X:         req.X1,
		Y:         req.Y1,
		X2:        req.X2,
		Y2:        req.Y2,
		Timestamp: time.Now().UnixMilli(),
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "swipe action performed"})
}

// TypeRequest represents type request
type TypeRequest struct {
	Text string `json:"text" binding:"required"`
}

// TypeText performs text input
func (h *Handler) TypeText(c *gin.Context) {
	instanceID := c.Param("id")
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	var req TypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	session, err := h.streamService.CreateSession(c.Request.Context(), instanceID, stream.SDP{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	defer h.streamService.CloseSession(session.ID)

	if err := h.streamService.HandleInput(session.ID, stream.InputEvent{
		Type:      "type",
		Text:      req.Text,
		Timestamp: time.Now().UnixMilli(),
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "text input performed"})
}

// KeyRequest represents key press request
type KeyRequest struct {
	KeyCode int `json:"key_code" binding:"required"`
}

// PressKey performs a key press
func (h *Handler) PressKey(c *gin.Context) {
	instanceID := c.Param("id")
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	var req KeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	session, err := h.streamService.CreateSession(c.Request.Context(), instanceID, stream.SDP{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	defer h.streamService.CloseSession(session.ID)

	if err := h.streamService.HandleInput(session.ID, stream.InputEvent{
		Type:      "key",
		KeyCode:   req.KeyCode,
		Timestamp: time.Now().UnixMilli(),
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "key press performed"})
}

// Device routes

// RegisterDeviceRequest represents device registration request
type RegisterDeviceRequest struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Name       string `json:"name"`
	Serial     string `json:"serial"`
	CPU        int    `json:"cpu"`
	Memory     int    `json:"memory"`
	Storage    int    `json:"storage"`
	Resolution string `json:"resolution"`
	ADBHost    string `json:"adb_host"`
	ADBPort    int    `json:"adb_port"`
}

// RegisterDevice registers a new device
func (h *Handler) RegisterDevice(c *gin.Context) {
	var req RegisterDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	deviceType := types.DeviceType(req.Type)
	if deviceType == "" {
		deviceType = types.DeviceTypeVirtual
	}

	d := &types.Device{
		ID:         req.ID,
		Type:       deviceType,
		Name:       req.Name,
		Serial:     req.Serial,
		CPU:        req.CPU,
		Memory:     req.Memory,
		Storage:    req.Storage,
		Resolution: req.Resolution,
		ADBHost:    req.ADBHost,
		ADBPort:    req.ADBPort,
	}

	if err := h.deviceManager.RegisterDevice(c.Request.Context(), d); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": d})
}

// ListDevices lists devices
func (h *Handler) ListDevices(c *gin.Context) {
	filter := device.DeviceFilter{}
	if status := c.Query("status"); status != "" {
		s := types.DeviceStatus(status)
		filter.Status = &s
	}
	if typ := c.Query("type"); typ != "" {
		t := types.DeviceType(typ)
		filter.Type = &t
	}
	if node := c.Query("node_name"); node != "" {
		filter.NodeName = node
	}
	if available := c.Query("available"); available == "true" {
		filter.Available = true
	}
	if cpu := c.Query("cpu"); cpu != "" {
		filter.CPU, _ = strconv.Atoi(cpu)
	}
	if mem := c.Query("memory"); mem != "" {
		filter.Memory, _ = strconv.Atoi(mem)
	}

	devices, err := h.deviceManager.ListDevices(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": devices})
}

// GetDevice gets a device
func (h *Handler) GetDevice(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "device ID is required"})
		return
	}

	d, err := h.deviceManager.GetDevice(c.Request.Context(), id)
	if err != nil {
		if err == device.ErrDeviceNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "device not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": d})
}

// UnregisterDevice unregisters a device
func (h *Handler) UnregisterDevice(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "device ID is required"})
		return
	}

	if err := h.deviceManager.UnregisterDevice(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "device unregistered"})
}

// AllocateDevice allocates a device
func (h *Handler) AllocateDevice(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "device ID is required"})
		return
	}

	var req device.DeviceRequirements
	_ = c.ShouldBindJSON(&req)

	// If a specific device ID is provided, we try to allocate it by requirements
	// that match the device. The manager's AllocateDevice uses pool, so we
	// pass requirements and let it find the best match.
	d, err := h.deviceManager.AllocateDevice(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": d})
}

// ReleaseDevice releases a device
func (h *Handler) ReleaseDevice(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "device ID is required"})
		return
	}

	if err := h.deviceManager.ReleaseDevice(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "device released"})
}

// Automation routes

// CreateScript creates a script
func (h *Handler) CreateScript(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var script automation.Script
	if err := c.ShouldBindJSON(&script); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	script.UserID = userID

	if err := h.automationEngine.CreateScript(c.Request.Context(), &script); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": script})
}

// ListScripts lists scripts
func (h *Handler) ListScripts(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	scripts, err := h.automationEngine.ListScripts(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": scripts})
}

// GetScript gets a script
func (h *Handler) GetScript(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "script ID is required"})
		return
	}

	script, err := h.automationEngine.GetScript(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if script == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "script not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": script})
}

// DeleteScript deletes a script
func (h *Handler) DeleteScript(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "script ID is required"})
		return
	}

	if err := h.automationEngine.DeleteScript(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "script deleted"})
}

// ExecuteScriptRequest represents execute script request
type ExecuteScriptRequest struct {
	InstanceID string                 `json:"instance_id" binding:"required"`
	ScriptID   string                 `json:"script_id" binding:"required"`
	Params     map[string]interface{} `json:"params,omitempty"`
}

// ExecuteScript executes a script
func (h *Handler) ExecuteScript(c *gin.Context) {
	var req ExecuteScriptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	result, err := h.automationEngine.ExecuteScript(c.Request.Context(), req.InstanceID, req.ScriptID, req.Params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

// ListExecutions lists executions
func (h *Handler) ListExecutions(c *gin.Context) {
	instanceID := c.Query("instance_id")
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance_id query parameter is required"})
		return
	}

	executions, err := h.automationEngine.ListExecutions(instanceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": executions})
}

// GetExecution gets an execution
func (h *Handler) GetExecution(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "execution ID is required"})
		return
	}

	execution, ok := h.automationEngine.GetExecution(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "execution not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": execution})
}

// StopExecution stops an execution
func (h *Handler) StopExecution(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "execution ID is required"})
		return
	}

	if err := h.automationEngine.StopExecution(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "execution stopped"})
}

// AI routes

// ExecuteAITaskRequest represents execute AI task request
type ExecuteAITaskRequest struct {
	Goal        string `json:"goal" binding:"required"`
	MaxAttempts int    `json:"max_attempts"`
	TimeoutSec  int    `json:"timeout_sec"`
}

// ExecuteAITask executes an AI task
func (h *Handler) ExecuteAITask(c *gin.Context) {
	instanceID := c.Param("id")
	if instanceID == "" {
		instanceID = c.Query("instance_id")
	}
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	var req ExecuteAITaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	timeout := 5 * time.Minute
	if req.TimeoutSec > 0 {
		timeout = time.Duration(req.TimeoutSec) * time.Second
	}

	task := ai.Task{
		ID:          string(ai.TaskTypeCustom) + "_" + strconv.FormatInt(time.Now().UnixNano(), 10),
		Type:        ai.TaskTypeCustom,
		Goal:        req.Goal,
		MaxAttempts: req.MaxAttempts,
		Timeout:     timeout,
	}
	if task.MaxAttempts == 0 {
		task.MaxAttempts = 10
	}

	result, err := h.aiAgent.ExecuteTask(c.Request.Context(), instanceID, task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

// AnalyzeScreenRequest represents analyze screen request
type AnalyzeScreenRequest struct {
	Query string `json:"query"`
}

// AnalyzeScreen analyzes the screen
func (h *Handler) AnalyzeScreen(c *gin.Context) {
	instanceID := c.Param("id")
	if instanceID == "" {
		instanceID = c.Query("instance_id")
	}
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	var req AnalyzeScreenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	serial, err := h.deviceManager.GetSerialByInstanceID(c.Request.Context(), instanceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	screenshot, err := h.adbClient.Screenshot(serial)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	analysis, err := h.aiAgent.AnalyzeScreen(c.Request.Context(), screenshot, req.Query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": analysis})
}

// ExecuteNaturalLanguageRequest represents natural language request
type ExecuteNaturalLanguageRequest struct {
	Instruction string `json:"instruction" binding:"required"`
}

// ExecuteNaturalLanguage executes natural language instruction
func (h *Handler) ExecuteNaturalLanguage(c *gin.Context) {
	instanceID := c.Param("id")
	if instanceID == "" {
		instanceID = c.Query("instance_id")
	}
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	var req ExecuteNaturalLanguageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	result, err := h.aiAgent.ExecuteNaturalLanguage(c.Request.Context(), instanceID, req.Instruction)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

// App routes

// ListApps lists apps
func (h *Handler) ListApps(c *gin.Context) {
	filter := app.AppFilter{}
	if category := c.Query("category"); category != "" {
		filter.Category = category
	}
	if search := c.Query("search"); search != "" {
		filter.Search = search
	}
	if status := c.Query("status"); status != "" {
		s := app.AppStatus(status)
		filter.Status = &s
	}

	apps, err := h.appManager.ListApps(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": apps})
}

// RegisterApp registers an app
func (h *Handler) RegisterApp(c *gin.Context) {
	var a app.App
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.appManager.RegisterApp(c.Request.Context(), &a); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": a})
}

// GetApp gets an app
func (h *Handler) GetApp(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "app ID is required"})
		return
	}

	a, err := h.appManager.GetApp(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if a == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "app not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": a})
}

// UpdateApp updates an app
func (h *Handler) UpdateApp(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "app ID is required"})
		return
	}

	var a app.App
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	a.ID = id

	if err := h.appManager.UpdateApp(c.Request.Context(), &a); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": a})
}

// DeleteApp deletes an app
func (h *Handler) DeleteApp(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "app ID is required"})
		return
	}

	if err := h.appManager.DeleteApp(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "app deleted"})
}

// ListInstalledApps lists installed apps on an instance
func (h *Handler) ListInstalledApps(c *gin.Context) {
	instanceID := c.Param("id")
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	apps, err := h.appManager.GetInstalledApps(c.Request.Context(), instanceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": apps})
}

// InstallApp installs an app on an instance
func (h *Handler) InstallApp(c *gin.Context) {
	instanceID := c.Param("id")
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID is required"})
		return
	}

	var req struct {
		AppID string `json:"app_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.appManager.InstallApp(c.Request.Context(), instanceID, req.AppID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "app installation started"})
}

// UninstallApp uninstalls an app from an instance
func (h *Handler) UninstallApp(c *gin.Context) {
	instanceID := c.Param("id")
	packageName := c.Param("package_name")
	if instanceID == "" || packageName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID and package name are required"})
		return
	}

	if err := h.appManager.UninstallApp(c.Request.Context(), instanceID, packageName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "app uninstalled"})
}

// LaunchApp launches an app on an instance
func (h *Handler) LaunchApp(c *gin.Context) {
	instanceID := c.Param("id")
	packageName := c.Param("package_name")
	if instanceID == "" || packageName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID and package name are required"})
		return
	}

	if err := h.appManager.LaunchApp(c.Request.Context(), instanceID, packageName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "app launched"})
}

// StopApp stops an app on an instance
func (h *Handler) StopApp(c *gin.Context) {
	instanceID := c.Param("id")
	packageName := c.Param("package_name")
	if instanceID == "" || packageName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "instance ID and package name are required"})
		return
	}

	if err := h.appManager.StopApp(c.Request.Context(), instanceID, packageName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "app stopped"})
}

// Helper functions

func getUserID(c *gin.Context) string {
	if userID := c.GetHeader("X-User-ID"); userID != "" {
		return userID
	}
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}
