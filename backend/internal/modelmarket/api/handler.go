// Package api provides HTTP handlers for model market API
package api

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/modelmarket/models"
	"gaas-platform/backend/internal/modelmarket/service"

	"github.com/gin-gonic/gin"
)

// Handler handles model market API requests
type Handler struct {
	modelSvc service.ModelService
	router   service.Router
}

// NewHandler creates a new model market handler
func NewHandler(modelSvc service.ModelService, router service.Router) *Handler {
	return &Handler{
		modelSvc: modelSvc,
		router:   router,
	}
}

// RegisterRoutes registers model market routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// Model routes
	models := router.Group("/models")
	{
		models.GET("", h.ListModels)
		models.POST("", h.RegisterModel)
		models.GET("/:id", h.GetModel)
		models.PUT("/:id", h.UpdateModel)
		models.DELETE("/:id", h.DeleteModel)

		// Sharing
		models.POST("/:id/share", h.ShareModel)
		models.DELETE("/:id/share", h.UnshareModel)

		// Usage
		models.GET("/:id/usage", h.GetModelUsage)
	}

	// Model calling
	models.POST("/call", h.CallModel)
	models.POST("/estimate", h.EstimateCost)

	// API Keys
	apiKeys := router.Group("/api-keys")
	{
		apiKeys.GET("", h.ListAPIKeys)
		apiKeys.POST("", h.AddAPIKey)
		apiKeys.DELETE("/:id", h.DeleteAPIKey)
	}

	// Usage
	usage := router.Group("/usage")
	{
		usage.GET("", h.GetUsage)
	}
}

// getUserID extracts user ID from request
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

// ListModelsRequest represents list models request
type ListModelsRequest struct {
	OwnerID    string `form:"owner_id"`
	Ownership  string `form:"ownership"`
	Visibility string `form:"visibility"`
	Status     string `form:"status"`
	Provider   string `form:"provider"`
	Page       int    `form:"page"`
	PageSize   int    `form:"page_size"`
}

// ListModels lists models
func (h *Handler) ListModels(c *gin.Context) {
	var req ListModelsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	listReq := &service.ListModelsRequest{
		OwnerID:    req.OwnerID,
		Page:       req.Page,
		PageSize:   req.PageSize,
	}

	if req.Ownership != "" {
		listReq.Ownership = models.ModelOwnership(req.Ownership)
	}
	if req.Visibility != "" {
		listReq.Visibility = models.Visibility(req.Visibility)
	}
	if req.Status != "" {
		listReq.Status = models.ModelStatus(req.Status)
	}
	if req.Provider != "" {
		listReq.Provider = models.ModelProvider(req.Provider)
	}

	models, total, err := h.modelSvc.ListModels(c.Request.Context(), listReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": models,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// RegisterModelRequest represents register model request
type RegisterModelRequest struct {
	Name         string            `json:"name" binding:"required"`
	Provider     string            `json:"provider" binding:"required"`
	DisplayName  string            `json:"display_name"`
	Description  string            `json:"description"`
	Version      string            `json:"version"`
	APIKeyID     string            `json:"api_key_id"`
	Endpoint     string            `json:"endpoint"`
	Capabilities map[string]bool   `json:"capabilities"`
}

// RegisterModel registers a new model
func (h *Handler) RegisterModel(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req RegisterModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.RegisterModelRequest{
		OwnerID:      userID,
		Name:         req.Name,
		Provider:     models.ModelProvider(req.Provider),
		DisplayName:  req.DisplayName,
		Description:  req.Description,
		Version:      req.Version,
		APIKeyID:     req.APIKeyID,
		Endpoint:     req.Endpoint,
		Capabilities: req.Capabilities,
	}

	model, err := h.modelSvc.RegisterModel(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": model})
}

// GetModel gets a model by ID
func (h *Handler) GetModel(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "model ID is required"})
		return
	}

	model, err := h.modelSvc.GetModel(c.Request.Context(), id)
	if err != nil {
		if err == service.ErrModelNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": model})
}

// UpdateModelRequest represents update model request
type UpdateModelRequest struct {
	DisplayName    string  `json:"display_name"`
	Description    string  `json:"description"`
	Status         string  `json:"status"`
	PricePerToken  float64 `json:"price_per_token"`
	PricePerCall   float64 `json:"price_per_call"`
	MaxPricePerCall float64 `json:"max_price_per_call"`
	DailyQuota     int     `json:"daily_quota"`
	TotalQuota     int     `json:"total_quota"`
}

// UpdateModel updates a model
func (h *Handler) UpdateModel(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "model ID is required"})
		return
	}

	var req UpdateModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.UpdateModelRequest{
		ID:             id,
		DisplayName:    req.DisplayName,
		Description:    req.Description,
		PricePerToken: req.PricePerToken,
		PricePerCall:   req.PricePerCall,
		MaxPricePerCall: req.MaxPricePerCall,
		DailyQuota:    req.DailyQuota,
		TotalQuota:    req.TotalQuota,
	}

	if req.Status != "" {
		svcReq.Status = models.ModelStatus(req.Status)
	}

	model, err := h.modelSvc.UpdateModel(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	// Verify ownership
	if model.OwnerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "not the model owner"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": model})
}

// DeleteModel deletes a model
func (h *Handler) DeleteModel(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "model ID is required"})
		return
	}

	// Check ownership first
	model, err := h.modelSvc.GetModel(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if model.OwnerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "not the model owner"})
		return
	}

	if err := h.modelSvc.DeleteModel(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "model deleted"})
}

// ShareModelRequest represents share model request
type ShareModelRequest struct {
	PricePerToken  float64  `json:"price_per_token"`
	PricePerCall   float64  `json:"price_per_call"`
	DailyQuota     int      `json:"daily_quota"`
	TotalQuota     int      `json:"total_quota"`
	AllowedUsers   []string `json:"allowed_users"`
	BlockedUsers   []string `json:"blocked_users"`
	MinAITBalance  float64  `json:"min_ait_balance"`
	OwnerShare     float64  `json:"owner_share"`
	PlatformShare  float64  `json:"platform_share"`
}

// ShareModel enables model sharing
func (h *Handler) ShareModel(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "model ID is required"})
		return
	}

	var req ShareModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// Check ownership
	model, err := h.modelSvc.GetModel(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if model.OwnerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "not the model owner"})
		return
	}

	config := &models.ShareConfig{
		Enabled:       true,
		PricePerToken: req.PricePerToken,
		PricePerCall:  req.PricePerCall,
		DailyQuota:    req.DailyQuota,
		TotalQuota:    req.TotalQuota,
		AllowedUsers:  req.AllowedUsers,
		BlockedUsers:  req.BlockedUsers,
		MinAITBalance: req.MinAITBalance,
		OwnerShare:    req.OwnerShare,
		PlatformShare: req.PlatformShare,
	}

	if config.OwnerShare == 0 {
		config.OwnerShare = 0.9
	}
	if config.PlatformShare == 0 {
		config.PlatformShare = 0.1
	}

	if err := h.modelSvc.ShareModel(c.Request.Context(), id, config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "model shared"})
}

// UnshareModel disables model sharing
func (h *Handler) UnshareModel(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "model ID is required"})
		return
	}

	// Check ownership
	model, err := h.modelSvc.GetModel(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if model.OwnerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "not the model owner"})
		return
	}

	if err := h.modelSvc.UnshareModel(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "model unshared"})
}

// GetModelUsage gets usage for a model
func (h *Handler) GetModelUsage(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "model ID is required"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	records, total, err := h.modelSvc.GetModelUsage(c.Request.Context(), id, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": records,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// CallModelRequest represents call model request
type CallModelRequest struct {
	Model       string                 `json:"model" binding:"required"`
	Provider    string                  `json:"provider"`
	Messages    []models.Message        `json:"messages" binding:"required"`
	System      string                  `json:"system"`
	Temperature float64                 `json:"temperature"`
	MaxTokens   int                     `json:"max_tokens"`
	TopP        float64                 `json:"top_p"`
	Stream      bool                    `json:"stream"`
	Tools       []models.Tool           `json:"tools"`
	Metadata    map[string]interface{}  `json:"metadata"`
}

// CallModel calls a model with intelligent routing
func (h *Handler) CallModel(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req CallModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	modelReq := &models.ModelCallRequest{
		Model:       req.Model,
		Provider:    models.ModelProvider(req.Provider),
		Messages:    req.Messages,
		System:      req.System,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		TopP:        req.TopP,
		Stream:      req.Stream,
		Tools:       req.Tools,
		Metadata:    req.Metadata,
	}

	response, err := h.router.RouteAndCall(c.Request.Context(), modelReq, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": response})
}

// EstimateCostRequest represents cost estimate request
type EstimateCostRequest struct {
	ModelName    string `json:"model_name" binding:"required"`
	InputTokens  int    `json:"input_tokens" binding:"required"`
	OutputTokens int    `json:"output_tokens"`
}

// EstimateCost estimates cost for a model call
func (h *Handler) EstimateCost(c *gin.Context) {
	var req EstimateCostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if req.OutputTokens == 0 {
		req.OutputTokens = req.InputTokens / 4 // Estimate output
	}

	estimate, err := h.modelSvc.EstimateCost(c.Request.Context(), req.ModelName, req.InputTokens, req.OutputTokens)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": estimate})
}

// AddAPIKeyRequest represents add API key request
type AddAPIKeyRequest struct {
	Provider     string `json:"provider" binding:"required"`
	Name         string `json:"name"`
	APIKey       string `json:"api_key" binding:"required"`
	DefaultModel string `json:"default_model"`
}

// AddAPIKey adds a user API key
func (h *Handler) AddAPIKey(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req AddAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.AddAPIKeyRequest{
		UserID:       userID,
		Provider:     models.ModelProvider(req.Provider),
		Name:         req.Name,
		APIKey:       req.APIKey,
		DefaultModel: req.DefaultModel,
	}

	apiKey, err := h.modelSvc.AddAPIKey(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": apiKey})
}

// DeleteAPIKey deletes a user API key
func (h *Handler) DeleteAPIKey(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "API key ID is required"})
		return
	}

	if err := h.modelSvc.DeleteAPIKey(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "API key deleted"})
}

// ListAPIKeys lists user's API keys
func (h *Handler) ListAPIKeys(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	keys, err := h.modelSvc.ListAPIKeys(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	// Mask API keys for security
	for _, key := range keys {
		if len(key.APIKeyHash) > 8 {
			key.APIKeyHash = "****" + key.APIKeyHash[len(key.APIKeyHash)-8:]
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": keys})
}

// GetUsage gets user's usage records
func (h *Handler) GetUsage(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	records, total, err := h.modelSvc.GetUsage(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": records,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}
