// Package config provides agent configuration module
package config

import (
	"gaas-platform/backend/internal/gateway/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents the agent config module
type Module struct {
	db      *gorm.DB
	service *Service
	handler *Handler
}

// NewModule creates a new agent config module
func NewModule(db *gorm.DB) *Module {
	service := NewService(db)
	handler := NewHandler(service)

	return &Module{
		db:      db,
		service: service,
		handler: handler,
	}
}

// Name returns the module name
func (m *Module) Name() string {
	return "agent-config"
}

// Init initializes the module
func (m *Module) Init() error {
	return m.service.AutoMigrate()
}

// RegisterRoutes registers routes to the router
func (m *Module) RegisterRoutes(router *gin.RouterGroup, authMiddleware *middleware.AuthMiddleware) {
	api := router.Group("/api/v1")
	if authMiddleware != nil {
		api.Use(authMiddleware.RequireAuth())
	}
	m.handler.RegisterRoutes(api)
}

// GetService returns the service instance
func (m *Module) GetService() *Service {
	return m.service
}
