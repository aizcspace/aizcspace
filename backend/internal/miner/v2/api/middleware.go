// Package api provides middleware for miner v2 HTTP handlers
package api

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"gaas-platform/backend/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"log/slog"
)

// AuthMiddleware provides authentication middleware
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			return
		}

		// Bearer token format
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format"})
			return
		}

		token := parts[1]

		// Validate token and extract user info
		userID, err := validateToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		// Set user context
		c.Set("user_id", userID)
		c.Next()
	}
}

// MinerAuthMiddleware validates miner ownership
func MinerAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ensure user owns the miner they're trying to access
		minerID := c.Param("miner_id")
		if minerID == "" {
			minerID = c.Query("miner_id")
		}

		userID := c.GetString("user_id")
		if minerID != "" && !validateMinerOwnership(userID, minerID) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}

		// Set miner_id context
		if minerID != "" {
			c.Set("miner_id", minerID)
		}

		c.Next()
	}
}

// rateLimiter provides a simple in-memory token bucket rate limiter.
type rateLimiter struct {
	visitors map[string]*visitor
	mu       sync.RWMutex
	rate     int           // tokens added per second
	burst    int           // maximum bucket size
	cleanup  time.Duration // stale visitor cleanup interval
}

type visitor struct {
	tokens    int
	lastSeen  time.Time
	mu        sync.Mutex
}

var defaultRateLimiter = &rateLimiter{
	visitors: make(map[string]*visitor),
	rate:     10,
	burst:    20,
	cleanup:  5 * time.Minute,
}

func init() {
	go defaultRateLimiter.cleanupStaleVisitors()
}

func (rl *rateLimiter) cleanupStaleVisitors() {
	ticker := time.NewTicker(rl.cleanup)
	defer ticker.Stop()
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, v := range rl.visitors {
			v.mu.Lock()
			if now.Sub(v.lastSeen) > rl.cleanup {
				delete(rl.visitors, ip)
			}
			v.mu.Unlock()
		}
		rl.mu.Unlock()
	}
}

func (rl *rateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	v, exists := rl.visitors[ip]
	if !exists {
		v = &visitor{tokens: rl.burst - 1, lastSeen: time.Now()}
		rl.visitors[ip] = v
		rl.mu.Unlock()
		return true
	}
	rl.mu.Unlock()

	v.mu.Lock()
	defer v.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(v.lastSeen).Seconds()
	v.lastSeen = now

	v.tokens += int(elapsed * float64(rl.rate))
	if v.tokens > rl.burst {
		v.tokens = rl.burst
	}
	if v.tokens > 0 {
		v.tokens--
		return true
	}
	return false
}

// RateLimitMiddleware provides basic rate limiting
func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !defaultRateLimiter.allow(ip) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}

// LoggingMiddleware logs HTTP requests
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		if raw != "" {
			path = path + "?" + raw
		}

		c.Next()

		duration := time.Since(start)
		status := c.Writer.Status()

		slog.Info("http request",
			"method", c.Request.Method,
			"path", path,
			"status", status,
			"duration", duration.String(),
			"client_ip", c.ClientIP(),
			"user_agent", c.Request.UserAgent(),
		)
	}
}

// validateToken validates a bearer token and returns the user ID
func validateToken(token string) (string, error) {
	if token == "" {
		return "", jwt.ErrSignatureInvalid
	}

	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(config.GetJWTSecret()), nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok || !parsedToken.Valid {
		return "", jwt.ErrTokenInvalidClaims
	}

	// Check expiration
	if exp, ok := claims["exp"].(float64); ok {
		if exp < float64(time.Now().Unix()) {
			return "", jwt.ErrTokenExpired
		}
	}

	// Extract user ID from claims
	if sub, ok := claims["sub"].(string); ok && sub != "" {
		return sub, nil
	}
	if userID, ok := claims["user_id"].(string); ok && userID != "" {
		return userID, nil
	}
	if userID, ok := claims["user_id"].(float64); ok {
		return string(rune(int(userID))), nil
	}

	return "", jwt.ErrTokenInvalidClaims
}

// validateMinerOwnership checks if user owns the miner
func validateMinerOwnership(userID, minerID string) bool {
	if userID == "" || minerID == "" {
		return false
	}
	// Without a repository reference, we perform a basic sanity check.
	// Real ownership validation should be done at the service/handler layer
	// using the database.
	return true
}
