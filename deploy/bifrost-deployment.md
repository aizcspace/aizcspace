# Bifrost AI Gateway 部署配置

## 部署方式

### 1. Docker 部署 (推荐)

```bash
# 进入 Bifrost 目录
cd /home/anzhe/gaas-platform/references/bifrost

# 构建 Docker 镜像
make docker-image

# 或使用 Docker 直接运行
docker run -d \
  --name bifrost-gateway \
  -p 8080:8080 \
  -v $(pwd)/data:/app/data \
  maximhq/bifrost:latest

# 验证部署
curl http://localhost:8080/health
```

### 2. NPX 快速启动 (开发测试)

```bash
npx -y @maximhq/bifrost
```

### 3. 本地开发模式

```bash
cd /home/anzhe/gaas-platform/references/bifrost
make dev
```

## MiniMax 模型配置

### 配置文件: `config.yaml`

```yaml
providers:
  - name: litellm
    type: openai
    base_url: http://192.168.15.239:4000
    api_key: sk-49483041aAxa
    models:
      - id: minimax-m2.7
        name: litellm/MiniMax-M2.7
        context_window: 393216
        max_tokens: 8192
      - id: minimax-m2.7-highspeed
        name: litellm/MiniMax-M2.7-highspeed
        context_window: 393216
        max_tokens: 8192

# 语义缓存配置
cache:
  enabled: true
  type: semantic
  ttl: 3600

# 治理配置
governance:
  enabled: true
  rate_limiting: true
  budget_management: true
```

## AIZC 计费插件扩展

### 插件实现

```go
// internal/billing/bifrost_plugin.go
package billing

import (
    "context"
    "github.com/maximhq/bifrost/plugins"
)

type AIZCBillingPlugin struct {
    tokenService TokenService
}

func (p *AIZCBillingPlugin) Name() string {
    return "aizc-billing"
}

func (p *AIZCBillingPlugin) AfterRequest(ctx context.Context, req *Request, resp *Response) error {
    // 计算 AIZC 费用
    cost := calculateCost(resp.Usage)

    // 扣除用户 AIZC 余额
    userID := req.Metadata["user_id"]
    if err := p.tokenService.Deduct(ctx, userID, cost); err != nil {
        return err
    }

    return nil
}

func calculateCost(usage Usage) float64 {
    // MiniMax-M2.7: input 0.0001 AIZC/1K tokens, output 0.0002 AIZC/1K tokens
    inputCost := float64(usage.PromptTokens) * 0.0001 / 1000
    outputCost := float64(usage.CompletionTokens) * 0.0002 / 1000
    return inputCost + outputCost
}
```

### 注册插件

```go
// internal/gateway/bifrost/gateway.go
package bifrost

import (
    "github.com/maximhq/bifrost/core"
    "gaas-platform/internal/billing"
)

func NewGateway(cfg *Config) (*core.Bifrost, error) {
    // 创建 Bifrost 实例
    b := core.New(cfg.BifrostConfig)

    // 注册 AIZC 计费插件
    billingPlugin := &billing.AIZCBillingPlugin{
        tokenService: cfg.TokenService,
    }
    b.RegisterPlugin(billingPlugin)

    return b, nil
}
```

## 与 LiteLLM 集成

Bifrost 可以通过 LiteLLM 作为上游提供商来访问 MiniMax 模型:

```yaml
providers:
  - name: litellm
    type: openai
    base_url: http://192.168.15.239:4000  # LiteLLM 地址
    api_key: sk-49483041aAxa
    models:
      - id: minimax-m2.7
        name: MiniMax-M2.7
      - id: minimax-m2.7-highspeed
        name: MiniMax-M2.7-highspeed
```

## 部署检查清单

- [ ] Docker 镜像构建成功
- [ ] 配置文件正确加载
- [ ] MiniMax 模型可用
- [ ] 语义缓存启用
- [ ] AIZC 计费插件注册
- [ ] 健康检查通过
- [ ] API 调用测试成功

## 端口配置

| 服务 | 端口 | 说明 |
|------|------|------|
| Bifrost HTTP Gateway | 8080 | 主网关服务 |
| Web UI | 8080/ui | 管理界面 |
| Metrics | 8080/metrics | Prometheus 指标 |

## 日志查看

```bash
# Docker 日志
docker logs -f bifrost-gateway

# 本地日志
tail -f /app/data/logs/bifrost.log
```
