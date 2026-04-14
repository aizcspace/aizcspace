// Package api provides HTTP handlers for authentication
package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/auth/jwt"
	"gaas-platform/backend/internal/auth/keycloak"
)

// Handler handles authentication HTTP requests
type Handler struct {
	keycloakClient *keycloak.Client
	jwtValidator   *jwt.Validator
}

// NewHandler creates a new authentication handler
func NewHandler(kcClient *keycloak.Client, jwtValidator *jwt.Validator) *Handler {
	return &Handler{
		keycloakClient: kcClient,
		jwtValidator:   jwtValidator,
	}
}

// RegisterRoutes registers authentication routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	auth := router.Group("/auth")
	{
		auth.POST("/login", h.Login)
		auth.POST("/register", h.Register)
		auth.POST("/refresh", h.RefreshToken)
		auth.POST("/logout", h.Logout)
		auth.GET("/me", h.Me)
	}
}

// LoginRequest represents a login request
// @Description Login request body
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} TokenResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/login [post]
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// TokenResponse represents a successful authentication response
// @Description Token response with access and refresh tokens
// @Accept json
// @Produce json
// @Success 200 {object} TokenResponse
type TokenResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	TokenType    string       `json:"token_type"`
	ExpiresIn    int          `json:"expires_in"`
	User         UserResponse `json:"user"`
}

// UserResponse represents user information in API responses
// @Description User information
type UserResponse struct {
	ID       string   `json:"id"`
	Email    string   `json:"email"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	Wallet   string   `json:"wallet,omitempty"`
}

// ErrorResponse represents an error response
// @Description Error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Login handles user login
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Authenticate with Keycloak
	tokenResp, err := h.keycloakClient.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "authentication_failed",
			Message: "Invalid credentials",
		})
		return
	}

	// Parse the access token to get user info
	claims, err := h.jwtValidator.Validate(tokenResp.AccessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "token_validation_failed",
			Message: "Failed to validate token",
		})
		return
	}

	c.JSON(http.StatusOK, TokenResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    tokenResp.ExpiresIn,
		User: UserResponse{
			ID:       claims.UserID,
			Email:    claims.Email,
			Username: claims.Username,
			Roles:    claims.Roles,
		},
	})
}

// RegisterRequest represents a registration request
// @Description Registration request body
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration details"
// @Success 201 {object} TokenResponse
// @Failure 400 {object} ErrorResponse
// @Router /auth/register [post]
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Username string `json:"username" binding:"required,min=3,max=50"`
}

// Register handles user registration
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Register user in Keycloak
	userID, err := h.keycloakClient.RegisterUser(c.Request.Context(), keycloak.UserRegistration{
		Email:    req.Email,
		Password: req.Password,
		Username: req.Username,
	})
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			c.JSON(http.StatusConflict, ErrorResponse{
				Error:   "user_exists",
				Message: "User with this email already exists",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "registration_failed",
			Message: "Failed to create user",
		})
		return
	}

	// Auto-login after registration
	tokenResp, err := h.keycloakClient.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusCreated, gin.H{
			"message": "User created successfully",
			"user_id": userID,
		})
		return
	}

	// Parse the access token to get user info
	claims, err := h.jwtValidator.Validate(tokenResp.AccessToken)
	if err != nil {
		c.JSON(http.StatusCreated, gin.H{
			"message": "User created successfully",
			"user_id": userID,
		})
		return
	}

	c.JSON(http.StatusCreated, TokenResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    tokenResp.ExpiresIn,
		User: UserResponse{
			ID:       claims.UserID,
			Email:    claims.Email,
			Username: claims.Username,
			Roles:    claims.Roles,
		},
	})
}

// RefreshTokenRequest represents a token refresh request
// @Description Refresh token request body
// @Accept json
// @Produce json
// @Param request body RefreshTokenRequest true "Refresh token"
// @Success 200 {object} TokenResponse
// @Failure 400 {object} ErrorResponse
// @Router /auth/refresh [post]
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshToken handles token refresh
func (h *Handler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	tokenResp, err := h.keycloakClient.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "refresh_failed",
			Message: "Invalid or expired refresh token",
		})
		return
	}

	// Parse the access token to get user info
	claims, err := h.jwtValidator.Validate(tokenResp.AccessToken)
	if err != nil {
		c.JSON(http.StatusOK, TokenResponse{
			AccessToken:  tokenResp.AccessToken,
			RefreshToken: tokenResp.RefreshToken,
			TokenType:    "Bearer",
			ExpiresIn:    tokenResp.ExpiresIn,
		})
		return
	}

	c.JSON(http.StatusOK, TokenResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    tokenResp.ExpiresIn,
		User: UserResponse{
			ID:       claims.UserID,
			Email:    claims.Email,
			Username: claims.Username,
			Roles:    claims.Roles,
		},
	})
}

// Logout handles user logout
func (h *Handler) Logout(c *gin.Context) {
	// Get the refresh token from the request body
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	c.ShouldBindJSON(&req)

	// In a real implementation, you might want to invalidate the token in Keycloak
	// For now, we just return success as the client should discard the tokens
	c.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully",
	})
}

// Me returns the current user's information
func (h *Handler) Me(c *gin.Context) {
	claims, exists := jwt.GetClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "unauthorized",
			Message: "Authentication required",
		})
		return
	}

	c.JSON(http.StatusOK, UserResponse{
		ID:       claims.UserID,
		Email:    claims.Email,
		Username: claims.Username,
		Roles:    claims.Roles,
		Wallet:   claims.Wallet,
	})
}

