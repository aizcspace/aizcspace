# 矿工 AI API 服务 (Miner AI API)

## 概述

矿工工作台对外提供 AI API 服务，让用户的 OpenClaw 插件可以连接平台的 AI 资源。用户通过 API 地址和 Key 访问平台的多模型 AI 服务。

## 核心功能

### 1. API Key 管理 (AIService)
- 创建/删除 API Key
- API Key 验证
- 权限管理
- 月度预算控制

### 2. OpenAI 兼容 API
- 聊天补全 (/chat/completions)
- 模型列表 (/models)
- 流式响应支持

### 3. 请求路由
- 矿工节点选择
- 负载均衡
- 故障转移

### 4. 计费追踪
- AIZC 扣费
- AIT 矿工收益 (90%)
- 用量统计

### 5. 限流控制
- 基于 Redis 的限流
- 每分钟请求限制
- 月度预算限制

## 目录结构

```
aiapi/
├── module.go           # 模块初始化和路由注册
├── handler.go          # HTTP API 处理器
├── service/
│   ├── service.go      # AI 服务核心逻辑
│   └── pool.go         # 矿工池管理
├── repository/
│   └── repository.go   # 数据访问层
└── types/
    └── types.go        # 类型定义
```

## API 端点

### OpenAI 兼容 API
```
GET    /api/v1/miner/ai/models           模型列表
POST   /api/v1/miner/ai/chat/completions 聊天补全
```

### API Key 管理
```
POST   /api/v1/miner/ai/keys             创建 API Key
GET    /api/v1/miner/ai/keys             列出 API Keys
GET    /api/v1/miner/ai/keys/:id         获取 API Key
DELETE /api/v1/miner/ai/keys/:id         删除 API Key
```

### 用量统计
```
GET    /api/v1/miner/ai/usage            使用统计
GET    /api/v1/miner/ai/usage/:key_id    API Key 用量
GET    /api/v1/miner/ai/pricing          模型定价
```

## 使用示例

### 创建 API Key
```go
module, _ := aiapi.NewModule(db, walletSvc, earningsSvc)

key, err := module.service.CreateAPIKey(ctx, "user_123", &types.CreateAPIKeyRequest{
    Name:          "My OpenClaw Plugin",
    Permissions:   []string{"chat", "embeddings"},
    RateLimit:     1000,
    MonthlyBudget: 1000, // AIZC
})
```

### 调用聊天补全 API
```bash
curl -X POST https://api.gaas-platform.com/api/v1/miner/ai/chat/completions \
  -H "X-API-Key: mk_xxxxxxxxxxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-3-opus",
    "messages": [
      {"role": "user", "content": "Hello"}
    ],
    "stream": false
  }'
```

### 流式响应
```bash
curl -X POST https://api.gaas-platform.com/api/v1/miner/ai/chat/completions \
  -H "X-API-Key: mk_xxxxxxxxxxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-3-opus",
    "messages": [
      {"role": "user", "content": "Hello"}
    ],
    "stream": true
  }'
```

## 配置

```go
config := &service.Config{
    KeyPrefix:            "mk_",
    DefaultRateLimit:     60,   // requests per minute
    RevenueShareMiner:    0.9,  // 90% to miner
    RevenueSharePlatform: 0.1,  // 10% to platform
    ModelPricing: map[string]service.ModelPrice{
        "claude-3-opus":   {InputPrice: 0.015, OutputPrice: 0.075},
        "claude-3-sonnet": {InputPrice: 0.003, OutputPrice: 0.015},
        "gemini-pro":      {InputPrice: 0.001, OutputPrice: 0.002},
        "kimi-k2":         {InputPrice: 0.002, OutputPrice: 0.006},
        "gpt-4":           {InputPrice: 0.03, OutputPrice: 0.06},
        "gpt-3.5-turbo":   {InputPrice: 0.0015, OutputPrice: 0.002},
    },
}
```

## 数据模型

### APIKey (API 密钥)
```go
type APIKey struct {
    ID            string       // 密钥ID
    UserID        string       // 用户ID
    Key           string       // 密钥值 (mk_xxx)
    Name          string       // 密钥名称
    Permissions   JSONB        // 权限列表
    RateLimit     int          // 每分钟请求限制
    MonthlyBudget float64      // 月度预算 (AIZC)
    CurrentSpend  float64      // 本月已用 (AIZC)
    Status        APIKeyStatus // active/inactive/expired/revoked
    ExpiresAt     *time.Time   // 过期时间
}
```

### UsageRecord (使用记录)
```go
type UsageRecord struct {
    ID           string    // 记录ID
    APIKeyID     string    // API Key ID
    UserID       string    // 用户ID
    Model        string    // 使用的模型
    InputTokens  int64     // 输入 token 数
    OutputTokens int64     // 输出 token 数
    Cost         float64   // 费用 (AIZC)
    MinerID      string    // 服务矿工ID
    Latency      int64     // 延迟 (ms)
    Status       string    // success/error
}
```

## 支持的模型

- `claude-3-opus` - Claude 3 Opus
- `claude-3-sonnet` - Claude 3 Sonnet
- `gemini-pro` - Google Gemini Pro
- `kimi-k2` - Moonshot Kimi K2
- `gpt-4` - OpenAI GPT-4
- `gpt-3.5-turbo` - OpenAI GPT-3.5 Turbo

## 集成 OpenClaw

```go
// OpenClaw 配置
config := {
    "ai_api": {
        "base_url": "https://api.gaas-platform.com/api/v1/miner/ai",
        "api_key": "mk_xxxxxxxxxxxxxxxx",
        "default_model": "claude-3-opus"
    }
}

// OpenClaw 调用
func (p *OpenClawPlugin) CallAI(ctx context.Context, prompt string) (string, error) {
    req := &ChatRequest{
        Model: p.config.AIAPI.DefaultModel,
        Messages: []Message{
            {Role: "user", Content: prompt},
        },
    }

    resp, err := p.httpClient.Post(
        p.config.AIAPI.BaseURL+"/chat/completions",
        req,
        WithHeader("X-API-Key", p.config.AIAPI.APIKey),
    )
    if err != nil {
        return "", err
    }

    return resp.Choices[0].Message.Content, nil
}
```

## 收益分配

```
用户支付 AIZC
    ↓
90% → 矿工 AIT 收益 (30天锁定)
10% → 平台收入
```

## 集成方式

### 在 Router 中注册
```go
func (r *Router) registerMinerAIAPIRoutes(group *gin.RouterGroup) error {
    module, err := aiapi.NewModule(r.db, r.walletSvc, r.earningsSvc)
    if err != nil {
        return err
    }
    module.RegisterRoutes(group)
    return nil
}
```

---

**最后更新**: 2026-03-26
**版本**: v1.0.0
