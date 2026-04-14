// Package aiapi provides miner AI API module
package aiapi

import (
	"gaas-platform/backend/internal/miner/aiapi/repository"
	"gaas-platform/backend/internal/miner/aiapi/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents miner AI API module
type Module struct {
	handler *Handler
}

// Handler represents HTTP handler
type Handler struct {
	service *service.AIService
}

// NewModule creates a new miner AI API module
func NewModule(db *gorm.DB, walletSvc service.WalletService, earningsSvc service.EarningsService, bifrostClient service.BifrostClient) (*Module, error) {
	// Migrate tables
	if err := repository.MigrateTables(db); err != nil {
		return nil, err
	}

	// Create repositories
	apiKeyRepo := repository.NewGormAPIKeyRepository(db)
	usageRepo := repository.NewGormUsageRepository(db)

	// Create service
	aiService := service.NewAIService(
		apiKeyRepo,
		usageRepo,
		walletSvc,
		earningsSvc,
		bifrostClient,
		nil, // Rate limiter
		nil, // Config
		nil, // Logger
	)

	handler := &Handler{
		service: aiService,
	}

	return &Module{
		handler: handler,
	}, nil
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// RegisterRoutes registers HTTP routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	v1 := router.Group("/v1/miner/ai")

	// OpenAI compatible API
	v1.GET("/models", h.ListModels)
	v1.POST("/chat/completions", h.ChatCompletion)

	// API Key management
	v1.POST("/keys", h.CreateAPIKey)
	v1.GET("/keys", h.ListAPIKeys)
	v1.GET("/keys/:id", h.GetAPIKey)
	v1.DELETE("/keys/:id", h.DeleteAPIKey)

	// Usage
	v1.GET("/usage", h.GetUsage)
	v1.GET("/usage/:key_id", h.GetAPIKeyUsage)
	v1.GET("/pricing", h.GetPricing)
}
