// Package deployment provides HTTP handlers for agent deployment
package deployment

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler provides HTTP handlers for deployment management
type Handler struct {
	service *Service
}

// NewHandler creates a new deployment handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers deployment routes to the router
func (h *Handler) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	deployments := router.Group("/deployments")
	deployments.Use(authMiddleware)

	// Deployment CRUD
	deployments.POST("", h.CreateDeployment)
	deployments.GET("", h.ListDeployments)
	deployments.GET("/:id", h.GetDeployment)
	deployments.PUT("/:id", h.UpdateDeployment)
	deployments.DELETE("/:id", h.DeleteDeployment)

	// Deployment actions
	deployments.POST("/:id/start", h.StartDeployment)
	deployments.POST("/:id/stop", h.StopDeployment)
	deployments.POST("/:id/restart", h.RestartDeployment)

	// Deployment info
	deployments.GET("/:id/events", h.GetDeploymentEvents)
	deployments.GET("/:id/logs", h.GetDeploymentLogs)
	deployments.GET("/:id/metrics", h.GetDeploymentMetrics)

	// Available nodes
	deployments.GET("/nodes", h.GetAvailableNodes)
}

// CreateDeployment godoc
// @Summary Create a new deployment
// @Description Create a new agent deployment
// @Tags deployments
// @Accept json
// @Produce json
// @Param deployment body CreateDeploymentRequest true "Deployment creation request"
// @Success 201 {object} AgentDeployment
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /deployments [post]
func (h *Handler) CreateDeployment(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateDeploymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	deployment, err := h.service.CreateDeployment(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, deployment)
}

// GetDeployment godoc
// @Summary Get deployment by ID
// @Description Get a deployment's details by its ID
// @Tags deployments
// @Accept json
// @Produce json
// @Param id path string true "Deployment ID"
// @Success 200 {object} AgentDeployment
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /deployments/{id} [get]
func (h *Handler) GetDeployment(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deploymentID := c.Param("id")

	deployment, err := h.service.GetDeployment(c.Request.Context(), deploymentID, userID)
	if err != nil {
		if err.Error() == "permission denied" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, deployment)
}

// UpdateDeployment godoc
// @Summary Update deployment
// @Description Update a deployment's configuration
// @Tags deployments
// @Accept json
// @Produce json
// @Param id path string true "Deployment ID"
// @Param deployment body UpdateDeploymentRequest true "Deployment update request"
// @Success 200 {object} AgentDeployment
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /deployments/{id} [put]
func (h *Handler) UpdateDeployment(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deploymentID := c.Param("id")

	var req UpdateDeploymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	deployment, err := h.service.UpdateDeployment(c.Request.Context(), deploymentID, &req, userID)
	if err != nil {
		if err.Error() == "only owner can update deployment" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, deployment)
}

// DeleteDeployment godoc
// @Summary Delete deployment
// @Description Delete a deployment
// @Tags deployments
// @Accept json
// @Produce json
// @Param id path string true "Deployment ID"
// @Param force query bool false "Force delete"
// @Success 204
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /deployments/{id} [delete]
func (h *Handler) DeleteDeployment(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deploymentID := c.Param("id")
	force := c.Query("force") == "true"

	if err := h.service.DeleteDeployment(c.Request.Context(), deploymentID, userID, force); err != nil {
		if err.Error() == "only owner can delete deployment" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// ListDeployments godoc
// @Summary List deployments
// @Description List deployments with filters and pagination
// @Tags deployments
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Param agent_id query string false "Filter by agent ID"
// @Param agent_type query string false "Filter by agent type"
// @Param target_type query string false "Filter by target type"
// @Param status query string false "Filter by status"
// @Param search query string false "Search keyword"
// @Success 200 {object} ListDeploymentsResponse
// @Failure 401 {object} ErrorResponse
// @Router /deployments [get]
func (h *Handler) ListDeployments(c *gin.Context) {
	userID := c.GetString("user_id")

	var req ListDeploymentsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.UserID = userID

	resp, err := h.service.ListDeployments(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// StartDeployment godoc
// @Summary Start deployment
// @Description Start a stopped deployment
// @Tags deployments
// @Accept json
// @Produce json
// @Param id path string true "Deployment ID"
// @Success 200 {object} DeploymentActionResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /deployments/{id}/start [post]
func (h *Handler) StartDeployment(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deploymentID := c.Param("id")

	if err := h.service.StartDeployment(c.Request.Context(), deploymentID, userID); err != nil {
		if err.Error() == "permission denied" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, DeploymentActionResponse{
		DeploymentID: deploymentID,
		Action:       "start",
		Status:       DeploymentStatusStarting,
		Message:      "Deployment is starting",
	})
}

// StopDeployment godoc
// @Summary Stop deployment
// @Description Stop a running deployment
// @Tags deployments
// @Accept json
// @Produce json
// @Param id path string true "Deployment ID"
// @Param force query bool false "Force stop"
// @Success 200 {object} DeploymentActionResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /deployments/{id}/stop [post]
func (h *Handler) StopDeployment(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deploymentID := c.Param("id")
	force := c.Query("force") == "true"

	if err := h.service.StopDeployment(c.Request.Context(), deploymentID, userID, force); err != nil {
		if err.Error() == "permission denied" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, DeploymentActionResponse{
		DeploymentID: deploymentID,
		Action:       "stop",
		Status:       DeploymentStatusStopping,
		Message:      "Deployment is stopping",
	})
}

// RestartDeployment godoc
// @Summary Restart deployment
// @Description Restart a deployment
// @Tags deployments
// @Accept json
// @Produce json
// @Param id path string true "Deployment ID"
// @Param force query bool false "Force restart"
// @Success 200 {object} DeploymentActionResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /deployments/{id}/restart [post]
func (h *Handler) RestartDeployment(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deploymentID := c.Param("id")
	force := c.Query("force") == "true"

	if err := h.service.RestartDeployment(c.Request.Context(), deploymentID, userID, force); err != nil {
		if err.Error() == "permission denied" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, DeploymentActionResponse{
		DeploymentID: deploymentID,
		Action:       "restart",
		Status:       DeploymentStatusRestarting,
		Message:      "Deployment is restarting",
	})
}

// GetDeploymentEvents godoc
// @Summary Get deployment events
// @Description Get events for a deployment
// @Tags deployments
// @Accept json
// @Produce json
// @Param id path string true "Deployment ID"
// @Param limit query int false "Limit results" default(100)
// @Success 200 {array} DeploymentEvent
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /deployments/{id}/events [get]
func (h *Handler) GetDeploymentEvents(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deploymentID := c.Param("id")
	limit := 100

	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}

	events, err := h.service.GetDeploymentEvents(c.Request.Context(), deploymentID, userID, limit)
	if err != nil {
		if err.Error() == "permission denied" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

// GetDeploymentLogs godoc
// @Summary Get deployment logs
// @Description Get logs from a deployment
// @Tags deployments
// @Accept json
// @Produce json
// @Param id path string true "Deployment ID"
// @Param lines query int false "Number of lines" default(100)
// @Success 200 {object} GetLogsResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /deployments/{id}/logs [get]
func (h *Handler) GetDeploymentLogs(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deploymentID := c.Param("id")
	lines := 100

	if l := c.Query("lines"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			lines = n
		}
	}

	logs, err := h.service.GetDeploymentLogs(c.Request.Context(), deploymentID, userID, lines)
	if err != nil {
		if err.Error() == "permission denied" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, logs)
}

// GetDeploymentMetrics godoc
// @Summary Get deployment metrics
// @Description Get metrics from a deployment
// @Tags deployments
// @Accept json
// @Produce json
// @Param id path string true "Deployment ID"
// @Success 200 {object} GetMetricsResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /deployments/{id}/metrics [get]
func (h *Handler) GetDeploymentMetrics(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deploymentID := c.Param("id")

	metrics, err := h.service.GetDeploymentMetrics(c.Request.Context(), deploymentID, userID)
	if err != nil {
		if err.Error() == "permission denied" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, metrics)
}

// GetAvailableNodes godoc
// @Summary Get available nodes
// @Description Get available nodes for deployment
// @Tags deployments
// @Accept json
// @Produce json
// @Param target_type query string true "Target type (harvest|k8s|edge)"
// @Param region query string false "Filter by region"
// @Success 200 {array} NodeInfo
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /deployments/nodes [get]
func (h *Handler) GetAvailableNodes(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	targetType := DeploymentTarget(c.Query("target_type"))
	region := c.Query("region")

	if targetType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "target_type is required"})
		return
	}

	nodes, err := h.service.GetAvailableNodes(c.Request.Context(), targetType, region)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, nodes)
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}
