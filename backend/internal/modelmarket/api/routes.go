// Package api provides route registration for model market API
package api

import (
	"github.com/gin-gonic/gin"
)

// RegisterPublicRoutes registers public model market routes
func RegisterPublicRoutes(router *gin.RouterGroup, h *Handler) {
	// Public model listing (read-only)
	router.GET("/models", h.ListModels)
	router.GET("/models/:id", h.GetModel)
	router.POST("/estimate", h.EstimateCost)
}

// RegisterPrivateRoutes registers authenticated model market routes
func RegisterPrivateRoutes(router *gin.RouterGroup, h *Handler) {
	// Model management
	router.POST("/models", h.RegisterModel)
	router.PUT("/models/:id", h.UpdateModel)
	router.DELETE("/models/:id", h.DeleteModel)

	// Sharing
	router.POST("/models/:id/share", h.ShareModel)
	router.DELETE("/models/:id/share", h.UnshareModel)

	// Usage
	router.GET("/models/:id/usage", h.GetModelUsage)
	router.GET("/usage", h.GetUsage)

	// Model calling
	router.POST("/call", h.CallModel)

	// API Keys
	router.GET("/api-keys", h.ListAPIKeys)
	router.POST("/api-keys", h.AddAPIKey)
	router.DELETE("/api-keys/:id", h.DeleteAPIKey)
}
