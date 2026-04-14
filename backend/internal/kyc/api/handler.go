package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/kyc/provider"
	"gaas-platform/backend/internal/kyc/service"
	"gaas-platform/backend/internal/kyc/types"
)

// Handler KYC处理器
type Handler struct {
	kycService     *service.KYCService
	webhookService *service.WebhookService
}

// NewHandler 创建KYC处理器
func NewHandler(kycService *service.KYCService, webhookService *service.WebhookService) *Handler {
	return &Handler{
		kycService:     kycService,
		webhookService: webhookService,
	}
}

// Apply KYC申请
// POST /api/v1/kyc/apply
func (h *Handler) Apply(c *gin.Context) {
	var req KYCApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证级别
	if !types.IsValidKYCLevel(req.Level) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid KYC level"})
		return
	}

	// 获取用户ID (从auth中间件)
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// 选择提供商
	providerName := req.Provider
	if providerName == "" {
		providerName = h.kycService.SelectProviderByCountry(req.CountryCode)
	}

	// 构建申请请求
	applyReq := &provider.KYCApplyRequest{
		UserID:      userID,
		Provider:    providerName,
		Level:       req.Level,
		CountryCode: req.CountryCode,
		Name:        req.Name,
		IDCardType:  req.IDCardType,
	}

	// 发起申请
	resp, err := h.kycService.Apply(c.Request.Context(), applyReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, KYCApplyResponse{
		ApplyID:     resp.ApplyID,
		RedirectURL: resp.RedirectURL,
		ExpiresAt:   resp.ExpiresAt,
	})
}

// GetStatus 获取KYC状态
// GET /api/v1/kyc/status
func (h *Handler) GetStatus(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	status, err := h.kycService.GetKYCStatus(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, KYCStatusResponse{
		Status: status,
		Level:  types.KYCLevelBasic,
	})
}

// GetVerifyURL 获取验证URL
// GET /api/v1/kyc/verify-url
func (h *Handler) GetVerifyURL(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// 获取申请记录并返回URL
	// 实际实现需要查询数据库
	c.JSON(http.StatusOK, KYCVerifyURLResponse{
		URL:       "",
		ApplyID:   "",
		ExpiresAt: 0,
	})
}

// Callback 回调处理
// POST /api/v1/kyc/callback
func (h *Handler) Callback(c *gin.Context) {
	var req KYCCallbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 根据提供商处理回调
	var err error
	switch req.Provider {
	case types.KYCProviderJumio:
		payload, _ := c.GetRawData()
		_, err = h.handleJumioCallback(c, payload)
	case types.KYCProviderAliyun:
		payload, _ := c.GetRawData()
		_, err = h.handleAliyunCallback(c, payload)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid provider"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, KYCCallbackResponse{
		Success: true,
		Message: "callback processed",
	})
}

// handleJumioCallback 处理Jumio回调
func (h *Handler) handleJumioCallback(c *gin.Context, payload []byte) (*provider.KYCResult, error) {
	return h.webhookService.HandleJumioWebhook(c.Request.Context(), payload)
}

// handleAliyunCallback 处理阿里云回调
func (h *Handler) handleAliyunCallback(c *gin.Context, payload []byte) (*provider.KYCResult, error) {
	return h.webhookService.HandleAliyunWebhook(c.Request.Context(), payload)
}
