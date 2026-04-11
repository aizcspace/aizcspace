# CLI Proxy 模块

## 模块概述

CLI 路由代理服务，负责将用户的 CLI 请求路由到不同的 AI 编码助手（Claude Code、Cursor、Windsurf）。支持智能路由、负载均衡和会话管理。

**核心特性**:
- 多 CLI 工具路由
- 智能负载均衡
- 会话持久化
- 请求重试机制
- 使用量统计

## 核心功能

### 1. 路由管理器
根据用户配置和 CLI 工具特性，智能选择最合适的后端服务。

**技术实现**:
```go
type CLIRouter struct {
    backends map[string]*Backend
    strategy RoutingStrategy
}

func (r *CLIRouter) Route(ctx context.Context, req *CLIRequest) (*CLIResponse, error) {
    backend := r.strategy.Select(req, r.backends)
    return backend.Forward(ctx, req)
}
```

### 2. 会话管理
维护用户与 CLI 工具之间的会话状态，支持长连接和断线重连。

### 3. 请求转换
将不同 CLI 工具的请求格式统一转换为标准格式，实现协议适配。

## 技术架构

### 依赖模块
- backend/internal/auth: 用户认证
- backend/internal/usage: 使用量统计
- NATS: 消息队列

### 被依赖模块
- frontend/src/features/console/dev-workbench: 开发工作台前端

### 数据流
```
用户 CLI → CLIProxy → 路由选择 → 后端 CLI 服务 → AI 模型
```

## API 接口

### HTTP 接口
```
POST /api/v1/cli/execute
POST /api/v1/cli/stream
GET  /api/v1/cli/status
```

### 内部接口
```go
type CLIProxyService interface {
    Execute(ctx context.Context, req *ExecuteRequest) (*ExecuteResponse, error)
    Stream(ctx context.Context, req *StreamRequest) (<-chan *StreamChunk, error)
    GetStatus(ctx context.Context, sessionID string) (*SessionStatus, error)
}
```

## 配置说明

```yaml
cliproxy:
  backends:
    - name: claude-code
      endpoint: http://claude-code-service:8080
      weight: 3
    - name: cursor
      endpoint: http://cursor-service:8080
      weight: 2
    - name: windsurf
      endpoint: http://windsurf-service:8080
      weight: 1
  strategy: weighted_round_robin
  timeout: 30s
```

## 部署要求

- 端口: 8090
- 副本数: 3
- 资源限制: CPU 1 核, 内存 2GB

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: 模拟多 CLI 工具请求
- 性能测试: 并发 1000 请求，响应时间 < 200ms

## 参考项目

- [n8n](../../../references/n8n/) - 工作流路由参考

## 相关文档

- [Collaboration 模块](../collaboration/.claude/CLAUDE.md)
- [ContextGen 模块](../contextgen/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
