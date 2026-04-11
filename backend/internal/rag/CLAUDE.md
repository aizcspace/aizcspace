# RAG Engine - GAAS Platform

## 模块概述

RAG (Retrieval-Augmented Generation) 引擎是 GAAS Platform 的核心 AI 组件，提供完整的检索增强生成功能。

**版本**: v2.0  
**更新日期**: 2026-03-30  
**状态**: 已实现核心功能

## 核心功能

### 1. 数据摄取 (Ingestion)

支持文档格式：
- 文本: `.txt`, `.md`, `.markdown`
- 结构化: `.json`, `.csv`, `.xml`, `.yaml`, `.yml`
- 富文本: `.html`, `.htm`
- PDF: `.pdf` (基础支持，需外部库增强)
- Word: `.docx` (支持)

**分块策略**:
- 递归分块 (Recursive Chunking)
- 智能分隔符选择: `\n\n` → `\n` → `. ` → ` ` → `""`
- 可配置块大小和重叠

**文件位置**:
- `ingestion/parser.go` - 核心解析器
- `ingestion/parsers/` - 格式特定解析器

### 2. 嵌入生成 (Embedding)

支持模型：
- OpenAI `text-embedding-3-small` (1536维)
- OpenAI `text-embedding-3-large` (3072维)
- OpenAI `text-embedding-ada-002` (1536维)
- Bifrost AI Gateway

**特性**:
- 批量嵌入生成
- 指数退避重试
- 内存缓存
- 余弦相似度计算

**文件位置**:
- `embed/embedder.go`

### 3. 向量检索 (Retrieval)

检索策略：
- **向量搜索**: 余弦相似度
- **混合搜索**: 向量 + 关键词 (70/30 权重)
- **重排序**: Cross-encoder 重排序
- **过滤**: 元数据过滤

**文件位置**:
- `retrieval/vector.go`

### 4. 答案生成 (Generation)

功能：
- 上下文组装
- Prompt 模板管理
- 流式响应
- 引用追踪
- 多轮对话

**文件位置**:
- `generation/generator.go`

### 5. 核心引擎 (Engine)

统一入口点， orchestrates 完整 RAG 流程。

**文件位置**:
- `engine.go` - 核心引擎
- `config.go` - 配置管理
- `metrics.go` - 性能监控
- `stream.go` - 流式支持

## 架构

```
┌─────────────────────────────────────────────────────────┐
│                    RAG Engine                           │
├─────────────────────────────────────────────────────────┤
│  ┌──────────┐  ┌──────────┐  ┌──────────┐              │
│  │ Ingest   │→ │ Embed    │→ │ Store    │              │
│  │ Pipeline │  │ Service  │  │ VectorDB │              │
│  └──────────┘  └──────────┘  └──────────┘              │
│        ↑                                    ↓           │
│        │                              ┌──────────┐     │
│        │                              │ Retrieve │     │
│        │                              │ Service  │     │
│        │                              └──────────┘     │
│        │                                    ↓           │
│  ┌──────────┐                    ┌──────────────────┐  │
│  │ Document │← Context Assembly →│ Generate Service │  │
│  │  Store   │                    └──────────────────┘  │
│  └──────────┘                                           │
└─────────────────────────────────────────────────────────┘
```

## API 使用

### 基本使用

```go
// 创建引擎
config := &rag.Config{
    EmbeddingModel:      "text-embedding-3-small",
    EmbeddingDimensions: 1536,
    VectorStore:         myVectorStore,
    LLMProvider:         myLLMProvider,
}

engine, err := rag.NewEngine(config)
if err != nil {
    log.Fatal(err)
}
defer engine.Close()

// 摄取文档
result, err := engine.Ingest(ctx, &rag.IngestRequest{
    KnowledgeBaseID: "kb-001",
    Title:           "文档标题",
    Content:         []byte("文档内容..."),
    Filename:        "doc.txt",
})

// 查询
response, err := engine.Query(ctx, &rag.QueryRequest{
    KnowledgeBaseID: "kb-001",
    Query:           "问题?",
    TopK:            5,
})
```

### 流式响应

```go
stream, result, err := engine.QueryStream(ctx, &rag.QueryRequest{
    KnowledgeBaseID: "kb-001",
    Query:           "问题?",
})

for chunk := range stream {
    fmt.Print(chunk.Content)
}
```

## 配置

### 环境变量

```bash
RAG_EMBEDDING_MODEL=text-embedding-3-small
RAG_EMBEDDING_DIMENSIONS=1536
RAG_CHUNK_SIZE=1000
RAG_CHUNK_OVERLAP=200
RAG_TOP_K=10
RAG_SIMILARITY_THRESHOLD=0.7
RAG_USE_HYBRID_SEARCH=true
RAG_DEFAULT_MODEL=gpt-4
RAG_DEFAULT_TEMPERATURE=0.7
RAG_ENABLE_METRICS=true
RAG_ENABLE_CACHE=true
```

### 配置文件

```go
loader := rag.NewConfigLoader()
loader.LoadFromFile("rag-config.json")
loader.LoadFromEnv()
config := loader.GetConfig()
```

## 性能监控

自动收集指标：
- `query_duration` - 查询耗时
- `retrieval_duration` - 检索耗时
- `generation_duration` - 生成耗时
- `ingest_duration` - 摄取耗时
- `chunks_created` - 创建分块数
- `chunks_retrieved` - 检索分块数

```go
stats := engine.GetStats()
fmt.Printf("平均查询耗时: %.2fms\n", stats.AverageQueryTime)
```

## 目录结构

```
rag/
├── engine.go              # 核心RAG引擎
├── config.go              # 配置管理
├── metrics.go             # 性能监控
├── stream.go              # 流式支持
├── rag_test.go            # 单元测试
├── example_test.go        # 使用示例
├── README.md              # 完整文档
├── types/
│   └── rag.go             # 类型定义
├── ingestion/
│   ├── parser.go          # 文档解析
│   └── parsers/           # 格式解析器
│       ├── pdf.go
│       ├── word.go
│       └── html.go
├── embed/
│   └── embedder.go        # 嵌入生成
├── retrieval/
│   └── vector.go          # 向量检索
├── generation/
│   └── generator.go       # 答案生成
├── service/
│   └── service.go         # 业务服务
├── api/
│   └── handler.go         # HTTP接口
└── pipeline/
    └── pipeline.go        # 处理流程
```

## 接口定义

### VectorStore

```go
type VectorStore interface {
    Store(ctx context.Context, chunkID string, embedding []float32, metadata map[string]interface{}) error
    Search(ctx context.Context, queryVector []float32, topK int, filters map[string]interface{}) ([]*SearchResult, error)
    Delete(ctx context.Context, chunkID string) error
    DeleteByDocument(ctx context.Context, docID string) error
    Close() error
}
```

### LLMProvider

```go
type LLMProvider interface {
    Complete(ctx context.Context, messages []Message, config *GenerationConfig) (*CompletionResponse, error)
    CompleteStream(ctx context.Context, messages []Message, config *GenerationConfig) (<-chan StreamChunk, error)
}
```

## 依赖

- Go 1.23+
- PostgreSQL 15+ (可选)
- Redis 7+ (可选)
- 向量数据库 (Qdrant/PGVector/Milvus)

## 参考

- [R2R](https://github.com/SciPhi-AI/R2R) - RAG引擎架构参考
- [LangChain](https://github.com/langchain-ai/langchain) - 链式调用模式
- [LlamaIndex](https://github.com/run-llama/llama_index) - 数据索引

---

**维护者**: GAAS Platform Team  
**许可证**: MIT
