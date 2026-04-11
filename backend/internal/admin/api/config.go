package api

import (
	"net/http"

	"gaas-platform/backend/internal/admin/service"

	"github.com/gin-gonic/gin"
)

// CreateConfig creates a new system config
func (h *Handler) CreateConfig(c *gin.Context) {
	var req service.CreateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	adminID := getAdminID(c)

	config, err := h.configService.CreateConfig(c.Request.Context(), adminID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), adminID, "create", "config", config.ID, map[string]interface{}{
		"category": req.Category,
		"key":      req.Key,
	}, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusCreated, Response{Data: config})
}

// ListConfigs lists configs by category
func (h *Handler) ListConfigs(c *gin.Context) {
	category := c.Query("category")
	if category == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "category is required"})
		return
	}

	offset, limit := parsePagination(c)

	configs, total, err := h.configService.ListConfigs(c.Request.Context(), category, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": configs,
			"total": total,
		},
	})
}

// GetAllConfigs gets all configs
func (h *Handler) GetAllConfigs(c *gin.Context) {
	configs, err := h.configService.ListAllConfigs(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: configs})
}

// GetConfig gets a config by ID
func (h *Handler) GetConfig(c *gin.Context) {
	id := c.Param("id")

	config, err := h.configService.GetConfig(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: config})
}

// GetConfigByKey gets a config by category and key
func (h *Handler) GetConfigByKey(c *gin.Context) {
	category := c.Param("category")
	key := c.Param("key")

	config, err := h.configService.GetConfigByKey(c.Request.Context(), category, key)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: config})
}

// UpdateConfig updates a config
func (h *Handler) UpdateConfig(c *gin.Context) {
	id := c.Param("id")
	adminID := getAdminID(c)

	var req service.UpdateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	config, err := h.configService.UpdateConfig(c.Request.Context(), id, adminID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), adminID, "update", "config", id, map[string]interface{}{
		"category": config.Category,
		"key":      config.Key,
	}, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{Data: config})
}

// UpdateConfigByKey updates a config by category and key
func (h *Handler) UpdateConfigByKey(c *gin.Context) {
	category := c.Param("category")
	key := c.Param("key")
	adminID := getAdminID(c)

	var req struct {
		Value string `json:"value" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	config, err := h.configService.UpdateConfigByKey(c.Request.Context(), category, key, adminID, req.Value)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), adminID, "update", "config", config.ID, map[string]interface{}{
		"category": category,
		"key":      key,
	}, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{Data: config})
}

// DeleteConfig deletes a config
func (h *Handler) DeleteConfig(c *gin.Context) {
	id := c.Param("id")

	if err := h.configService.DeleteConfig(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "delete", "config", id, nil, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{Message: "config deleted"})
}

// GetConfigCategories gets all config categories
func (h *Handler) GetConfigCategories(c *gin.Context) {
	categories := h.configService.GetConfigCategories()
	c.JSON(http.StatusOK, Response{Data: categories})
}
