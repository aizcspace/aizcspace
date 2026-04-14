package auth

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/auth/jwt"
)

// SocialBindingHandler handles social account binding HTTP requests
type SocialBindingHandler struct {
	socialClient *SocialBindingClient
}

// NewSocialBindingHandler creates a new social binding handler
func NewSocialBindingHandler(keycloakClient *KeycloakClient) *SocialBindingHandler {
	return &SocialBindingHandler{
		socialClient: NewSocialBindingClient(keycloakClient),
	}
}

// GetSocialIdentitiesResponse represents the response for getting social identities
// swagger:model GetSocialIdentitiesResponse
type GetSocialIdentitiesResponse struct {
	Identities []SocialIdentity `json:"identities"`
}

// LinkSocialAccountRequest represents a request to link a social account
// swagger:model LinkSocialAccountRequest
type LinkSocialAccountRequest struct {
	// Provider name (google, github, etc.)
	// required: true
	Provider string `json:"provider" binding:"required"`
	// OAuth access token from the provider
	// required: true
	AccessToken string `json:"accessToken" binding:"required"`
}

// LinkSocialAccountResponse represents the response from linking a social account
// swagger:model LinkSocialAccountResponse
type LinkSocialAccountResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// UnlinkSocialAccountRequest represents a request to unlink a social account
// swagger:model UnlinkSocialAccountRequest
type UnlinkSocialAccountRequest struct {
	// Provider name (google, github, etc.)
	// required: true
	Provider string `json:"provider" binding:"required"`
}

// UnlinkSocialAccountResponse represents the response from unlinking a social account
// swagger:model UnlinkSocialAccountResponse
type UnlinkSocialAccountResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// CheckSocialAccountResponse represents the response for checking if a social account exists
// swagger:model CheckSocialAccountResponse
type CheckSocialAccountResponse struct {
	Exists bool   `json:"exists"`
	UserID string `json:"userId,omitempty"`
}

// GetSocialAuthURLResponse represents the response for getting social auth URL
// swagger:model GetSocialAuthURLResponse
type GetSocialAuthURLResponse struct {
	URL string `json:"url"`
}

// GetSocialIdentities gets all social identities linked to the current user
// @Summary Get social identities
// @Description Get all social accounts linked to the current user
// @Tags auth
// @Produce json
// @Security Bearer
// @Success 200 {object} GetSocialIdentitiesResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/social/identities [get]
func (h *SocialBindingHandler) GetSocialIdentities(c *gin.Context) {
	claims, exists := jwt.GetClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Get admin token from configuration or service account
	adminToken, err := h.getAdminToken(c)
	if err != nil {
		slog.Error("failed to get admin token", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to authenticate", "details": err.Error()})
		return
	}

	identities, err := h.socialClient.GetUserSocialIdentities(claims.UserID, adminToken)
	if err != nil {
		slog.Error("failed to get social identities", "error", err, "userID", claims.UserID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get social identities", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, GetSocialIdentitiesResponse{
		Identities: identities,
	})
}

// LinkSocialAccount links a social account to the current user
// @Summary Link social account
// @Description Link a social account (Google/GitHub) to the current user
// @Tags auth
// @Accept json
// @Produce json
// @Security Bearer
// @Param body body LinkSocialAccountRequest true "Link request"
// @Success 200 {object} LinkSocialAccountResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/social/link [post]
func (h *SocialBindingHandler) LinkSocialAccount(c *gin.Context) {
	claims, exists := jwt.GetClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req LinkSocialAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "details": err.Error()})
		return
	}

	// Get admin token
	adminToken, err := h.getAdminToken(c)
	if err != nil {
		slog.Error("failed to get admin token", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to authenticate", "details": err.Error()})
		return
	}

	// Check if social account is already linked to another user
	exists2, existingUserID, err := h.socialClient.CheckSocialAccountExists(req.Provider, req.AccessToken, adminToken)
	if err != nil {
		slog.Error("failed to check social account", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check social account", "details": err.Error()})
		return
	}

	if exists2 && existingUserID != claims.UserID {
		c.JSON(http.StatusConflict, gin.H{"error": "social account already linked to another user"})
		return
	}

	// Link the social account
	if err := h.socialClient.LinkSocialAccount(claims.UserID, req.Provider, req.AccessToken, adminToken); err != nil {
		slog.Error("failed to link social account", "error", err, "userID", claims.UserID, "provider", req.Provider)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to link social account", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, LinkSocialAccountResponse{
		Success: true,
		Message: "Social account linked successfully",
	})
}

// UnlinkSocialAccount unlinks a social account from the current user
// @Summary Unlink social account
// @Description Unlink a social account from the current user
// @Tags auth
// @Accept json
// @Produce json
// @Security Bearer
// @Param body body UnlinkSocialAccountRequest true "Unlink request"
// @Success 200 {object} UnlinkSocialAccountResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/social/unlink [post]
func (h *SocialBindingHandler) UnlinkSocialAccount(c *gin.Context) {
	claims, exists := jwt.GetClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req UnlinkSocialAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "details": err.Error()})
		return
	}

	// Get admin token
	adminToken, err := h.getAdminToken(c)
	if err != nil {
		slog.Error("failed to get admin token", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to authenticate", "details": err.Error()})
		return
	}

	// Unlink the social account
	if err := h.socialClient.UnlinkSocialAccount(claims.UserID, req.Provider, adminToken); err != nil {
		slog.Error("failed to unlink social account", "error", err, "userID", claims.UserID, "provider", req.Provider)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to unlink social account", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, UnlinkSocialAccountResponse{
		Success: true,
		Message: "Social account unlinked successfully",
	})
}

// CheckSocialAccount checks if a social account is already linked to any user
// @Summary Check social account existence
// @Description Check if a social account is already linked to any user
// @Tags auth
// @Produce json
// @Param provider query string true "Provider name (google, github)"
// @Param social_user_id query string true "Social user ID"
// @Success 200 {object} CheckSocialAccountResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/social/check [get]
func (h *SocialBindingHandler) CheckSocialAccount(c *gin.Context) {
	provider := c.Query("provider")
	socialUserID := c.Query("social_user_id")

	if provider == "" || socialUserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provider and social_user_id are required"})
		return
	}

	// Get admin token
	adminToken, err := h.getAdminToken(c)
	if err != nil {
		slog.Error("failed to get admin token", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to authenticate", "details": err.Error()})
		return
	}

	exists, userID, err := h.socialClient.CheckSocialAccountExists(provider, socialUserID, adminToken)
	if err != nil {
		slog.Error("failed to check social account", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check social account", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, CheckSocialAccountResponse{
		Exists: exists,
		UserID: userID,
	})
}

// GetSocialAuthURL generates the OAuth URL for social login/binding
// @Summary Get social auth URL
// @Description Generate OAuth URL for social login or account binding
// @Tags auth
// @Produce json
// @Param provider query string true "Provider name (google, github)"
// @Param redirect_uri query string true "Redirect URI after OAuth"
// @Param state query string true "State parameter for security"
// @Success 200 {object} GetSocialAuthURLResponse
// @Failure 400 {object} ErrorResponse
// @Router /auth/social/auth-url [get]
func (h *SocialBindingHandler) GetSocialAuthURL(c *gin.Context) {
	provider := c.Query("provider")
	redirectURI := c.Query("redirect_uri")
	state := c.Query("state")

	if provider == "" || redirectURI == "" || state == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provider, redirect_uri, and state are required"})
		return
	}

	authURL := h.socialClient.GetSocialAuthURL(provider, redirectURI, state)

	c.JSON(http.StatusOK, GetSocialAuthURLResponse{
		URL: authURL,
	})
}

// getAdminToken obtains an admin token for Keycloak Admin API operations
// Priority: 1) service account env, 2) admin credentials env, 3) dev headers, 4) user bearer token
func (h *SocialBindingHandler) getAdminToken(c *gin.Context) (string, error) {
	// 1. Production: service account token from environment
	if saToken := os.Getenv("KEYCLOAK_SERVICE_ACCOUNT_TOKEN"); saToken != "" {
		return saToken, nil
	}

	// 2. Production: admin credentials from environment
	adminUsername := os.Getenv("KEYCLOAK_ADMIN_USERNAME")
	adminPassword := os.Getenv("KEYCLOAK_ADMIN_PASSWORD")
	if adminUsername != "" && adminPassword != "" {
		return h.socialClient.keycloakClient.GetAdminToken(adminUsername, adminPassword)
	}

	// 3. Development/testing: headers
	headerUsername := c.GetHeader("X-Admin-Username")
	headerPassword := c.GetHeader("X-Admin-Password")
	if headerUsername != "" && headerPassword != "" {
		return h.socialClient.keycloakClient.GetAdminToken(headerUsername, headerPassword)
	}

	// 4. Fallback: user's bearer token (if they have admin role)
	userToken := c.GetHeader("Authorization")
	if userToken != "" {
		if len(userToken) > 7 && userToken[:7] == "Bearer " {
			return userToken[7:], nil
		}
		return userToken, nil
	}

	return "", fmt.Errorf("no admin token available")
}
