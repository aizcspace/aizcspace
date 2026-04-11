// Package middleware provides HTTP middleware implementations
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware provides authentication middleware
type AuthMiddleware struct {
	// ValidateToken validates the auth token
	ValidateToken func(token string) (string, error)
}

// NewAuthMiddleware creates a new AuthMiddleware
func NewAuthMiddleware(validateToken func(token string) (string, error)) *AuthMiddleware {
	return &AuthMiddleware{ValidateToken: validateToken}
}

// RequireAuth returns a gin handler that requires authentication
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing authorization header",
			})
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authorization header format",
			})
			return
		}

		token := parts[1]
		userID, err := m.ValidateToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token",
			})
			return
		}

		c.Set("userID", userID)
		c.Next()
	}
}
