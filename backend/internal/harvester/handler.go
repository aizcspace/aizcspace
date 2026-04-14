// Package harvester provides HTTP API handlers for Harvester VM management
package harvester

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"log/slog"

	"gaas-platform/backend/internal/harvester/client"
	"gaas-platform/backend/internal/harvester/service"
	"gaas-platform/backend/internal/harvester/types"
)

// Handler handles Harvester API requests
type Handler struct {
	service *service.Service
	logger  *slog.Logger
}

// NewHandler creates a new harvester handler
func NewHandler(service *service.Service, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		service: service,
		logger:  logger,
	}
}

// RegisterRoutes registers harvester routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	vms := router.Group("/vms")
	{
		// VM lifecycle
		vms.POST("", h.CreateVM)
		vms.GET("", h.ListVMs)
		vms.GET("/:id", h.GetVM)
		vms.PUT("/:id", h.UpdateVM)
		vms.DELETE("/:id", h.DeleteVM)

		// VM actions
		vms.POST("/:id/start", h.StartVM)
		vms.POST("/:id/stop", h.StopVM)
		vms.POST("/:id/restart", h.RestartVM)
		vms.POST("/:id/pause", h.PauseVM)
		vms.POST("/:id/resume", h.ResumeVM)
		vms.POST("/:id/resize", h.ResizeVM)

		// Snapshots
		vms.POST("/:id/snapshots", h.CreateSnapshot)
		vms.GET("/:id/snapshots", h.ListSnapshots)
		vms.POST("/snapshots/:snapshot_id/restore", h.RestoreSnapshot)
		vms.DELETE("/snapshots/:snapshot_id", h.DeleteSnapshot)

		// Migration & Clone
		vms.POST("/:id/migrate", h.MigrateVM)
		vms.POST("/:id/clone", h.CloneVM)

		// VNC
		vms.GET("/:id/vnc", h.GetVNC)

		// Metrics
		vms.GET("/:id/metrics", h.GetVMMetrics)
	}

	// Volumes
	volumes := router.Group("/volumes")
	{
		volumes.POST("", h.CreateVolume)
		volumes.GET("", h.ListVolumes)
		volumes.GET("/:id", h.GetVolume)
		volumes.PUT("/:id", h.UpdateVolume)
		volumes.DELETE("/:id", h.DeleteVolume)
		volumes.POST("/:id/attach", h.AttachVolume)
		volumes.POST("/:id/detach", h.DetachVolume)
		volumes.POST("/:id/resize", h.ResizeVolume)
	}

	// Networks
	networks := router.Group("/networks")
	{
		networks.POST("", h.CreateNetwork)
		networks.GET("", h.ListNetworks)
		networks.GET("/:id", h.GetNetwork)
		networks.PUT("/:id", h.UpdateNetwork)
		networks.DELETE("/:id", h.DeleteNetwork)
	}

	// Images
	images := router.Group("/images")
	{
		images.POST("", h.UploadImage)
		images.GET("", h.ListImages)
		images.GET("/:id", h.GetImage)
		images.DELETE("/:id", h.DeleteImage)
	}

	// Admin/Stats
	router.GET("/stats", h.GetStats)
}

// ========== VM Handlers ==========

// CreateVMRequest represents a request to create a VM
type CreateVMRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	CPU         int      `json:"cpu" binding:"required,min=1"`
	Memory      int64    `json:"memory" binding:"required,min=512"`
	DiskSize    int64    `json:"disk_size" binding:"required,min=10"`
	ImageID     string   `json:"image_id" binding:"required"`
	NetworkID   string   `json:"network_id"`
	SSHKeyIDs   []string `json:"ssh_key_ids"`
}

// CreateVM creates a new virtual machine
func (h *Handler) CreateVM(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req CreateVMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.CreateVMRequest{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		CPU:         req.CPU,
		Memory:      req.Memory,
		DiskSize:    req.DiskSize,
		ImageID:     req.ImageID,
		NetworkID:   req.NetworkID,
		SSHKeyIDs:   req.SSHKeyIDs,
	}

	vm, err := h.service.VM.CreateVM(c.Request.Context(), svcReq)
	if err != nil {
		h.logger.Error("failed to create VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": vm})
}

// ListVMs lists all VMs
func (h *Handler) ListVMs(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	offset := (page - 1) * pageSize
	vms, total, err := h.service.VM.ListVMsByUser(c.Request.Context(), userID, offset, pageSize)
	if err != nil {
		h.logger.Error("failed to list VMs", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": vms,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// GetVM gets a VM by ID
func (h *Handler) GetVM(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "VM ID is required"})
		return
	}

	vm, err := h.service.VM.GetVM(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("failed to get VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	if vm == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "VM not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": vm})
}

// UpdateVMRequest represents a request to update a VM
type UpdateVMRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Labels      []string `json:"labels"`
	Tags        []string `json:"tags"`
}

// UpdateVM updates a VM
func (h *Handler) UpdateVM(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "VM ID is required"})
		return
	}

	var req UpdateVMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	updates := map[string]interface{}{
		"name":        req.Name,
		"description": req.Description,
		"labels":      req.Labels,
		"tags":        req.Tags,
	}

	if err := h.service.VM.UpdateVM(c.Request.Context(), id, updates); err != nil {
		h.logger.Error("failed to update VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "VM updated"})
}

// DeleteVM deletes a VM
func (h *Handler) DeleteVM(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "VM ID is required"})
		return
	}

	deleteVolumes, _ := strconv.ParseBool(c.DefaultQuery("delete_volumes", "false"))

	if err := h.service.VM.DeleteVM(c.Request.Context(), id, deleteVolumes); err != nil {
		h.logger.Error("failed to delete VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "VM deleted"})
}

// StartVM starts a VM
func (h *Handler) StartVM(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.VM.StartVM(c.Request.Context(), id); err != nil {
		h.logger.Error("failed to start VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "VM starting"})
}

// StopVM stops a VM
func (h *Handler) StopVM(c *gin.Context) {
	id := c.Param("id")
	force, _ := strconv.ParseBool(c.DefaultQuery("force", "false"))

	if err := h.service.VM.StopVM(c.Request.Context(), id, force); err != nil {
		h.logger.Error("failed to stop VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "VM stopping"})
}

// RestartVM restarts a VM
func (h *Handler) RestartVM(c *gin.Context) {
	id := c.Param("id")
	force, _ := strconv.ParseBool(c.DefaultQuery("force", "false"))

	if err := h.service.VM.RestartVM(c.Request.Context(), id, force); err != nil {
		h.logger.Error("failed to restart VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "VM restarting"})
}

// PauseVM pauses a VM
func (h *Handler) PauseVM(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.VM.PauseVM(c.Request.Context(), id); err != nil {
		h.logger.Error("failed to pause VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "VM paused"})
}

// ResumeVM resumes a VM
func (h *Handler) ResumeVM(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.VM.ResumeVM(c.Request.Context(), id); err != nil {
		h.logger.Error("failed to resume VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "VM resumed"})
}

// ResizeVMRequest represents a request to resize a VM
type ResizeVMRequest struct {
	CPU    int   `json:"cpu" binding:"required,min=1"`
	Memory int64 `json:"memory" binding:"required,min=512"`
}

// ResizeVM resizes a VM
func (h *Handler) ResizeVM(c *gin.Context) {
	id := c.Param("id")

	var req ResizeVMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.VM.ResizeVM(c.Request.Context(), id, req.CPU, req.Memory); err != nil {
		h.logger.Error("failed to resize VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "VM resized"})
}

// ========== Snapshot Handlers ==========

// CreateSnapshotRequest represents a request to create a snapshot
type CreateSnapshotRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

// CreateSnapshot creates a VM snapshot
func (h *Handler) CreateSnapshot(c *gin.Context) {
	vmID := c.Param("id")

	var req CreateSnapshotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.CreateSnapshotRequest{
		VMID:        vmID,
		Name:        req.Name,
		Description: req.Description,
	}

	snapshot, err := h.service.Snapshot.CreateSnapshot(c.Request.Context(), svcReq)
	if err != nil {
		h.logger.Error("failed to create snapshot", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": snapshot})
}

// ListSnapshots lists VM snapshots
func (h *Handler) ListSnapshots(c *gin.Context) {
	vmID := c.Param("id")

	snapshots, err := h.service.Snapshot.ListSnapshots(c.Request.Context(), vmID)
	if err != nil {
		h.logger.Error("failed to list snapshots", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": snapshots})
}

// RestoreSnapshot restores a VM from snapshot
func (h *Handler) RestoreSnapshot(c *gin.Context) {
	snapshotID := c.Param("snapshot_id")

	if err := h.service.Snapshot.RestoreSnapshot(c.Request.Context(), snapshotID); err != nil {
		h.logger.Error("failed to restore snapshot", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "Snapshot restored"})
}

// DeleteSnapshot deletes a snapshot
func (h *Handler) DeleteSnapshot(c *gin.Context) {
	snapshotID := c.Param("snapshot_id")

	if err := h.service.Snapshot.DeleteSnapshot(c.Request.Context(), snapshotID); err != nil {
		h.logger.Error("failed to delete snapshot", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "Snapshot deleted"})
}

// ========== Migration & Clone Handlers ==========

// MigrateVMRequest represents a request to migrate a VM
type MigrateVMRequest struct {
	TargetNode string `json:"target_node" binding:"required"`
	Live       bool   `json:"live"`
}

// MigrateVM migrates a VM to another node
func (h *Handler) MigrateVM(c *gin.Context) {
	vmID := c.Param("id")

	var req MigrateVMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.Migration.MigrateVM(c.Request.Context(), vmID, req.TargetNode, req.Live); err != nil {
		h.logger.Error("failed to migrate VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "VM migration started"})
}

// CloneVMRequest represents a request to clone a VM
type CloneVMRequest struct {
	Name string `json:"name" binding:"required"`
}

// CloneVM clones a VM
func (h *Handler) CloneVM(c *gin.Context) {
	vmID := c.Param("id")

	var req CloneVMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	newVM, err := h.service.Migration.CloneVM(c.Request.Context(), vmID, req.Name)
	if err != nil {
		h.logger.Error("failed to clone VM", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": newVM})
}

// ========== VNC Handlers ==========

// GetVNC gets VNC connection details
func (h *Handler) GetVNC(c *gin.Context) {
	vmID := c.Param("id")

	conn, err := h.service.VNC.GetVNCConnection(c.Request.Context(), vmID)
	if err != nil {
		h.logger.Error("failed to get VNC connection", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": conn})
}

// ========== Metrics Handlers ==========

// GetVMMetrics gets VM metrics
func (h *Handler) GetVMMetrics(c *gin.Context) {
	vmID := c.Param("id")

	metrics, err := h.service.VM.GetVMMetrics(c.Request.Context(), vmID)
	if err != nil {
		h.logger.Error("failed to get VM metrics", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"cpu_usage":        metrics.CPUUsage / 100.0,
			"cpu_time":         metrics.CPUTime,
			"memory_usage":     metrics.MemoryUsage / 100.0,
			"memory_used":      metrics.MemoryUsed,
			"memory_total":     metrics.MemoryTotal,
			"disk_read_bytes":  metrics.DiskReadBytes,
			"disk_write_bytes": metrics.DiskWriteBytes,
			"disk_read_iops":   metrics.DiskReadIOPS,
			"disk_write_iops":  metrics.DiskWriteIOPS,
			"network_in":       metrics.NetworkRxBytes,
			"network_out":      metrics.NetworkTxBytes,
			"network_in_packets":  metrics.NetworkRxPackets,
			"network_out_packets": metrics.NetworkTxPackets,
		},
	})
}

// ========== Volume Handlers ==========

func (h *Handler) CreateVolume(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req service.CreateVolumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	req.UserID = userID

	volume, err := h.service.Volume.Volume.CreateVolume(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("failed to create volume", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": volume})
}

func (h *Handler) ListVolumes(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	offset := (page - 1) * pageSize

	volumes, total, err := h.service.Volume.Volume.ListVolumesByUser(c.Request.Context(), userID, offset, pageSize)
	if err != nil {
		h.logger.Error("failed to list volumes", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": volumes,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

func (h *Handler) GetVolume(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "volume ID is required"})
		return
	}

	volume, err := h.service.Volume.Volume.GetVolume(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("failed to get volume", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": volume})
}

func (h *Handler) UpdateVolume(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "volume ID is required"})
		return
	}

	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	updates := map[string]interface{}{}
	if name, ok := body["name"].(string); ok {
		updates["name"] = name
	}
	if desc, ok := body["description"].(string); ok {
		updates["description"] = desc
	}

	if err := h.service.Volume.Volume.UpdateVolume(c.Request.Context(), id, updates); err != nil {
		h.logger.Error("failed to update volume", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "volume updated"})
}

func (h *Handler) DeleteVolume(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "volume ID is required"})
		return
	}

	if err := h.service.Volume.Volume.DeleteVolume(c.Request.Context(), id); err != nil {
		h.logger.Error("failed to delete volume", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "volume deleted"})
}

func (h *Handler) AttachVolume(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "volume ID is required"})
		return
	}

	var req service.AttachVolumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	req.VolumeID = id

	if err := h.service.Volume.Volume.AttachVolume(c.Request.Context(), &req); err != nil {
		h.logger.Error("failed to attach volume", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "volume attached"})
}

func (h *Handler) DetachVolume(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "volume ID is required"})
		return
	}

	if err := h.service.Volume.Volume.DetachVolume(c.Request.Context(), id); err != nil {
		h.logger.Error("failed to detach volume", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "volume detached"})
}

func (h *Handler) ResizeVolume(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "volume ID is required"})
		return
	}

	var req service.ResizeVolumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	req.VolumeID = id

	if err := h.service.Volume.Volume.ResizeVolume(c.Request.Context(), &req); err != nil {
		h.logger.Error("failed to resize volume", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "volume resized"})
}

// ========== Network Handlers ==========

func (h *Handler) CreateNetwork(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req service.CreateNetworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	req.UserID = userID

	network, err := h.service.Network.Network.CreateNetwork(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("failed to create network", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": network})
}

func (h *Handler) ListNetworks(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	offset := (page - 1) * pageSize

	networks, total, err := h.service.Network.Network.ListNetworksByUser(c.Request.Context(), userID, offset, pageSize)
	if err != nil {
		h.logger.Error("failed to list networks", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": networks,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

func (h *Handler) GetNetwork(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "network ID is required"})
		return
	}

	network, err := h.service.Network.Network.GetNetwork(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("failed to get network", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": network})
}

func (h *Handler) UpdateNetwork(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "network ID is required"})
		return
	}

	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	updates := map[string]interface{}{}
	if name, ok := body["name"].(string); ok {
		updates["name"] = name
	}
	if desc, ok := body["description"].(string); ok {
		updates["description"] = desc
	}
	if dhcp, ok := body["dhcp_enabled"].(bool); ok {
		updates["dhcp_enabled"] = dhcp
	}
	if dns, ok := body["dns_servers"].([]string); ok {
		updates["dns_servers"] = dns
	}

	if err := h.service.Network.Network.UpdateNetwork(c.Request.Context(), id, updates); err != nil {
		h.logger.Error("failed to update network", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "network updated"})
}

func (h *Handler) DeleteNetwork(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "network ID is required"})
		return
	}

	if err := h.service.Network.Network.DeleteNetwork(c.Request.Context(), id); err != nil {
		h.logger.Error("failed to delete network", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "network deleted"})
}

// ========== Image Handlers ==========

func (h *Handler) UploadImage(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "image file is required"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to open image file"})
		return
	}
	defer file.Close()

	imageType := types.ImageType(c.PostForm("type"))
	if imageType == "" {
		imageType = types.ImageTypeQCOW2
	}

	req := &client.UploadImageRequest{
		UserID:      userID,
		Name:        c.PostForm("name"),
		Description: c.PostForm("description"),
		Type:        imageType,
		OS:          c.PostForm("os"),
		OSVersion:   c.PostForm("os_version"),
		Reader:      file,
		Size:        fileHeader.Size,
		IsPublic:    c.PostForm("is_public") == "true",
		IsTemplate:  c.PostForm("is_template") == "true",
	}

	image, err := h.service.Image.UploadImage(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("failed to upload image", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": image})
}

func (h *Handler) ListImages(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	offset := (page - 1) * pageSize

	images, total, err := h.service.Image.ListImages(c.Request.Context(), userID, offset, pageSize)
	if err != nil {
		h.logger.Error("failed to list images", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": images,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

func (h *Handler) GetImage(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "image ID is required"})
		return
	}

	image, err := h.service.Image.GetImage(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("failed to get image", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": image})
}

func (h *Handler) DeleteImage(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "image ID is required"})
		return
	}

	if err := h.service.Image.DeleteImage(c.Request.Context(), id); err != nil {
		h.logger.Error("failed to delete image", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "image deleted"})
}

// ========== Stats Handlers ==========

// GetStats gets harvester statistics
func (h *Handler) GetStats(c *gin.Context) {
	stats, err := h.service.VM.GetStats(c.Request.Context())
	if err != nil {
		h.logger.Error("failed to get stats", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"total_vms":     stats.TotalVMs,
			"running_vms":   stats.RunningVMs,
			"stopped_vms":   stats.StoppedVMs,
			"total_volumes": stats.TotalVolumes,
			"total_images":  stats.TotalImages,
		},
	})
}

// ========== Helper Functions ==========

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
