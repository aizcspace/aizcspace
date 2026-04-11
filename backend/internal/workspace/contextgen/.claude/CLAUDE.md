# ContextGen 模块

## 模块概述

AI 上下文自动生成服务，分析项目代码结构、依赖关系、文档等信息，自动生成适合 AI 编码助手的上下文信息，提升 AI 代码生成质量。

**核心特性**:
- 项目结构分析
- 依赖关系图谱
- 代码语义理解
- 文档自动摘要
- 上下文压缩优化

## 核心功能

### 1. 代码分析引擎
使用 AST (抽象语法树) 分析代码结构，提取函数、类、接口等关键信息。

**技术实现**:
```go
type ContextGenerator struct {
    parser   *CodeParser
    analyzer *SemanticAnalyzer
    compressor *ContextCompressor
}

func (cg *ContextGenerator) Generate(ctx context.Context, projectPath string) (*Context, error) {
    ast := cg.parser.Parse(projectPath)
    semantics := cg.analyzer.Analyze(ast)
    return cg.compressor.Compress(semantics), nil
}
```

### 2. 依赖图谱构建
分析项目依赖关系，构建模块间的调用图谱，帮助 AI 理解代码结构。

### 3. RAG 集成
集成 RAG (Retrieval-Augmented Generation) 技术，从知识库检索相关文档和示例代码。

## 技术架构

### 依赖模块
- tree-sitter: 多语言代码解析
- backend/internal/rag: RAG 服务
- PostgreSQL: 代码索引存储

### 被依赖模块
- backend/internal/workspace/cliproxy: CLI 代理服务
- frontend/src/features/console/dev-workbench: 开发工作台前端

### 数据流
```
项目代码 → 代码解析 → 语义分析 → 上下文生成 → AI 模型
```

## API 接口

### HTTP 接口
```
POST /api/v1/context/generate
GET  /api/v1/context/:project_id
POST /api/v1/context/refresh
```

### 内部接口
```go
type ContextGenService interface {
    GenerateContext(ctx context.Context, projectID string) (*ProjectContext, error)
    RefreshContext(ctx context.Context, projectID string) error
    GetContext(ctx context.Context, projectID string) (*ProjectContext, error)
}
```

## 配置说明

```yaml
contextgen:
  max_file_size: 10MB
  supported_languages:
    - go
    - typescript
    - python
    - rust
  rag:
    enabled: true
    top_k: 5
  compression:
    enabled: true
    max_tokens: 8000
```

## 部署要求

- 端口: 8093
- 副本数: 2
- 资源限制: CPU 2 核, 内存 4GB

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: 分析真实项目代码
- 性能测试: 分析 10000 文件项目 < 30s

## 参考项目

- [r2r](../../../references/r2r/) - RAG 引擎参考
- [dify](../../../references/dify/) - 上下文管理参考

## 相关文档

- [RAG 模块](../../rag/.claude/CLAUDE.md)
- [CLIProxy 模块](../cliproxy/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
