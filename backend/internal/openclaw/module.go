// Package openclaw provides OpenClaw plugin module for GAAS Platform
package openclaw

import (
	"log/slog"

	"gaas-platform/backend/internal/openclaw/plugin"
	"gaas-platform/backend/internal/openclaw/plugin/api"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents the OpenClaw plugin module
type Module struct {
	db      *gorm.DB
	service plugin.PluginService
	handler *api.Handler
	logger  *slog.Logger
}

// NewModule creates a new OpenClaw module
func NewModule(db *gorm.DB, logger *slog.Logger) (*Module, error) {
	// Auto-migrate database tables
	if err := db.AutoMigrate(
		&plugin.OpenClawPlugin{},
		&plugin.Task{},
	); err != nil {
		return nil, err
	}

	// Create service
	service := plugin.NewService(db, logger)

	// Create handler
	handler := api.NewHandler(service)

	return &Module{
		db:      db,
		service: service,
		handler: handler,
		logger:  logger,
	}, nil
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// Close closes the module
func (m *Module) Close() error {
	if m.service != nil {
		return m.service.Close()
	}
	return nil
}

// GetService returns the plugin service
func (m *Module) GetService() plugin.PluginService {
	return m.service
}
