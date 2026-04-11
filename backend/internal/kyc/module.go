package kyc

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"

	"gaas-platform/backend/internal/kyc/api"
	"gaas-platform/backend/internal/kyc/provider"
	"gaas-platform/backend/internal/kyc/service"
	"gaas-platform/backend/internal/kyc/types"
)

// Module KYC模块定义
type Module struct {
	kycService     *service.KYCService
	verifyService *service.VerificationService
	webhookService *service.WebhookService
	handler       *api.Handler
	adminHandler   *api.AdminHandler
}

// NewModule 创建KYC模块
func NewModule(jumioConfig provider.JumioConfig, aliyunConfig provider.AliyunConfig, encryptionKey string) (*Module, error) {
	// 创建服务
	kycService := service.NewKYCService()
	verifyService, err := service.NewVerificationService(encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create verification service: %w", err)
	}
	webhookService := service.NewWebhookService(kycService)

	// 注册提供商
	kycService.RegisterProvider(types.KYCProviderJumio, provider.NewJumioProvider(jumioConfig))
	kycService.RegisterProvider(types.KYCProviderAliyun, provider.NewAliyunProvider(aliyunConfig))
	kycService.RegisterProvider(types.KYCProviderMock, provider.NewMockProvider())

	// 创建处理器
	handler := api.NewHandler(kycService)
	adminHandler := api.NewAdminHandler(kycService)

	return &Module{
		kycService:     kycService,
		verifyService: verifyService,
		webhookService: webhookService,
		handler:       handler,
		adminHandler:   adminHandler,
	}, nil
}

// RegisterRoutes 注册路由
func (m *Module) RegisterRoutes(router gin.IRouter) {
	// KYC用户接口
	v1 := router.Group("/api/v1/kyc")
	{
		v1.POST("/apply", m.handler.Apply)
		v1.GET("/status", m.handler.GetStatus)
		v1.GET("/verify-url", m.handler.GetVerifyURL)
		v1.POST("/callback", m.handler.Callback)
	}

	// KYC管理接口
	admin := router.Group("/api/v1/admin/kyc")
	{
		admin.GET("/list", m.adminHandler.List)
		admin.POST("/review", m.adminHandler.Review)
		admin.GET("/:id", m.adminHandler.Detail)
		admin.GET("/by-status", m.adminHandler.ListByStatus)
	}
}

// Init 初始化模块
func (m *Module) Init(ctx context.Context) error {
	// 初始化逻辑
	return nil
}

// Stop 停止模块
func (m *Module) Stop(ctx context.Context) error {
	// 清理逻辑
	return nil
}
