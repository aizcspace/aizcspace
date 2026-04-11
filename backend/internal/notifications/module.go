// Package notifications provides the notification module for GAAS Platform
package notifications

import (
	"gaas-platform/backend/internal/notifications/api"
	"gaas-platform/backend/internal/notifications/repository"
	"gaas-platform/backend/internal/notifications/service"
	"gaas-platform/backend/internal/notifications/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module encapsulates the notification module dependencies
type Module struct {
	Handler *api.Handler
	Service *service.NotificationService
}

// NewModule creates and wires the notifications module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate database schema
	db.AutoMigrate(&types.Notification{})

	// Repository
	repo := repository.NewGormNotificationRepository(db)

	// Service
	svc := service.NewNotificationService(repo)

	// Handler
	handler := api.NewHandler(svc)

	return &Module{
		Handler: handler,
		Service: svc,
	}
}

// RegisterRoutes registers the notification routes under the given router group
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
}
