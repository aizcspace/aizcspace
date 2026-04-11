// Package ad provides module initialization
package ad

import (
	"gaas-platform/backend/internal/ad/api"
	"gaas-platform/backend/internal/ad/repository"
	"gaas-platform/backend/internal/ad/service"
	"gaas-platform/backend/internal/ad/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents ad module
type Module struct {
	Handler *api.Handler
}

// NewModule creates a new ad module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate types
	db.AutoMigrate(
		&types.Ad{},
		&types.Campaign{},
		&types.Advertiser{},
		&types.UserReward{},
		&types.FLClient{},
		&types.FLRound{},
	)

	// Create repository
	adRepo := repository.NewGormAdRepository(db)

	// Create service
	adService := service.NewAdService(adRepo, nil)

	// Create handler
	handler := api.NewHandler(adService)

	return &Module{
		Handler: handler,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
}
