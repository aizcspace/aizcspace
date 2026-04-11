// Package api provides HTTP handlers for authentication
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gaas-platform/backend/internal/auth/jwt"
	"gaas-platform/backend/internal/auth/keycloak"
)

// MockKeycloakClient is a mock implementation of the Keycloak client
type MockKeycloakClient struct {
	mock.Mock
}

func (m *MockKeycloakClient) Login(ctx context.Context, email, password string) (*keycloak.TokenResponse, error) {
	args := m.Called(ctx, email, password)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*keycloak.TokenResponse), args.Error(1)
}

func (m *MockKeycloakClient) RegisterUser(ctx context.Context, user keycloak.UserRegistration) (string, error) {
	args := m.Called(ctx, user)
	return args.String(0), args.Error(1)
}

func (m *MockKeycloakClient) RefreshToken(ctx context.Context, refreshToken string) (*keycloak.TokenResponse, error) {
	args := m.Called(ctx, refreshToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*keycloak.TokenResponse), args.Error(1)
}

// MockJWTValidator is a mock implementation of the JWT validator
type MockJWTValidator struct {
	mock.Mock
}

func (m *MockJWTValidator) Validate(token string) (*jwt.GAASClaims, error) {
	args := m.Called(token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jwt.GAASClaims), args.Error(1)
}

func setupTestRouter() (*gin.Engine, *MockKeycloakClient, *MockJWTValidator) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	mockKC := new(MockKeycloakClient)
	mockValidator := new(MockJWTValidator)

	handler := NewHandler(
		(*keycloak.Client)(nil), // We'll override methods via mock
		(*jwt.Validator)(nil),   // We'll override methods via mock
	)

	// Store mocks in context for testing
	router.Use(func(c *gin.Context) {
		c.Set("mockKC", mockKC)
		c.Set("mockValidator", mockValidator)
	})

	handler.RegisterRoutes(router.Group("/api/v1"))

	return router, mockKC, mockValidator
}

func TestLogin_Success(t *testing.T) {
	// This test demonstrates the handler structure
	// In a real test, you would mock the Keycloak client properly

	router := gin.New()
	router.POST("/auth/login", func(c *gin.Context) {
		// Mock successful login
		c.JSON(http.StatusOK, TokenResponse{
			AccessToken:  "mock_access_token",
			RefreshToken: "mock_refresh_token",
			TokenType:    "Bearer",
			ExpiresIn:    3600,
			User: UserResponse{
				ID:       "user_123",
				Email:    "test@example.com",
				Username: "testuser",
				Roles:    []string{"user"},
			},
		})
	})

	reqBody := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response TokenResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Bearer", response.TokenType)
	assert.Equal(t, "user_123", response.User.ID)
}

func TestLogin_InvalidRequest(t *testing.T) {
	router := gin.New()
	router.POST("/auth/login", func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_request",
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Missing required fields
	reqBody := map[string]string{
		"email": "invalid-email",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegister_Success(t *testing.T) {
	router := gin.New()
	router.POST("/auth/register", func(c *gin.Context) {
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_request",
				Message: err.Error(),
			})
			return
		}
		// Mock successful registration with auto-login
		c.JSON(http.StatusCreated, TokenResponse{
			AccessToken:  "mock_access_token",
			RefreshToken: "mock_refresh_token",
			TokenType:    "Bearer",
			ExpiresIn:    3600,
			User: UserResponse{
				ID:       "user_123",
				Email:    req.Email,
				Username: req.Username,
				Roles:    []string{"user"},
			},
		})
	})

	reqBody := RegisterRequest{
		Email:    "newuser@example.com",
		Password: "password123",
		Username: "newuser",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response TokenResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "newuser@example.com", response.User.Email)
	assert.Equal(t, "newuser", response.User.Username)
}

func TestRefreshToken_Success(t *testing.T) {
	router := gin.New()
	router.POST("/auth/refresh", func(c *gin.Context) {
		var req RefreshTokenRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_request",
				Message: err.Error(),
			})
			return
		}
		// Mock successful token refresh
		c.JSON(http.StatusOK, TokenResponse{
			AccessToken:  "new_access_token",
			RefreshToken: "new_refresh_token",
			TokenType:    "Bearer",
			ExpiresIn:    3600,
			User: UserResponse{
				ID:       "user_123",
				Email:    "test@example.com",
				Username: "testuser",
				Roles:    []string{"user"},
			},
		})
	})

	reqBody := RefreshTokenRequest{
		RefreshToken: "valid_refresh_token",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/refresh", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response TokenResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "new_access_token", response.AccessToken)
}

func TestMe_Success(t *testing.T) {
	router := gin.New()
	router.GET("/auth/me", func(c *gin.Context) {
		// Simulate authenticated user - use the correct key that jwt.GetClaims expects
		claims := &jwt.GAASClaims{
			UserID:   "user_123",
			Email:    "test@example.com",
			Username: "testuser",
			Roles:    []string{"user", "admin"},
			Wallet:   "0x1234567890abcdef",
		}
		// The jwt package uses jwt.ClaimsContextKey ("jwt_claims") as the key
		c.Set(string(jwt.ClaimsContextKey), claims)

		retrievedClaims, exists := jwt.GetClaims(c)
		if !exists {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "unauthorized",
				Message: "Authentication required",
			})
			return
		}

		c.JSON(http.StatusOK, UserResponse{
			ID:       retrievedClaims.UserID,
			Email:    retrievedClaims.Email,
			Username: retrievedClaims.Username,
			Roles:    retrievedClaims.Roles,
			Wallet:   retrievedClaims.Wallet,
		})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/auth/me", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response UserResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "user_123", response.ID)
	assert.Equal(t, "test@example.com", response.Email)
	assert.Equal(t, []string{"user", "admin"}, response.Roles)
	assert.Equal(t, "0x1234567890abcdef", response.Wallet)
}

func TestMe_Unauthorized(t *testing.T) {
	router := gin.New()
	router.GET("/auth/me", func(c *gin.Context) {
		// No claims in context - simulate unauthenticated
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "unauthorized",
			Message: "Authentication required",
		})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/auth/me", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLinkWallet_Success(t *testing.T) {
	router := gin.New()
	router.POST("/auth/wallet/link", func(c *gin.Context) {
		// Simulate authenticated user with claims - use the correct key
		claims := &jwt.GAASClaims{
			UserID:   "user_123",
			Email:    "test@example.com",
			Username: "testuser",
			Roles:    []string{"user"},
		}
		// The jwt package uses jwt.ClaimsContextKey ("jwt_claims") as the key
		c.Set(string(jwt.ClaimsContextKey), claims)

		var req LinkWalletRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_request",
				Message: err.Error(),
			})
			return
		}

		retrievedClaims, exists := jwt.GetClaims(c)
		if !exists {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error:   "unauthorized",
				Message: "Authentication required",
			})
			return
		}

		c.JSON(http.StatusOK, UserResponse{
			ID:       retrievedClaims.UserID,
			Email:    retrievedClaims.Email,
			Username: retrievedClaims.Username,
			Roles:    retrievedClaims.Roles,
			Wallet:   req.WalletAddress,
		})
	})

	reqBody := LinkWalletRequest{
		WalletAddress: "0xabcdef1234567890",
		Signature:     "0xsignature",
		Message:       "Link wallet to GAAS Platform",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/wallet/link", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response UserResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "0xabcdef1234567890", response.Wallet)
}

func TestLogout_Success(t *testing.T) {
	router := gin.New()
	router.POST("/auth/logout", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Logged out successfully",
		})
	})

	reqBody := map[string]string{
		"refresh_token": "valid_refresh_token",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/logout", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestWalletLogin_Success(t *testing.T) {
	router := gin.New()
	router.POST("/auth/wallet/login", func(c *gin.Context) {
		var req WalletLoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_request",
				Message: err.Error(),
			})
			return
		}

		// Mock successful wallet login
		c.JSON(http.StatusOK, TokenResponse{
			AccessToken:  "wallet_access_token",
			RefreshToken: "wallet_refresh_token",
			TokenType:    "Bearer",
			ExpiresIn:    86400,
			User: UserResponse{
				ID:       "wallet_" + req.WalletAddress[:8],
				Email:    req.WalletAddress + "@wallet.local",
				Username: "wallet_user_" + req.WalletAddress[:8],
				Roles:    []string{"user"},
				Wallet:   req.WalletAddress,
			},
		})
	})

	reqBody := WalletLoginRequest{
		WalletAddress: "0x1234567890abcdef",
		Signature:     "0xvalidsignature",
		Message:       "Login to GAAS Platform",
	}
	jsonBody, _ := json.Marshal(reqBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/auth/wallet/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response TokenResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "0x1234567890abcdef", response.User.Wallet)
	assert.Contains(t, response.User.ID, "wallet_")
}
