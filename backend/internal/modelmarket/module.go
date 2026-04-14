// Package modelmarket provides AI model marketplace functionality
package modelmarket

import (
	"log/slog"

	"gaas-platform/backend/internal/gateway/bifrost"
	"gaas-platform/backend/internal/modelmarket/api"
	"gaas-platform/backend/internal/modelmarket/models"
	"gaas-platform/backend/internal/modelmarket/repository"
	"gaas-platform/backend/internal/modelmarket/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents the model market module
type Module struct {
	Handler      *api.Handler
	AdminHandler *api.AdminHandler
	Service      service.ModelService
	Router       service.Router
}

// NewModule creates a new model market module
func NewModule(db *gorm.DB, logger *slog.Logger) *Module {
	if logger == nil {
		logger = slog.Default()
	}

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
		&models.AITAccount{},
		&models.AITTransaction{},
	)

	// Create repositories
	modelRepo := repository.NewGormModelRepository(db)
	apiKeyRepo := repository.NewGormUserAPIKeyRepository(db)
	usageRepo := repository.NewGormUsageRepository(db)
	priceRepo := repository.NewGormPriceTierRepository(db)
	earningRepo := repository.NewGormEarningRepository(db)
	aitAccountRepo := repository.NewGormAITAccountRepository(db)
	aitTxRepo := repository.NewGormAITTransactionRepository(db)

	// Create billing service
	billingSvc := service.NewAITBillingService(aitAccountRepo, aitTxRepo, earningRepo, logger)

	// Create Bifrost client
	bifrostClient := bifrost.DefaultClient()

	// Create services
	modelSvc := service.NewModelService(
		modelRepo,
		apiKeyRepo,
		usageRepo,
		priceRepo,
		billingSvc,
		logger,
	)

	router := service.NewRouter(
		modelRepo,
		apiKeyRepo,
		usageRepo,
		modelSvc,
		billingSvc,
		bifrostClient,
		logger,
	)

	// Resolve circular dependency
	modelSvc.SetRouter(router)
	modelSvc.SetBifrostClient(bifrostClient)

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
