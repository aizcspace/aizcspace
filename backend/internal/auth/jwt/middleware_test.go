package jwt

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMiddleware_ValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	secret := []byte("test-secret")
	validator := NewValidatorWithSecret(secret)

	claims := &GAASClaims{
		UserID:   "user-123",
		Email:    "test@example.com",
		Username: "testuser",
		Roles:    []string{"user"},
	}
	token, err := GenerateToken(claims, secret, time.Hour)
	require.NoError(t, err)

	router := gin.New()
	router.Use(Middleware(validator))
	router.GET("/protected", func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		c.JSON(http.StatusOK, gin.H{"user_id": userID})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "user-123")
}

func TestMiddleware_MissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator := NewValidatorWithSecret([]byte("test"))

	router := gin.New()
	router.Use(Middleware(validator))
	router.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "missing authorization header")
}

func TestMiddleware_InvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator := NewValidatorWithSecret([]byte("test"))

	router := gin.New()
	router.Use(Middleware(validator))
	router.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRequireRole_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(ClaimsContextKey), &GAASClaims{
			UserID: "user-123",
			Roles:  []string{"user", "admin"},
		})
		c.Next()
	})
	router.Use(RequireRole("admin"))
	router.GET("/admin", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "admin access granted"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/admin", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequireRole_Forbidden(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(ClaimsContextKey), &GAASClaims{
			UserID: "user-123",
			Roles:  []string{"user"},
		})
		c.Next()
	})
	router.Use(RequireRole("admin"))
	router.GET("/admin", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "admin access granted"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/admin", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "insufficient permissions")
}

func TestGetClaims(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("claims exist", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		expectedClaims := &GAASClaims{
			UserID: "user-123",
			Roles:  []string{"user"},
		}
		c.Set(string(ClaimsContextKey), expectedClaims)

		claims, ok := GetClaims(c)
		assert.True(t, ok)
		assert.Equal(t, "user-123", claims.UserID)
	})

	t.Run("claims do not exist", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())

		claims, ok := GetClaims(c)
		assert.False(t, ok)
		assert.Nil(t, claims)
	})
}

func TestGAASClaims_HasRole(t *testing.T) {
	claims := &GAASClaims{
		Roles: []string{"user", "miner"},
	}

	assert.True(t, claims.HasRole("user"))
	assert.True(t, claims.HasRole("miner"))
	assert.False(t, claims.HasRole("admin"))
}

func TestGAASClaims_IsAdmin(t *testing.T) {
	t.Run("is admin", func(t *testing.T) {
		claims := &GAASClaims{Roles: []string{"admin"}}
		assert.True(t, claims.IsAdmin())
	})

	t.Run("is not admin", func(t *testing.T) {
		claims := &GAASClaims{Roles: []string{"user"}}
		assert.False(t, claims.IsAdmin())
	})
}
