// Package api provides HTTP handlers for notifications
package api

import (
	"context"
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/notifications/types"

	"github.com/gin-gonic/gin"
)

// NotificationServiceIface defines the service contract for the handler
type NotificationServiceIface interface {
	List(ctx context.Context, userID string, req *types.ListNotificationsRequest) ([]*types.Notification, int64, error)
	GetUnreadCount(ctx context.Context, userID string) (int64, error)
	MarkRead(ctx context.Context, id string, userID string) error
	MarkAllRead(ctx context.Context, userID string) error
	Delete(ctx context.Context, id string, userID string) error
	GetStats(ctx context.Context, userID string) (*types.NotificationStats, error)
	Create(ctx context.Context, req *types.CreateNotificationRequest) (*types.Notification, error)
}

// Handler provides HTTP handlers for notification operations
type Handler struct {
	svc NotificationServiceIface
}

// NewHandler creates a new notification handler
func NewHandler(svc NotificationServiceIface) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes registers all notification routes under the given router group
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	n := router.Group("/notifications")
	{
		n.GET("", h.ListNotifications)
		n.GET("/unread-count", h.GetUnreadCount)
		n.GET("/stats", h.GetStats)
		n.PUT("/read-all", h.MarkAllRead)
		n.PUT("/:id/read", h.MarkRead)
		n.DELETE("/:id", h.DeleteNotification)

		// Internal: create notification (service-to-service)
		n.POST("", h.CreateNotification)
	}
}

// getUserID extracts the authenticated user ID from the Gin context.
// Supports both string and numeric (float64) representations set by JWTMiddleware.
func getUserID(c *gin.Context) (string, bool) {
	// Try string first
	if id, exists := c.Get("userID"); exists {
		switch v := id.(type) {
		case string:
			if v != "" {
				return v, true
			}
		case int64:
			return strconv.FormatInt(v, 10), true
		case float64:
			return strconv.FormatInt(int64(v), 10), true
		}
	}
	// Try claims map
	if claims, exists := c.Get("claims"); exists {
		if m, ok := claims.(map[string]interface{}); ok {
			if uid, ok := m["user_id"]; ok {
				switch v := uid.(type) {
				case string:
					return v, true
				case float64:
					return strconv.FormatInt(int64(v), 10), true
				}
			}
			if sub, ok := m["sub"].(string); ok && sub != "" {
				return sub, true
			}
		}
	}
	return "", false
}

// ListNotifications godoc
// GET /api/v1/notifications
// Query params: page, page_size, read (bool), type, category, priority
func (h *Handler) ListNotifications(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req types.ListNotificationsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	list, total, err := h.svc.List(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list notifications"})
		return
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data":    list,
		"meta": gin.H{
			"page":      page,
			"page_size": pageSize,
			"total":     total,
		},
	})
}

// GetUnreadCount godoc
// GET /api/v1/notifications/unread-count
func (h *Handler) GetUnreadCount(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	count, err := h.svc.GetUnreadCount(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get unread count"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data":    gin.H{"unread_count": count},
	})
}

// GetStats godoc
// GET /api/v1/notifications/stats
func (h *Handler) GetStats(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	stats, err := h.svc.GetStats(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data":    stats,
	})
}

// MarkRead godoc
// PUT /api/v1/notifications/:id/read
func (h *Handler) MarkRead(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "notification id is required"})
		return
	}

	if err := h.svc.MarkRead(c.Request.Context(), id, userID); err != nil {
		if err.Error() == "forbidden: notification does not belong to user" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to mark notification as read"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok"})
}

// MarkAllRead godoc
// PUT /api/v1/notifications/read-all
func (h *Handler) MarkAllRead(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.svc.MarkAllRead(c.Request.Context(), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to mark all notifications as read"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok"})
}

// DeleteNotification godoc
// DELETE /api/v1/notifications/:id
func (h *Handler) DeleteNotification(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "notification id is required"})
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id, userID); err != nil {
		if err.Error() == "forbidden: notification does not belong to user" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete notification"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok"})
}

// CreateNotification godoc
// POST /api/v1/notifications
// This is an internal endpoint for service-to-service communication
func (h *Handler) CreateNotification(c *gin.Context) {
	var req types.CreateNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	n, err := h.svc.Create(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create notification"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    0,
		"message": "ok",
		"data":    n,
	})
}
