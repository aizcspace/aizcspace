package api

import (
	"net/http"
	"strings"
	"time"

	"gaas-platform/backend/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware 认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "missing authorization header"})
			c.Abort()
			return
		}

		// Bearer token
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "invalid authorization format"})
			c.Abort()
			return
		}

		tokenString := parts[1]
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(config.GetJWTSecret()), nil
		})
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "invalid token: " + err.Error()})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "invalid token claims"})
			c.Abort()
			return
		}

		// Check expiration
		if exp, ok := claims["exp"].(float64); ok {
			if exp < float64(time.Now().Unix()) {
				c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "token expired"})
				c.Abort()
				return
			}
		}

		// Extract user_id and set in context
		if userID, ok := claims["user_id"].(string); ok && userID != "" {
			c.Set("user_id", userID)
		} else if sub, ok := claims["sub"].(string); ok && sub != "" {
			c.Set("user_id", sub)
		}

		c.Next()
	}
}
