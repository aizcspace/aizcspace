// Package projects provides module initialization
package projects

import (
	"gaas-platform/backend/internal/billing/repository"
	billingService "gaas-platform/backend/internal/billing/service"
	billingTypes "gaas-platform/backend/internal/billing/types"
	"gaas-platform/backend/internal/projects/api"
	"gaas-platform/backend/internal/projects/domain"
	projectRepo "gaas-platform/backend/internal/projects/repository"
	projectService "gaas-platform/backend/internal/projects/service"
	tokenRepo "gaas-platform/backend/internal/token/repository"
	tokenService "gaas-platform/backend/internal/token/service"
	tokenTypes "gaas-platform/backend/internal/token/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents projects module
type Module struct {
	Handler *api.Handler
}

// NewModule creates a new projects module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate domain models
	db.AutoMigrate(
		&domain.Project{},
		&domain.Member{},
	)

	// Create repository
	projectRepo := projectRepo.NewGormRepository(db)

	// Create service
	projectService := projectService.NewService(projectRepo)

	// Create billing repository and service for integration
	billingRepo := repository.NewGormBillingRepository(db)
	billingSvc := billingService.NewBillingService(billingRepo, nil)

	// Create token repository and service for integration
	tokenRepo := tokenRepo.NewGormTokenRepository(db)
	tokenSvc := tokenService.NewTokenService(tokenRepo, nil)

	// Auto-migrate billing and token tables (idempotent)
	db.AutoMigrate(
		&billingTypes.Charge{},
		&billingTypes.Wallet{},
		&billingTypes.Transaction{},
		&billingTypes.PricingTier{},
		&billingTypes.UsageRecord{},
		&tokenTypes.Balance{},
		&tokenTypes.Transaction{},
		&tokenTypes.Staking{},
	)

	// Create handler
	handler := api.NewHandler(projectService, billingSvc, tokenSvc)

	return &Module{
		Handler: handler,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
}
