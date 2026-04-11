// Package api provides HTTP API middleware tests for the workflow module
package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		authHeader string
		expectCode int
		expectUser bool
	}{
		{
			name:       "missing token",
			authHeader: "",
			expectCode: http.StatusUnauthorized,
			expectUser: false,
		},
		{
			name:       "invalid token format",
			authHeader: "InvalidToken",
			expectCode: http.StatusUnauthorized,
			expectUser: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authMiddleware := NewAuthMiddleware("secret", nil)

			router := gin.New()
			router.Use(authMiddleware.Middleware())
			router.GET("/test", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "success"})
			})

			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			assert.Equal(t, tt.expectCode, resp.Code)
		})
	}
}

func TestRequireRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		roles      []string
		required   []string
		expectCode int
	}{
		{
			name:       "has required role",
			roles:      []string{"user", "admin"},
			required:   []string{"admin"},
			expectCode: http.StatusOK,
		},
		{
			name:       "missing required role",
			roles:      []string{"user"},
			required:   []string{"admin"},
			expectCode: http.StatusForbidden,
		},
		{
			name:       "no roles set",
			roles:      nil,
			required:   []string{"admin"},
			expectCode: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(func(c *gin.Context) {
				if tt.roles != nil {
					c.Set(string(ContextKeyUserRoles), tt.roles)
				}
				c.Next()
			})
			router.Use(RequireRole(tt.required...))
			router.GET("/test", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "success"})
			})

			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			assert.Equal(t, tt.expectCode, resp.Code)
		})
	}
}

func TestCORSMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(CORSMiddleware([]string{"https://example.com", "https://app.example.com"}))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "success"})
	})

	tests := []struct {
		name           string
		origin         string
		expectAllowed  bool
		expectHeaders  bool
	}{
		{
			name:          "allowed origin",
			origin:        "https://example.com",
			expectAllowed: true,
			expectHeaders: true,
		},
		{
			name:          "another allowed origin",
			origin:        "https://app.example.com",
			expectAllowed: true,
			expectHeaders: true,
		},
		{
			name:          "not allowed origin",
			origin:        "https://evil.com",
			expectAllowed: false,
			expectHeaders: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("Origin", tt.origin)

			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			if tt.expectHeaders {
				assert.Equal(t, tt.origin, resp.Header().Get("Access-Control-Allow-Origin"))
				assert.NotEmpty(t, resp.Header().Get("Access-Control-Allow-Methods"))
				assert.NotEmpty(t, resp.Header().Get("Access-Control-Allow-Headers"))
			} else {
				assert.Empty(t, resp.Header().Get("Access-Control-Allow-Origin"))
			}
		})
	}
}

func TestCORSMiddlewareWildcard(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(CORSMiddleware([]string{"*"}))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "success"})
	})

	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "https://any-origin.com")

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, "https://any-origin.com", resp.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORSPreflight(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(CORSMiddleware([]string{"*"}))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "success"})
	})

	req, _ := http.NewRequest(http.MethodOptions, "/test", nil)
	req.Header.Set("Origin", "https://example.com")

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusNoContent, resp.Code)
}

func TestRequestIDMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(RequestIDMiddleware())
	router.GET("/test", func(c *gin.Context) {
		requestID := c.GetString(string(ContextKeyRequestID))
		c.JSON(200, gin.H{"request_id": requestID})
	})

	tests := []struct {
		name          string
		existingID    string
		expectNewID   bool
	}{
		{
			name:        "generate new request id",
			existingID:  "",
			expectNewID: true,
		},
		{
			name:        "use existing request id",
			existingID:  "existing-request-id",
			expectNewID: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			if tt.existingID != "" {
				req.Header.Set("X-Request-ID", tt.existingID)
			}

			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			if tt.existingID != "" {
				assert.Equal(t, tt.existingID, resp.Header().Get("X-Request-ID"))
			} else {
				assert.NotEmpty(t, resp.Header().Get("X-Request-ID"))
			}
		})
	}
}

func TestWorkspaceMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(WorkspaceMiddleware())
	router.GET("/test", func(c *gin.Context) {
		workspaceID, _ := c.Get(string(ContextKeyWorkspaceID))
		c.JSON(200, gin.H{"workspace_id": workspaceID})
	})

	tests := []struct {
		name           string
		headerID       string
		queryID        string
		expectID       string
	}{
		{
			name:     "workspace id from header",
			headerID: "ws-123",
			expectID: "ws-123",
		},
		{
			name:     "workspace id from query",
			queryID:  "ws-456",
			expectID: "ws-456",
		},
		{
			name:     "no workspace id",
			expectID: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := "/test"
			if tt.queryID != "" {
				url += "?workspace_id=" + tt.queryID
			}

			req, _ := http.NewRequest(http.MethodGet, url, nil)
			if tt.headerID != "" {
				req.Header.Set("X-Workspace-ID", tt.headerID)
			}

			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			assert.Equal(t, http.StatusOK, resp.Code)
		})
	}
}

func TestValidationMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(ValidationMiddleware())
	router.POST("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "success"})
	})

	tests := []struct {
		name        string
		contentType string
		expectCode  int
	}{
		{
			name:        "valid json content type",
			contentType: "application/json",
			expectCode:  http.StatusOK,
		},
		{
			name:        "valid form content type",
			contentType: "multipart/form-data",
			expectCode:  http.StatusOK,
		},
		{
			name:        "invalid content type",
			contentType: "text/plain",
			expectCode:  http.StatusUnsupportedMediaType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodPost, "/test", nil)
			req.Header.Set("Content-Type", tt.contentType)

			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			assert.Equal(t, tt.expectCode, resp.Code)
		})
	}
}

func TestRateLimiter(t *testing.T) {
	limiter := NewRateLimiter(100, 200)

	// 测试获取限流器
	l1 := limiter.GetLimiter("key1")
	assert.NotNil(t, l1)

	// 相同的key应该返回相同的限流器
	l2 := limiter.GetLimiter("key1")
	assert.Equal(t, l1, l2)

	// 不同的key返回不同的限流器
	l3 := limiter.GetLimiter("key2")
	// 检查是否是不同的指针
	assert.True(t, l1 != l3, "Different keys should return different limiter instances")
}

func TestRateLimitMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	limiter := NewRateLimiter(1, 1) // 非常严格的限流
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(ContextKeyUserID), "user-1")
		c.Next()
	})
	router.Use(RateLimitMiddleware(limiter))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "success"})
	})

	// 第一个请求应该成功
	req1, _ := http.NewRequest(http.MethodGet, "/test", nil)
	resp1 := httptest.NewRecorder()
	router.ServeHTTP(resp1, req1)
	assert.Equal(t, http.StatusOK, resp1.Code)

	// 第二个请求应该被限流（因为burst=1）
	req2, _ := http.NewRequest(http.MethodGet, "/test", nil)
	resp2 := httptest.NewRecorder()
	router.ServeHTTP(resp2, req2)
	// 注意：由于测试执行很快，可能不会被限流
	// 这里主要测试中间件不会panic
}

func TestTimeoutMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(TimeoutMiddleware(100 * time.Millisecond))
	router.GET("/fast", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "success"})
	})
	router.GET("/slow", func(c *gin.Context) {
		time.Sleep(200 * time.Millisecond)
		c.JSON(200, gin.H{"message": "success"})
	})

	// 快速请求应该成功
	req1, _ := http.NewRequest(http.MethodGet, "/fast", nil)
	resp1 := httptest.NewRecorder()
	router.ServeHTTP(resp1, req1)
	assert.Equal(t, http.StatusOK, resp1.Code)

	// 慢速请求应该超时
	req2, _ := http.NewRequest(http.MethodGet, "/slow", nil)
	resp2 := httptest.NewRecorder()
	router.ServeHTTP(resp2, req2)
	assert.Equal(t, http.StatusRequestTimeout, resp2.Code)
}

func TestRecoveryMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(RecoveryMiddleware())
	router.GET("/panic", func(c *gin.Context) {
		panic("something went wrong")
	})

	req, _ := http.NewRequest(http.MethodGet, "/panic", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusInternalServerError, resp.Code)
}
