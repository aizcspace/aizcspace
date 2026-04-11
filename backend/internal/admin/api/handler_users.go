package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// adminUserItem represents a user in admin responses
type adminUserItem struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	Status        string `json:"status"`
	Role          string `json:"role"`
	EmailVerified bool   `json:"email_verified"`
	CreatedAt     string `json:"created_at"`
}

// ListUsers returns user list for admin
// GET /admin/users
func (h *Handler) ListUsers(c *gin.Context) {
	pageStr := c.Query("page")
	limitStr := c.Query("limit")
	search := c.Query("search")
	status := c.Query("status")
	role := c.Query("role")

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

	var items []adminUserItem
	var total int64

	// Build base query
	baseQuery := `
		SELECT
			id, COALESCE(username, '') as username, COALESCE(email, '') as email,
			COALESCE(name, '') as name, COALESCE(status, 'active') as status,
			COALESCE(role, 'user') as role, COALESCE(email_verified, false) as email_verified,
			COALESCE(TO_CHAR(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), '') as created_at
		FROM users
		WHERE 1=1
	`
	args := []interface{}{}

	if search != "" {
		baseQuery += " AND (username ILIKE ? OR email ILIKE ? OR name ILIKE ?)"
		searchPattern := "%" + search + "%"
		args = append(args, searchPattern, searchPattern, searchPattern)
	}
	if status != "" && status != "all" {
		baseQuery += " AND status = ?"
		args = append(args, status)
	}
	if role != "" {
		baseQuery += " AND role = ?"
		args = append(args, role)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM (" + baseQuery + ") t"
	_ = h.db.Raw(countQuery, args...).Scan(&total)

	// Fetch items with pagination
	query := baseQuery + " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)
	h.db.Raw(query, args...).Scan(&items)

	c.JSON(http.StatusOK, Response{
		Data: gin.H{
			"users": items,
			"total": total,
			"page":  page,
			"limit": pageSize,
		},
	})
}
