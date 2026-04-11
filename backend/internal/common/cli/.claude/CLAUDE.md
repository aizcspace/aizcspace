# 统一 CLI 工具管理器

## 模块概述

统一管理多个 AI CLI 工具（Claude、Gemini、Kimi、OpenAI），提供工具注册、认证管理、智能路由和故障转移。

**核心特性**:
- 工具自动发现和注册
- 统一认证管理
- 智能路由选择
- 健康检查和故障转移
- 可扩展适配器架构

## 核心功能

### 1. 工具管理
```go
manager := cli.NewManager()

// 注册工具
manager.RegisterTool(cli.NewClaudeAdapter())
manager.RegisterTool(cli.NewGeminiAdapter())
manager.RegisterTool(cli.NewKimiAdapter())
manager.RegisterTool(cli.NewOpenAIAdapter())

// 执行请求
resp, err := manager.Execute(ctx, &cli.Request{
    Prompt: "生成代码",
    Model:  "claude-opus-4",
})
```

### 2. 智能路由
- 用户指定工具优先
- 健康检查自动切换
- 负载均衡

### 3. 认证管理
- 统一认证接口
- 加密存储凭证
- 自动刷新 Token

## 技术架构

### 依赖模块
- backend/internal/workspace: 工作空间集成
- backend/internal/auth: 认证服务

### 被依赖模块
- backend/internal/workspace/cliproxy: CLI 代理

## API 接口

```go
type Tool interface {
    Name() string
    Version() string
    Authenticate(ctx context.Context, config *AuthConfig) error
    Execute(ctx context.Context, req *Request) (*Response, error)
    Health(ctx context.Context) error
}
```

## 配置说明

```yaml
cli_tools:
  claude:
    enabled: true
    priority: 1
  gemini:
    enabled: true
    priority: 2
  kimi:
    enabled: true
    priority: 3
  openai:
    enabled: true
    priority: 4
```

## 参考项目

- references/opencode/ - CLI 工具管理参考

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
