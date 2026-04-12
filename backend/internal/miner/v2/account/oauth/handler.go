package oauth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler handles OAuth-related HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates a new OAuth handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers OAuth routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	oauth := router.Group("/oauth")
	{
		// Generate login link
		oauth.POST("/login-link", h.GenerateLoginLink)

		// Exchange code for tokens
		oauth.POST("/exchange", h.ExchangeCode)

		// Get session status (for polling)
		oauth.GET("/session/:session_id", h.GetSessionStatus)

		// Refresh token
		oauth.POST("/refresh/:account_id", h.RefreshToken)

		// List OAuth accounts
		oauth.GET("/accounts", h.ListAccounts)

		// Delete OAuth account
		oauth.DELETE("/accounts/:account_id", h.DeleteAccount)
	}
}

// GenerateLoginLinkRequest represents request for generating login link
type GenerateLoginLinkRequest struct {
	Provider string `json:"provider" binding:"required,oneof=openai anthropic gemini"`
}

// GenerateLoginLinkResponse represents response for login link
type GenerateLoginLinkResponse struct {
	AuthURL   string `json:"auth_url"`
	SessionID string `json:"session_id"`
	ExpiresIn int    `json:"expires_in"`
}

// GenerateLoginLink generates an OAuth login link
// POST /api/v2/miner/accounts/oauth/login-link
func (h *Handler) GenerateLoginLink(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "miner not authenticated"})
		return
	}

	var req GenerateLoginLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.GenerateAuthURL(c.Request.Context(), minerID, req.Provider)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, GenerateLoginLinkResponse{
		AuthURL:   result.AuthURL,
		SessionID: result.SessionID,
		ExpiresIn: result.ExpiresIn,
	})
}

// ExchangeCodeRequest represents request for exchanging code
type ExchangeCodeRequest struct {
	SessionID   string `json:"session_id" binding:"required"`
	Code        string `json:"code" binding:"required"`
	State       string `json:"state" binding:"required"`
	RedirectURI string `json:"redirect_uri"`
}

// ExchangeCode exchanges authorization code for tokens and creates account
// POST /api/v2/miner/accounts/oauth/exchange
func (h *Handler) ExchangeCode(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "miner not authenticated"})
		return
	}

	var req ExchangeCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := &ExchangeCodeInput{
		SessionID:   req.SessionID,
		Code:        req.Code,
		State:       req.State,
		RedirectURI: req.RedirectURI,
	}

	account, err := h.service.ExchangeCode(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, account)
}

// GetSessionStatus gets the status of an OAuth session (for polling)
// GET /api/v2/miner/accounts/oauth/session/:session_id
func (h *Handler) GetSessionStatus(c *gin.Context) {
	sessionID := c.Param("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id is required"})
		return
	}

	session, err := h.service.GetSessionStatus(c.Request.Context(), sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found or expired"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id": session.ID,
		"status":     session.Status,
		"provider":   session.Provider,
		"account_id": session.AccountID,
		"expires_at": session.ExpiresAt,
	})
}

// RefreshToken refreshes the OAuth token for an account
// POST /api/v2/miner/accounts/oauth/refresh/:account_id
func (h *Handler) RefreshToken(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "miner not authenticated"})
		return
	}

	accountID := c.Param("account_id")
	if accountID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "account_id is required"})
		return
	}

	// Get account to verify ownership
	account, err := h.service.GetAccount(c.Request.Context(), accountID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
		return
	}

	if account.MinerID != minerID {
		c.JSON(http.StatusForbidden, gin.H{"error": "account does not belong to this miner"})
		return
	}

	refreshed, err := h.service.RefreshToken(c.Request.Context(), accountID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, refreshed)
}

// ListAccounts lists OAuth accounts for the authenticated miner
// GET /api/v2/miner/accounts/oauth/accounts
func (h *Handler) ListAccounts(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "miner not authenticated"})
		return
	}

	accounts, err := h.service.ListAccounts(c.Request.Context(), minerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"accounts": accounts,
		"total":    len(accounts),
	})
}

// DeleteAccount deletes an OAuth account
// DELETE /api/v2/miner/accounts/oauth/accounts/:account_id
func (h *Handler) DeleteAccount(c *gin.Context) {
	minerID := c.GetString("miner_id")
	if minerID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "miner not authenticated"})
		return
	}

	accountID := c.Param("account_id")
	if accountID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "account_id is required"})
		return
	}

	if err := h.service.DeleteAccount(c.Request.Context(), minerID, accountID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "OAuth account deleted successfully",
	})
}
