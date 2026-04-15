package auth

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/auth/jwt"
	userdomain "gaas-platform/backend/internal/user/domain"
)

// Handler handles authentication-related HTTP requests
type Handler struct {
	keycloakClient *KeycloakClient
	jwtSecret      []byte
	tokenExpiry    time.Duration
	userRepo       UserRepositoryInterface
}

// UserRepositoryInterface defines the interface for user repository operations needed by auth handler
type UserRepositoryInterface interface {
	GetByKeycloakID(ctx context.Context, keycloakID string) (*userdomain.User, error)
	GetByEmail(ctx context.Context, email string) (*userdomain.User, error)
}

// NewHandler creates a new authentication handler
func NewHandler(keycloakURL, realm, clientID, clientSecret string, jwtSecret []byte, userRepo UserRepositoryInterface) *Handler {
	return &Handler{
		keycloakClient: NewKeycloakClient(keycloakURL, realm, clientID, clientSecret),
		jwtSecret:      jwtSecret,
		tokenExpiry:    time.Hour * 24,
		userRepo:       userRepo,
	}
}

// LoginRequest represents a login request
// swagger:model LoginRequest
type LoginRequest struct {
	// Username or email (accepts both "username" and "email" fields)
	// required: true
	Username string `json:"username"`
	// Email field (alias for username, frontend sends this)
	Email    string `json:"email"`
	// User password
	// required: true
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents a successful login response
// swagger:model LoginResponse
type LoginResponse struct {
	// JWT access token
	AccessToken string `json:"access_token"`
	// Token type (Bearer)
	TokenType string `json:"token_type"`
	// Token expiration time in seconds
	ExpiresIn int `json:"expires_in"`
	// User information
	User UserInfo `json:"user"`
}

// UserInfo represents user information in login response
type UserInfo struct {
	ID          string   `json:"id"`
	Email       string   `json:"email"`
	Username    string   `json:"username"`
	Roles       []string `json:"roles"`
	IsSuperuser bool     `json:"is_superuser"`
}

// RefreshRequest represents a token refresh request
// swagger:model RefreshRequest
type RefreshRequest struct {
	// Refresh token from login
	// required: true
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshResponse represents a successful token refresh response
// swagger:model RefreshResponse
type RefreshResponse struct {
	// New JWT access token
	AccessToken string `json:"access_token"`
	// New refresh token
	RefreshToken string `json:"refresh_token"`
	// Token type (Bearer)
	TokenType string `json:"token_type"`
	// Token expiration time in seconds
	ExpiresIn int `json:"expires_in"`
}

// LogoutRequest represents a logout request
// swagger:model LogoutRequest
type LogoutRequest struct {
	// Refresh token to invalidate
	// required: true
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// MeResponse represents current user information
// swagger:model MeResponse
type MeResponse struct {
	ID          string   `json:"id"`
	Email       string   `json:"email"`
	Username    string   `json:"username"`
	Roles       []string `json:"roles"`
	IsSuperuser bool     `json:"is_superuser"`
	Wallet      string   `json:"wallet,omitempty"`
}

// Login handles user login
// RegisterRequest represents a registration request
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Username string `json:"username" binding:"required,min=3,max=50"`
}

// Register handles user registration
// @Summary Register new user
// @Description Create a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param body body RegisterRequest true "Registration details"
// @Success 201 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "details": err.Error()})
		return
	}

	slog.Info("register attempt", "email", req.Email, "username", req.Username)

	// Register user in Keycloak
	userID, err := h.keycloakClient.RegisterUser(req.Username, req.Email, req.Password)
	if err != nil {
		slog.Error("registration failed", "email", req.Email, "error", err.Error())
		if strings.Contains(err.Error(), "already exists") {
			c.JSON(http.StatusConflict, gin.H{"error": "user_exists", "message": "User with this email already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "registration_failed", "message": "Failed to create user"})
		return
	}

	slog.Info("user registered successfully", "user_id", userID, "email", req.Email)

	// Auto-login after registration
	authResp, err := h.keycloakClient.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusCreated, gin.H{
			"message": "User created successfully",
			"user_id": userID,
		})
		return
	}

	// Generate platform JWT
	claims := &jwt.GAASClaims{
		UserID:   authResp.UserID,
		Email:    authResp.Email,
		Username: authResp.Username,
		Roles:    authResp.Roles,
	}

	token, tokenErr := jwt.GenerateToken(claims, h.jwtSecret, h.tokenExpiry)
	if tokenErr != nil {
		slog.Error("failed to generate token", "error", tokenErr)
		c.JSON(http.StatusCreated, gin.H{
			"message": "User created successfully",
			"user_id": userID,
		})
		return
	}

	c.JSON(http.StatusCreated, LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int(h.tokenExpiry.Seconds()),
		User: UserInfo{
			ID:          authResp.UserID,
			Email:       authResp.Email,
			Username:    authResp.Username,
			Roles:       authResp.Roles,
			IsSuperuser: hasAdminRole(authResp.Roles),
		},
	})
}

// @Summary User login
// @Description Authenticate user with username and password
// @Tags auth
// @Accept json
// @Produce json
// @Param body body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "details": err.Error()})
		return
	}

	// 兼容前端发送 email 字段（VITE_API_URL=https://gateway.aizcspace.com 时）
	username := req.Username
	if username == "" {
		username = req.Email
	}
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "details": "username or email is required"})
		return
	}

	slog.Info("login attempt", "username", username, "client_ip", c.ClientIP(), "password_len", len(req.Password))

	// Authenticate with Keycloak
	authResp, err := h.keycloakClient.Login(username, req.Password)
	if err != nil {
		slog.Error("login failed", "username", username, "error", err.Error())

		// Check if this might be an OAuth user without password
		// Try to find the user by email to check if they need password setup
		ctx := c.Request.Context()
		var needsPasswordSetup bool
		var userID string
		var userEmail string

		if h.userRepo != nil {
			// Try to find user by email
			user, userErr := h.userRepo.GetByEmail(ctx, username)
			if userErr == nil && user != nil && user.KeycloakID != "" {
				// User exists, check if they need password setup
				// Get admin token to check user credentials
				adminToken, adminErr := h.keycloakClient.GetAdminToken(
					h.keycloakClient.keycloakAdminUser,
					h.keycloakClient.keycloakAdminPass,
				)
				if adminErr == nil {
					needsPasswordSetup, _ = h.keycloakClient.CheckPasswordSetup(user.KeycloakID, adminToken)
					if needsPasswordSetup {
						userID = user.KeycloakID
						userEmail = user.Email
					}
				}
			}
		}

		if needsPasswordSetup {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":                "PASSWORD_SETUP_REQUIRED",
				"message":              "Your account was created via OAuth and requires password setup",
				"details":              err.Error(),
				"needs_password_setup": true,
				"user_id":              userID,
				"email":                userEmail,
			})
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication failed", "details": err.Error()})
		}
		return
	}

	slog.Info("login successful", "username", username, "user_id", authResp.UserID, "roles", authResp.Roles)

	// 查询本地用户获取钱包信息
	ctx := c.Request.Context()
	var platformUser *userdomain.User
	var userErr error

	// 优先使用 Keycloak ID 查询，如果没有则尝试用邮箱查询
	if h.userRepo != nil {
		platformUser, userErr = h.userRepo.GetByKeycloakID(ctx, authResp.UserID)
		if userErr != nil && authResp.Email != "" {
			platformUser, userErr = h.userRepo.GetByEmail(ctx, authResp.Email)
		}
		if userErr != nil {
			slog.Warn("failed to find local user", "keycloak_id", authResp.UserID, "email", authResp.Email, "error", userErr)
		}
	}

	// 生成平台 JWT（包含钱包信息）
	claims := &jwt.GAASClaims{
		UserID:          authResp.UserID,
		Email:           authResp.Email,
		Username:        authResp.Username,
		Roles:           authResp.Roles,
		Wallet:          "",
		AizcAddress:     "",
		ArbitrumAddress: "",
	}

	// 如果找到本地用户，添加钱包信息
	if platformUser != nil {
		claims.Wallet = platformUser.AizcAddress
		claims.AizcAddress = platformUser.AizcAddress
		claims.ArbitrumAddress = platformUser.ArbitrumAddress
		slog.Info("found local user with wallet", "user_id", platformUser.ID, "aizc_address", platformUser.AizcAddress)
	}

	token, tokenErr := jwt.GenerateToken(claims, h.jwtSecret, h.tokenExpiry)
	if tokenErr != nil {
		slog.Error("failed to generate token", "error", tokenErr)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	// Build response with platform JWT
	resp := LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int(h.tokenExpiry.Seconds()),
		User: UserInfo{
			ID:          authResp.UserID,
			Email:       authResp.Email,
			Username:    authResp.Username,
			Roles:       authResp.Roles,
			IsSuperuser: hasAdminRole(authResp.Roles),
		},
	}

	c.JSON(http.StatusOK, resp)
}

// RefreshToken handles token refresh
// @Summary Refresh access token
// @Description Get new access token using refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param body body RefreshRequest true "Refresh token"
// @Success 200 {object} RefreshResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/refresh [post]
func (h *Handler) RefreshToken(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "details": err.Error()})
		return
	}

	// Refresh token with Keycloak
	refreshResp, err := h.keycloakClient.RefreshToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token refresh failed", "details": err.Error()})
		return
	}

	resp := RefreshResponse{
		AccessToken:  refreshResp.AccessToken,
		RefreshToken: refreshResp.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    refreshResp.ExpiresIn,
	}

	c.JSON(http.StatusOK, resp)
}

// Logout handles user logout
// @Summary User logout
// @Description Invalidate refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param body body LogoutRequest true "Logout request"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Router /auth/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "details": err.Error()})
		return
	}

	// Logout with Keycloak
	err := h.keycloakClient.Logout(req.RefreshToken)
	if err != nil {
		// Log error but don't fail - token might already be expired
		slog.Warn("logout failed", "error", err)
	}

	c.JSON(http.StatusOK, gin.H{"message": "logout successful"})
}

// Me returns current user information
// @Summary Get current user
// @Description Get information about the currently authenticated user
// @Tags auth
// @Produce json
// @Security Bearer
// @Success 200 {object} MeResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/me [get]
func (h *Handler) Me(c *gin.Context) {
	claims, exists := jwt.GetClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	resp := MeResponse{
		ID:          claims.UserID,
		Email:       claims.Email,
		Username:    claims.Username,
		Roles:       claims.Roles,
		IsSuperuser: hasAdminRole(claims.Roles),
		Wallet:      claims.Wallet,
	}

	c.JSON(http.StatusOK, resp)
}

// SetupPassword handles password setup for OAuth users
// @Summary Setup password for OAuth users
// @Description Set up a password for users who logged in via OAuth (Google/GitHub)
// @Tags auth
// @Accept json
// @Produce json
// @Param body body SetupPasswordRequest true "Password setup request"
// @Success 200 {object} SetupPasswordResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/setup-password [post]
func (h *Handler) SetupPassword(c *gin.Context) {
	var req SetupPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "details": err.Error()})
		return
	}

	// Get admin token from environment or configuration
	// In production, this should be a service account with limited privileges
	adminUsername := c.GetHeader("X-Admin-Username")
	adminPassword := c.GetHeader("X-Admin-Password")

	// If admin credentials not provided, use the user's own token (if they have permission)
	userToken := c.GetHeader("Authorization")
	if userToken == "" && (adminUsername == "" || adminPassword == "") {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var adminToken string
	var err error

	if adminUsername != "" && adminPassword != "" {
		// Get admin token using admin credentials
		adminToken, err = h.keycloakClient.GetAdminToken(adminUsername, adminPassword)
		if err != nil {
			slog.Error("failed to get admin token", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to authenticate admin", "details": err.Error()})
			return
		}
	} else {
		// Try configured admin credentials first
		cfgAdminUser, cfgAdminPass := h.keycloakClient.GetAdminCredentials()
		if cfgAdminUser != "" && cfgAdminPass != "" {
			adminToken, err = h.keycloakClient.GetAdminToken(cfgAdminUser, cfgAdminPass)
			if err != nil {
				slog.Error("failed to get admin token from config", "error", err)
			}
		}
		if adminToken == "" {
			// Fall back to user's token (extract from Authorization header)
			adminToken = userToken
			if len(adminToken) > 7 && adminToken[:7] == "Bearer " {
				adminToken = adminToken[7:]
			}
		}
	}

	// Set password in Keycloak
	err = h.keycloakClient.SetupPassword(req.UserID, req.Password, adminToken)
	if err != nil {
		slog.Error("failed to setup password", "error", err, "userID", req.UserID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to setup password", "details": err.Error()})
		return
	}

	// Return success response
	resp := SetupPasswordResponse{
		Success: true,
		Message: "Password setup successful",
		User: UserInfo{
			ID:    req.UserID,
			Email: req.Email,
		},
	}

	// If we have tokens, include them in response
	if req.AccessToken != "" {
		resp.AccessToken = req.AccessToken
	}
	if req.RefreshToken != "" {
		resp.RefreshToken = req.RefreshToken
	}

	c.JSON(http.StatusOK, resp)
}

// SuccessResponse represents a success response
// swagger:model SuccessResponse
type SuccessResponse struct {
	Message string `json:"message"`
}

// SetupPasswordRequest represents a password setup request for OAuth users
// swagger:model SetupPasswordRequest
type SetupPasswordRequest struct {
	// User ID from Keycloak
	// required: true
	UserID string `json:"userId" binding:"required"`
	// New password to set
	// required: true
	// min length: 8
	Password string `json:"password" binding:"required,min=8"`
	// User email (optional, for wallet login)
	Email string `json:"email,omitempty"`
	// OAuth provider (google, github, wallet)
	Provider string `json:"provider,omitempty"`
	// Current access token
	AccessToken string `json:"accessToken,omitempty"`
	// Current refresh token
	RefreshToken string `json:"refreshToken,omitempty"`
}

// SetupPasswordResponse represents the response from password setup
// swagger:model SetupPasswordResponse
type SetupPasswordResponse struct {
	// Success status
	Success bool `json:"success"`
	// Access token (if refreshed)
	AccessToken string `json:"access_token,omitempty"`
	// Refresh token (if refreshed)
	RefreshToken string `json:"refresh_token,omitempty"`
	// User information
	User UserInfo `json:"user,omitempty"`
	// Response message
	Message string `json:"message,omitempty"`
}

// CheckPasswordSetupRequest represents a request to check if password setup is needed
// swagger:model CheckPasswordSetupRequest
type CheckPasswordSetupRequest struct {
	// User ID from Keycloak
	// required: true
	UserID string `json:"user_id" form:"user_id" binding:"required"`
}

// CheckPasswordSetupResponse represents the response from checking password setup status
// swagger:model CheckPasswordSetupResponse
type CheckPasswordSetupResponse struct {
	// Whether the user needs to set up a password
	NeedsPasswordSetup bool `json:"needsPasswordSetup"`
	// User ID
	UserID string `json:"userId,omitempty"`
	// Response message
	Message string `json:"message,omitempty"`
}

// CheckPasswordSetup checks if a user needs to set up their password
// @Summary Check if password setup is needed
// @Description Check if a user (especially OAuth users) needs to set up their password
// @Tags auth
// @Accept json
// @Produce json
// @Param user_id query string true "User ID"
// @Success 200 {object} CheckPasswordSetupResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/check-password-setup [get]
func (h *Handler) CheckPasswordSetup(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// Get admin token from environment or configuration
	adminUsername := c.GetHeader("X-Admin-Username")
	adminPassword := c.GetHeader("X-Admin-Password")

	// If admin credentials not provided, use the user's own token
	userToken := c.GetHeader("Authorization")
	if userToken == "" && (adminUsername == "" || adminPassword == "") {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}

	var adminToken string
	var err error

	if adminUsername != "" && adminPassword != "" {
		// Get admin token using admin credentials
		adminToken, err = h.keycloakClient.GetAdminToken(adminUsername, adminPassword)
		if err != nil {
			slog.Error("failed to get admin token", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to authenticate admin", "details": err.Error()})
			return
		}
	} else {
		// Try configured admin credentials first
		cfgAdminUser, cfgAdminPass := h.keycloakClient.GetAdminCredentials()
		if cfgAdminUser != "" && cfgAdminPass != "" {
			adminToken, err = h.keycloakClient.GetAdminToken(cfgAdminUser, cfgAdminPass)
			if err != nil {
				slog.Error("failed to get admin token from config", "error", err)
			}
		}
		if adminToken == "" {
			// Fall back to user's token
			adminToken = userToken
			if len(adminToken) > 7 && adminToken[:7] == "Bearer " {
				adminToken = adminToken[7:]
			}
		}
	}

	// Check if user needs password setup
	needsSetup, err := h.keycloakClient.CheckPasswordSetup(userID, adminToken)
	if err != nil {
		slog.Error("failed to check password setup", "error", err, "userID", userID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check password setup", "details": err.Error()})
		return
	}

	resp := CheckPasswordSetupResponse{
		NeedsPasswordSetup: needsSetup,
		UserID:             userID,
		Message:            "Password setup check completed",
	}

	c.JSON(http.StatusOK, resp)
}

// hasAdminRole checks if the user has admin role in their roles list
// Supports "admin" realm role, "realm-admin" Keycloak client role,
// and "gaas-backend" client role
func hasAdminRole(roles []string) bool {
	adminRoles := []string{"admin", "realm-admin", "superuser", "super_admin", "gaas-backend"}
	for _, role := range roles {
		for _, adminRole := range adminRoles {
			if role == adminRole {
				return true
			}
		}
	}
	return false
}
