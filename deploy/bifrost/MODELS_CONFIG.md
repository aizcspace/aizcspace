# Bifrost AI Gateway - 模型配置指南

## 已配置的模型

### 本地模型 (无需 API Key)

| 模型 | 地址 | 用途 |
|------|------|------|
| IQuest Coder 40B | http://10.54.0.17:8003 | 代码生成 |
| Qwen3.5-35B | http://10.54.0.18:8010 | 通用对话、工具调用 |
| Qwen3.5-9B | http://10.54.0.18:8001 | 快速响应 |
| Gemini Flash | http://10.54.147.112:4000 | 快速响应 |
| Gemini Pro | http://10.54.147.112:4000 | 复杂推理 |

### NVIDIA API 模型 (需要 API Key)

| 模型 | RPM | 用途 |
|------|-----|------|
| Kimi K2.5 | 200 | 长上下文对话 |
| Kimi K2.5 Thinking | 200 | 深度推理 |
| Devstral-2 | 200 | 代码生成 |
| Qwen 3.5-122B | 200 | 大上下文 |
| DeepSeek V3.2 | 200 | 后端开发 |
| GLM-4.7 | 200 | 前端开发 |
| Step-3.5-Flash | 200 | 快速响应 |

### 远程模型 (需要 API Key)

| 模型 | 来源 | 用途 |
|------|------|------|
| OpenRouter Free | OpenRouter | 免费备用 |

## 智能路由别名

使用简化别名自动选择模型：

```bash
# 智能路由 - 自动选择最佳模型
curl -X POST http://localhost:7080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "smart",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'

# 快速响应
curl -X POST http://localhost:7080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "fast",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'

# 代码生成
curl -X POST http://localhost:7080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "code",
    "messages": [{"role": "user", "content": "Write a Go function"}]
  }'

# 本地优先
curl -X POST http://localhost:7080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "local",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

## 直接调用特定模型

```bash
# IQuest Coder 40B (本地)
curl -X POST http://localhost:7080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "iquest-coder-40b",
    "messages": [{"role": "user", "content": "Write a Go function"}]
  }'

# Qwen3.5-35B (本地)
curl -X POST http://localhost:7080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "qwen3.5-35b",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'

# Kimi K2.5 (NVIDIA)
curl -X POST http://localhost:7080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $NVIDIA_API_KEY_1" \
  -d '{
    "model": "moonshotai/kimi-k2.5",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'

# Gemini Flash (本地)
curl -X POST http://localhost:7080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gemini-flash",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

## GAAS 后端集成

```go
import "gaas-platform/backend/internal/gateway/bifrost"

// 创建客户端
client := bifrost.DefaultClient()

// 使用智能路由
resp, err := client.CreateChatCompletion(ctx, &bifrost.ChatCompletionRequest{
    Model: "smart",
    Messages: []bifrost.ChatMessage{
        {Role: "user", Content: "Hello!"},
    },
})

// 使用代码生成路由
resp, err := client.CreateChatCompletion(ctx, &bifrost.ChatCompletionRequest{
    Model: "code",
    Messages: []bifrost.ChatMessage{
        {Role: "user", Content: "Write a Go function to reverse a string"},
    },
})
```

## 故障排除

### 本地模型连接失败

检查本地模型服务是否运行：
```bash
# 检查 IQuest
curl http://10.54.0.17:8003/v1/models

# 检查 Qwen
curl http://10.54.0.18:8010/v1/models

# 检查 Gemini
curl http://10.54.147.112:4000/v1/models
```

### NVIDIA API 返回 401

检查 API Key 是否有效：
```bash
curl -H "Authorization: Bearer $NVIDIA_API_KEY_1" \
  https://integrate.api.nvidia.com/v1/models
```

### 查看 Bifrost 日志

```bash
cd /home/anzhe/gaas-platform/deploy/bifrost
./deploy.sh logs
```
