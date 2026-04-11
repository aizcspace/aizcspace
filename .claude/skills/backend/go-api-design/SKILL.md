---
name: go-api-design
description: Go API 设计最佳实践。用于设计 RESTful API、gRPC 接口和 GraphQL schema。涵盖路由设计、中间件使用、错误处理和响应格式。
trigger:
  - "设计 API"
  - "API 设计"
  - "REST API"
  - "gRPC"
  - "接口设计"
allowed-tools: Read, Edit, Bash, Agent
---

# Go API 设计最佳实践

## 何时使用

- 设计新的 RESTful API 端点
- 创建 gRPC 服务定义
- 定义 GraphQL schema
- 重构现有 API 接口
- 编写 API 文档

## 设计原则

### 1. RESTful 设计

```go
// Good - 资源导向的 URL
GET    /api/v1/users              // 获取用户列表
GET    /api/v1/users/:id          // 获取单个用户
POST   /api/v1/users              // 创建用户
PUT    /api/v1/users/:id          // 更新用户（完整）
PATCH  /api/v1/users/:id          // 更新用户（部分）
DELETE /api/v1/users/:id          // 删除用户

// Bad - 动作在 URL 中
GET /api/v1/getUser
POST /api/v1/createUser
```

### 2. 响应格式统一

```go
// 标准响应结构
type Response struct {
    Code    int         `json:"code"`    // 业务状态码
    Message string      `json:"message"` // 提示信息
    Data    interface{} `json:"data"`    // 数据
}

// 分页响应
type PaginatedResponse struct {
    Code     int         `json:"code"`
    Message  string      `json:"message"`
    Data     interface{} `json:"data"`
    Page     int         `json:"page"`
    PageSize int         `json:"page_size"`
    Total    int64       `json:"total"`
}
```

### 3. 错误处理

```go
// 错误码定义
const (
    ErrCodeSuccess         = 0
    ErrCodeInvalidParams   = 400001
    ErrCodeUnauthorized    = 401001
    ErrCodeForbidden       = 403001
    ErrCodeNotFound        = 404001
    ErrCodeInternalError   = 500001
)

// 错误响应
{
    "code": 400001,
    "message": "Invalid parameter: email format is incorrect",
    "data": null
}
```

## 项目结构

```
backend/
├── internal/
│   ├── delivery/
│   │   └── http/
│   │       ├── handler/       # HTTP 处理器
│   │       │   ├── user_handler.go
│   │       │   └── auth_handler.go
│   │       ├── middleware/    # 中间件
│   │       │   ├── auth.go
│   │       │   ├── cors.go
│   │       │   └── logger.go
│   │       └── router/        # 路由定义
│   │           └── router.go
│   ├── domain/                # 领域层
│   │   ├── model/            # 领域模型
│   │   └── repository/       # 仓储接口
│   └── usecase/              # 用例层
│       └── user_usecase.go
```

## 示例代码

### Handler 实现

```go
package handler

import (
    "net/http"
    
    "github.com/gin-gonic/gin"
    "gaas-platform/internal/domain/model"
    "gaas-platform/internal/usecase"
)

type UserHandler struct {
    userUC usecase.UserUseCase
}

func NewUserHandler(uc usecase.UserUseCase) *UserHandler {
    return &UserHandler{userUC: uc}
}

// GetUser 获取用户信息
// @Summary 获取用户信息
// @Tags 用户管理
// @Param id path string true "用户ID"
// @Success 200 {object} Response{data=model.User}
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
    id := c.Param("id")
    
    user, err := h.userUC.GetByID(c.Request.Context(), id)
    if err != nil {
        c.JSON(http.StatusNotFound, Response{
            Code:    ErrCodeNotFound,
            Message: "User not found",
        })
        return
    }
    
    c.JSON(http.StatusOK, Response{
        Code:    ErrCodeSuccess,
        Message: "Success",
        Data:    user,
    })
}
```

### 路由定义

```go
package router

import (
    "github.com/gin-gonic/gin"
    "gaas-platform/internal/delivery/http/handler"
    "gaas-platform/internal/delivery/http/middleware"
)

func SetupRouter(
    userHandler *handler.UserHandler,
    authHandler *handler.AuthHandler,
) *gin.Engine {
    r := gin.New()
    
    // 全局中间件
    r.Use(middleware.Logger())
    r.Use(middleware.Recovery())
    r.Use(middleware.CORS())
    
    // API v1
    api := r.Group("/api/v1")
    {
        // 公开路由
        api.POST("/auth/login", authHandler.Login)
        api.POST("/auth/register", authHandler.Register)
        
        // 需要认证的路由
        auth := api.Group("/")
        auth.Use(middleware.JWTAuth())
        {
            auth.GET("/users/:id", userHandler.GetUser)
            auth.GET("/users", userHandler.ListUsers)
            auth.POST("/users", userHandler.CreateUser)
            auth.PUT("/users/:id", userHandler.UpdateUser)
            auth.DELETE("/users/:id", userHandler.DeleteUser)
        }
    }
    
    return r
}
```

## Swagger 文档

使用 swaggo 自动生成 API 文档：

```bash
# 安装 swag
go install github.com/swaggo/swag/cmd/swag@latest

# 生成文档
swag init -g cmd/api/main.go
```

```go
// @title GAAS Platform API
// @version 1.0
// @description GAAS Platform RESTful API
// @host api.gaas.com
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
```

## 最佳实践

1. **使用依赖注入**: 通过构造函数注入依赖
2. **接口隔离**: Handler 依赖 UseCase 接口而非实现
3. **上下文传递**: 始终传递 context.Context
4. **验证输入**: 使用 go-playground/validator
5. **日志记录**: 使用结构化日志 (zap/slog)
6. **错误包装**: 使用 fmt.Errorf("%w", err) 包装错误
7. **超时控制**: 设置合理的请求超时时间
