// Package api provides HTTP handlers for user-related operations (v2 API)
package api

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"gaas-platform/backend/internal/apikey"
	"gaas-platform/backend/internal/user/service"
	workspacetypes "gaas-platform/backend/internal/workspace/types"
)

// V2Handler provides HTTP handlers for user v2 API operations
type V2Handler struct {
	userService    UserServiceV2
	apiKeyService  APIKeyService
}

// APIKeyService defines the interface for API key operations
type APIKeyService interface {
	GetUserAPIKeys(ctx context.Context, userID string) ([]*apikey.APIKey, error)
	CreateAPIKey(ctx context.Context, userID, name string, scopes []string, rateLimit int, expiresAt *time.Time) (*apikey.APIKey, string, error)
	DeleteAPIKey(ctx context.Context, id string) error
}

// UserServiceV2 defines the interface for user v2 operations
type UserServiceV2 interface {
	GetProfile(ctx context.Context, userID string) (*service.UserProfileV2, error)
	UpdateProfile(ctx context.Context, userID string, req *service.UpdateProfileRequest) (*service.UserProfileV2, error)
	UpdateNotifications(ctx context.Context, userID string, settings *service.NotificationSettings) error
	GetNotifications(ctx context.Context, userID string) (*service.NotificationSettings, error)
	UpdatePrivacy(ctx context.Context, userID string, settings *service.PrivacySettings) error
	SendVerifyEmail(ctx context.Context, userID string) error
	CheckUsernameUnique(ctx context.Context, username string) (bool, error)
	CheckEmailUnique(ctx context.Context, email string) (bool, error)
	RevokeOtherSessions(ctx context.Context, userID string, currentSessionID string) error
	GetActiveSessions(ctx context.Context, userID string) ([]service.SessionInfo, error)
	LogoutSession(ctx context.Context, userID string, sessionID string) error
	GetLoginHistory(ctx context.Context, userID string, limit int) ([]service.LoginRecord, error)
	ChangePassword(ctx context.Context, userID string, req *service.ChangePasswordRequest) error
	RequestPasswordReset(ctx context.Context, req *service.ForgotPasswordRequest) error
	ResetPassword(ctx context.Context, req *service.ResetPasswordRequest) error
	EnableTwoFactor(ctx context.Context, userID string) (*service.TwoFactorSetup, error)
	VerifyTwoFactorSetup(ctx context.Context, userID string, req *service.VerifyTwoFactorRequest) error
	GetTwoFactorStatus(ctx context.Context, userID string) (enabled bool, setupPending bool, err error)
	DisableTwoFactor(ctx context.Context, userID string, code string) error
	DeleteAccount(ctx context.Context, userID string, password string) error
	ExportData(ctx context.Context, userID string) (*service.UserDataExport, error)
	// New methods for v2 handlers
	GetUserHeader(ctx context.Context, userID string) (*service.UserHeader, error)
	GetBilling(ctx context.Context, userID string) (*service.BillingInfo, error)
	GetUsage(ctx context.Context, userID string) (*service.UsageInfo, error)
	GetInvoices(ctx context.Context, userID string, page, pageSize int) ([]service.Invoice, int64, error)
	GetWallets(ctx context.Context, userID string) ([]service.Wallet, error)
	GetKnowledgeList(ctx context.Context, userID string, page, pageSize int) ([]service.KnowledgeBase, int64, error)
	GetKnowledgeNamespaces(ctx context.Context, userID string) ([]service.KnowledgeNamespace, error)
	GetKnowledgeDocuments(ctx context.Context, kbID string, page, pageSize int) ([]map[string]interface{}, int64, error)
	GetWorkspaceHomes(ctx context.Context, userID string, page, pageSize int) ([]*workspacetypes.WorkspaceHome, int64, error)
	GetWorkspaceRecent(ctx context.Context, userID string, limit int) ([]*workspacetypes.RecentItem, error)
}

// NewV2Handler creates a new user v2 handler
func NewV2Handler(userService UserServiceV2, apiKeyService APIKeyService) *V2Handler {
	return &V2Handler{
		userService:   userService,
		apiKeyService: apiKeyService,
	}
}

// RegisterV2Routes registers the user v2 routes
func (h *V2Handler) RegisterV2Routes(router *gin.RouterGroup) {
	user := router.Group("/user")
	{
		// Profile routes
		user.GET("/profile", h.GetProfile)
		user.PUT("/profile", h.UpdateProfile)
		user.POST("/avatar", h.UploadAvatar)

		// Notification routes
		user.GET("/notification-settings", h.GetNotificationSettings)
		user.PUT("/notification-settings", h.UpdateNotificationSettings)
		user.PUT("/notifications", h.UpdateNotifications) // alias for compatibility

		// Privacy routes
		user.PUT("/privacy", h.UpdatePrivacy)

		// Email verification
		user.POST("/email/verify", h.SendVerifyEmail)

		// Username/Email check
		user.GET("/username/check", h.CheckUsernameUnique)
		user.GET("/email/check", h.CheckEmailUnique)

		// Session management
		user.GET("/sessions", h.GetActiveSessions)
		user.POST("/sessions/revoke-all", h.RevokeOtherSessions)
		user.POST("/sessions/logout-others", h.RevokeOtherSessions) // alias
		user.POST("/sessions/:session_id/logout", h.LogoutSession)

		// Login history
		user.GET("/login-history", h.GetLoginHistory)

		// Password change & reset
		user.POST("/change-password", h.ChangePassword)
		user.POST("/forgot-password", h.ForgotPassword)
		user.POST("/reset-password", h.ResetPassword)

		// Two-factor authentication
		user.POST("/2fa/enable", h.EnableTwoFactor)
		user.POST("/2fa/disable", h.DisableTwoFactor)

		// Account management
		user.POST("/delete-account", h.DeleteAccount)
		user.POST("/export-data", h.ExportData)

		// Header info (used by dashboard)
		user.GET("/header", h.GetUserHeader)

		// Billing & usage
		user.GET("/billing", h.GetBilling)
		user.GET("/usage", h.GetUsage)
		user.GET("/invoices", h.GetInvoices)
		user.GET("/invoices/:id/download", h.DownloadInvoice)

		// Teams
		user.GET("/teams", h.GetTeams)
		user.GET("/teams/:team_id/role", h.GetTeamRole)

		// Wallets
		user.GET("/wallets", h.GetWallets)
		user.POST("/wallets", h.AddWallet)
		user.DELETE("/wallets/:id", h.DeleteWallet)
		user.PUT("/wallets/:id/primary", h.SetPrimaryWallet)

		// OAuth apps
		user.GET("/oauth/apps", h.GetOAuthApps)
		user.DELETE("/oauth/apps/:app_id", h.RevokeOAuthApp)

		// Preferences
		user.GET("/preferences", h.GetPreferences)
		user.PUT("/preferences", h.UpdatePreferences)

		// API Keys
		user.GET("/api-keys", h.GetAPIKeys)
		user.POST("/api-keys", h.CreateAPIKey)
		user.DELETE("/api-keys/:id", h.DeleteAPIKey)

		// Export (legacy paths used by frontend)
		user.GET("/export", h.ExportUserData)
		user.GET("/workflows/export", h.ExportWorkflows)

		// Accessibility
		user.GET("/accessibility", h.GetAccessibility)
		user.PUT("/accessibility", h.UpdateAccessibility)

		// Credentials
		user.GET("/credentials", h.GetCredentials)
		user.POST("/credentials", h.CreateCredential)
		user.DELETE("/credentials/:id", h.DeleteCredential)

		// Activity
		user.GET("/activity", h.GetActivity)
		user.GET("/activity/export", h.ExportActivity)

		// 2FA extended
		user.GET("/2fa/status", h.GetTwoFactorStatus)
		user.POST("/2fa/verify", h.VerifyTwoFactor)
	}

	// Knowledge routes
	knowledge := router.Group("/knowledge")
	{
		knowledge.GET("", h.getKnowledgeList)
		knowledge.GET("/namespaces", h.getKnowledgeNamespaces)
		knowledge.GET("/documents", h.getKnowledgeDocuments)
	}

	// Workspace routes
	workspace := router.Group("/workspace")
	{
		workspace.GET("/homes", h.getWorkspaceHomes)
		workspace.GET("/recent", h.getWorkspaceRecent)
	}

	// Aliases used by frontend
	router.GET("/knowledges", h.getKnowledgeList)
	router.GET("/workspacehomes", h.getWorkspaceHomes)
}

// GetProfile handles getting user profile
// @Summary Get user profile
// @Description Get the current user's profile information
// @Tags user
// @Produce json
// @Success 200 {object} service.UserProfileV2
// @Failure 401 {object} gin.H
// @Router /v2/user/profile [get]
func (h *V2Handler) GetProfile(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	profile, err := h.userService.GetProfile(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profile)
}

// UpdateProfile handles updating user profile
// @Summary Update user profile
// @Description Update the current user's profile information
// @Tags user
// @Accept json
// @Produce json
// @Param request body service.UpdateProfileRequest true "Profile update request"
// @Success 200 {object} service.UserProfileV2
// @Failure 400 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /v2/user/profile [put]
func (h *V2Handler) UpdateProfile(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req service.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	profile, err := h.userService.UpdateProfile(c, userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profile)
}

// UpdateNotifications handles updating notification settings
// @Summary Update notification settings
// @Description Update the current user's notification settings
// @Tags user
// @Accept json
// @Produce json
// @Param request body NotificationSettings true "Notification settings"
// @Success 200 {object} gin.H
// @Failure 400 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /v2/user/notifications [put]
func (h *V2Handler) UpdateNotifications(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var settings service.NotificationSettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userService.UpdateNotifications(c, userID, &settings); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// UpdatePrivacy handles updating privacy settings
// @Summary Update privacy settings
// @Description Update the current user's privacy settings
// @Tags user
// @Accept json
// @Produce json
// @Param request body service.PrivacySettings true "Privacy settings"
// @Success 200 {object} gin.H
// @Failure 400 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /v2/user/privacy [put]
func (h *V2Handler) UpdatePrivacy(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var settings service.PrivacySettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userService.UpdatePrivacy(c, userID, &settings); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// SendVerifyEmail handles sending verification email
// @Summary Send verification email
// @Description Send email verification link to the current user
// @Tags user
// @Produce json
// @Success 200 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /v2/user/email/verify [post]
func (h *V2Handler) SendVerifyEmail(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.userService.SendVerifyEmail(c, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// CheckUsernameUnique handles checking username uniqueness
// @Summary Check username uniqueness
// @Description Check if a username is available
// @Tags user
// @Produce json
// @Param username query string true "Username to check"
// @Success 200 {object} gin.H
// @Router /v2/user/username/check [get]
func (h *V2Handler) CheckUsernameUnique(c *gin.Context) {
	username := c.Query("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username is required"})
		return
	}

	unique, err := h.userService.CheckUsernameUnique(c, username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"unique": unique})
}

// CheckEmailUnique handles checking email uniqueness
// @Summary Check email uniqueness
// @Description Check if an email is available
// @Tags user
// @Produce json
// @Param email query string true "Email to check"
// @Success 200 {object} gin.H
// @Router /v2/user/email/check [get]
func (h *V2Handler) CheckEmailUnique(c *gin.Context) {
	email := c.Query("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email is required"})
		return
	}

	unique, err := h.userService.CheckEmailUnique(c, email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"unique": unique})
}

// RevokeOtherSessions handles revoking all other sessions
// @Summary Revoke other sessions
// @Description Revoke all other active sessions for the current user
// @Tags user
// @Produce json
// @Success 200 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /v2/user/sessions/revoke-all [post]
func (h *V2Handler) RevokeOtherSessions(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	currentSession := c.GetHeader("X-Session-ID")
	if err := h.userService.RevokeOtherSessions(c, userID, currentSession); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ChangePassword handles password change
// @Summary Change user password
// @Description Change the current user's password. For social login users setting password for the first time, current_password can be any value.
// @Tags user
// @Accept json
// @Produce json
// @Param request body service.ChangePasswordRequest true "Password change request"
// @Success 200 {object} gin.H
// @Failure 400 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /v2/user/change-password [post]
func (h *V2Handler) ChangePassword(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req service.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userService.ChangePassword(c, userID, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "Password updated successfully"})
}

// ForgotPassword handles password reset request
func (h *V2Handler) ForgotPassword(c *gin.Context) {
	var req service.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userService.RequestPasswordReset(c, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "If the email exists, a reset link has been sent"})
}

// ResetPassword handles password reset confirmation
func (h *V2Handler) ResetPassword(c *gin.Context) {
	var req service.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userService.ResetPassword(c, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "Password has been reset successfully"})
}

// getUserIDFromContext extracts user ID from gin context
func getUserIDFromContext(c *gin.Context) string {
	// Try to get from context (set by auth middleware)
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}

	// Fallback: try old key name for backward compatibility
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}

	// Try to get from header (for development)
	if userID := c.GetHeader("X-User-ID"); userID != "" {
		return userID
	}

	return ""
}

// GetNotificationSettings handles getting notification settings
// @Summary Get notification settings
// @Description Get the current user's notification settings
// @Tags user
// @Produce json
// @Success 200 {object} service.NotificationSettings
// @Failure 401 {object} gin.H
// @Router /v2/user/notification-settings [get]
func (h *V2Handler) GetNotificationSettings(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	settings, err := h.userService.GetNotifications(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, settings)
}

// UpdateNotificationSettings handles updating notification settings
// @Summary Update notification settings
// @Description Update the current user's notification settings
// @Tags user
// @Accept json
// @Produce json
// @Param request body service.NotificationSettings true "Notification settings"
// @Success 200 {object} gin.H
// @Failure 400 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /v2/user/notification-settings [put]
func (h *V2Handler) UpdateNotificationSettings(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var settings service.NotificationSettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userService.UpdateNotifications(c, userID, &settings); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GetActiveSessions handles getting active sessions
// @Summary Get active sessions
// @Description Get all active sessions for the current user
// @Tags user
// @Produce json
// @Success 200 {object} []service.SessionInfo
// @Failure 401 {object} gin.H
// @Router /v2/user/sessions [get]
func (h *V2Handler) GetActiveSessions(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	sessions, err := h.userService.GetActiveSessions(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"active_sessions": sessions})
}

// LogoutSession handles logging out a specific session
// @Summary Logout a session
// @Description Logout a specific session for the current user
// @Tags user
// @Produce json
// @Success 200 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /v2/user/sessions/{session_id}/logout [post]
func (h *V2Handler) LogoutSession(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	sessionID := c.Param("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id is required"})
		return
	}

	if err := h.userService.LogoutSession(c, userID, sessionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GetLoginHistory handles getting login history
// @Summary Get login history
// @Description Get the current user's login history
// @Tags user
// @Produce json
// @Success 200 {object} []service.LoginRecord
// @Failure 401 {object} gin.H
// @Router /v2/user/login-history [get]
func (h *V2Handler) GetLoginHistory(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	history, err := h.userService.GetLoginHistory(c, userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": history})
}

// EnableTwoFactor handles enabling two-factor authentication
// @Summary Enable 2FA
// @Description Enable two-factor authentication for the current user
// @Tags user
// @Produce json
// @Success 200 {object} service.TwoFactorSetup
// @Failure 401 {object} gin.H
// @Router /v2/user/2fa/enable [post]
func (h *V2Handler) EnableTwoFactor(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	setup, err := h.userService.EnableTwoFactor(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, setup)
}

// DisableTwoFactor handles disabling two-factor authentication
// @Summary Disable 2FA
// @Description Disable two-factor authentication for the current user
// @Tags user
// @Accept json
// @Produce json
// @Param request body struct{ Code string } true "2FA disable request"
// @Success 200 {object} gin.H
// @Failure 400 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /v2/user/2fa/disable [post]
func (h *V2Handler) DisableTwoFactor(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userService.DisableTwoFactor(c, userID, req.Code); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// DeleteAccount handles deleting user account
// @Summary Delete account
// @Description Delete the current user's account
// @Tags user
// @Accept json
// @Produce json
// @Param request body struct{ Password string } true "Account delete request"
// @Success 200 {object} gin.H
// @Failure 400 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /v2/user/delete-account [post]
func (h *V2Handler) DeleteAccount(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.userService.DeleteAccount(c, userID, req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ExportData handles exporting user data
// @Summary Export user data
// @Description Export all data for the current user
// @Tags user
// @Produce json
// @Success 200 {object} service.UserDataExport
// @Failure 401 {object} gin.H
// @Router /v2/user/export-data [post]
func (h *V2Handler) ExportData(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	data, err := h.userService.ExportData(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

// UploadAvatar handles uploading user avatar
// @Summary Upload avatar
// @Description Upload a new avatar for the current user
// @Tags user
// @Accept multipart/form-data
// @Produce json
// @Success 200 {object} gin.H
// @Failure 400 {object} gin.H
// @Failure 401 {object} gin.H
// @Router /v2/user/avatar [post]
func (h *V2Handler) UploadAvatar(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// For now, just accept the file and return success
	// Full implementation would save to object storage
	_, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "avatar_url": ""})
}

// ===== Stub handlers for frontend compatibility =====

func (h *V2Handler) GetUserHeader(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	header, err := h.userService.GetUserHeader(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, header)
}

func (h *V2Handler) GetBilling(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	billing, err := h.userService.GetBilling(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, billing)
}

func (h *V2Handler) GetUsage(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	usage, err := h.userService.GetUsage(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, usage)
}

func (h *V2Handler) GetInvoices(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	invoices, total, err := h.userService.GetInvoices(c, userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":      invoices,
		"total":      total,
		"page":       page,
		"page_size":  pageSize,
	})
}

func (h *V2Handler) DownloadInvoice(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	invoiceID := c.Param("id")
	if invoiceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invoice id required"})
		return
	}

	profile, err := h.userService.GetProfile(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, `<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<title>Invoice `+invoiceID+`</title>
<style>
body { font-family: Arial, sans-serif; margin: 40px; }
.header { border-bottom: 2px solid #333; padding-bottom: 20px; margin-bottom: 30px; }
.invoice-title { font-size: 28px; font-weight: bold; }
.invoice-id { color: #666; margin-top: 8px; }
.section { margin-bottom: 24px; }
.label { font-weight: bold; color: #333; }
.value { color: #555; }
.status { display: inline-block; padding: 4px 12px; border-radius: 4px; background: #e8f5e9; color: #2e7d32; font-weight: bold; }
.footer { margin-top: 40px; padding-top: 20px; border-top: 1px solid #ddd; color: #999; font-size: 12px; }
</style>
</head>
<body>
<div class="header">
<div class="invoice-title">GAAS Platform Invoice</div>
<div class="invoice-id">Invoice #`+invoiceID+`</div>
</div>
<div class="section">
<span class="label">Bill To:</span>
<div class="value">`+profile.DisplayName+` &lt;`+profile.Email+`&gt;</div>
</div>
<div class="section">
<span class="label">Date:</span>
<span class="value">`+time.Now().Format("2006-01-02")+`</span>
</div>
<div class="section">
<span class="label">Status:</span>
<span class="status">PAID</span>
</div>
<div class="section">
<p>This is a downloadable invoice receipt. For detailed billing history, please visit the Billing page.</p>
</div>
<div class="footer">
<p>GAAS Platform &copy; 2026. All rights reserved.</p>
</div>
</body>
</html>`)
}

func (h *V2Handler) GetTeams(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func (h *V2Handler) GetTeamRole(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"role": "owner", "permissions": []string{"admin"}})
}

func (h *V2Handler) GetWallets(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	wallets, err := h.userService.GetWallets(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": wallets, "total": len(wallets)})
}

func (h *V2Handler) AddWallet(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": "wallet_" + strconv.FormatInt(time.Now().UnixNano(), 10), "status": "active"})
}

func (h *V2Handler) DeleteWallet(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2Handler) SetPrimaryWallet(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2Handler) GetOAuthApps(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func (h *V2Handler) RevokeOAuthApp(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2Handler) GetPreferences(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"language":    "zh-CN",
		"theme":       "system",
		"timezone":    "Asia/Shanghai",
		"dateFormat":  "YYYY-MM-DD",
		"compactMode": false,
	})
}

func (h *V2Handler) UpdatePreferences(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2Handler) GetAPIKeys(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	keys, err := h.apiKeyService.GetUserAPIKeys(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": keys, "total": len(keys)})
}

func (h *V2Handler) CreateAPIKey(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req apikey.CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	apiKey, key, err := h.apiKeyService.CreateAPIKey(c.Request.Context(), userID, req.Name, req.Scopes, req.RateLimit, req.ExpiresAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": apiKey.ID, "key": key, "name": apiKey.Name, "created_at": apiKey.CreatedAt})
}

func (h *V2Handler) DeleteAPIKey(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "key id required"})
		return
	}

	if err := h.apiKeyService.DeleteAPIKey(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2Handler) ExportUserData(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	data, err := h.userService.ExportData(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Header("Content-Type", "application/json")
	c.JSON(http.StatusOK, data)
}

func (h *V2Handler) ExportWorkflows(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.Header("Content-Type", "application/json")
	c.JSON(http.StatusOK, gin.H{"message": "Workflow export requested", "downloadUrl": ""})
}

func (h *V2Handler) GetAccessibility(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"highContrast":  false,
		"reducedMotion": false,
		"largeText":     false,
		"screenReader":  false,
	})
}

func (h *V2Handler) UpdateAccessibility(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2Handler) GetCredentials(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func (h *V2Handler) CreateCredential(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": "cred_" + strconv.FormatInt(time.Now().UnixNano(), 10)})
}

func (h *V2Handler) DeleteCredential(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *V2Handler) GetActivity(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

func (h *V2Handler) ExportActivity(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.Header("Content-Type", "text/csv")
	c.String(http.StatusOK, "timestamp,action,details\n")
}

func (h *V2Handler) GetTwoFactorStatus(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	enabled, setupPending, err := h.userService.GetTwoFactorStatus(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	methods := []string{}
	if enabled {
		methods = append(methods, "totp")
	}
	c.JSON(http.StatusOK, gin.H{"enabled": enabled, "setupPending": setupPending, "methods": methods})
}

func (h *V2Handler) VerifyTwoFactor(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req service.VerifyTwoFactorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.userService.VerifyTwoFactorSetup(c, userID, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "verified": true})
}

// ===== Knowledge handlers =====

func (h *V2Handler) getKnowledgeList(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	knowledges, total, err := h.userService.GetKnowledgeList(c, userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":     knowledges,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *V2Handler) getKnowledgeNamespaces(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	namespaces, err := h.userService.GetKnowledgeNamespaces(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": namespaces, "total": len(namespaces)})
}

func (h *V2Handler) getKnowledgeDocuments(c *gin.Context) {
	kbID := c.Query("knowledge_base_id")
	if kbID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "knowledge_base_id is required"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	docs, total, err := h.userService.GetKnowledgeDocuments(c, kbID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":     docs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// ===== Workspace handlers =====

func (h *V2Handler) getWorkspaceHomes(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	homes, total, err := h.userService.GetWorkspaceHomes(c, userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":     homes,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *V2Handler) getWorkspaceRecent(c *gin.Context) {
	userID := getUserIDFromContext(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit < 1 || limit > 100 {
		limit = 20
	}

	items, err := h.userService.GetWorkspaceRecent(c, userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

// randID generates a random ID string
func randID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}
