# Bifrost AI Gateway - GAAS Platform 部署指南

## 概述

Bifrost 是 GAAS Platform 的 AI 网关基础设施，提供统一的 AI 模型接入、智能路由、语义缓存和 MCP 网关功能。

## 服务端口

| 服务 | 端口 | 说明 |
|------|------|------|
| API 端点 | 7080 | OpenAI 兼容 API |
| Web UI | 7081 | 管理和监控界面 |
| Metrics | 7090 | Prometheus 指标 |

## 数据库配置

使用 GAAS 现有 PostgreSQL 数据库：
- **主机**: host.docker.internal:35432
- **数据库**: bifrost
- **用户名**: bifrost
- **密码**: yHnWa8CbYzKza4z8

## 快速开始

### 1. 初始化配置

```bash
cd /home/anzhe/gaas-platform/deploy/bifrost
./deploy.sh init
```

编辑 `.env` 文件，配置您的 API 密钥：

```bash
# 必需的 API 密钥 (至少配置一个)
OPENAI_API_KEY=sk-your-key
ANTHROPIC_API_KEY=sk-ant-your-key
GOOGLE_API_KEY=your-key

# GAAS 集成
GAAS_API_KEY=your-gaas-key
GAAS_JWT_SECRET=your-jwt-secret
```

### 2. 启动服务

```bash
./deploy.sh start
```

### 3. 验证部署

```bash
./deploy.sh test
```

### 4. 查看日志

```bash
./deploy.sh logs
```

## 支持的模型提供商

- OpenAI (GPT-4o, GPT-4o-mini)
- Anthropic (Claude 3.5 Sonnet, Claude 3 Haiku)
- Google Gemini (2.5 Flash, 2.0 Flash, 1.5 Pro)
- Cohere (Command R)
- Mistral (Mistral Large)
- Groq (Llama 3.3 70B, Mixtral 8x7B)
- DeepSeek (DeepSeek Chat)
- Moonshot (月之暗面)
- OpenRouter

## 智能路由别名

使用简化别名自动选择最佳模型：

| 别名 | 策略 | 说明 |
|------|------|------|
| `smart` | 质量优先 | Claude 3.5 → GPT-4o → Gemini 1.5 Pro |
| `fast` | 最低延迟 | GPT-4o-mini → Gemini 2.0 Flash → Claude 3 Haiku |
| `cheap` | 成本优化 | Gemini 2.0 Flash → GPT-4o-mini → DeepSeek |
| `long-context` | 长上下文 | Gemini 1.5 Pro → Claude 3.5 → GPT-4o |

## API 使用示例

### 基础调用

```bash
curl -X POST http://localhost:7080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "smart",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

### 指定模型

```bash
curl -X POST http://localhost:7080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "openai/gpt-4o-mini",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

### 流式响应

```bash
curl -X POST http://localhost:7080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "fast",
    "messages": [{"role": "user", "content": "Hello!"}],
    "stream": true
  }'
```

## GAAS 后端集成

### Go SDK 使用

```go
import "gaas-platform/backend/internal/gateway/bifrost"

// 创建客户端
client := bifrost.DefaultClient()

// 发送请求
resp, err := client.CreateChatCompletion(ctx, &bifrost.ChatCompletionRequest{
    Model: "smart",
    Messages: []bifrost.ChatMessage{
        {Role: "user", Content: "Hello, Bifrost!"},
    },
})

// 使用计费集成
billingClient := bifrost.NewBillingClient(bifrost.Config{
    BaseURL: "http://localhost:7080",
}, billingService)

resp, err := billingClient.CreateChatCompletionWithBilling(ctx, userID, req)
```

## 管理命令

```bash
# 启动服务
./deploy.sh start

# 停止服务
./deploy.sh stop

# 重启服务
./deploy.sh restart

# 查看状态
./deploy.sh status

# 查看日志
./deploy.sh logs

# 测试 API
./deploy.sh test

# 重新加载配置
./deploy.sh update

# 清理数据
./deploy.sh cleanup
```

## 配置文件

### 主配置: `config/bifrost.yaml`

- 服务器设置
- 数据库连接
- 缓存配置
- MCP 网关
- 监控和日志

### 提供商配置: `config/providers.yaml`

- 模型提供商设置
- API 密钥
- 模型列表和定价
- 路由策略

## Web UI

访问 http://localhost:7081 使用 Web 管理界面：

- 实时监控
- 模型管理
- 使用统计
- 配置管理

## 监控指标

Prometheus 指标端点: http://localhost:7090/metrics

关键指标：
- `bifrost_requests_total` - 请求总数
- `bifrost_request_duration_seconds` - 请求延迟
- `bifrost_tokens_total` - Token 使用量
- `bifrost_cache_hit_ratio` - 缓存命中率

## 故障排除

### 服务无法启动

1. 检查端口占用: `netstat -tuln | grep 708`
2. 检查数据库连接: `psql -h localhost -p 35432 -U bifrost`
3. 查看日志: `./deploy.sh logs`

### API 调用失败

1. 检查 API 密钥配置
2. 验证服务健康: `curl http://localhost:7080/health`
3. 测试简单请求: `./deploy.sh test`

### 数据库连接问题

确保 PostgreSQL 允许 Docker 容器连接：

```bash
# 检查 pg_hba.conf
# 添加以下行允许 Docker 访问:
host    bifrost    bifrost    172.0.0.0/8    md5
```

## 安全建议

1. **生产环境**使用 HTTPS
2. 定期轮换 API 密钥
3. 启用请求签名验证
4. 配置 IP 白名单
5. 设置合理的速率限制

## 参考文档

- [Bifrost 官方文档](https://docs.getbifrost.ai)
- [GAAS Platform 架构](../CLAUDE.md)
- [后端集成指南](../../backend/internal/gateway/bifrost/)

## 更新日志

### v1.0.0 (2026-03-25)
- 初始部署
- 集成 GAAS PostgreSQL 数据库
- 配置 7000 段端口
- 支持 15+ 模型提供商
