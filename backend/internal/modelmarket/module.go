// Package modelmarket provides AI model marketplace functionality
package modelmarket

import (
	"context"

	"gaas-platform/backend/internal/modelmarket/api"
	"gaas-platform/backend/internal/modelmarket/models"
	"gaas-platform/backend/internal/modelmarket/repository"
	"gaas-platform/backend/internal/modelmarket/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents the model market module
type Module struct {
	Handler     *api.Handler
	AdminHandler *api.AdminHandler
	Service     service.ModelService
	Router      service.Router
}

// NewModule creates a new model market module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate models
	db.AutoMigrate(
		&models.AIModel{},
		&models.ModelUsageRecord{},
		&models.UserAPIKey{},
		&models.PriceTier{},
		&models.ShareRevenue{},
		&models.DiscountRule{},
		&models.EarningRecord{},
		&models.MinerModelSubmission{},
	)

	// Create repositories
	modelRepo := repository.NewGormModelRepository(db)
	apiKeyRepo := repository.NewGormUserAPIKeyRepository(db)
	usageRepo := repository.NewGormUsageRepository(db)
	priceRepo := repository.NewGormPriceTierRepository(db)

	// Create billing service (interface to billing module)
	// In a full implementation, this would be injected or fetched from a service registry
	var billingSvc service.BillingService = &NoOpBillingService{}

	// Create services
	modelSvc := service.NewModelService(
		modelRepo,
		apiKeyRepo,
		usageRepo,
		priceRepo,
		billingSvc,
		nil,
	)

	router := service.NewRouter(
		modelRepo,
		apiKeyRepo,
		modelSvc,
		billingSvc,
		nil,
	)

	// Create handler
	handler := api.NewHandler(modelSvc, router)
	adminHandler := api.NewAdminHandler(modelSvc)

	return &Module{
		Handler:      handler,
		AdminHandler: adminHandler,
		Service:      modelSvc,
		Router:       router,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	if m.Handler != nil {
		m.Handler.RegisterRoutes(router)
	}
	if m.AdminHandler != nil {
		m.AdminHandler.RegisterAdminRoutes(router)
	}
}

// NoOpBillingService is a placeholder billing service for module initialization
// In production, this should be replaced with actual billing module integration
type NoOpBillingService struct{}

// Spend implements BillingService.Spend
func (s *NoOpBillingService) Spend(ctx context.Context, req *service.SpendRequest) error {
	// Placeholder - actual implementation would call billing module
	return nil
}

// GetBalance implements BillingService.GetBalance
func (s *NoOpBillingService) GetBalance(ctx context.Context, userID string) (float64, error) {
	// Placeholder - returns 0 balance
	// Actual implementation would check billing module wallet
	return 0, nil
}

// RecordEarning implements BillingService.RecordEarning
func (s *NoOpBillingService) RecordEarning(ctx context.Context, req *service.EarningRequest) error {
	// Placeholder - actual implementation would call billing module
	return nil
}
