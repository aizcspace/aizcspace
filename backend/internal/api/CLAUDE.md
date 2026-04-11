# API 层 - Claude 配置

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Gin**: `../../references/gin/`
  - 核心文件: `gin/gin.go` - Web 框架核心
  - 核心文件: `gin/context.go` - 请求上下文
  - 核心文件: `gin/routergroup.go` - 路由分组
  - 用途: HTTP 服务器、路由管理、中间件

- **Echo**: `../../references/echo/`
  - 核心文件: `echo/echo.go` - Web 框架
  - 核心文件: `echo/middleware/` - 中间件集合
  - 核心文件: `echo/context.go` - 上下文处理
  - 用途: 高性能 HTTP 框架、中间件设计

- **go-swagger**: `../../references/go-swagger/`
  - 核心文件: `go-swagger/generator/` - API 文档生成
  - 核心文件: `go-swagger/spec/` - OpenAPI 规范
  - 用途: API 文档、规范验证

### 辅助参考
- **validator**: `../../references/validator/`
  - 核心文件: `validator/validator.go` - 参数验证
  - 用途: 请求参数验证

- **cors**: `../../references/cors/`
  - 核心文件: `cors/cors.go` - CORS 中间件
  - 用途: 跨域资源共享

- **rate**: `../../references/rate/`
  - 核心文件: `rate/rate.go` - 限流器
  - 用途: API 限流

### 架构对比

**Gin 架构**:
```
Gin:
├── Engine (引擎)
│   ├── Router (路由器)
│   ├── RouterGroup (路由组)
│   ├── Middleware Chain (中间件链)
│   └── Handler Functions (处理函数)
├── Context (上下文)
│   ├── Request (请求)
│   ├── Response (响应)
│   ├── Params (参数)
│   └── Keys (键值对)
├── Binding (绑定)
│   ├── JSON Binding (JSON 绑定)
│   ├── Form Binding (表单绑定)
│   ├── Query Binding (查询绑定)
│   └── Validation (验证)
└── Rendering (渲染)
    ├── JSON (JSON)
    ├── XML (XML)
    ├── HTML (HTML)
    └── String (字符串)
```

**Echo 架构**:
```
Echo:
├── Router (路由)
│   ├── Static Routes (静态路由)
│   ├── Param Routes (参数路由)
│   ├── Wildcard Routes (通配符路由)
│   └── Route Groups (路由组)
├── Middleware (中间件)
│   ├── Logger (日志)
│   ├── Recover (恢复)
│   ├── CORS (跨域)
│   ├── JWT (JWT 认证)
│   └── Rate Limit (限流)
├── Context (上下文)
│   ├── Request/Response (请求/响应)
│   ├── Path Params (路径参数)
│   ├── Query Params (查询参数)
│   └── Bind/Validate (绑定/验证)
└── Error Handling (错误处理)
    ├── HTTP Error (HTTP 错误)
    ├── Custom Error (自定义错误)
    └── Error Handler (错误处理器)
```

**GAAS API 适配**:
```
GAAS API:
├── Routing - 参考 Gin
│   ├── RESTful 风格路由
│   ├── 版本化 API (/api/v1/)
│   ├── 路由分组（auth/workspace/workflow）
│   └── 动态路由参数
├── Middleware - 参考 Gin + Echo
│   ├── 认证中间件（JWT/API Key）
│   ├── CORS 中间件
│   ├── 限流中间件（Redis）
│   ├── 日志中间件（结构化日志）
│   ├── 链路追踪（OpenTelemetry）
│   └── 错误恢复
├── Validation - 参考 validator
│   ├── 请求参数验证
│   ├── 自定义验证规则
│   ├── 错误信息国际化
│   └── 批量验证
├── Response - 扩展
│   ├── 统一响应格式
│   ├── 分页响应
│   ├── 错误码标准化
│   └── 国际化错误消息
└── Documentation - 参考 go-swagger
    ├── OpenAPI 3.0 规范
    ├── Swagger UI
    ├── API 文档自动生成
    └── 请求/响应示例
```

### 代码示例

参考 `gin/gin.go:100-200`:
```go
// API 服务器（参考 Gin Engine）
type Server struct {
    engine *gin.Engine
    config *config.ServerConfig
}

// 创建服务器（参考 Gin New）
func NewServer(cfg *config.Config) *Server {
    // 1. 创建 Gin 引擎（参考 Gin New）
    if cfg.Server.Mode == "production" {
        gin.SetMode(gin.ReleaseMode)
    }

    engine := gin.New()

    // 2. 注册全局中间件（参考 Gin Use）
    engine.Use(
        middleware.Logger(),        // 日志
        middleware.Recovery(),      // 错误恢复
        middleware.CORS(),          // CORS
        middleware.RequestID(),     // 请求 ID
        middleware.Trace(),         // 链路追踪
    )

    // 3. 健康检查端点
    engine.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })

    // 4. 注册路由（参考 Gin RouterGroup）
    v1 := engine.Group("/api/v1")
    {
        // 认证路由（无需认证）
        auth := v1.Group("/auth")
        {
            auth.POST("/login", handlers.Login)
            auth.POST("/logout", handlers.Logout)
            auth.POST("/refresh", handlers.RefreshToken)
        }

        // 需要认证的路由
        authenticated := v1.Group("")
        authenticated.Use(middleware.Auth())
        {
            // 工作空间
            workspaces := authenticated.Group("/workspaces")
            {
                workspaces.GET("", handlers.ListWorkspaces)
                workspaces.POST("", handlers.CreateWorkspace)
                workspaces.GET("/:id", handlers.GetWorkspace)
                workspaces.PUT("/:id", handlers.UpdateWorkspace)
                workspaces.DELETE("/:id", handlers.DeleteWorkspace)
            }

            // 工作流
            workflows := authenticated.Group("/workflows")
            {
                workflows.GET("", handlers.ListWorkflows)
                workflows.POST("", handlers.CreateWorkflow)
                workflows.GET("/:id", handlers.GetWorkflow)
                workflows.PUT("/:id", handlers.UpdateWorkflow)
                workflows.DELETE("/:id", handlers.DeleteWorkflow)
                workflows.POST("/:id/execute", handlers.ExecuteWorkflow)
            }
        }
    }

    return &Server{
        engine: engine,
        config: &cfg.Server,
    }
}

// 启动服务器（参考 Gin Run）
func (s *Server) Start() error {
    addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
    slog.Info("starting server", "addr", addr)

    return s.engine.Run(addr)
}
```

参考 `gin/context.go:100-200`:
```go
// 请求处理器示例（参考 Gin Handler）
type WorkspaceHandler struct {
    service *workspace.Service
}

// 创建工作空间（参考 Gin ShouldBindJSON）
func (h *WorkspaceHandler) Create(c *gin.Context) {
    // 1. 绑定请求参数（参考 Gin ShouldBindJSON）
    var req CreateWorkspaceRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, Response{
            Code:    CodeBadRequest,
            Message: "Invalid request parameters",
        })
        return
    }

    // 2. 验证参数（参考 validator）
    if err := validator.Validate(req); err != nil {
        c.JSON(400, Response{
            Code:    CodeBadRequest,
            Message: err.Error(),
        })
        return
    }

    // 3. 获取用户信息（从中间件设置的上下文）
    userID := c.GetString("user_id")

    // 4. 调用服务层
    ws, err := h.service.Create(c.Request.Context(), userID, &req)
    if err != nil {
        c.JSON(500, Response{
            Code:    CodeInternalError,
            Message: "Failed to create workspace",
        })
        return
    }

    // 5. 返回响应（参考 Gin JSON）
    c.JSON(201, Response{
        Code:    CodeSuccess,
        Message: "Workspace created successfully",
        Data:    ws,
    })
}

// 列表查询（参考 Gin Query + Pagination）
func (h *WorkspaceHandler) List(c *gin.Context) {
    // 1. 解析查询参数（参考 Gin Query）
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
    name := c.Query("name")

    // 2. 构建过滤条件
    filter := &workspace.Filter{
        Name:     name,
        Page:     page,
        PageSize: pageSize,
    }

    // 3. 查询数据
    workspaces, total, err := h.service.List(c.Request.Context(), filter)
    if err != nil {
        c.JSON(500, Response{
            Code:    CodeInternalError,
            Message: "Failed to list workspaces",
        })
        return
    }

    // 4. 返回分页响应
    c.JSON(200, PagedResponse{
        Code:    CodeSuccess,
        Message: "Success",
        Data:    workspaces,
        Meta: PageMeta{
            Page:     page,
            PageSize: pageSize,
            Total:    total,
        },
    })
}
```

参考 `gin/middleware.go:50-150`:
```go
// 认证中间件（参考 Gin Middleware）
func Auth() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. 获取 Token（参考 JWT Middleware）
        token := c.GetHeader("Authorization")
        if token == "" {
            c.AbortWithStatusJSON(401, Response{
                Code:    CodeUnauthorized,
                Message: "Missing authorization token",
            })
            return
        }

        // 2. 移除 Bearer 前缀
        token = strings.TrimPrefix(token, "Bearer ")

        // 3. 验证 Token
        claims, err := jwtService.ValidateToken(token)
        if err != nil {
            c.AbortWithStatusJSON(401, Response{
                Code:    CodeUnauthorized,
                Message: "Invalid token",
            })
            return
        }

        // 4. 设置用户信息到上下文（参考 Gin Set）
        c.Set("user_id", claims.UserID)
        c.Set("roles", claims.Roles)
        c.Set("permissions", claims.Permissions)

        // 5. 继续处理（参考 Gin Next）
        c.Next()
    }
}

// 限流中间件（参考 rate limiter）
func RateLimit(limiter *rate.Limiter) gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. 获取限流 key（用户 ID 或 IP）
        key := c.GetString("user_id")
        if key == "" {
            key = c.ClientIP()
        }

        // 2. 检查限流（参考 rate.Limiter Allow）
        allowed, err := limiter.Allow(c.Request.Context(), key)
        if err != nil {
            c.AbortWithStatusJSON(500, Response{
                Code:    CodeInternalError,
                Message: "Rate limit check failed",
            })
            return
        }

        if !allowed {
            c.AbortWithStatusJSON(429, Response{
                Code:    429,
                Message: "Too many requests",
            })
            return
        }

        c.Next()
    }
}

// 日志中间件（参考 Gin Logger）
func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.Request.URL.Path
        method := c.Request.Method

        // 处理请求
        c.Next()

        // 记录日志（参考结构化日志）
        duration := time.Since(start)
        status := c.Writer.Status()

        slog.Info("http request",
            "method", method,
            "path", path,
            "status", status,
            "duration", duration.String(),
            "ip", c.ClientIP(),
            "user_agent", c.Request.UserAgent(),
        )
    }
}
```

### 核心创新

**相比 Gin 和 Echo 的扩展**:
1. **统一响应格式**: 标准化的 JSON 响应结构，包含错误码和消息
2. **国际化支持**: 错误消息支持多语言，根据 Accept-Language 返回
3. **链路追踪**: 集成 OpenTelemetry，支持分布式追踪
4. **智能限流**: 基于 Redis 的分布式限流，支持用户级和 IP 级
5. **API 版本管理**: 支持多版本 API 并存，平滑升级
6. **自动文档**: 基于注释自动生成 OpenAPI 文档
7. **请求重放**: 支持请求重放功能，方便调试和测试

## 模块职责

API 层负责：
1. HTTP 请求处理
2. 请求验证和参数绑定
3. 中间件管理
4. 路由定义
5. 响应格式化

## 目录结构

```
api/
├── handlers/           # 请求处理器
│   ├── auth.go        # 认证相关
│   ├── workspace.go   # 工作空间
│   ├── cliproxy.go    # CLI Proxy
│   ├── workflow.go    # 工作流
│   ├── rag.go         # RAG 知识库
│   ├── mcp.go         # MCP 服务
│   ├── skill.go       # 技能管理
│   ├── user.go        # 用户管理
│   └── admin.go       # 管理接口
├── middleware/         # 中间件
│   ├── auth.go        # 认证中间件
│   ├── cors.go        # CORS
│   ├── logger.go      # 请求日志
│   ├── ratelimit.go   # 限流
│   ├── recovery.go    # 错误恢复
│   └── trace.go       # 链路追踪
└── routes/             # 路由定义
    ├── router.go      # 主路由
    ├── v1.go          # v1 API
    └── admin.go       # 管理路由
```

## API 设计规范

### RESTful 风格
```
GET    /api/v1/workspaces           # 列表
POST   /api/v1/workspaces           # 创建
GET    /api/v1/workspaces/:id       # 详情
PUT    /api/v1/workspaces/:id       # 更新
DELETE /api/v1/workspaces/:id       # 删除
```

### 统一响应格式
```go
type Response struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

type PagedResponse struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data"`
    Meta    PageMeta    `json:"meta"`
}

type PageMeta struct {
    Page     int   `json:"page"`
    PageSize int   `json:"page_size"`
    Total    int64 `json:"total"`
}
```

### 错误码定义
```go
const (
    CodeSuccess       = 0
    CodeBadRequest    = 400
    CodeUnauthorized  = 401
    CodeForbidden     = 403
    CodeNotFound      = 404
    CodeConflict      = 409
    CodeInternalError = 500
)
```

## 主要 API 端点

### 认证 API
```
POST   /api/v1/auth/login           # 登录
POST   /api/v1/auth/logout          # 登出
POST   /api/v1/auth/refresh         # 刷新 Token
GET    /api/v1/auth/me              # 当前用户
```

### 工作空间 API
```
GET    /api/v1/workspaces           # 工作空间列表
POST   /api/v1/workspaces           # 创建工作空间
GET    /api/v1/workspaces/:id       # 工作空间详情
PUT    /api/v1/workspaces/:id       # 更新工作空间
DELETE /api/v1/workspaces/:id       # 删除工作空间
```

### CLI Proxy API (OpenAI 兼容)
```
POST   /api/v1/chat/completions     # Chat Completions
GET    /api/v1/models               # 模型列表
```

### 工作流 API
```
GET    /api/v1/workflows            # 工作流列表
POST   /api/v1/workflows            # 创建工作流
GET    /api/v1/workflows/:id        # 工作流详情
PUT    /api/v1/workflows/:id        # 更新工作流
DELETE /api/v1/workflows/:id        # 删除工作流
POST   /api/v1/workflows/:id/run    # 执行工作流
POST   /api/v1/workflows/generate   # AI 生成工作流
```

### RAG API
```
GET    /api/v1/rag/collections      # 知识库列表
POST   /api/v1/rag/collections      # 创建知识库
POST   /api/v1/rag/documents        # 上传文档
POST   /api/v1/rag/query            # 检索查询
```

### MCP API
```
GET    /api/v1/mcp/servers          # MCP 服务器列表
POST   /api/v1/mcp/servers          # 注册 MCP 服务器
POST   /api/v1/mcp/tools/:name      # 调用 MCP 工具
```

## 中间件链

```go
router.Use(
    middleware.Recovery(),
    middleware.Logger(),
    middleware.CORS(),
    middleware.Trace(),
    middleware.RateLimit(),
)

// 需要认证的路由
authGroup := router.Group("/api/v1")
authGroup.Use(middleware.Auth())
```

## 开发要点

1. **参数验证**
   - 使用 validator 标签
   - 自定义验证规则
   - 友好的错误提示

2. **错误处理**
   - 统一错误响应
   - 错误日志记录
   - 敏感信息过滤

3. **性能优化**
   - 请求超时控制
   - 响应压缩
   - 连接池管理
