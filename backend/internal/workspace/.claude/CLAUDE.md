# Workspace 模块 - 开发工作空间

## 模块概述

Workspace 模块提供 AI 辅助的开发工作空间，集成 CLI 路由器、上下文生成、RAG 知识库和代码助手。支持 Claude Code、Cursor、Windsurf 等多种 AI 编程工具。

**核心特性**:
- CLI 路由器 (多工具支持)
- AI 上下文自动生成
- RAG 知识库集成
- 代码补全和建议
- 项目模板管理

## 核心功能

### 1. CLI 路由器
路由不同的 AI 编程工具请求。

**技术实现**:
```go
type CLIRouter struct {
    claudeProxy  *ClaudeProxy
    cursorProxy  *CursorProxy
    windsurfProxy *WindsurfProxy
}

func (r *CLIRouter) Route(ctx context.Context, req *CLIRequest) (*CLIResponse, error) {
    switch req.Tool {
    case "claude":
        return r.claudeProxy.Handle(req)
    case "cursor":
        return r.cursorProxy.Handle(req)
    case "windsurf":
        return r.windsurfProxy.Handle(req)
    default:
        return nil, ErrUnsupportedTool
    }
}
```

### 2. 上下文生成
自动生成 AI 编程所需的上下文。

### 3. RAG 检索
从知识库检索相关代码和文档。

### 4. 协作功能
多人实时协作编程。

### 5. 模板管理
管理项目模板和代码片段。

## 技术架构

### 依赖模块
- rag: RAG 检索
- aizc: AI 核心功能
- domain: 工作空间模型

### 被依赖模块
- frontend/dev-workbench: 开发工作台界面

### 数据流
```
CLI 请求 → 路由器 → 上下文生成 → RAG 检索 → AI 处理 → 返回结果
```

## API 接口

### HTTP 接口
```
POST   /api/v1/workspace/cli/route       路由 CLI 请求
POST   /api/v1/workspace/context/generate  生成上下文
POST   /api/v1/workspace/rag/search      RAG 搜索
GET    /api/v1/workspace/templates       查询模板
```

## 配置说明

```yaml
workspace:
  cli_router:
    supported_tools:
      - claude
      - cursor
      - windsurf
  context_gen:
    max_context_size: 100000
    include_dependencies: true
  rag:
    top_k: 10
    similarity_threshold: 0.7
```

## 部署要求

- 端口: 8055
- 副本数: 3
- 资源限制: CPU 2 核, 内存 4GB

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: CLI 路由、上下文生成、RAG 检索
- 性能测试: 响应时间 < 500ms

## 参考项目

- [references/dify/](../../../references/dify/) - AI 应用开发参考
- [references/r2r/](../../../references/r2r/) - RAG 引擎参考

## 相关文档

- [RAG 模块](../rag/.claude/CLAUDE.md)
- [AIZC 模块](../aizc/.claude/CLAUDE.md)
- [前端开发工作台](../../../frontend/src/features/console/dev-workbench/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
