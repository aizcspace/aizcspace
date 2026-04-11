// Package forum provides module initialization
package forum

import (
	"gaas-platform/backend/internal/forum/api"
	"gaas-platform/backend/internal/forum/repository"
	"gaas-platform/backend/internal/forum/service"
	"gaas-platform/backend/internal/forum/types"
	"gaas-platform/backend/internal/forum/websocket"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents forum module
type Module struct {
	Handler         *api.Handler
	WebSocketHandler *websocket.Handler
	Hub             *websocket.Hub
}

// NewModule creates a new forum module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate types
	db.AutoMigrate(
		&types.Post{},
		&types.Category{},
		&types.Tag{},
		&types.Comment{},
		&types.Mention{},
		&types.UserInteraction{},
		&types.Follow{},
		&types.PrivateMessage{},
		&types.Report{},
		&types.SensitiveWord{},
		&types.UserBan{},
		&types.Notification{},
	)

	// Create repository
	repo := repository.NewGormForumRepository(db)

	// Create service
	svc := service.NewForumService(repo)

	// Create handler
	handler := api.NewHandler(svc)

	// Create WebSocket hub and handler
	hub := websocket.NewHub()
	go hub.Run()

	wsHandler := websocket.NewHandler(hub)

	return &Module{
		Handler:         handler,
		WebSocketHandler: wsHandler,
		Hub:             hub,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	if m.Handler != nil {
		m.Handler.RegisterRoutes(router)
	}
	if m.WebSocketHandler != nil {
		m.WebSocketHandler.RegisterRoutes(router)
	}
}
