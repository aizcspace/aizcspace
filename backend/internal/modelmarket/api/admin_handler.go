// Package api provides admin HTTP handlers for model market management
package api

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"gaas-platform/backend/internal/modelmarket/models"
	"gaas-platform/backend/internal/modelmarket/service"

	"github.com/gin-gonic/gin"
)

// AdminHandler handles admin model market API requests
type AdminHandler struct {
	modelSvc service.ModelService
}

// NewAdminHandler creates a new admin handler
func NewAdminHandler(modelSvc service.ModelService) *AdminHandler {
	return &AdminHandler{modelSvc: modelSvc}
}

// RegisterAdminRoutes registers admin routes
func (h *AdminHandler) RegisterAdminRoutes(router *gin.RouterGroup) {
	// Admin model management
	admin := router.Group("/admin/models")
	{
		admin.GET("", h.AdminListModels)
		admin.POST("", h.AdminCreateModel)
		admin.POST("/batch", h.AdminBatchCreateModels)
		admin.POST("/import/csv", h.AdminImportModelsCSV)
		admin.POST("/import/json", h.AdminImportModelsJSON)
		admin.GET("/template", h.GetImportTemplate)
		admin.GET("/:id", h.AdminGetModel)
		admin.PUT("/:id", h.AdminUpdateModel)
		admin.DELETE("/:id", h.AdminDeleteModel)
		admin.POST("/sync-from-bifrost", h.AdminSyncFromBifrost)
	}

	// Miner model submissions
	miners := router.Group("/admin/miner-submissions")
	{
		miners.GET("", h.ListMinerSubmissions)
		miners.POST("/:id/approve", h.ApproveMinerModel)
		miners.POST("/:id/reject", h.RejectMinerModel)
	}

	// Public endpoint for miners to submit models
	router.POST("/miner/models/submit", h.SubmitMinerModel)
}

// isAdmin checks if user is admin
func isAdmin(c *gin.Context) bool {
	// Check admin role from context
	if roles, exists := c.Get("roles"); exists {
		if r, ok := roles.([]string); ok {
			for _, role := range r {
				if role == "admin" || role == "super-admin" {
					return true
				}
			}
		}
	}
	// Check admin header for development
	if c.GetHeader("X-Admin-Key") != "" {
		return true
	}
	return false
}

// AdminListModels lists all models for admin
func (h *AdminHandler) AdminListModels(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	provider := c.Query("provider")
	status := c.Query("status")

	listReq := &service.ListModelsRequest{
		Page:     page,
		PageSize: pageSize,
	}

	if provider != "" {
		listReq.Provider = models.ModelProvider(provider)
	}
	if status != "" {
		listReq.Status = models.ModelStatus(status)
	}

	modelList, total, err := h.modelSvc.ListModels(c.Request.Context(), listReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": modelList,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// AdminCreateModelRequest represents admin create model request
type AdminCreateModelRequest struct {
	Name             string            `json:"name" binding:"required"`
	Provider         string            `json:"provider" binding:"required"`
	DisplayName      string            `json:"display_name"`
	Description      string            `json:"description"`
	Category         string            `json:"category"`
	Capabilities     []string          `json:"capabilities"`
	ContextWindow    int               `json:"context_window"`
	PriceInput       float64           `json:"price_input"`
	PriceOutput      float64           `json:"price_output"`
	Status           string            `json:"status"`
	IsOfficial       bool              `json:"is_official"`
	Icon             string            `json:"icon"`
	Color            string            `json:"color"`
	OfficialPrice    string            `json:"official_price"`
	PlatformPrice    string            `json:"platform_price"`
}

// AdminCreateModel creates a new model (admin only)
func (h *AdminHandler) AdminCreateModel(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	var req AdminCreateModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// Set ownership to platform
	ownership := models.OwnershipPlatform
	if !req.IsOfficial {
		ownership = models.OwnershipShared
	}

	status := models.StatusOnline
	if req.Status != "" {
		status = models.ModelStatus(req.Status)
	}

	// Build capabilities JSONB
	caps := make(models.JSONB)
	for _, cap := range req.Capabilities {
		caps[cap] = true
	}

	model := &models.AIModel{
		Name:          req.Name,
		Provider:      models.ModelProvider(req.Provider),
		Ownership:     ownership,
		DisplayName:   req.DisplayName,
		Description:   req.Description,
		ContextWindow: req.ContextWindow,
		Capabilities:  caps,
		PricePerToken: (req.PriceInput + req.PriceOutput) / 2,
		PricePerCall:  req.PriceInput,
		Status:        status,
		Visibility:    models.VisibilityPublic,
	}

	// Set metadata for UI display
	metadata := map[string]interface{}{
		"category":       req.Category,
		"capabilities":   req.Capabilities,
		"icon":           req.Icon,
		"color":          req.Color,
		"official_price": req.OfficialPrice,
		"platform_price": req.PlatformPrice,
		"price_input":    req.PriceInput,
		"price_output":   req.PriceOutput,
	}
	model.SharedConfig = metadata

	createdModel, err := h.modelSvc.CreateModel(c.Request.Context(), model)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": createdModel})
}

// AdminBatchCreateModels creates multiple models at once
func (h *AdminHandler) AdminBatchCreateModels(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	var requests []AdminCreateModelRequest
	if err := c.ShouldBindJSON(&requests); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	var results []interface{}
	var errors []string

	for _, req := range requests {
		ownership := models.OwnershipPlatform
		if !req.IsOfficial {
			ownership = models.OwnershipShared
		}

		status := models.StatusOnline
		if req.Status != "" {
			status = models.ModelStatus(req.Status)
		}

		caps := make(models.JSONB)
		for _, cap := range req.Capabilities {
			caps[cap] = true
		}

		model := &models.AIModel{
			Name:          req.Name,
			Provider:      models.ModelProvider(req.Provider),
			Ownership:     ownership,
			DisplayName:   req.DisplayName,
			Description:   req.Description,
			ContextWindow: req.ContextWindow,
			Capabilities:  caps,
			PricePerToken: (req.PriceInput + req.PriceOutput) / 2,
			PricePerCall:  req.PriceInput,
			Status:        status,
			Visibility:    models.VisibilityPublic,
		}

		metadata := map[string]interface{}{
			"category":       req.Category,
			"capabilities":   req.Capabilities,
			"icon":           req.Icon,
			"color":          req.Color,
			"official_price": req.OfficialPrice,
			"platform_price": req.PlatformPrice,
			"price_input":    req.PriceInput,
			"price_output":   req.PriceOutput,
		}
		model.SharedConfig = metadata

		created, err := h.modelSvc.CreateModel(c.Request.Context(), model)
		if err != nil {
			errors = append(errors, "Failed to create "+req.Name+": "+err.Error())
		} else {
			results = append(results, created)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":   0,
		"data":   results,
		"errors": errors,
		"summary": gin.H{
			"total":   len(requests),
			"success": len(results),
			"failed":  len(errors),
		},
	})
}

// AdminImportModelsCSV imports models from CSV file
func (h *AdminHandler) AdminImportModelsCSV(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "file required"})
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1 // Allow variable fields

	// Read header
	header, err := reader.Read()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "failed to read CSV header"})
		return
	}

	// Create column index map
	colMap := make(map[string]int)
	for i, col := range header {
		colMap[strings.ToLower(strings.TrimSpace(col))] = i
	}

	var results []interface{}
	var errors []string
	lineNum := 1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			errors = append(errors, "Line "+strconv.Itoa(lineNum)+": "+err.Error())
			lineNum++
			continue
		}
		lineNum++

		// Parse required fields
		name := getCSVValue(record, colMap, "name")
		provider := getCSVValue(record, colMap, "provider")

		if name == "" || provider == "" {
			errors = append(errors, "Line "+strconv.Itoa(lineNum)+": name and provider are required")
			continue
		}

		// Parse optional fields
		displayName := getCSVValue(record, colMap, "display_name")
		description := getCSVValue(record, colMap, "description")
		category := getCSVValue(record, colMap, "category")
		icon := getCSVValue(record, colMap, "icon")
		color := getCSVValue(record, colMap, "color")
		officialPrice := getCSVValue(record, colMap, "official_price")
		platformPrice := getCSVValue(record, colMap, "platform_price")

		contextWindow, _ := strconv.Atoi(getCSVValue(record, colMap, "context_window"))
		priceInput, _ := strconv.ParseFloat(getCSVValue(record, colMap, "price_input"), 64)
		priceOutput, _ := strconv.ParseFloat(getCSVValue(record, colMap, "price_output"), 64)

		// Parse capabilities
		var capabilities []string
		if capsStr := getCSVValue(record, colMap, "capabilities"); capsStr != "" {
			capabilities = strings.Split(capsStr, ",")
			for i := range capabilities {
				capabilities[i] = strings.TrimSpace(capabilities[i])
			}
		}

		// Build model
		caps := make(models.JSONB)
		for _, cap := range capabilities {
			caps[cap] = true
		}

		model := &models.AIModel{
			Name:          name,
			Provider:      models.ModelProvider(provider),
			Ownership:     models.OwnershipPlatform,
			DisplayName:   displayName,
			Description:   description,
			ContextWindow: contextWindow,
			Capabilities:  caps,
			PricePerToken: (priceInput + priceOutput) / 2,
			PricePerCall:  priceInput,
			Status:        models.StatusOnline,
			Visibility:    models.VisibilityPublic,
		}

		metadata := map[string]interface{}{
			"category":       category,
			"capabilities":   capabilities,
			"icon":           icon,
			"color":          color,
			"official_price": officialPrice,
			"platform_price": platformPrice,
			"price_input":    priceInput,
			"price_output":   priceOutput,
		}
		model.SharedConfig = metadata

		created, err := h.modelSvc.CreateModel(c.Request.Context(), model)
		if err != nil {
			errors = append(errors, "Line "+strconv.Itoa(lineNum)+" ("+name+"): "+err.Error())
		} else {
			results = append(results, created)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":   0,
		"data":   results,
		"errors": errors,
		"summary": gin.H{
			"total":   lineNum - 1,
			"success": len(results),
			"failed":  len(errors),
		},
	})
}

// AdminImportModelsJSON imports models from JSON file
func (h *AdminHandler) AdminImportModelsJSON(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "file required"})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "failed to read file"})
		return
	}

	var requests []AdminCreateModelRequest
	if err := json.Unmarshal(data, &requests); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid JSON format"})
		return
	}

	var results []interface{}
	var errors []string

	for i, req := range requests {
		ownership := models.OwnershipPlatform
		if !req.IsOfficial {
			ownership = models.OwnershipShared
		}

		status := models.StatusOnline
		if req.Status != "" {
			status = models.ModelStatus(req.Status)
		}

		caps := make(models.JSONB)
		for _, cap := range req.Capabilities {
			caps[cap] = true
		}

		model := &models.AIModel{
			Name:          req.Name,
			Provider:      models.ModelProvider(req.Provider),
			Ownership:     ownership,
			DisplayName:   req.DisplayName,
			Description:   req.Description,
			ContextWindow: req.ContextWindow,
			Capabilities:  caps,
			PricePerToken: (req.PriceInput + req.PriceOutput) / 2,
			PricePerCall:  req.PriceInput,
			Status:        status,
			Visibility:    models.VisibilityPublic,
		}

		metadata := map[string]interface{}{
			"category":       req.Category,
			"capabilities":   req.Capabilities,
			"icon":           req.Icon,
			"color":          req.Color,
			"official_price": req.OfficialPrice,
			"platform_price": req.PlatformPrice,
			"price_input":    req.PriceInput,
			"price_output":   req.PriceOutput,
		}
		model.SharedConfig = metadata

		created, err := h.modelSvc.CreateModel(c.Request.Context(), model)
		if err != nil {
			errors = append(errors, "Item "+strconv.Itoa(i+1)+" ("+req.Name+"): "+err.Error())
		} else {
			results = append(results, created)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":   0,
		"data":   results,
		"errors": errors,
		"summary": gin.H{
			"total":   len(requests),
			"success": len(results),
			"failed":  len(errors),
		},
	})
}

// AdminGetModel gets model details for admin
func (h *AdminHandler) AdminGetModel(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "model ID is required"})
		return
	}

	model, err := h.modelSvc.GetModel(c.Request.Context(), id)
	if err != nil {
		if err == service.ErrModelNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "model not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": model})
}

// AdminUpdateModelRequest represents admin update model request
type AdminUpdateModelRequest struct {
	DisplayName     string   `json:"display_name"`
	Description     string   `json:"description"`
	Category        string   `json:"category"`
	Capabilities    []string `json:"capabilities"`
	ContextWindow   int      `json:"context_window"`
	PriceInput      float64  `json:"price_input"`
	PriceOutput     float64  `json:"price_output"`
	Status          string   `json:"status"`
	Icon            string   `json:"icon"`
	Color           string   `json:"color"`
	OfficialPrice   string   `json:"official_price"`
	PlatformPrice   string   `json:"platform_price"`
}

// AdminUpdateModel updates a model (admin only)
func (h *AdminHandler) AdminUpdateModel(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "model ID is required"})
		return
	}

	var req AdminUpdateModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	model, err := h.modelSvc.GetModel(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	// Update fields
	if req.DisplayName != "" {
		model.DisplayName = req.DisplayName
	}
	if req.Description != "" {
		model.Description = req.Description
	}
	if req.ContextWindow > 0 {
		model.ContextWindow = req.ContextWindow
	}
	if req.PriceInput > 0 || req.PriceOutput > 0 {
		model.PricePerToken = (req.PriceInput + req.PriceOutput) / 2
		model.PricePerCall = req.PriceInput
	}
	if req.Status != "" {
		model.Status = models.ModelStatus(req.Status)
	}

	// Update capabilities
	if len(req.Capabilities) > 0 {
		caps := make(models.JSONB)
		for _, cap := range req.Capabilities {
			caps[cap] = true
		}
		model.Capabilities = caps
	}

	// Update metadata
	metadata := make(map[string]interface{})
	if model.SharedConfig != nil {
		for k, v := range model.SharedConfig {
			metadata[k] = v
		}
	}
	if req.Category != "" {
		metadata["category"] = req.Category
	}
	if req.Capabilities != nil {
		metadata["capabilities"] = req.Capabilities
	}
	if req.Icon != "" {
		metadata["icon"] = req.Icon
	}
	if req.Color != "" {
		metadata["color"] = req.Color
	}
	if req.OfficialPrice != "" {
		metadata["official_price"] = req.OfficialPrice
	}
	if req.PlatformPrice != "" {
		metadata["platform_price"] = req.PlatformPrice
	}
	if req.PriceInput > 0 {
		metadata["price_input"] = req.PriceInput
	}
	if req.PriceOutput > 0 {
		metadata["price_output"] = req.PriceOutput
	}
	model.SharedConfig = metadata

	updated, err := h.modelSvc.UpdateModelFull(c.Request.Context(), model)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": updated})
}

// AdminDeleteModel deletes a model (admin only)
func (h *AdminHandler) AdminDeleteModel(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "model ID is required"})
		return
	}

	if err := h.modelSvc.DeleteModel(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "model deleted"})
}

// AdminSyncFromBifrost syncs models from Bifrost gateway
func (h *AdminHandler) AdminSyncFromBifrost(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	synced, err := h.modelSvc.SyncFromBifrost(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "sync completed",
		"data": gin.H{
			"synced": synced,
		},
	})
}

// getCSVValue safely gets value from CSV record
func getCSVValue(record []string, colMap map[string]int, col string) string {
	if idx, ok := colMap[col]; ok && idx < len(record) {
		return strings.TrimSpace(record[idx])
	}
	return ""
}

// SubmitMinerModelRequest represents miner model submission request
type SubmitMinerModelRequest struct {
	MinerID        string   `json:"miner_id" binding:"required"`
	MinerName      string   `json:"miner_name"`
	ModelName      string   `json:"model_name" binding:"required"`
	Provider       string   `json:"provider" binding:"required"`
	DisplayName    string   `json:"display_name"`
	Description    string   `json:"description"`
	Category       string   `json:"category"`
	Capabilities   []string `json:"capabilities"`
	ContextWindow  int      `json:"context_window"`
	PricePerToken  float64  `json:"price_per_token"`
	APIEndpoint    string   `json:"api_endpoint"`
	Latency        int      `json:"latency"`
	Throughput     int      `json:"throughput"`
	MaxConcurrency int      `json:"max_concurrency"`
}

// SubmitMinerModel allows miners to submit models for approval
func (h *AdminHandler) SubmitMinerModel(c *gin.Context) {
	var req SubmitMinerModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.MinerModelSubmissionRequest{
		MinerID:        req.MinerID,
		MinerName:      req.MinerName,
		ModelName:      req.ModelName,
		Provider:       req.Provider,
		DisplayName:    req.DisplayName,
		Description:    req.Description,
		Category:       req.Category,
		Capabilities:   req.Capabilities,
		ContextWindow:  req.ContextWindow,
		PricePerToken:  req.PricePerToken,
		APIEndpoint:    req.APIEndpoint,
		Latency:        req.Latency,
		Throughput:     req.Throughput,
		MaxConcurrency: req.MaxConcurrency,
	}

	submission, err := h.modelSvc.SubmitMinerModel(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": submission})
}

// ListMinerSubmissions lists miner model submissions for admin review
func (h *AdminHandler) ListMinerSubmissions(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	submissions, total, err := h.modelSvc.ListMinerSubmissions(c.Request.Context(), status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": submissions,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// RejectMinerModelRequest represents reject model request
type RejectMinerModelRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// ApproveMinerModel approves a miner model submission
func (h *AdminHandler) ApproveMinerModel(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	adminID := getUserID(c)
	if adminID == "" {
		adminID = "admin" // fallback for development
	}

	submissionID := c.Param("id")
	if submissionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "submission ID is required"})
		return
	}

	if err := h.modelSvc.ApproveMinerModel(c.Request.Context(), submissionID, adminID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "model approved"})
}

// RejectMinerModel rejects a miner model submission
func (h *AdminHandler) RejectMinerModel(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	adminID := getUserID(c)
	if adminID == "" {
		adminID = "admin" // fallback for development
	}

	submissionID := c.Param("id")
	if submissionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "submission ID is required"})
		return
	}

	var req RejectMinerModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.modelSvc.RejectMinerModel(c.Request.Context(), submissionID, adminID, req.Reason); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "model rejected"})
}

// GetImportTemplate returns import template for admin
func (h *AdminHandler) GetImportTemplate(c *gin.Context) {
	if !isAdmin(c) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "admin access required"})
		return
	}

	format := c.Query("format")
	if format == "csv" {
		c.Header("Content-Type", "text/csv")
		c.Header("Content-Disposition", "attachment; filename=model_import_template.csv")
		c.String(http.StatusOK, "name,provider,display_name,description,category,capabilities,context_window,price_input,price_output,icon,color,official_price,platform_price\n")
		return
	}

	// JSON template
	template := []map[string]interface{}{
		{
			"name":           "gpt-4o",
			"provider":       "openai",
			"display_name":   "GPT-4o",
			"description":    "OpenAI最强大的多模态模型",
			"category":       "llm",
			"capabilities":   []string{"text-generation", "vision", "function-calling"},
			"context_window": 128000,
			"price_input":    2.5,
			"price_output":   10.0,
			"icon":           "🤖",
			"color":          "from-emerald-500 to-teal-500",
			"official_price": "$2.5/M",
			"platform_price": "$2.0/M",
		},
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": template})
}
