// Package talent provides module initialization
package talent

import (
	"gaas-platform/backend/internal/talent/api"
	"gaas-platform/backend/internal/talent/repository"
	"gaas-platform/backend/internal/talent/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents talent module
type Module struct {
	db      *gorm.DB
	repo    *repository.Repository
	handler *api.Handler
}

// NewModule creates a new talent module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate types per CLAUDE.md schema
	db.AutoMigrate(
		&types.Talent{},
		&types.Experience{},
		&types.Education{},
		&types.PortfolioProject{},
		&types.Project{},
		&types.Application{},
		&types.Contract{},
		&types.Milestone{},
		&types.Resume{},
		&types.Match{},
		&types.Hire{},
		&types.Payment{},
		&types.Recruitment{},
		&types.Report{},
	)

	repo := repository.New(db)

	return &Module{
		db:      db,
		repo:    repo,
		handler: api.NewHandler(db),
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}
