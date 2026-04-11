package middleware

import (
	"net/http"
	"strings"
	"time"

	"gaas-platform/backend/internal/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gin-gonic/gin"
)

// JWTMiddleware 使用配置的密钥验证 JWT
func JWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从header获取Token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing"})
			return
		}

		// 去掉Bearer前缀
		var tokenString string
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			tokenString = authHeader
		}

		// 解析JWT
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// 确保是HMAC签名的令牌
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			// 从配置获取密钥
			secret := config.GetJWTSecret()
			return []byte(secret), nil
		})
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token: " + err.Error()})
			return
		}

		// 获取claims并检查过期
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			return
		}

		// 检查token是否过期
		if exp, ok := claims["exp"].(float64); ok {
			if exp < float64(time.Now().Unix()) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token expired"})
				return
			}
		}

		// 将用户ID设置到上下文
		if userIDFloat, ok := claims["user_id"]; ok {
			if userID, ok := userIDFloat.(float64); ok {
				c.Set("userID", int64(userID))
			}
		}

		// 将完整claims设置到上下文
		c.Set("claims", claims)

		c.Next()
	}
}
