# Gateway Module - API Gateway

> 版本: v2.0 | 更新: 2026-03-30

## 模块概述

API Gateway 是 GAAS Platform 的核心组件，提供统一的 AI 服务接入点，集成 Bifrost AI Gateway 的强大功能。

### 核心功能

| 组件 | 功能 | 说明 |
|------|------|------|
| **Bifrost 集成** | HTTP 客户端封装 | 支持 15+ LLM 提供商统一接入 |
| **路由管理** | 动态路由配置 | 支持 A/B 测试、加权负载均衡 |
| **语义缓存** | 智能缓存系统 | 基于嵌入向量的相似度匹配 |
| **限流熔断** | 流量控制 | 令牌桶/滑动窗口限流、熔断器模式 |
| **MCP 网关** | 工具协议支持 | Model Context Protocol 工具调用 |
| **密钥管理** | 虚拟 API Key | 权限控制、使用量统计、自动轮换 |

## 架构设计

```
┌─────────────────────────────────────────────────────────────────┐
│                        API Gateway                              │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐             │
│  │   Bifrost   │  │   Router    │  │    Cache    │             │
│  │   Client    │  │  Manager    │  │   Semantic  │             │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘             │
│         │                │                │                     │
│  ┌──────┴────────────────┴────────────────┴──────┐             │
│  │              Request Handler                   │             │
│  └──────┬────────────────┬────────────────┬──────┘             │
│         │                │                │                     │
│  ┌──────▼──────┐  ┌──────▼──────┐  ┌──────▼──────┐             │
│  │ Rate Limiter│  │   Circuit   │  │   MCP       │             │
│  │             │  │   Breaker   │  │   Gateway   │             │
│  └─────────────┘  └─────────────┘  └─────────────┘             │
│                                                                 │
│  ┌─────────────────────────────────────────────────────┐       │
│  │                   Key Manager                        │       │
│  │  (Virtual API Keys, Permissions, Usage Tracking)     │       │
│  └─────────────────────────────────────────────────────┘       │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## 目录结构

```
gateway/
├── bifrost/          # Bifrost 集成客户端
│   ├── client.go     # HTTP 客户端封装
│   └── middleware.go # Gin 中间件
├── router/           # 路由管理系统
│   └── router.go     # 动态路由、A/B 测试
├── cache/            # 语义缓存
│   └── semantic.go   # 向量相似度缓存
├── middleware/       # 限流熔断中间件
│   ├── ratelimit.go  # 速率限制
│   ├── circuitbreaker.go # 熔断器
│   └── fallback.go   # 降级策略
├── mcp/              # MCP 网关
│   └── gateway.go    # Model Context Protocol 支持
├── key/              # 虚拟密钥管理
│   ├── manager.go    # 密钥生命周期管理
│   └── store.go      # 存储实现
└── module.go         # 模块入口
```

## 快速开始

### 初始化模块

```go
import "gaas-platform/backend/internal/gateway"

// 使用默认配置
module := gateway.NewModule(db, redis, nil)

// 自定义配置
config := &gateway.ModuleConfig{
    BifrostURL:      "http://localhost:7080",
    CacheEnabled:    true,
    RateLimitRPS:    100,
    MCPEnabled:      true,
}
module := gateway.NewModule(db, redis, config)
```

### 注册路由

```go
router := gin.Default()
module.RegisterRoutes(router.Group("/api"))
```

## 组件详解

### 1. Bifrost 集成 (bifrost/)

Bifrost 是开源的 AI Gateway，支持 15+ LLM 提供商。

```go
// 创建客户端
client := bifrost.NewClient(bifrost.Config{
    BaseURL: "http://localhost:7080",
    APIKey:  "your-api-key",
    Timeout: 30 * time.Second,
})

// 调用聊天补全
resp, err := client.CreateChatCompletion(ctx, &bifrost.ChatCompletionRequest{
    Model:    "gpt-4o",
    Messages: []bifrost.ChatMessage{
        {Role: "user", Content: "Hello!"},
    },
})
```

### 2. 路由管理 (router/)

支持动态路由、A/B 测试、加权负载均衡。

```go
// 注册路由
router.RegisterRoute(&router.Route{
    ID:       "chat-completion",
    Path:     "/v1/chat/completions",
    Methods:  []string{"POST"},
    Target:   "openai",
    Weight:   100,
    Priority: 1,
})

// 注册提供商
router.RegisterProvider(&router.Provider{
    ID:       "openai",
    Name:     "OpenAI",
    Type:     router.ProviderOpenAI,
    Endpoint: "https://api.openai.com",
    Models:   []string{"gpt-4o", "gpt-4o-mini"},
    Weight:   100,
})

// A/B 测试
router.CreateABTest(&router.ABTest{
    ID:   "model-test",
    Name: "GPT-4 vs Claude",
    Variants: []router.Variant{
        {ID: "gpt4", Target: "openai", Weight: 50},
        {ID: "claude", Target: "anthropic", Weight: 50},
    },
    TrafficSplit: map[string]int{"gpt4": 50, "claude": 50},
})
```

### 3. 语义缓存 (cache/)

基于嵌入向量的智能缓存系统。

```go
// 创建缓存
store := cache.NewInMemoryVectorStore()
semanticCache, _ := cache.NewSemanticCache(store, cache.DefaultCacheConfig(), embeddingFunc)

// 检查缓存
result, err := semanticCache.Get(ctx, &cache.CacheRequest{
    Messages: []cache.Message{{Role: "user", Content: "Hello"}},
    Model:    "gpt-4o",
})

if result.Hit {
    // 使用缓存响应
    fmt.Println(result.Response)
} else {
    // 调用模型并缓存响应
    semanticCache.Set(ctx, request, response)
}
```

### 4. 限流熔断 (middleware/)

#### 速率限制

```go
// 令牌桶限流
limiter := middleware.NewRateLimiter(middleware.RateLimiterConfig{
    RPS:     100,
    Burst:   10,
    KeyFunc: middleware.KeyByUser,
})

// 滑动窗口限流
swLimiter := middleware.NewSlidingWindowRateLimiter(config)

// 使用中间件
router.Use(limiter.Middleware())
```

#### 熔断器

```go
// 创建熔断器
cb := middleware.NewCircuitBreaker(middleware.CircuitBreakerConfig{
    Name:             "openai",
    FailureThreshold: 5,
    SuccessThreshold: 3,
    Timeout:          30 * time.Second,
})

// 管理多个熔断器
cbManager := middleware.NewCircuitBreakerManager(config)
router.Use(cbManager.Middleware("default"))
```

### 5. MCP 网关 (mcp/)

支持 Model Context Protocol 工具调用。

```go
// 创建 MCP 网关
mcpGateway := mcp.NewGateway(mcp.DefaultGatewayConfig())

// 注册 MCP 服务器
mcpGateway.RegisterServer(&mcp.ServerConnection{
    ID:       "filesystem",
    Name:     "File System",
    Type:     mcp.ServerTypeSTDIO,
    Endpoint: "/usr/local/bin/mcp-filesystem",
})

// 调用工具
result, err := mcpGateway.CallTool(ctx, sessionID, "read_file", map[string]interface{}{
    "path": "/path/to/file",
})
```

### 6. 虚拟密钥管理 (key/)

```go
// 创建密钥管理器
store := key.NewRedisKeyStore(redisClient, "gaas:key")
keyManager := key.NewManager(store, key.DefaultManagerConfig())

// 创建 API Key
key, fullKey, err := keyManager.CreateKey(ctx, userID, &key.CreateKeyRequest{
    Name:        "Production Key",
    Permissions: &key.KeyPermissions{
        AllowChat:       true,
        AllowEmbeddings: true,
        AllowedModels:   []string{"gpt-4o-mini"},
    },
    RateLimit: 100,
})

// 验证密钥
virtualKey, err := keyManager.ValidateKey(ctx, apiKey)

// 轮换密钥
newKey, newFullKey, err := keyManager.RotateKey(ctx, keyHash)
```

## API 端点

### 公开端点

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/v1/models` | 列出可用模型 |
| POST | `/v1/chat/completions` | 聊天补全 |
| POST | `/v1/embeddings` | 文本嵌入 |

### MCP 端点

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/v1/mcp/tools` | 列出可用工具 |
| POST | `/v1/mcp/invoke` | 调用工具 |
| POST | `/v1/mcp/sessions` | 创建会话 |

### 密钥管理

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/keys` | 创建 API Key |
| GET | `/keys` | 列出 API Keys |
| GET | `/keys/:id` | 获取 Key 详情 |
| PUT | `/keys/:id` | 更新 Key |
| DELETE | `/keys/:id` | 撤销 Key |
| POST | `/keys/:id/rotate` | 轮换 Key |

### 管理端点

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/admin/stats` | 网关统计 |
| GET | `/admin/routes` | 列出路由 |
| POST | `/admin/routes` | 注册路由 |
| GET | `/admin/providers` | 列出提供商 |
| POST | `/admin/providers` | 注册提供商 |

## 配置示例

```yaml
# gateway.yaml
gateway:
  bifrost:
    url: "http://localhost:7080"
    api_key: ""
    timeout: 30s
  
  router:
    default_model: "gpt-4o-mini"
    default_provider: "openai"
  
  cache:
    enabled: true
    embedding_model: "text-embedding-3-small"
    dimension: 1536
    ttl: 5m
    threshold: 0.8
  
  rate_limit:
    enabled: true
    rps: 100
    burst: 10
  
  circuit_breaker:
    enabled: true
    failure_threshold: 5
    success_threshold: 3
    timeout: 30s
  
  mcp:
    enabled: true
    tool_timeout: 30s
    max_tools_per_server: 100
  
  key_management:
    enabled: true
    prefix: "gaas"
    max_keys_per_user: 10
    rotation_period: 90d
    expiration_period: 365d
```

## 依赖关系

- **Bifrost**: 外部 AI Gateway 服务
- **Redis**: 缓存、限流计数器、密钥存储
- **PostgreSQL**: 持久化存储
- **Embedding Service**: 文本嵌入生成

## 参考项目

- [Bifrost](https://github.com/maximhq/bifrost) - AI Gateway 核心
- [MCP](https://modelcontextprotocol.io/) - Model Context Protocol
