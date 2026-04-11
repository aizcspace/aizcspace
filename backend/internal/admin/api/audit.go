package api

import (
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/admin/service"

	"github.com/gin-gonic/gin"
)

// ListAuditLogs lists audit logs with filters
func (h *Handler) ListAuditLogs(c *gin.Context) {
	var req service.ListAuditLogsRequest

	// Parse query parameters
	req.AdminID = c.Query("admin_id")
	req.Action = c.Query("action")
	req.TargetType = c.Query("target_type")
	req.TargetID = c.Query("target_id")
	req.Status = c.Query("status")

	// Parse time range
	if startTime := c.Query("start_time"); startTime != "" {
		if t, err := time.Parse(time.RFC3339, startTime); err == nil {
			req.StartTime = &t
		}
	}
	if endTime := c.Query("end_time"); endTime != "" {
		if t, err := time.Parse(time.RFC3339, endTime); err == nil {
			req.EndTime = &t
		}
	}

	req.Offset, req.Limit = parsePagination(c)

	logs, total, err := h.auditService.ListAuditLogs(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": logs,
			"total": total,
		},
	})
}

// GetAuditLog gets an audit log by ID
func (h *Handler) GetAuditLog(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: "invalid id"})
		return
	}

	log, err := h.auditService.GetAuditLog(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: log})
}

// GetAuditStats gets audit log statistics
func (h *Handler) GetAuditStats(c *gin.Context) {
	// Parse time range
	startTime := time.Now().AddDate(0, 0, -30) // Default to last 30 days
	endTime := time.Now()

	if start := c.Query("start_time"); start != "" {
		if t, err := time.Parse(time.RFC3339, start); err == nil {
			startTime = t
		}
	}
	if end := c.Query("end_time"); end != "" {
		if t, err := time.Parse(time.RFC3339, end); err == nil {
			endTime = t
		}
	}

	stats, err := h.auditService.GetStats(c.Request.Context(), startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: stats})
}

// ListUserOperations lists user operations
func (h *Handler) ListUserOperations(c *gin.Context) {
	offset, limit := parsePagination(c)

	// Filter by admin if specified
	adminID := c.Query("admin_id")
	if adminID != "" {
		operations, total, err := h.auditService.ListAdminOperations(c.Request.Context(), adminID, offset, limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
			return
		}
		c.JSON(http.StatusOK, Response{
			Data: map[string]interface{}{
				"items": operations,
				"total": total,
			},
		})
		return
	}

	// Filter by user if specified
	userID := c.Query("user_id")
	if userID != "" {
		operations, total, err := h.auditService.ListUserOperations(c.Request.Context(), userID, offset, limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
			return
		}
		c.JSON(http.StatusOK, Response{
			Data: map[string]interface{}{
				"items": operations,
				"total": total,
			},
		})
		return
	}

	c.JSON(http.StatusBadRequest, Response{Error: "admin_id or user_id required"})
}

// GetUserOperations gets operations for a specific user
func (h *Handler) GetUserOperations(c *gin.Context) {
	userID := c.Param("user_id")
	offset, limit := parsePagination(c)

	operations, total, err := h.auditService.ListUserOperations(c.Request.Context(), userID, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": operations,
			"total": total,
		},
	})
}
