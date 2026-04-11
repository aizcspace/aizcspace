---
name: go-api-design
description: GAAS Go API 设计最佳实践
trigger:
  - "设计 API"
  - "创建 handler"
  - "REST API"
---

# Go API 设计 Skill

## 何时使用

设计或实现后端 API 接口时使用本 Skill。

## 核心规范

### 1. Handler 结构

每个模块创建独立的 handler 文件：

```go
package handler

import (
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

// Handler 处理 HTTP 请求
type Handler struct {
    service Service
    logger  *zap.Logger
}

// NewHandler 创建 Handler 实例
func NewHandler(service Service, logger *zap.Logger) *Handler {
    return &Handler{
        service: service,
        logger:  logger,
    }
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
    r.GET("/resources", h.List)
    r.GET("/resources/:id", h.Get)
    r.POST("/resources", h.Create)
    r.PUT("/resources/:id", h.Update)
    r.DELETE("/resources/:id", h.Delete)
}
```

### 2. 请求/响应类型

请求和响应使用 DTO（数据传输对象）：

```go
package dto

// CreateRequest 创建请求
type CreateRequest struct {
    Name  string `json:"name" binding:"required"`
    Email string `json:"email" binding:"required,email"`
}

// Response 统一响应结构
type Response struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

// ListResponse 列表响应
type ListResponse struct {
    Items      []Response `json:"items"`
    Total      int64      `json:"total"`
    Page       int        `json:"page"`
    PageSize   int        `json:"page_size"`
}
```

### 3. 错误处理

使用统一的错误处理：

```go
package errors

import "github.com/gin-gonic/gin"

// AppError 应用错误
type AppError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Status  int    `json:"status"`
}

func (e *AppError) Error() string {
    return e.Message
}

// 预定义错误
var (
    ErrNotFound     = &AppError{Code: "NOT_FOUND", Message: "Resource not found", Status: 404}
    ErrInvalidInput = &AppError{Code: "INVALID_INPUT", Message: "Invalid input", Status: 400}
    ErrUnauthorized = &AppError{Code: "UNAUTHORIZED", Message: "Unauthorized", Status: 401}
    ErrForbidden    = &AppError{Code: "FORBIDDEN", Message: "Forbidden", Status: 403}
    ErrInternal     = &AppError{Code: "INTERNAL_ERROR", Message: "Internal server error", Status: 500}
)

// HandleError 统一错误处理
func HandleError(c *gin.Context, err error, logger *zap.Logger) {
    if appErr, ok := err.(*AppError); ok {
        c.JSON(appErr.Status, gin.H{"error": appErr.Code, "message": appErr.Message})
        return
    }
    logger.Error("unexpected error", zap.Error(err))
    c.JSON(500, gin.H{"error": "INTERNAL_ERROR", "message": "Internal server error"})
}
```

### 4. Handler 实现模板

```go
// Create 创建资源
func (h *Handler) Create(c *gin.Context) {
    var req dto.CreateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "INVALID_INPUT", "message": err.Error()})
        return
    }

    resource, err := h.service.Create(c.Request.Context(), req)
    if err != nil {
        errors.HandleError(c, err, h.logger)
        return
    }

    c.JSON(201, resource)
}

// Get 获取单个资源
func (h *Handler) Get(c *gin.Context) {
    id := c.Param("id")

    resource, err := h.service.GetByID(c.Request.Context(), id)
    if err != nil {
        errors.HandleError(c, err, h.logger)
        return
    }

    c.JSON(200, resource)
}

// List 获取列表
func (h *Handler) List(c *gin.Context) {
    var query dto.ListQuery
    if err := c.ShouldBindQuery(&query); err != nil {
        c.JSON(400, gin.H{"error": "INVALID_INPUT", "message": err.Error()})
        return
    }

    resources, total, err := h.service.List(c.Request.Context(), query)
    if err != nil {
        errors.HandleError(c, err, h.logger)
        return
    }

    c.JSON(200, dto.ListResponse{
        Items:    resources,
        Total:    total,
        Page:     query.Page,
        PageSize: query.PageSize,
    })
}
```

### 5. 中间件使用

```go
// AuthMiddleware 认证中间件
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.AbortWithStatusJSON(401, gin.H{"error": "UNAUTHORIZED"})
            return
        }

        // 验证 token
        claims, err := jwt.Parse(token, jwtSecret)
        if err != nil {
            c.AbortWithStatusJSON(401, gin.H{"error": "UNAUTHORIZED"})
            return
        }

        c.Set("userID", claims.UserID)
        c.Next()
    }
}

// LoggerMiddleware 日志中间件
func LoggerMiddleware(logger *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.Request.URL.Path

        c.Next()

        logger.Info("request",
            zap.String("method", c.Request.Method),
            zap.String("path", path),
            zap.Int("status", c.Writer.Status()),
            zap.Duration("duration", time.Since(start)),
        )
    }
}
```

## API 设计原则

1. **RESTful 设计**
   - 使用 HTTP 方法表示操作：GET、POST、PUT、DELETE
   - 使用复数名词表示资源：/users、/orders
   - 使用嵌套表示关系：/users/{id}/orders

2. **版本控制**
   - URL 路径版本：/v1/users
   - Header 版本：Accept: application/vnd.gaas.v1+json

3. **分页设计**
   - 使用 page 和 page_size 参数
   - 返回 total 字段支持客户端计算页数

4. **过滤和排序**
   - 过滤：?status=active&type=premium
   - 排序：?sort=created_at&order=desc

5. **响应格式**
   - 成功：直接返回数据或包装在 data 字段
   - 错误：统一格式 {error: code, message: string}

## 示例

完整的 API 模块实现：

```go
// internal/user/handler/handler.go
package handler

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

type Handler struct {
    service *service.Service
    logger  *zap.Logger
}

func New(service *service.Service, logger *zap.Logger) *Handler {
    return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
    r.GET("/users", h.List)
    r.GET("/users/:id", h.Get)
    r.POST("/users", h.Create)
}
```
