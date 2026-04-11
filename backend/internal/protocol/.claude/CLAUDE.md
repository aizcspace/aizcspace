# Protocol 模块 - 协议适配器

## 模块概述

Protocol 模块提供多种 AI 协议的适配器，支持 OpenAI、Google Gemini、MCP (Model Context Protocol) 等协议。统一不同 AI 服务的接口，简化集成和切换。

**核心特性**:
- OpenAI API 适配
- Google Gemini 适配
- MCP 协议支持
- 统一接口抽象
- 自动重试和容错

## 核心功能

### 1. 协议适配
适配不同 AI 服务的协议。

**技术实现**:
```go
type ProtocolAdapter interface {
    Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
    Embed(ctx context.Context, text string) ([]float32, error)
    Complete(ctx context.Context, prompt string) (string, error)
}

type OpenAIAdapter struct {
    client *openai.Client
}

func (a *OpenAIAdapter) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
    // 转换请求格式
    // 调用 OpenAI API
    // 转换响应格式
}
```

### 2. 请求转换
转换统一请求到特定协议格式。

### 3. 响应标准化
标准化不同协议的响应格式。

### 4. 错误处理
统一处理不同协议的错误。

### 5. 重试机制
自动重试失败的请求。

## 技术架构

### 依赖模块
- common: 公共工具
- domain: 协议模型

### 被依赖模块
- aizc: AI 核心功能
- workspace: 开发工作空间

### 数据流
```
统一请求 → 协议适配 → 外部 API → 响应转换 → 统一响应
```

## API 接口

### 内部接口
```go
type ProtocolService interface {
    GetAdapter(protocol string) (ProtocolAdapter, error)
    Chat(ctx context.Context, protocol string, req *ChatRequest) (*ChatResponse, error)
    Embed(ctx context.Context, protocol string, text string) ([]float32, error)
}
```

## 配置说明

```yaml
protocol:
  openai:
    api_key: ${OPENAI_API_KEY}
    base_url: https://api.openai.com/v1
    timeout: 30s
  google:
    api_key: ${GOOGLE_API_KEY}
    timeout: 30s
  mcp:
    enabled: true
    servers:
      - name: filesystem
        command: npx
        args: ["-y", "@modelcontextprotocol/server-filesystem"]
```

## 部署要求

- 端口: 内部服务
- 副本数: 2
- 资源限制: CPU 0.5 核, 内存 1GB

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: 各协议适配器功能
- 性能测试: 响应时间 < 500ms

## 相关文档

- [OpenAI 适配器](./openai/.claude/CLAUDE.md)
- [Google 适配器](./google/.claude/CLAUDE.md)
- [MCP 适配器](./mcp/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
