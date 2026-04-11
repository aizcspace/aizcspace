package api

import (
	"net/http"

	"gaas-platform/backend/internal/admin/service"

	"github.com/gin-gonic/gin"
)

// CreatePermission creates a new permission
func (h *Handler) CreatePermission(c *gin.Context) {
	var req service.CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	permission, err := h.rbacService.CreatePermission(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "create", "permission", permission.ID, nil, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusCreated, Response{Data: permission})
}

// ListPermissions lists all permissions
func (h *Handler) ListPermissions(c *gin.Context) {
	offset, limit := parsePagination(c)

	// Check if filtering by category
	category := c.Query("category")
	if category != "" {
		permissions, err := h.rbacService.ListPermissionsByCategory(c.Request.Context(), category)
		if err != nil {
			c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
			return
		}
		c.JSON(http.StatusOK, Response{Data: permissions})
		return
	}

	permissions, total, err := h.rbacService.ListPermissions(c.Request.Context(), offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": permissions,
			"total": total,
		},
	})
}

// GetPermission gets a permission by ID
func (h *Handler) GetPermission(c *gin.Context) {
	id := c.Param("id")

	permission, err := h.rbacService.GetPermission(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: permission})
}

// UpdatePermission updates a permission
func (h *Handler) UpdatePermission(c *gin.Context) {
	id := c.Param("id")

	var req service.UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	permission, err := h.rbacService.UpdatePermission(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "update", "permission", id, nil, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{Data: permission})
}

// DeletePermission deletes a permission
func (h *Handler) DeletePermission(c *gin.Context) {
	id := c.Param("id")

	if err := h.rbacService.DeletePermission(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "delete", "permission", id, nil, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{Message: "permission deleted"})
}

// GetPermissionCategories gets all permission categories
func (h *Handler) GetPermissionCategories(c *gin.Context) {
	// Return common categories
	categories := []string{
		"user",
		"admin",
		"permission",
		"role",
		"config",
		"system",
		"audit",
		"finance",
		"content",
	}
	c.JSON(http.StatusOK, Response{Data: categories})
}

// ListRoles lists all available roles
func (h *Handler) ListRoles(c *gin.Context) {
	roles := h.rbacService.GetRoleList()

	roleList := make([]map[string]interface{}, len(roles))
	for i, role := range roles {
		roleList[i] = map[string]interface{}{
			"role":        role,
			"name":        h.rbacService.GetRoleDisplayName(role),
			"permissions": h.rbacService.GetDefaultRolePermissions(role),
		}
	}

	c.JSON(http.StatusOK, Response{Data: roleList})
}

// GetRolePermissions gets permissions for a role
func (h *Handler) GetRolePermissions(c *gin.Context) {
	role := c.Param("role")

	permissions, err := h.rbacService.GetRolePermissions(c.Request.Context(), role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: permissions})
}

// AssignPermission assigns a permission to a role
func (h *Handler) AssignPermission(c *gin.Context) {
	role := c.Param("role")

	var req service.AssignPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}
	req.Role = role

	if err := h.rbacService.AssignPermission(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "assign_permission", "role", role, map[string]interface{}{
		"permission_id": req.PermissionID,
	}, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{Message: "permission assigned"})
}

// RevokePermission revokes a permission from a role
func (h *Handler) RevokePermission(c *gin.Context) {
	role := c.Param("role")
	permissionID := c.Param("permission_id")

	if err := h.rbacService.RevokePermission(c.Request.Context(), role, permissionID); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "revoke_permission", "role", role, map[string]interface{}{
		"permission_id": permissionID,
	}, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{Message: "permission revoked"})
}
