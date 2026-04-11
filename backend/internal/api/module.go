// Package api provides API gateway and routing for GAAS Platform
package api

import (
	"log/slog"

	"gaas-platform/backend/internal/api/gateway"
	"gaas-platform/backend/internal/api/handlers/aimodel"
	"gaas-platform/backend/internal/api/middleware"
	"gaas-platform/backend/internal/api/routes"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents the API module
type Module struct {
	db          *gorm.DB
	router      *routes.Router
	gateway     *gateway.Gateway
	logger      *slog.Logger
}

// NewModule creates a new API module
func NewModule(db *gorm.DB, logger *slog.Logger) (*Module, error) {
	// Create router
	router := routes.NewRouter(db)

	// Create gateway
	gw := gateway.NewGateway()

	// Register all routes
	if err := router.RegisterRoutes(); err != nil {
		return nil, err
	}

	return &Module{
		db:      db,
		router:  router,
		gateway: gw,
		logger:  logger,
	}, nil
}

// RegisterPublicRoutes registers public API routes
func (m *Module) RegisterPublicRoutes(router *gin.Engine) {
	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	// API routes are registered in routes.Router
	// This method is for module interface compatibility
}

// GetRouter returns the gin engine
func (m *Module) GetRouter() *gin.Engine {
	return m.router.GetRouter()
}

// GetGateway returns the API gateway
func (m *Module) GetGateway() *gateway.Gateway {
	return m.gateway
}

// AIModelHandler returns the AI model handler
func (m *Module) AIModelHandler() *aimodel.Handler {
	return aimodel.NewHandler(nil)
}

// JWTMiddleware returns the JWT middleware
func JWTMiddleware() gin.HandlerFunc {
	return middleware.JWTMiddleware()
}

// VersionMiddleware returns the API version middleware
func VersionMiddleware() gin.HandlerFunc {
	return middleware.VersionMiddleware()
}

// RequireVersion returns a middleware that requires specific API versions
func RequireVersion(versions ...string) gin.HandlerFunc {
	return middleware.RequireVersion(versions...)
}
