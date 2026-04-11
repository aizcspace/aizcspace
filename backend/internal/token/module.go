// Package token provides module initialization
package token

import (
	"gaas-platform/backend/internal/token/api"
	"gaas-platform/backend/internal/token/repository"
	"gaas-platform/backend/internal/token/service"
	"gaas-platform/backend/internal/token/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents token module
type Module struct {
	Handler *api.Handler
}

// NewModule creates a new token module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate types
	db.AutoMigrate(&types.Balance{}, &types.Transaction{}, &types.Staking{})

	// Create repository
	tokenRepo := repository.NewGormTokenRepository(db)

	// Create service
	tokenService := service.NewTokenService(tokenRepo, nil)

	// Create handler
	handler := api.NewHandler(tokenService)

	return &Module{
		Handler: handler,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
}
