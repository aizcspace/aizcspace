package admin

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ProxyAdminHandler provides admin APIs for proxy provider and traffic plan management
type ProxyAdminHandler struct {
	service *ProxyProviderService
}

// NewProxyAdminHandler creates a new proxy admin handler
func NewProxyAdminHandler(service *ProxyProviderService) *ProxyAdminHandler {
	return &ProxyAdminHandler{service: service}
}

// ==================== 服务商管理接口 ====================

// ListProxyProviders lists all proxy providers
func (h *ProxyAdminHandler) ListProxyProviders(c *gin.Context) {
	status := c.Query("status")
	if status == "" {
		status = "active"
	}

	providers, err := h.service.ListProviders(c.Request.Context(), status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": providers,
	})
}

// GetProxyProvider gets a proxy provider by ID
func (h *ProxyAdminHandler) GetProxyProvider(c *gin.Context) {
	providerID := c.Param("id")

	provider, err := h.service.GetProvider(c.Request.Context(), providerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": provider,
	})
}

// CreateProxyProvider creates a new proxy provider
func (h *ProxyAdminHandler) CreateProxyProvider(c *gin.Context) {
	var req CreateProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider, err := h.service.CreateProvider(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":    provider,
		"message": "Proxy provider created successfully",
	})
}

// UpdateProxyProvider updates a proxy provider
func (h *ProxyAdminHandler) UpdateProxyProvider(c *gin.Context) {
	providerID := c.Param("id")

	var req CreateProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider, err := h.service.UpdateProvider(c.Request.Context(), providerID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":    provider,
		"message": "Proxy provider updated successfully",
	})
}

// DeleteProxyProvider deletes a proxy provider
func (h *ProxyAdminHandler) DeleteProxyProvider(c *gin.Context) {
	providerID := c.Param("id")

	if err := h.service.DeleteProvider(c.Request.Context(), providerID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Proxy provider deleted successfully",
	})
}

// TestProxyProvider tests a proxy provider connectivity
func (h *ProxyAdminHandler) TestProxyProvider(c *gin.Context) {
	providerID := c.Param("id")

	result, err := h.service.TestProvider(c.Request.Context(), providerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

// ==================== 流量套餐管理接口 ====================

// ListTrafficPlans lists all traffic plans
func (h *ProxyAdminHandler) ListTrafficPlans(c *gin.Context) {
	status := c.Query("status")
	if status == "" {
		status = "active"
	}

	plans, err := h.service.ListTrafficPlans(c.Request.Context(), status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": plans,
	})
}

// GetTrafficPlan gets a traffic plan by ID
func (h *ProxyAdminHandler) GetTrafficPlan(c *gin.Context) {
	planID := c.Param("id")

	plan, err := h.service.GetTrafficPlan(c.Request.Context(), planID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": plan,
	})
}

// CreateTrafficPlan creates a new traffic plan
func (h *ProxyAdminHandler) CreateTrafficPlan(c *gin.Context) {
	var req CreateTrafficPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	plan, err := h.service.CreateTrafficPlan(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":    plan,
		"message": "Traffic plan created successfully",
	})
}

// UpdateTrafficPlan updates a traffic plan
func (h *ProxyAdminHandler) UpdateTrafficPlan(c *gin.Context) {
	planID := c.Param("id")

	var req CreateTrafficPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	plan, err := h.service.UpdateTrafficPlan(c.Request.Context(), planID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":    plan,
		"message": "Traffic plan updated successfully",
	})
}

// DeleteTrafficPlan deletes a traffic plan
func (h *ProxyAdminHandler) DeleteTrafficPlan(c *gin.Context) {
	planID := c.Param("id")

	if err := h.service.DeleteTrafficPlan(c.Request.Context(), planID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Traffic plan deleted successfully",
	})
}

// ==================== 统计报表接口 ====================

// GetTrafficStats gets traffic statistics
func (h *ProxyAdminHandler) GetTrafficStats(c *gin.Context) {
	// Parse date range
	startDateStr := c.DefaultQuery("start_date", time.Now().AddDate(0, 0, -30).Format("2006-01-02"))
	endDateStr := c.DefaultQuery("end_date", time.Now().Format("2006-01-02"))

	startDate, _ := time.Parse("2006-01-02", startDateStr)
	endDate, _ := time.Parse("2006-01-02", endDateStr)
	endDate = endDate.Add(24 * time.Hour) // Include the end date

	stats, err := h.service.GetTrafficStats(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": stats,
	})
}
