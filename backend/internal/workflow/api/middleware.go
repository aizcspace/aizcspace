package api

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// WorkflowContextKey 上下文键类型
type WorkflowContextKey string

const (
	// ContextKeyUserID 用户ID上下文键
	ContextKeyUserID WorkflowContextKey = "user_id"
	// ContextKeyUserRoles 用户角色上下文键
	ContextKeyUserRoles WorkflowContextKey = "user_roles"
	// ContextKeyWorkspaceID 工作空间ID上下文键
	ContextKeyWorkspaceID WorkflowContextKey = "workspace_id"
	// ContextKeyRequestID 请求ID上下文键
	ContextKeyRequestID WorkflowContextKey = "request_id"
)

// AuthMiddleware 认证中间件
type AuthMiddleware struct {
	jwtSecret string
	keycloak  KeycloakClient
}

// KeycloakClient Keycloak客户端接口
type KeycloakClient interface {
	ValidateToken(token string) (*TokenClaims, error)
	GetUserRoles(userID string) ([]string, error)
}

// TokenClaims JWT令牌声明
type TokenClaims struct {
	UserID      string   `json:"sub"`
	Username    string   `json:"preferred_username"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	WorkspaceID string   `json:"workspace_id,omitempty"`
	Exp         int64    `json:"exp"`
}

// NewAuthMiddleware 创建认证中间件
func NewAuthMiddleware(jwtSecret string, keycloak KeycloakClient) *AuthMiddleware {
	return &AuthMiddleware{
		jwtSecret: jwtSecret,
		keycloak:  keycloak,
	}
}

// Middleware 返回Gin中间件函数
func (am *AuthMiddleware) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, NewErrorResponse(CodeUnauthorized, "missing authorization token"))
			c.Abort()
			return
		}

		// 移除Bearer前缀
		token = strings.TrimPrefix(token, "Bearer ")

		// 验证令牌
		claims, err := am.validateToken(token)
		if err != nil || claims == nil {
			c.JSON(http.StatusUnauthorized, NewErrorResponse(CodeUnauthorized, "invalid token"))
			c.Abort()
			return
		}

		// 检查令牌是否过期
		if time.Now().Unix() > claims.Exp {
			c.JSON(http.StatusUnauthorized, NewErrorResponse(CodeUnauthorized, "token expired"))
			c.Abort()
			return
		}

		// 设置用户信息到上下文
		c.Set(string(ContextKeyUserID), claims.UserID)
		c.Set(string(ContextKeyUserRoles), claims.Roles)
		c.Set(string(ContextKeyWorkspaceID), claims.WorkspaceID)

		c.Next()
	}
}

// validateToken 验证JWT令牌
func (am *AuthMiddleware) validateToken(token string) (*TokenClaims, error) {
	// 如果有Keycloak客户端，使用Keycloak验证
	if am.keycloak != nil {
		return am.keycloak.ValidateToken(token)
	}

	// 否则使用本地JWT验证（简化实现）
	// 实际项目中应该使用github.com/golang-jwt/jwt库
	return nil, nil
}

// RequireRole 要求特定角色的中间件
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoles, exists := c.Get(string(ContextKeyUserRoles))
		if !exists {
			c.JSON(http.StatusForbidden, NewErrorResponse(CodeForbidden, "no roles found"))
			c.Abort()
			return
		}

		userRoleList, ok := userRoles.([]string)
		if !ok {
			c.JSON(http.StatusForbidden, NewErrorResponse(CodeForbidden, "invalid roles format"))
			c.Abort()
			return
		}

		// 检查是否有要求的角色
		hasRole := false
		for _, requiredRole := range roles {
			for _, userRole := range userRoleList {
				if userRole == requiredRole {
					hasRole = true
					break
				}
			}
			if hasRole {
				break
			}
		}

		if !hasRole {
			c.JSON(http.StatusForbidden, NewErrorResponse(CodeForbidden, "insufficient permissions"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// RateLimiter 限流器
type RateLimiter struct {
	limiters map[string]*rate.Limiter
	mu       sync.RWMutex
	rate     rate.Limit
	burst    int
}

// NewRateLimiter 创建限流器
func NewRateLimiter(r rate.Limit, burst int) *RateLimiter {
	return &RateLimiter{
		limiters: make(map[string]*rate.Limiter),
		rate:     r,
		burst:    burst,
	}
}

// GetLimiter 获取或创建限流器
func (rl *RateLimiter) GetLimiter(key string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, exists := rl.limiters[key]
	if !exists {
		limiter = rate.NewLimiter(rl.rate, rl.burst)
		rl.limiters[key] = limiter
	}

	return limiter
}

// RateLimitMiddleware 限流中间件
func RateLimitMiddleware(limiter *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 优先使用用户ID作为限流键
		key, exists := c.Get(string(ContextKeyUserID))
		if !exists {
			// 否则使用IP地址
			key = c.ClientIP()
		}

		keyStr, ok := key.(string)
		if !ok {
			keyStr = c.ClientIP()
		}

		l := limiter.GetLimiter(keyStr)
		if !l.Allow() {
			c.JSON(http.StatusTooManyRequests, NewErrorResponse(429, "rate limit exceeded"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// LoggerMiddleware 日志中间件
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		// 生成请求ID
		requestID := GenerateID()
		c.Set(string(ContextKeyRequestID), requestID)
		c.Header("X-Request-ID", requestID)

		// 处理请求
		c.Next()

		// 记录日志
		duration := time.Since(start)
		status := c.Writer.Status()

		// 获取用户ID（如果已认证）
		userID, _ := c.Get(string(ContextKeyUserID))

		// 结构化日志（使用slog）
		// slog.Info("http request",
		// 	"method", method,
		// 	"path", path,
		// 	"status", status,
		// 	"duration", duration.String(),
		// 	"request_id", requestID,
		// 	"user_id", userID,
		// 	"ip", c.ClientIP(),
		// 	"user_agent", c.Request.UserAgent(),
		// )

		// 简化输出，实际使用slog
		_ = method
		_ = path
		_ = status
		_ = duration
		_ = userID
	}
}

// RecoveryMiddleware 错误恢复中间件
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, err interface{}) {
		// 记录错误
		// slog.Error("panic recovered",
		// 	"error", err,
		// 	"path", c.Request.URL.Path,
		// 	"request_id", c.GetString(string(ContextKeyRequestID)),
		// )

		c.JSON(http.StatusInternalServerError, NewErrorResponse(
			CodeInternalError,
			"internal server error",
		))
		c.Abort()
	})
}

// CORSMiddleware CORS中间件
func CORSMiddleware(allowedOrigins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// 检查是否允许该来源
		allowed := false
		for _, allowedOrigin := range allowedOrigins {
			if allowedOrigin == "*" || allowedOrigin == origin {
				allowed = true
				break
			}
		}

		if allowed {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
			c.Header("Access-Control-Expose-Headers", "X-Request-ID")
			c.Header("Access-Control-Max-Age", "86400")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// RequestIDMiddleware 请求ID中间件
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = GenerateID()
		}

		c.Set(string(ContextKeyRequestID), requestID)
		c.Header("X-Request-ID", requestID)

		c.Next()
	}
}

// WorkspaceMiddleware 工作空间验证中间件
func WorkspaceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		workspaceID := c.GetHeader("X-Workspace-ID")
		if workspaceID == "" {
			workspaceID = c.Query("workspace_id")
		}

		if workspaceID != "" {
			c.Set(string(ContextKeyWorkspaceID), workspaceID)
		}

		c.Next()
	}
}

// ValidationMiddleware 请求验证中间件
func ValidationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 验证Content-Type
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			contentType := c.ContentType()
			if contentType != "application/json" && contentType != "multipart/form-data" {
				c.JSON(http.StatusUnsupportedMediaType, NewErrorResponse(
					CodeBadRequest,
					"unsupported content type: "+contentType,
				))
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// TimeoutMiddleware 超时中间件
func TimeoutMiddleware(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)

		done := make(chan struct{})
		go func() {
			c.Next()
			close(done)
		}()

		select {
		case <-done:
			return
		case <-ctx.Done():
			c.JSON(http.StatusRequestTimeout, NewErrorResponse(
				CodeInternalError,
				"request timeout",
			))
			c.Abort()
			return
		}
	}
}
