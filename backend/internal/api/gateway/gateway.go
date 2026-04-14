package gateway

import (
	"context"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/time/rate"
)

// Gateway API 网关
type Gateway struct {
	router      *gin.Engine
	rateLimiter *RateLimiter
	circuitBreaker *CircuitBreaker
	auth        *AuthMiddleware
}

// RateLimiter 限流器
type RateLimiter struct {
	limiters map[string]*rate.Limiter
	mu       sync.RWMutex
}

// CircuitBreaker 熔断器
type CircuitBreaker struct {
	failures    map[string]int
	lastAttempt map[string]time.Time
	mu          sync.RWMutex
	threshold   int
	timeout     time.Duration
}

// AuthMiddleware 认证中间件
type AuthMiddleware struct {
	jwtSecret string
}

// NewGateway 创建网关
func NewGateway() *Gateway {
	return &Gateway{
		router:      gin.Default(),
		rateLimiter: NewRateLimiter(),
		circuitBreaker: NewCircuitBreaker(5, 30*time.Second),
		auth:        NewAuthMiddleware("secret"),
	}
}

// NewRateLimiter 创建限流器
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		limiters: make(map[string]*rate.Limiter),
	}
}

// Allow 检查是否允许请求
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, exists := rl.limiters[key]
	if !exists {
		limiter = rate.NewLimiter(rate.Limit(100), 200) // 100 req/s, burst 200
		rl.limiters[key] = limiter
	}

	return limiter.Allow()
}

// NewCircuitBreaker 创建熔断器
func NewCircuitBreaker(threshold int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		failures:    make(map[string]int),
		lastAttempt: make(map[string]time.Time),
		threshold:   threshold,
		timeout:     timeout,
	}
}

// IsOpen 检查熔断器是否打开
func (cb *CircuitBreaker) IsOpen(service string) bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	failures := cb.failures[service]
	lastAttempt := cb.lastAttempt[service]

	if failures >= cb.threshold {
		if time.Since(lastAttempt) < cb.timeout {
			return true
		}
		// 超时后重置
		cb.failures[service] = 0
	}

	return false
}

// RecordSuccess 记录成功
func (cb *CircuitBreaker) RecordSuccess(service string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures[service] = 0
}

// RecordFailure 记录失败
func (cb *CircuitBreaker) RecordFailure(service string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures[service]++
	cb.lastAttempt[service] = time.Now()
}

// NewAuthMiddleware 创建认证中间件
func NewAuthMiddleware(secret string) *AuthMiddleware {
	return &AuthMiddleware{jwtSecret: secret}
}

// Middleware 认证中间件
func (am *AuthMiddleware) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			c.Abort()
			return
		}

		// Strip Bearer prefix
		token = strings.TrimPrefix(token, "Bearer ")
		token = strings.TrimSpace(token)

		// Parse and validate JWT
		parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(am.jwtSecret), nil
		})
		if err != nil || !parsedToken.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		// Extract claims and set in context
		if claims, ok := parsedToken.Claims.(jwt.MapClaims); ok {
			if userID, ok := claims["user_id"].(string); ok {
				c.Set("user_id", userID)
			}
			if roles, ok := claims["roles"].([]interface{}); ok {
				c.Set("roles", roles)
			}
		}

		c.Next()
	}
}

// RateLimitMiddleware 限流中间件
func (g *Gateway) RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP()
		if !g.rateLimiter.Allow(key) {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// CircuitBreakerMiddleware 熔断器中间件
func (g *Gateway) CircuitBreakerMiddleware(service string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if g.circuitBreaker.IsOpen(service) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "service unavailable"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// Start 启动网关
func (g *Gateway) Start(ctx context.Context, addr string) error {
	// 应用中间件
	g.router.Use(g.RateLimitMiddleware())
	g.router.Use(g.auth.Middleware())

	// 注册路由
	g.registerRoutes()

	return g.router.Run(addr)
}

// registerRoutes 注册路由
func (g *Gateway) registerRoutes() {
	g.router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 注册各模块反向代理路由
	routes := map[string]string{
		"/api/v1/token":        "http://localhost:8081",
		"/api/v1/marketplace":  "http://localhost:8082",
		"/api/v1/dex":          "http://localhost:8083",
		"/api/v1/miner":        "http://localhost:8084",
		"/api/v1/billing":      "http://localhost:8085",
		"/api/v1/workspace":    "http://localhost:8086",
		"/api/v1/workflow":     "http://localhost:8087",
		"/api/v1/rag":          "http://localhost:8088",
		"/api/v1/user":         "http://localhost:8089",
		"/api/v1/notifications":"http://localhost:8090",
	}

	for path, target := range routes {
		targetURL, err := url.Parse(target)
		if err != nil {
			continue
		}
		proxy := httputil.NewSingleHostReverseProxy(targetURL)
		g.router.Any(path+"/*proxyPath", g.CircuitBreakerMiddleware(path), func(c *gin.Context) {
			proxy.ServeHTTP(c.Writer, c.Request)
		})
	}
}
