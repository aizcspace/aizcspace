// Package websocket provides WebSocket HTTP handlers
package websocket

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler handles WebSocket HTTP requests
type Handler struct {
	hub *Hub
}

// NewHandler creates a new WebSocket handler
func NewHandler(hub *Hub) *Handler {
	return &Handler{hub: hub}
}

// RegisterRoutes registers WebSocket routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/ws", h.ServeWS)
	router.GET("/stats", h.GetStats)
}

// ServeWS handles WebSocket connections
func (h *Handler) ServeWS(c *gin.Context) {
	h.hub.ServeWS(c)
}

// GetStats returns WebSocket statistics
func (h *Handler) GetStats(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"online_users":   h.hub.GetOnlineUsers(),
		"online_clients": h.hub.GetOnlineClients(),
	})
}
