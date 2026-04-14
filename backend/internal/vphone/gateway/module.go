// Package gateway provides vphone gateway module
package gateway

import (
	"gaas-platform/backend/internal/vphone/client"
	"gaas-platform/backend/internal/vphone/gateway/repository"
	"gaas-platform/backend/internal/vphone/gateway/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents vphone gateway module
type Module struct {
	gatewaySvc *service.GatewayService
	taskSvc    *service.TaskService
	aiSvc      *service.AIService
	billingSvc *service.BillingService
	handler    *Handler
	config     *service.Config
}

// Handler represents HTTP handler
type Handler struct {
	gatewaySvc *service.GatewayService
	taskSvc    *service.TaskService
	aiSvc      *service.AIService
	billingSvc *service.BillingService
}

// NewModule creates a new vphone gateway module
func NewModule(db *gorm.DB, walletSvc service.WalletService, config *service.Config) (*Module, error) {
	// Migrate tables
	if err := repository.MigrateTables(db); err != nil {
		return nil, err
	}

	// Create repositories
	instanceRepo := repository.NewGormInstanceRepository(db)
	taskRepo := repository.NewGormTaskRepository(db)
	billingRepo := repository.NewGormBillingRepository(db)

	// Create services
	gatewaySvc := service.NewGatewayService(instanceRepo, taskRepo, billingRepo, walletSvc, config, nil)

	// Create ADB control client for real device automation
	adbClient := client.NewADBClient()
	controlClient := service.NewADBControlClient(adbClient, instanceRepo)
	aiSvc := service.NewAIService(controlClient, service.NewMockVisionModel(nil), nil)

	taskSvc := service.NewTaskService(taskRepo, instanceRepo, gatewaySvc, aiSvc, nil)
	// Start task scheduler
	taskSvc.Start()

	billingSvc := service.NewBillingService(billingRepo, walletSvc, config, nil)

	handler := &Handler{
		gatewaySvc: gatewaySvc,
		taskSvc:    taskSvc,
		aiSvc:      aiSvc,
		billingSvc: billingSvc,
	}

	return &Module{
		gatewaySvc: gatewaySvc,
		taskSvc:    taskSvc,
		aiSvc:      aiSvc,
		billingSvc: billingSvc,
		handler:    handler,
		config:     config,
	}, nil
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// RegisterRoutes registers HTTP routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	v1 := router.Group("/v1/vphone/gateway")

	// Rent management
	v1.POST("/rent", h.RentInstances)
	v1.POST("/release", h.ReleaseInstances)
	v1.GET("/instances", h.GetInstances)
	v1.GET("/instances/:id", h.GetInstance)
	v1.POST("/instances/:id/renew", h.RenewInstance)

	// Task management
	v1.POST("/tasks", h.CreateTask)
	v1.POST("/batch-tasks", h.CreateBatchTasks)
	v1.GET("/tasks", h.ListTasks)
	v1.GET("/tasks/:id", h.GetTask)
	v1.PUT("/tasks/:id/cancel", h.CancelTask)

	// AI control
	v1.POST("/ai-action", h.AIAction)
	v1.POST("/ai-vision", h.AIVision)

	// Billing
	v1.GET("/billing/plans", h.GetBillingPlans)
	v1.GET("/billing/records", h.GetBillingRecords)
	v1.GET("/billing/total", h.GetTotalCost)
	v1.POST("/billing/invoice", h.GenerateInvoice)
}
