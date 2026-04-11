// Package billing provides module initialization
package billing

import (
	"gaas-platform/backend/internal/billing/api"
	"gaas-platform/backend/internal/billing/repository"
	"gaas-platform/backend/internal/billing/service"
	"gaas-platform/backend/internal/billing/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents billing module
type Module struct {
	Handler *api.Handler
}

// NewModule creates a new billing module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate types
	db.AutoMigrate(
		&types.Charge{},
		&types.Wallet{},
		&types.Transaction{},
		&types.PricingTier{},
		&types.UsageRecord{},
	)

	// Create repository
	repo := repository.NewGormBillingRepository(db)

	// Create service
	svc := service.NewBillingService(repo, nil)

	// Create handler
	handler := api.NewHandler(svc)

	return &Module{
		Handler: handler,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	if m.Handler != nil {
		m.Handler.RegisterRoutes(router)
	}
}
