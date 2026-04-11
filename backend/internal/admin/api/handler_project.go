package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// adminProjectItem represents a project in admin responses
type adminProjectItem struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Visibility    string    `json:"visibility"`
	Status        string    `json:"status"`
	OwnerUserID   string    `json:"owner_user_id"`
	OwnerName     string    `json:"owner_name"`
	OwnerEmail    string    `json:"owner_email"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ListPendingProjects returns projects pending admin review
// GET /admin/projects/pending
func (h *Handler) ListPendingProjects(c *gin.Context) {
	pageStr := c.Query("page")
	limitStr := c.Query("limit")
	tenantID := c.Query("tenantId")
	domain := c.Query("domain")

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

	var items []adminProjectItem
	var total int64

	// Build base query joining projects with users to get owner email
	baseQuery := `
		SELECT
			p.id, p.name, p.description,
			COALESCE(NULLIF(p.settings->>'visibility', ''), 'private') as visibility,
			p.status, p.owner_id as owner_user_id,
			COALESCE(u.name, '') as owner_name,
			COALESCE(u.email, '') as owner_email,
			p.created_at, p.updated_at
		FROM projects p
		LEFT JOIN users u ON p.owner_id = u.id
		WHERE p.status = ? AND p.deleted_at IS NULL
	`
	args := []interface{}{"pending"}

	if tenantID != "" {
		baseQuery += " AND p.owner_id = ?"
		args = append(args, tenantID)
	}
	if domain != "" {
		baseQuery += " AND (p.name ILIKE ? OR p.description ILIKE ?)"
		searchPattern := "%" + domain + "%"
		args = append(args, searchPattern, searchPattern)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM (" + baseQuery + ") t"
	_ = h.db.Raw(countQuery, args...).Scan(&total)

	// Fetch items with pagination
	query := baseQuery + " ORDER BY p.created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)
	h.db.Raw(query, args...).Scan(&items)

	c.JSON(http.StatusOK, Response{
		Data: gin.H{
			"items": items,
			"total": total,
			"page":  page,
			"limit": pageSize,
		},
	})
}

// ApproveProject approves a pending project
// POST /admin/projects/:id/approve
func (h *Handler) ApproveProject(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "project id is required"})
		return
	}

	result := h.db.Exec("UPDATE projects SET status = ?, updated_at = ? WHERE id = ? AND status = ?", "active", time.Now(), id, "pending")
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to approve project"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, Response{Error: "project not found or already approved"})
		return
	}

	c.JSON(http.StatusOK, Response{
		Message: "project approved successfully",
		Data:    gin.H{"id": id, "status": "active"},
	})
}

// ForceApproveProject force-approves a project (skips some checks)
// POST /admin/projects/:id/force-approve
func (h *Handler) ForceApproveProject(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "project id is required"})
		return
	}

	result := h.db.Exec("UPDATE projects SET status = ?, updated_at = ? WHERE id = ?", "active", time.Now(), id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to force approve project"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, Response{Error: "project not found"})
		return
	}

	c.JSON(http.StatusOK, Response{
		Message: "project force approved successfully",
		Data:    gin.H{"id": id, "status": "active", "force": true},
	})
}

// RejectProject rejects a pending project
// POST /admin/projects/:id/reject
func (h *Handler) RejectProject(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, Response{Error: "project id is required"})
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	c.ShouldBindJSON(&req)

	result := h.db.Exec("UPDATE projects SET status = ?, updated_at = ? WHERE id = ? AND status = ?", "archived", time.Now(), id, "pending")
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to reject project"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, Response{Error: "project not found or already processed"})
		return
	}

	c.JSON(http.StatusOK, Response{
		Message: "project rejected successfully",
		Data:    gin.H{"id": id, "status": "archived", "reason": req.Reason},
	})
}

// ListProjects returns all projects with filters
// GET /admin/projects
func (h *Handler) ListProjects(c *gin.Context) {
	pageStr := c.Query("page")
	limitStr := c.Query("limit")
	status := c.Query("status")
	domain := c.Query("domain")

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

	var items []adminProjectItem
	var total int64

	// Build base query
	baseQuery := `
		SELECT
			p.id, p.name, p.description,
			COALESCE(NULLIF(p.settings->>'visibility', ''), 'private') as visibility,
			p.status, p.owner_id as owner_user_id,
			COALESCE(u.name, '') as owner_name,
			COALESCE(u.email, '') as owner_email,
			p.created_at, p.updated_at
		FROM projects p
		LEFT JOIN users u ON p.owner_id = u.id
		WHERE p.deleted_at IS NULL
	`
	args := []interface{}{}

	if status != "" && status != "all" {
		baseQuery += " AND p.status = ?"
		args = append(args, status)
	}
	if domain != "" {
		baseQuery += " AND (p.name ILIKE ? OR p.description ILIKE ?)"
		searchPattern := "%" + domain + "%"
		args = append(args, searchPattern, searchPattern)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM (" + baseQuery + ") t"
	_ = h.db.Raw(countQuery, args...).Scan(&total)

	// Fetch items with pagination
	query := baseQuery + " ORDER BY p.created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)
	h.db.Raw(query, args...).Scan(&items)

	c.JSON(http.StatusOK, Response{
		Data: gin.H{
			"items": items,
			"total": total,
			"page":  page,
			"limit": pageSize,
		},
	})
}
