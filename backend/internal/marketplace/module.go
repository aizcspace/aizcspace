// Package marketplace provides module initialization
package marketplace

import (
	"gaas-platform/backend/internal/marketplace/api"
	"gaas-platform/backend/internal/marketplace/marketdata"
	"gaas-platform/backend/internal/marketplace/models"
	"gaas-platform/backend/internal/marketplace/repository"
	"gaas-platform/backend/internal/marketplace/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents marketplace module
type Module struct {
	Handler           *api.Handler
	MarketDataHandler *api.MarketDataHandler
}

// NewModule creates a new marketplace module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate types
	db.AutoMigrate(
		&models.Resource{},
		&models.ResourceVersion{},
		&models.Review{},
		&models.Transaction{},
		&models.SecurityReport{},
	)

	// Create repositories
	resourceRepo := repository.NewGormResourceRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	versionRepo := repository.NewVersionRepository(db)
	securityReportRepo := repository.NewSecurityReportRepository(db)
	userPurchaseRepo := repository.NewUserPurchaseRepository(db)

	// Create services
	resourceService := services.NewResourceService(resourceRepo)
	reviewService := services.NewReviewService(reviewRepo, transactionRepo, resourceRepo)
	searchService := services.NewSearchService(resourceRepo, nil)
	versionService := services.NewVersionService(versionRepo, resourceRepo)
	securityService := services.NewSecurityService(securityReportRepo, resourceRepo, services.NewDefaultScanner())
	transactionService := services.NewTransactionService(transactionRepo)

	// Create handler - payment service needs more dependencies, use mock for now
	handler := api.NewHandler(
		resourceService,
		nil, // paymentService - needs aptos client and config
		reviewService,
		searchService,
		versionService,
		securityService,
	)

	// Create market data service
	marketDataService := marketdata.NewService()
	marketDataHandler := api.NewMarketDataHandler(marketDataService)

	// Avoid unused variable warning
	_ = transactionService
	_ = userPurchaseRepo

	return &Module{
		Handler:           handler,
		MarketDataHandler: marketDataHandler,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	if m.Handler != nil {
		api.RegisterPublicRoutes(router, m.Handler)
		api.RegisterProtectedRoutes(router, m.Handler)
	}
	if m.MarketDataHandler != nil {
		api.RegisterMarketDataRoutes(router, m.MarketDataHandler)
	}
}
