// Package launchpad provides AI project token launchpad functionality
package launchpad

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents launchpad module
type Module struct {
	db *gorm.DB
}

// NewModule creates a new launchpad module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate launchpad models
	db.AutoMigrate(
		&Project{},
		&Sale{},
		&Contribution{},
	)

	return &Module{
		db: db,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	RegisterRoutes(router, m.db)
}
