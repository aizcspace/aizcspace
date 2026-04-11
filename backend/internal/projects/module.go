// Package projects provides module initialization
package projects

import (
	"gaas-platform/backend/internal/projects/api"
	"gaas-platform/backend/internal/projects/domain"
	"gaas-platform/backend/internal/projects/repository"
	"gaas-platform/backend/internal/projects/service"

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
	projectRepo := repository.NewGormRepository(db)

	// Create service
	projectService := service.NewService(projectRepo)

	// Create handler
	handler := api.NewHandler(projectService)

	return &Module{
		Handler: handler,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
}
