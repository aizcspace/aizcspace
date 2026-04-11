# Protocol MCP 模块

## 模块概述

Model Context Protocol (MCP) 协议适配器，提供标准化的 AI 模型上下文管理接口。支持工具调用、资源访问、提示词管理等功能。

**核心特性**:
- MCP 协议实现
- 工具注册与调用
- 资源管理
- 提示词模板
- 会话管理

## 核心功能

### 1. 协议实现
实现 MCP 协议规范。

**技术实现**:
```go
type MCPServer struct {
    tools     map[string]*Tool
    resources map[string]*Resource
}

func (s *MCPServer) CallTool(ctx context.Context, name string, args map[string]interface{}) (interface{}, error) {
    tool := s.tools[name]
    return tool.Execute(ctx, args)
}
```

### 2. 工具管理
注册和管理可调用的工具。

### 3. 资源访问
提供对文件、数据库等资源的访问。

## 技术架构

### 依赖模块
- MCP SDK

### 被依赖模块
- backend/internal/workspace: 工作空间服务

### 数据流
```
MCP 请求 → 工具路由 → 工具执行 → 结果返回
```

## API 接口

### 内部接口
```go
type MCPProtocol interface {
    RegisterTool(tool *Tool) error
    CallTool(ctx context.Context, name string, args map[string]interface{}) (interface{}, error)
    ListTools(ctx context.Context) ([]*Tool, error)
    GetResource(ctx context.Context, uri string) ([]byte, error)
}
```

## 配置说明

```yaml
mcp:
  server_name: gaas-mcp-server
  version: 1.0.0
  tools_dir: /etc/gaas/mcp-tools
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
