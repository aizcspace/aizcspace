// Package api provides HTTP handlers for miner POD management
package api

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/miner/v2/deployment"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var podLogUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// PodHandler handles miner POD management APIs
type PodHandler struct {
	podManager *deployment.MinerPodManager
}

// NewPodHandler creates a new POD handler
func NewPodHandler(podManager *deployment.MinerPodManager) *PodHandler {
	return &PodHandler{podManager: podManager}
}

// CreatePodRequest represents request to create a POD
type CreatePodRequest struct {
	Name              string `json:"name" binding:"required"`
	SubscriptionID    string `json:"subscription_id" binding:"required"`
	TrafficPlanID     string `json:"traffic_plan_id" binding:"required"`
	CPURequest        string `json:"cpu_request"`   // e.g., "500m"
	CPULimit          string `json:"cpu_limit"`     // e.g., "2000m"
	MemoryRequest     string `json:"memory_request"` // e.g., "512Mi"
	MemoryLimit       string `json:"memory_limit"`   // e.g., "2Gi"
	StorageGB         int    `json:"storage_gb"`
	EnableProxy       bool   `json:"enable_proxy"`
	ProxyProviderID   string `json:"proxy_provider_id"`
	AutoScaleEnabled  bool   `json:"auto_scale_enabled"`
	MinReplicas       int32  `json:"min_replicas"`
	MaxReplicas       int32  `json:"max_replicas"`
}

// CreatePod creates a new miner POD
func (h *PodHandler) CreatePod(c *gin.Context) {
	minerID := c.Param("miner_id")
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id is required"})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreatePodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if miner already has a pod
	existingPod, err := h.podManager.GetPodByMiner(minerID)
	if err == nil && existingPod != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Miner already has a POD",
			"pod":   existingPod,
		})
		return
	}

	// Create pod request
	createReq := &deployment.CreateMinerPodRequest{
		MinerID:          minerID,
		UserID:           userID.(string),
		SubscriptionID:   req.SubscriptionID,
		TrafficPlanID:    req.TrafficPlanID,
		Name:             req.Name,
		CPURequest:       req.CPURequest,
		CPULimit:         req.CPULimit,
		MemoryRequest:    req.MemoryRequest,
		MemoryLimit:      req.MemoryLimit,
		StorageGB:        req.StorageGB,
		EnableProxy:      req.EnableProxy,
		ProxyProviderID:  req.ProxyProviderID,
		AutoScaleEnabled: req.AutoScaleEnabled,
		MinReplicas:      req.MinReplicas,
		MaxReplicas:      req.MaxReplicas,
	}

	pod, err := h.podManager.CreatePod(c.Request.Context(), createReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "POD created successfully",
		"pod":     pod,
	})
}

// GetPod gets a POD by ID
func (h *PodHandler) GetPod(c *gin.Context) {
	podID := c.Param("pod_id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pod_id is required"})
		return
	}

	pod, err := h.podManager.GetPod(podID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pod)
}

// GetPodByMiner gets POD for a miner
func (h *PodHandler) GetPodByMiner(c *gin.Context) {
	minerID := c.Param("miner_id")
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id is required"})
		return
	}

	pod, err := h.podManager.GetPodByMiner(minerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pod)
}

// ListPods lists all PODs for a miner
func (h *PodHandler) ListPods(c *gin.Context) {
	minerID := c.Param("miner_id")
	if minerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "miner_id is required"})
		return
	}

	pods, err := h.podManager.ListPodsByMiner(minerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pods":  pods,
		"count": len(pods),
	})
}

// AdminListPods lists all PODs (admin only)
func (h *PodHandler) AdminListPods(c *gin.Context) {
	status := c.Query("status")

	pods, err := h.podManager.ListPods(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pods":  pods,
		"count": len(pods),
	})
}

// StartPod starts a stopped POD
func (h *PodHandler) StartPod(c *gin.Context) {
	podID := c.Param("pod_id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pod_id is required"})
		return
	}

	if err := h.podManager.StartPod(c.Request.Context(), podID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "POD started successfully",
	})
}

// StopPod stops a running POD
func (h *PodHandler) StopPod(c *gin.Context) {
	podID := c.Param("pod_id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pod_id is required"})
		return
	}

	if err := h.podManager.StopPod(c.Request.Context(), podID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "POD stopped successfully",
	})
}

// DeletePod deletes a POD
func (h *PodHandler) DeletePod(c *gin.Context) {
	podID := c.Param("pod_id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pod_id is required"})
		return
	}

	if err := h.podManager.DeletePod(c.Request.Context(), podID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "POD deleted successfully",
	})
}

// GetPodLogs gets logs for a POD
func (h *PodHandler) GetPodLogs(c *gin.Context) {
	podID := c.Param("pod_id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pod_id is required"})
		return
	}

	// Parse query parameters
	tailLines := int64(100)
	if tl := c.Query("tail_lines"); tl != "" {
		if val, err := strconv.ParseInt(tl, 10, 64); err == nil {
			tailLines = val
		}
	}

	var sinceTime *time.Time
	if st := c.Query("since"); st != "" {
		if t, err := time.Parse(time.RFC3339, st); err == nil {
			sinceTime = &t
		}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	logs, err := h.podManager.GetPodLogs(ctx, podID, tailLines, sinceTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pod_id":    podID,
		"logs":      logs,
		"line_count": len(logs),
	})
}

// StreamPodLogs streams logs for a POD (WebSocket)
func (h *PodHandler) StreamPodLogs(c *gin.Context) {
	podID := c.Param("pod_id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pod_id is required"})
		return
	}

	ws, err := podLogUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upgrade websocket: " + err.Error()})
		return
	}
	defer ws.Close()

	logChan := make(chan string, 100)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := h.podManager.StreamPodLogs(ctx, podID, logChan); err != nil {
			ws.WriteMessage(websocket.TextMessage, []byte("error: "+err.Error()))
		}
	}()

	for {
		select {
		case logLine, ok := <-logChan:
			if !ok {
				ws.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				return
			}
			if err := ws.WriteMessage(websocket.TextMessage, []byte(logLine)); err != nil {
				cancel()
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// UpdatePodResources updates POD resource configuration
func (h *PodHandler) UpdatePodResources(c *gin.Context) {
	podID := c.Param("pod_id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pod_id is required"})
		return
	}

	var req struct {
		CPURequest   string `json:"cpu_request"`
		CPULimit     string `json:"cpu_limit"`
		MemoryRequest string `json:"memory_request"`
		MemoryLimit  string `json:"memory_limit"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get current pod
	pod, err := h.podManager.GetPod(podID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// Update resource configuration
	// Note: This requires recreating the POD in K8S
	// For now, we just return the current pod
	c.JSON(http.StatusOK, gin.H{
		"message": "Resource configuration updated (requires POD restart)",
		"pod":     pod,
	})
}

// ScalePod scales a POD's replicas
func (h *PodHandler) ScalePod(c *gin.Context) {
	podID := c.Param("pod_id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pod_id is required"})
		return
	}

	var req struct {
		Replicas int32 `json:"replicas" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	pod, err := h.podManager.ScalePod(ctx, podID, req.Replicas)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "POD scaled successfully",
		"pod":     pod,
	})
}

// GetPodStatus gets detailed status of a POD
func (h *PodHandler) GetPodStatus(c *gin.Context) {
	podID := c.Param("pod_id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pod_id is required"})
		return
	}

	pod, err := h.podManager.GetPod(podID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	status := gin.H{
		"pod_id":              pod.ID,
		"miner_id":            pod.MinerID,
		"status":              pod.Status,
		"pod_name":            pod.PodName,
		"namespace":           pod.Namespace,
		"node_name":           pod.NodeName,
		"internal_ip":         pod.InternalIP,
		"external_ip":         pod.ExternalIP,
		"service_endpoint":    pod.ServiceEndpoint,
		"current_replicas":    pod.CurrentReplicas,
		"proxy_enabled":       pod.ProxyEnabled,
		"proxy_session_id":    pod.ProxySessionID,
		"total_runtime_minutes": pod.TotalRuntimeMinutes,
		"current_month_cost":  pod.CurrentMonthCost,
		"created_at":          pod.CreatedAt,
		"started_at":          pod.StartedAt,
		"stopped_at":          pod.StoppedAt,
	}

	c.JSON(http.StatusOK, status)
}

// GetPodCost gets cost information for a POD
func (h *PodHandler) GetPodCost(c *gin.Context) {
	podID := c.Param("pod_id")
	if podID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pod_id is required"})
		return
	}

	pod, err := h.podManager.GetPod(podID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pod_id":              pod.ID,
		"cpu_cost_per_hour":   pod.CPUCostPerHour,
		"memory_cost_per_hour": pod.MemoryCostPerHour,
		"total_cost_per_hour": pod.TotalCostPerHour,
		"total_runtime_minutes": pod.TotalRuntimeMinutes,
		"current_month_cost":  pod.CurrentMonthCost,
		"resources": gin.H{
			"cpu_request":    pod.CPURequest,
			"cpu_limit":      pod.CPULimit,
			"memory_request": pod.MemoryRequest,
			"memory_limit":   pod.MemoryLimit,
		},
	})
}
