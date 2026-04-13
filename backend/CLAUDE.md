# GAAS Platform Backend - Go 服务

## 📋 参考项目

本模块参考以下开源项目实现：

### 直接集成的开源组件

- **Bifrost**: `../references/bifrost/`
  - 核心文件: `core/bifrost.go` - AI Gateway 核心
  - 核心文件: `providers/` - 15+ LLM 提供商适配器
  - 核心文件: `plugins/semanticcache/` - 语义缓存
  - 用途: AI Gateway、多模型路由、语义缓存、MCP 网关
  - 部署: 独立服务 (端口 8080)
  - 集成: HTTP API + Go SDK

- **DeerFlow**: `../references/deer-flow/`
  - 核心文件: `backend/packages/harness/deerflow/` - Agent 核心
  - 核心文件: `agents/lead_agent/` - 主代理
  - 核心文件: `skills/` - 技能系统 (19个内置技能)
  - 用途: AI Agent 编排、技能系统、子代理、长期记忆
  - 部署: 独立服务 (端口 2026)
  - 集成: HTTP API + Python Client

### 架构参考项目

- **Hatchet**: `../references/hatchet/`
  - 核心文件: `internal/services/dispatcher/` - 任务调度
  - 核心文件: `internal/services/worker/` - Worker 管理
  - 用途: 工作流引擎架构参考 (Go 自研实现)

- **ADK-Go**: `../references/adk-go/`
  - 核心文件: `internal/agent/` - Agent 框架
  - 核心文件: `internal/tool/` - 工具系统
  - 用途: Agent 框架架构参考 (Go 自研实现)

### 主要参考
- **Gin**: `../references/gin/`
  - 核心文件: `gin.go` - Web 框架核心
  - 核心文件: `context.go` - 请求上下文
  - 核心文件: `routergroup.go` - 路由分组
  - 用途: HTTP 服务器、路由管理、中间件

- **GORM**: `../references/gorm/`
  - 核心文件: `gorm.go` - ORM 核心
  - 核心文件: `callbacks/` - 回调系统
  - 用途: PostgreSQL ORM、模型映射

- **Viper**: `../references/viper/`
  - 核心文件: `viper.go` - 配置管理
  - 用途: 配置加载、环境变量

### 辅助参考
- **go-redis**: `../references/go-redis/`
  - 核心文件: `redis/client.go` - Redis 客户端
  - 用途: 缓存、会话存储

- **MinIO Go SDK**: `../references/minio-go/`
  - 核心文件: `api.go` - MinIO API
  - 用途: 对象存储

- **NATS**: `../references/nats/`
  - 核心文件: `nats.go` - NATS 客户端
  - 用途: 消息队列

### Multica 架构借鉴 ⭐⭐⭐

- **Multica**: `../references/multica/`
  - 核心文件: `server/internal/realtime/hub.go` - WebSocket Hub (workspace 房间隔离)
  - 核心文件: `server/internal/events/bus.go` - 内存同步事件总线
  - 核心文件: `server/internal/handler/daemon.go` - Daemon 任务生命周期
  - 核心文件: `server/internal/daemon/daemon.go` - 本地 Daemon 轮询 + 心跳
  - 核心文件: `server/pkg/db/queries/` - sqlc 类型安全数据库代码
  - 用途:
    - WebSocket 实时通信与房间隔离
    - 后端模块间解耦通信 (Event Bus)
    - Daemon + 云端任务队列模式 (AIZC Coder 演进)
    - sqlc 复杂查询代码生成 (与 GORM 互补)

**WebSocket Hub 设计**:
```go
// backend/internal/realtime/hub.go (参考 Multica)
type Hub struct {
    rooms      map[string]map[*Client]bool // workspaceID -> clients
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
}

// 双认证模式
// 1. Cookie auth (web 客户端) - 升级前验证
// 2. First-message token auth (desktop/CLI) - 升级后首条消息验证
```

**内存事件总线**:
```go
// backend/internal/events/bus.go (参考 Multica)
type Bus struct {
    mu     sync.RWMutex
    subs   map[string][]chan Event
}

func (b *Bus) Publish(topic string, evt Event) {
    b.mu.RLock()
    defer b.mu.RUnlock()
    for _, ch := range b.subs[topic] {
        ch <- evt
    }
}
```

**sqlc 代码生成**:
```go
// backend/sqlc/ (参考 Multica，与 GORM 互补)
// queries/workspaces.sql
-- name: GetWorkspaceByID :one
SELECT * FROM workspaces WHERE id = $1 LIMIT 1;

// 自动生成代码
// workspaces.sql.go
func (q *Queries) GetWorkspaceByID(ctx context.Context, id uuid.UUID) (Workspace, error) { ... }
```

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
└── Binding (绑定)
    ├── JSON/Form/Query
    └── Validation (验证)
```

**GAAS Backend 适配**:
```
GAAS Backend:
├── API Gateway Layer
│   ├── Bifrost (开源集成) - AI Gateway
│   │   ├── Multi Provider (15+ LLM)
│   │   ├── Semantic Cache (50x性能)
│   │   ├── MCP Gateway
│   │   └── Virtual Key Management
│   └── GAAS Core Gateway (自研)
│       ├── Auth (Keycloak集成)
│       ├── Rate Limiter
│       ├── Router
│       └── Billing (AIZC计费)
├── Service Layer
│   ├── Agent Bridge (DeerFlow集成)
│   │   ├── Skill Adapter
│   │   ├── Session Manager
│   │   └── Billing Bridge
│   ├── Domain Layer - DDD
│   │   ├── Models (领域模型)
│   │   ├── Services (领域服务)
│   │   ├── Repository (仓储接口)
│   │   └── Events (领域事件)
│   └── Business Modules - GAAS 特有
│       ├── Token (双代币系统)
│       ├── Miner (矿工管理)
│       ├── Marketplace (统一市场)
│       ├── Workflow (工作流引擎 - 参考Hatchet)
│       ├── RAG (知识库 - 参考R2R)
│       ├── Talent (人才市场)
│       └── Billing (计费支付)
└── Infrastructure
    ├── Store (存储层)
    │   ├── PostgreSQL (GORM)
    │   ├── Redis (go-redis)
    │   └── MinIO (minio-go)
    ├── Message Queue (NATS)
    └── External Services
        ├── DeerFlow (AI Agent - 端口2026)
        ├── Bifrost (AI Gateway - 端口8080)
        └── Aptos Node (区块链)
```

### 代码示例

参考 `gin/gin.go:100-200`:
```go
// 主应用入口（参考 Gin Engine）
package main

import (
    "github.com/gin-gonic/gin"
    "gaas-platform/internal/api"
    "gaas-platform/internal/config"
    "gaas-platform/internal/store"
)

func main() {
    // 1. 加载配置（参考 Viper）
    cfg, err := config.Load("config.yaml")
    if err != nil {
        panic(err)
    }

    // 2. 初始化存储层（参考 GORM + Redis + MinIO）
    stores, err := store.NewStores(cfg)
    if err != nil {
        panic(err)
    }
    defer stores.Close()

    // 3. 创建 Gin 引擎（参考 Gin New）
    if cfg.Server.Mode == "production" {
        gin.SetMode(gin.ReleaseMode)
    }
    router := gin.New()

    // 4. 注册全局中间件（参考 Gin Use）
    router.Use(
        gin.Logger(),
        gin.Recovery(),
        api.CORS(),
        api.RequestID(),
    )

    // 5. 注册路由（参考 Gin RouterGroup）
    api.RegisterRoutes(router, stores, cfg)

    // 6. 启动服务器（参考 Gin Run）
    addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
    if err := router.Run(addr); err != nil {
        panic(err)
    }
}
```

参考 `gorm/gorm.go:100-200`:
```go
// 存储层初始化（参考 GORM + Redis + MinIO）
package store

import (
    "gorm.io/gorm"
    "gorm.io/driver/postgres"
    "github.com/redis/go-redis/v9"
    "github.com/minio/minio-go/v7"
)

type Stores struct {
    DB    *gorm.DB
    Redis *redis.Client
    MinIO *minio.Client
}

func NewStores(cfg *config.Config) (*Stores, error) {
    // 1. 初始化 PostgreSQL（参考 GORM Open）
    db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Info),
    })
    if err != nil {
        return nil, err
    }

    // 2. 配置连接池（参考 GORM Connection Pool）
    sqlDB, _ := db.DB()
    sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
    sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
    sqlDB.SetConnMaxLifetime(cfg.Database.MaxLifetime)

    // 3. 初始化 Redis（参考 go-redis NewClient）
    rdb := redis.NewClient(&redis.Options{
        Addr:     cfg.Redis.Addr,
        Password: cfg.Redis.Password,
        DB:       cfg.Redis.DB,
    })

    // 4. 初始化 MinIO（参考 minio-go New）
    minioClient, err := minio.New(cfg.MinIO.Endpoint, &minio.Options{
        Creds:  credentials.NewStaticV4(cfg.MinIO.AccessKey, cfg.MinIO.SecretKey, ""),
        Secure: cfg.MinIO.UseSSL,
    })
    if err != nil {
        return nil, err
    }

    return &Stores{
        DB:    db,
        Redis: rdb,
        MinIO: minioClient,
    }, nil
}
```

### 开源组件集成代码示例

**Bifrost 集成 - AI Gateway 客户端**:
```go
// internal/gateway/bifrost/client.go
package bifrost

type Client struct {
    baseURL    string
    httpClient *http.Client
    apiKey     string
}

// CreateChatCompletion 调用 Bifrost 进行聊天补全
func (c *Client) CreateChatCompletion(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
    // 转发请求到 Bifrost 服务
    url := fmt.Sprintf("%s/v1/chat/completions", c.baseURL)
    // ... HTTP 调用实现
}

// AIZC Billing 插件扩展
func (c *Client) CreateChatCompletionWithBilling(ctx context.Context, userID string, req *ChatRequest) (*ChatResponse, error) {
    // 1. 检查用户 AIZC 余额
    if err := c.billingService.CheckBalance(ctx, userID); err != nil {
        return nil, err
    }

    // 2. 调用 Bifrost
    resp, err := c.CreateChatCompletion(ctx, req)
    if err != nil {
        return nil, err
    }

    // 3. 扣除 AIZC 费用
    cost := calculateCost(resp.Usage)
    if err := c.billingService.Deduct(ctx, userID, cost); err != nil {
        return nil, err
    }

    return resp, nil
}
```

**DeerFlow 集成 - Agent 适配层**:
```go
// internal/gateway/deerflow/client.go
package deerflow

type Client struct {
    baseURL string
    client  *http.Client
}

// ExecuteSkill 调用 DeerFlow 执行技能
func (c *Client) ExecuteSkill(ctx context.Context, req *SkillRequest) (*SkillResponse, error) {
    url := fmt.Sprintf("%s/api/skills/execute", c.baseURL)

    body := map[string]interface{}{
        "skill": req.SkillName,
        "input": req.Input,
        "thread_id": req.ThreadID,
    }

    // HTTP POST 调用 DeerFlow
    // ... 实现代码
}

// GetSkillList 获取可用技能列表
func (c *Client) GetSkillList(ctx context.Context) ([]Skill, error) {
    url := fmt.Sprintf("%s/api/skills", c.baseURL)
    // ... HTTP GET 调用
}

// StreamResponse 流式获取 Agent 响应
func (c *Client) StreamResponse(ctx context.Context, threadID string) (<-chan StreamEvent, error) {
    url := fmt.Sprintf("%s/api/threads/%s/stream", c.baseURL, threadID)
    // ... SSE 流式连接
}
```

**统一市场资源模型**:
```go
// internal/marketplace/resource/resource.go
package resource

// ResourceType 市场资源类型
type ResourceType string

const (
    TypeAIModel   ResourceType = "ai-model"
    TypeAPI       ResourceType = "api"
    TypeMCP       ResourceType = "mcp"
    TypeSkill     ResourceType = "skill"
    TypeTalent    ResourceType = "talent"
)

// Resource 统一资源模型
type Resource struct {
    ID          string                 `json:"id" db:"id"`
    Type        ResourceType           `json:"type" db:"type"`
    Name        string                 `json:"name" db:"name"`
    Description string                 `json:"description" db:"description"`
    AuthorID    string                 `json:"author_id" db:"author_id"`
    Version     string                 `json:"version" db:"version"`
    Tags        []string               `json:"tags" db:"tags"`
    Category    string                 `json:"category" db:"category"`
    Price       float64                `json:"price" db:"price"` // AIZC
    PriceModel  PriceModel             `json:"price_model" db:"price_model"`
    Status      ResourceStatus         `json:"status" db:"status"`
    Metadata    map[string]interface{} `json:"metadata" db:"metadata"`
    Downloads   int                    `json:"downloads" db:"downloads"`
    Rating      float64                `json:"rating" db:"rating"`
    Reviews     int                    `json:"reviews" db:"reviews"`
    CreatedAt   time.Time              `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time              `json:"updated_at" db:"updated_at"`
}

// AIModelMetadata AI模型特定元数据
type AIModelMetadata struct {
    Provider      string            `json:"provider"`
    ModelID       string            `json:"model_id"`
    ContextWindow int               `json:"context_window"`
    Pricing       ModelPricing      `json:"pricing"`
    Capabilities  []string          `json:"capabilities"`
}

// SkillMetadata 技能特定元数据
type SkillMetadata struct {
    EntryPoint  string   `json:"entry_point"`
    Language    string   `json:"language"`
    Dependencies []string `json:"dependencies"`
    Tools       []string `json:"tools"`
}
```

### 核心创新

**相比标准 Go Web 应用的扩展**:
1. **开源组件集成**: Bifrost + DeerFlow 直接集成，避免重复造轮子
2. **模块化架构**: 23+ 独立业务模块，清晰的职责划分
3. **DDD 领域驱动**: Domain/Repository/Service 分层
4. **双代币系统**: AIZC/AIT 代币经济完整实现
5. **统一市场模型**: 一套模型支持 AI模型/API/MCP/技能/人才市场
6. **K8S 原生**: 直接管理 K8S 集群和 Pod
7. **多语言支持**: 12种语言国际化
8. **AI 管理中枢**: AI 驱动的智能管理后台

## 项目概述

这是 GAAS 平台的后端服务，使用 Go 语言开发，提供：
- CLI Proxy API 服务
- 工作空间管理服务
- 工作流引擎服务
- 用户认证和授权服务

## 技术栈

### 核心框架
- **语言**: Go 1.23+
- **Web 框架**: Gin
- **ORM**: GORM / sqlx
- **数据库**: PostgreSQL 16+
- **缓存**: Redis 7+
- **对象存储**: MinIO (S3 兼容)
- **消息队列**: NATS
- **日志**: slog (结构化日志)
- **配置**: Viper
- **验证**: go-playground/validator

### 开源集成组件
- **AI Gateway**: Bifrost (Go)
  - 多模型统一接入 (15+ 提供商)
  - 语义缓存 (50x LiteLLM 性能)
  - MCP (Model Context Protocol) 网关
  - 虚拟密钥管理
  - 部署: 独立服务，HTTP API 集成

- **AI Agent平台**: DeerFlow (Python)
  - Super Agent Harness
  - 19个内置技能 (研究/PPT/图像/视频生成等)
  - 子代理并行执行
  - 长期记忆系统
  - 沙箱执行环境
  - 部署: 独立服务，HTTP API 集成

### 区块链
- **主链**: Aptos (Move)
- **SDK**: aptos-labs/ts-sdk

## 目录结构

```
backend/
├── cmd/                        # 应用入口
│   ├── server/                # API 服务器
│   ├── worker/                # 后台工作进程
│   └── migrate/               # 数据库迁移工具
├── internal/                   # 私有应用代码
│   ├── api/                   # HTTP API 层
│   │   ├── handlers/         # 请求处理器
│   │   ├── middleware/       # 中间件
│   │   └── routes/           # 路由定义
│   ├── gateway/              # Gateway 集成层
│   │   ├── bifrost/         # Bifrost AI Gateway 适配
│   │   │   ├── client.go    # HTTP 客户端
│   │   │   ├── billing.go   # 计费插件
│   │   │   └── cache.go     # 缓存适配
│   │   └── deerflow/        # DeerFlow Agent 适配
│   │       ├── client.go    # HTTP 客户端
│   │       ├── skill.go     # 技能调用
│   │       ├── session.go   # 会话管理
│   │       └── billing.go   # 计费对接
│   ├── config/               # 配置管理
│   ├── domain/               # 领域层 (DDD)
│   │   ├── models/          # 领域模型
│   │   ├── repository/      # 仓储接口
│   │   ├── service/         # 领域服务
│   │   ├── event/           # 领域事件
│   │   └── valueobject/     # 值对象
│   ├── marketplace/          # 统一市场系统
│   │   ├── resource/        # 统一资源模型
│   │   ├── search/          # 搜索服务
│   │   ├── billing/         # 市场计费
│   │   └── types/           # 市场类型
│   │       ├── aimodel/     # AI模型市场
│   │       ├── api/         # API市场
│   │       ├── mcp/         # MCP市场
│   │       ├── skill/       # 技能市场
│   │       └── talent/      # 人才市场
│   ├── miner/                # 矿工中心
│   │   ├── registry/        # 矿工注册
│   │   ├── deployment/      # K8S部署
│   │   ├── router/          # 智能路由
│   │   ├── earnings/        # 收益管理
│   │   └── reputation/      # 声誉系统
│   ├── workflow/             # 工作流引擎 (参考Hatchet)
│   │   ├── engine/          # 核心引擎
│   │   ├── dispatcher/      # 任务调度
│   │   ├── worker/          # Worker管理
│   │   ├── task/            # 任务管理
│   │   └── storage/         # 存储层
│   ├── rag/                  # RAG引擎 (参考R2R)
│   │   ├── ingestion/       # 数据摄取
│   │   ├── embedding/       # 嵌入生成
│   │   ├── retrieval/       # 向量检索
│   │   └── generation/      # 答案生成
│   ├── token/                # 代币经济
│   │   ├── aizc/            # AIZC代币
│   │   ├── ait/             # AIT代币
│   │   └── contract/        # 合约交互
│   ├── billing/              # 计费系统
│   │   ├── charge/          # 计费引擎
│   │   ├── payment/         # 支付处理
│   │   └── settlement/      # 结算系统
│   ├── auth/                 # 认证授权
│   │   ├── keycloak/        # Keycloak集成
│   │   ├── jwt/             # JWT管理
│   │   └── permission/      # 权限控制
│   └── store/                # 存储层
│       ├── postgres/        # PostgreSQL
│       ├── redis/           # Redis
│       └── minio/           # MinIO
├── pkg/                        # 公共包
│   ├── logger/               # 日志工具
│   ├── errors/               # 错误处理
│   ├── utils/                # 通用工具
│   └── crypto/               # 加密工具
├── api/                        # API 定义
│   ├── openapi/              # OpenAPI 规范
│   └── proto/                # Protobuf 定义
├── deployments/                # 部署配置
│   ├── docker/               # Docker Compose
│   └── k8s/                  # Kubernetes
├── migrations/                 # 数据库迁移
├── scripts/                    # 脚本
└── tests/                      # 测试
```

## 开发规范

### 代码组织
- `internal/` 存放私有代码，不对外暴露
- `pkg/` 存放可复用的公共包
- 每个模块独立，通过接口解耦

### 错误处理
```go
// 使用自定义错误类型
if err != nil {
    return errors.Wrap(err, "failed to create workspace")
}
```

### 日志规范
```go
// 使用结构化日志
slog.Info("workspace created",
    "workspace_id", ws.ID,
    "user_id", userID,
)
```

### 配置管理
```go
// 使用 Viper 加载配置
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Redis    RedisConfig    `mapstructure:"redis"`
}
```

## 常用命令

```bash
# 运行服务
go run cmd/server/main.go

# 运行测试
go test ./...

# 运行迁移
go run cmd/migrate/main.go up

# 生成 API 文档
swag init -g cmd/server/main.go

# 代码检查
golangci-lint run
```

## 环境变量

```bash
# 服务配置
SERVER_PORT=8080
SERVER_MODE=development

# 数据库
DATABASE_URL=postgres://user:pass@localhost:5432/gaas?sslmode=disable

# Redis
REDIS_URL=redis://localhost:6379

# MinIO
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRE=24h
```
