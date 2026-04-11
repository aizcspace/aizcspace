package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// adminOrgItem represents an organization in admin responses
type adminOrgItem struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	Logo        string    `json:"logo"`
	OwnerID     string    `json:"owner_id"`
	Status      string    `json:"status"`
	Plan        string    `json:"plan"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ListOrganizations returns organizations for admin
// GET /admin/organizations
func (h *Handler) ListOrganizations(c *gin.Context) {
	pageStr := c.Query("page")
	limitStr := c.Query("limit")
	status := c.Query("status")

	page := 1
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	pageSize := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			pageSize = l
		}
	}
	offset := (page - 1) * pageSize

	var items []adminOrgItem
	var total int64

	baseQuery := `
		SELECT id, name, slug, description, logo, owner_id, status, plan, created_at, updated_at
		FROM organizations
		WHERE 1=1
	`
	args := []interface{}{}

	if status != "" && status != "all" {
		baseQuery += " AND status = ?"
		args = append(args, status)
	}

	countQuery := "SELECT COUNT(*) FROM (" + baseQuery + ") t"
	if err := h.db.Raw(countQuery, args...).Scan(&total).Error; err != nil {
		if strings.Contains(err.Error(), "does not exist") || strings.Contains(err.Error(), "42P01") {
			c.JSON(http.StatusOK, Response{
				Data: gin.H{
					"items": []adminOrgItem{},
					"total": 0,
					"page":  page,
					"limit": pageSize,
				},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	query := baseQuery + " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)
	if err := h.db.Raw(query, args...).Scan(&items).Error; err != nil {
		if strings.Contains(err.Error(), "does not exist") || strings.Contains(err.Error(), "42P01") {
			c.JSON(http.StatusOK, Response{
				Data: gin.H{
					"items": []adminOrgItem{},
					"total": 0,
					"page":  page,
					"limit": pageSize,
				},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: gin.H{
			"items": items,
			"total": total,
			"page":  page,
			"limit": pageSize,
		},
	})
}

// UpdateOrganizationStatus updates organization status
// PUT /admin/organizations/:id/status
func (h *Handler) UpdateOrganizationStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "organization id is required"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	result := h.db.Exec("UPDATE organizations SET status = ?, updated_at = ? WHERE id = ?", req.Status, time.Now(), id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to update organization status"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, Response{Error: "organization not found"})
		return
	}

	c.JSON(http.StatusOK, Response{
		Message: "organization status updated",
		Data:    gin.H{"id": id, "status": req.Status},
	})
}
