package api

import (
	"net/http"

	"gaas-platform/backend/internal/admin/service"

	"github.com/gin-gonic/gin"
)

// Login handles admin login
func (h *Handler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	req.IP = getAdminIP(c)

	resp, err := h.adminService.Login(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: resp})
}

// Logout handles admin logout
func (h *Handler) Logout(c *gin.Context) {
	// In a real implementation, invalidate the token
	c.JSON(http.StatusOK, Response{Message: "logged out"})
}

// GetCurrentAdmin gets current admin info
func (h *Handler) GetCurrentAdmin(c *gin.Context) {
	adminID := getAdminID(c)
	if adminID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	admin, err := h.adminService.GetAdmin(c.Request.Context(), adminID)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: admin})
}

// CreateAdmin creates a new admin
func (h *Handler) CreateAdmin(c *gin.Context) {
	var req service.CreateAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	admin, err := h.adminService.CreateAdmin(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "create", "admin", admin.ID, nil, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusCreated, Response{Data: admin})
}

// ListAdmins lists all admins
func (h *Handler) ListAdmins(c *gin.Context) {
	offset, limit := parsePagination(c)

	admins, total, err := h.adminService.ListAdmins(c.Request.Context(), offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": admins,
			"total": total,
		},
	})
}

// GetAdmin gets an admin by ID
func (h *Handler) GetAdmin(c *gin.Context) {
	id := c.Param("id")

	admin, err := h.adminService.GetAdmin(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: admin})
}

// UpdateAdmin updates an admin
func (h *Handler) UpdateAdmin(c *gin.Context) {
	id := c.Param("id")

	var req service.UpdateAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	admin, err := h.adminService.UpdateAdmin(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "update", "admin", id, nil, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{Data: admin})
}

// DeleteAdmin deletes an admin
func (h *Handler) DeleteAdmin(c *gin.Context) {
	id := c.Param("id")

	if err := h.adminService.DeleteAdmin(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "delete", "admin", id, nil, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{Message: "admin deleted"})
}

// ChangePassword changes current admin's password
func (h *Handler) ChangePassword(c *gin.Context) {
	adminID := getAdminID(c)
	if adminID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	var req service.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	if err := h.adminService.ChangePassword(c.Request.Context(), adminID, &req); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "password changed"})
}

// ResetPassword resets an admin's password
func (h *Handler) ResetPassword(c *gin.Context) {
	id := c.Param("id")

	newPassword, err := h.adminService.ResetPassword(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "reset_password", "admin", id, nil, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{
		Data: map[string]string{
			"new_password": newPassword,
		},
	})
}

// LockAdmin locks an admin account
func (h *Handler) LockAdmin(c *gin.Context) {
	id := c.Param("id")

	if err := h.adminService.LockAccount(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "lock", "admin", id, nil, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{Message: "admin locked"})
}

// UnlockAdmin unlocks an admin account
func (h *Handler) UnlockAdmin(c *gin.Context) {
	id := c.Param("id")

	if err := h.adminService.UnlockAccount(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	// Log the action
	_ = h.auditService.LogActionSuccess(c.Request.Context(), getAdminID(c), "unlock", "admin", id, nil, getAdminIP(c), getUserAgent(c))

	c.JSON(http.StatusOK, Response{Message: "admin unlocked"})
}

// CheckPermissionRequest represents permission check request
type CheckPermissionRequest struct {
	PermissionCode string `json:"permission_code" binding:"required"`
}

// CheckPermission checks if current admin has a specific permission
func (h *Handler) CheckPermission(c *gin.Context) {
	adminID := getAdminID(c)
	if adminID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	var req CheckPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	hasPermission, err := h.adminService.CheckPermission(c.Request.Context(), adminID, req.PermissionCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: map[string]bool{"has_permission": hasPermission}})
}

// GetAdminPermissions gets current admin's permissions
func (h *Handler) GetAdminPermissions(c *gin.Context) {
	adminID := getAdminID(c)
	if adminID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	permissions, err := h.rbacService.GetAdminPermissions(c.Request.Context(), adminID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: permissions})
}
