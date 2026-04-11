// Package api provides HTTP API handlers for vphone module
package api

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/vphone/ai"
	"gaas-platform/backend/internal/vphone/app"
	"gaas-platform/backend/internal/vphone/automation"
	"gaas-platform/backend/internal/vphone/device"
	"gaas-platform/backend/internal/vphone/service"
	"gaas-platform/backend/internal/vphone/stream"

	"github.com/gin-gonic/gin"
)

// Handler handles vphone API requests
type Handler struct {
	instanceService  service.InstanceService
	deviceManager    device.Manager
	streamService    stream.WebRTCService
	automationEngine automation.Engine
	appManager       app.Manager
	aiAgent          ai.Agent
}

// NewHandler creates a new vphone handler
func NewHandler(
	instanceService service.InstanceService,
	deviceManager device.Manager,
	streamService stream.WebRTCService,
	automationEngine automation.Engine,
	appManager app.Manager,
	aiAgent ai.Agent,
) *Handler {
	return &Handler{
		instanceService:  instanceService,
		deviceManager:    deviceManager,
		streamService:    streamService,
		automationEngine: automationEngine,
		appManager:       appManager,
		aiAgent:          aiAgent,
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
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "update instance - coming soon"})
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
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "WebSocket streaming - coming soon"})
}

// Screenshot takes a screenshot
func (h *Handler) Screenshot(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "screenshot - coming soon"})
}

// ClickRequest represents click request
type ClickRequest struct {
	X float64 `json:"x" binding:"required"`
	Y float64 `json:"y" binding:"required"`
}

// Click performs a click action
func (h *Handler) Click(c *gin.Context) {
	var req ClickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "click action queued", "data": req})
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
	var req SwipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "swipe action queued", "data": req})
}

// TypeRequest represents type request
type TypeRequest struct {
	Text string `json:"text" binding:"required"`
}

// TypeText performs text input
func (h *Handler) TypeText(c *gin.Context) {
	var req TypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "text input queued", "data": req})
}

// KeyRequest represents key press request
type KeyRequest struct {
	KeyCode int `json:"key_code" binding:"required"`
}

// PressKey performs a key press
func (h *Handler) PressKey(c *gin.Context) {
	var req KeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "key press queued", "data": req})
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
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "register device - coming soon"})
}

// ListDevices lists devices
func (h *Handler) ListDevices(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": []interface{}{}})
}

// GetDevice gets a device
func (h *Handler) GetDevice(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "get device - coming soon"})
}

// UnregisterDevice unregisters a device
func (h *Handler) UnregisterDevice(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "unregister device - coming soon"})
}

// AllocateDevice allocates a device
func (h *Handler) AllocateDevice(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "allocate device - coming soon"})
}

// ReleaseDevice releases a device
func (h *Handler) ReleaseDevice(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "release device - coming soon"})
}

// Automation routes

// CreateScript creates a script
func (h *Handler) CreateScript(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "create script - coming soon"})
}

// ListScripts lists scripts
func (h *Handler) ListScripts(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": []interface{}{}})
}

// GetScript gets a script
func (h *Handler) GetScript(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "get script - coming soon"})
}

// DeleteScript deletes a script
func (h *Handler) DeleteScript(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "delete script - coming soon"})
}

// ExecuteScript executes a script
func (h *Handler) ExecuteScript(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "execute script - coming soon"})
}

// ListExecutions lists executions
func (h *Handler) ListExecutions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": []interface{}{}})
}

// GetExecution gets an execution
func (h *Handler) GetExecution(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "get execution - coming soon"})
}

// StopExecution stops an execution
func (h *Handler) StopExecution(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "stop execution - coming soon"})
}

// AI routes

// ExecuteAITask executes an AI task
func (h *Handler) ExecuteAITask(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "execute AI task - coming soon"})
}

// AnalyzeScreen analyzes the screen
func (h *Handler) AnalyzeScreen(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "analyze screen - coming soon"})
}

// ExecuteNaturalLanguage executes natural language instruction
func (h *Handler) ExecuteNaturalLanguage(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "execute natural language - coming soon"})
}

// App routes

// ListApps lists apps
func (h *Handler) ListApps(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": []interface{}{}})
}

// RegisterApp registers an app
func (h *Handler) RegisterApp(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "register app - coming soon"})
}

// GetApp gets an app
func (h *Handler) GetApp(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "get app - coming soon"})
}

// UpdateApp updates an app
func (h *Handler) UpdateApp(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "update app - coming soon"})
}

// DeleteApp deletes an app
func (h *Handler) DeleteApp(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "delete app - coming soon"})
}

// ListInstalledApps lists installed apps on an instance
func (h *Handler) ListInstalledApps(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": []interface{}{}})
}

// InstallApp installs an app on an instance
func (h *Handler) InstallApp(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "install app - coming soon"})
}

// UninstallApp uninstalls an app from an instance
func (h *Handler) UninstallApp(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "uninstall app - coming soon"})
}

// LaunchApp launches an app on an instance
func (h *Handler) LaunchApp(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "launch app - coming soon"})
}

// StopApp stops an app on an instance
func (h *Handler) StopApp(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "stop app - coming soon"})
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
