package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gaas-platform/backend/internal/auth/jwt"
	"gaas-platform/backend/internal/user/domain"
)

// mockUserRepo is a mock implementation of UserRepositoryInterface
type mockUserRepo struct{}

func (m *mockUserRepo) GetByKeycloakID(ctx context.Context, keycloakID string) (*domain.User, error) {
	return nil, nil
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return nil, nil
}

func TestHandler_Me(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create handler
	handler := NewHandler("http://localhost:7082", "gaas", "gaas-backend", "", []byte("test-secret"), &mockUserRepo{})

	// Create router with JWT middleware
	validator := jwt.NewValidatorWithSecret([]byte("test-secret"))
	router := gin.New()
	authGroup := router.Group("/api/v1")
	RegisterRoutes(authGroup, handler, validator)

	t.Run("returns user info when authenticated", func(t *testing.T) {
		// Generate a valid token (使用 time.Duration)
		claims := &jwt.GAASClaims{
			UserID:   "user-123",
			Email:    "test@example.com",
			Username: "testuser",
			Roles:    []string{"user", "admin"},
			Wallet:   "0x1234567890abcdef",
		}
		token, err := jwt.GenerateToken(claims, []byte("test-secret"), 3600*time.Second)
		assert.NoError(t, err)

		// Make request
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/auth/me", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)

		var resp MeResponse
		err = json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NoError(t, err)
		assert.Equal(t, "user-123", resp.ID)
		assert.Equal(t, "test@example.com", resp.Email)
		assert.Equal(t, "testuser", resp.Username)
		assert.Contains(t, resp.Roles, "user")
		assert.Contains(t, resp.Roles, "admin")
		assert.Equal(t, "0x1234567890abcdef", resp.Wallet)
	})

	t.Run("returns unauthorized when not authenticated", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/auth/me", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestHandler_Login_Validation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewHandler("http://localhost:7082", "gaas", "gaas-backend", "", []byte("test-secret"), &mockUserRepo{})
	router := gin.New()
	authGroup := router.Group("/api/v1")
	RegisterRoutes(authGroup, handler, nil)

	t.Run("returns error when username is missing", func(t *testing.T) {
		body := map[string]string{
			"password": "test123",
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("returns error when password is missing", func(t *testing.T) {
		body := map[string]string{
			"username": "testuser",
		}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestHandler_RefreshToken_Validation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewHandler("http://localhost:7082", "gaas", "gaas-backend", "", []byte("test-secret"), &mockUserRepo{})
	router := gin.New()
	authGroup := router.Group("/api/v1")
	RegisterRoutes(authGroup, handler, nil)

	t.Run("returns error when refresh_token is missing", func(t *testing.T) {
		body := map[string]string{}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/refresh", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestHandler_Logout_Validation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewHandler("http://localhost:7082", "gaas", "gaas-backend", "", []byte("test-secret"), &mockUserRepo{})
	router := gin.New()
	authGroup := router.Group("/api/v1")
	RegisterRoutes(authGroup, handler, nil)

	t.Run("returns error when refresh_token is missing", func(t *testing.T) {
		body := map[string]string{}
		jsonBody, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/auth/logout", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
