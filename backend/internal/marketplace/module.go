// Package marketplace provides module initialization
package marketplace

import (
	"gaas-platform/backend/internal/financial/market"
	"gaas-platform/backend/internal/marketplace/api"
	"gaas-platform/backend/internal/marketplace/blockchain"
	"gaas-platform/backend/internal/marketplace/config"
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
		&models.UserPurchase{},
	)

	// Create repositories
	resourceRepo := repository.NewGormResourceRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	versionRepo := repository.NewVersionRepository(db)
	securityReportRepo := repository.NewSecurityReportRepository(db)
	userPurchaseRepo := repository.NewUserPurchaseRepository(db)

	// Create services
	resourceService := services.NewResourceService(resourceRepo, userPurchaseRepo)
	reviewService := services.NewReviewService(reviewRepo, transactionRepo, resourceRepo)
	searchService := services.NewSearchService(resourceRepo, nil)
	versionService := services.NewVersionService(versionRepo, resourceRepo)
	securityService := services.NewSecurityService(securityReportRepo, resourceRepo, services.NewDefaultScanner())
	transactionService := services.NewTransactionService(transactionRepo)

	// Create real payment service with blockchain integration
	userRepo := repository.NewUserRepository(db)
	aptosClient := blockchain.NewAptosClient(&config.DefaultPaymentConfig().AptosConfig)
	paymentService := services.NewPaymentService(
		config.DefaultPaymentConfig(),
		aptosClient,
		resourceRepo,
		userRepo,
		userPurchaseRepo,
		transactionRepo,
		nil, // payoutRepo optional for now
	)

	// Create handler
	handler := api.NewHandler(
		resourceService,
		paymentService,
		reviewService,
		searchService,
		versionService,
		securityService,
	)

	// Create market data service (explicitly using mock provider for now)
	marketDataService := marketdata.NewService(market.NewMockProvider())
	marketDataHandler := api.NewMarketDataHandler(marketDataService)

	// Avoid unused variable warning
	_ = transactionService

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
