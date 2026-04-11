// Package miner provides miner module adapter for v2
package miner

import (
	"gaas-platform/backend/internal/miner/api"
	"gaas-platform/backend/internal/miner/repository"
	"gaas-platform/backend/internal/miner/service"
	"gaas-platform/backend/internal/miner/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents miner module
type Module struct {
	Handler *api.Handler
}

// NewModule creates a new miner module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate types
	db.AutoMigrate(
		&types.Miner{},
		&types.Task{},
		&types.Earning{},
	)

	// Create repository
	repo := repository.NewGormMinerRepository(db)

	// Create service
	svc := service.NewMinerService(repo, nil)

	// Create handler
	handler := api.NewHandler(svc)

	return &Module{
		Handler: handler,
	}
}

// RegisterRoutes registers miner routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	if m.Handler != nil {
		m.Handler.RegisterRoutes(router)
	}
}
