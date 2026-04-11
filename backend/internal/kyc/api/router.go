package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/kyc/service"
	"gaas-platform/backend/internal/kyc/types"
)

// AdminHandler KYC管理后台处理器
type AdminHandler struct {
	handler *Handler
}

// NewAdminHandler 创建管理后台处理器
func NewAdminHandler(kycService *service.KYCService) *AdminHandler {
	return &AdminHandler{
		handler: NewHandler(kycService),
	}
}

// List KYC列表
// GET /api/v1/admin/kyc/list
func (h *AdminHandler) List(c *gin.Context) {
	var req AdminKYCListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	// 实际实现需要查询数据库
	c.JSON(http.StatusOK, AdminKYCListResponse{
		List:       []*KYCListItem{},
		Total:       0,
		Page:        req.Page,
		PageSize:    req.PageSize,
	})
}

// Review 人工审核
// POST /api/v1/admin/kyc/review
func (h *AdminHandler) Review(c *gin.Context) {
	var req AdminKYCReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证操作
	if req.Action != "approve" && req.Action != "reject" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid action, must be approve or reject"})
		return
	}

	// 实际实现需要更新数据库
	// 更新KYC状态

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "review processed",
	})
}

// Detail KYC详情
// GET /api/v1/admin/kyc/:id
func (h *AdminHandler) Detail(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	// 实际实现需要查询数据库
	c.JSON(http.StatusOK, gin.H{
		"id":         id,
		"user_id":    "",
		"provider":   "",
		"level":      "",
		"status":     "",
		"name":       "",
		"created_at": nil,
		"updated_at": nil,
	})
}

// ListByStatus 按状态列出KYC
// GET /api/v1/admin/kyc/by-status
func (h *AdminHandler) ListByStatus(c *gin.Context) {
	status := c.Query("status")
	if !types.IsValidStatus(status) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}

	// 实际实现需要查询数据库
	c.JSON(http.StatusOK, gin.H{
		"list":  []*KYCListItem{},
		"total": 0,
	})
}
