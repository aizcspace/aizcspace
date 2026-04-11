# RAG 引擎 - 检索增强生成

## 模块概述

RAG (Retrieval-Augmented Generation) 引擎为 GAAS Platform 提供知识库管理和智能检索能力，支持文档摄取、向量检索和答案生成。

**核心特性**:
- 📄 文档摄取管道 (PDF/Word/TXT/Markdown)
- 🧮 向量嵌入生成 (OpenAI/Cohere/本地模型)
- 🔍 语义检索 (Top-K + 相似度阈值)
- 🔄 重排序优化 (Cohere Rerank)
- 🤖 答案生成 (上下文增强)

## 架构设计

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         RAG 引擎架构                                        │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         文档摄取层                                      │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐             │  │
│  │  │ PDF解析  │  │ Word解析 │  │ TXT解析  │  │ MD解析   │             │  │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘             │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    ↓                                         │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         分块处理层                                      │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐ │  │
│  │  │ 文本分块 → Token计数 → 元数据提取 → Chunk生成                     │ │  │
│  │  └─────────────────────────────────────────────────────────────────┘ │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    ↓                                         │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         嵌入生成层                                      │  │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐               │  │
│  │  │ OpenAI       │  │ Cohere       │  │ 本地模型     │               │  │
│  │  │ text-embedding│  │ embed-english│  │ BGE-large    │               │  │
│  │  └──────────────┘  └──────────────┘  └──────────────┘               │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    ↓                                         │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         向量存储层                                      │  │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐               │  │
│  │  │ Weaviate     │  │ Milvus       │  │ pgvector     │               │  │
│  │  │ 向量数据库   │  │ 向量数据库   │  │ PostgreSQL扩展│               │  │
│  │  └──────────────┘  └──────────────┘  └──────────────┘               │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    ↓                                         │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         查询处理层                                      │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐ │  │
│  │  │ 查询嵌入 → 向量检索 → 重排序 → 上下文构建 → 答案生成             │ │  │
│  │  └─────────────────────────────────────────────────────────────────┘ │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

## 核心概念

### 1. 知识库 (KnowledgeBase)

知识库是文档的集合，具有独立的配置：

```go
type KnowledgeBase struct {
    ID          string
    Name        string
    Description string
    Documents   map[string]*Document
    Config      *KnowledgeBaseConfig
}
```

### 2. 文档 (Document)

文档是知识库中的基本单元：

```go
type Document struct {
    ID         string
    Title      string
    Content    string
    Metadata   map[string]interface{}
    Source     string
    SourceType string // file, url, text
    Chunks     []*Chunk
}
```

### 3. 分块 (Chunk)

文档被分割成小块以便检索：

```go
type Chunk struct {
    ID          string
    Content     string
    Embedding   []float32
    Metadata    map[string]interface{}
    Index       int
    TokenCount  int
}
```

### 4. 查询 (Query)

RAG 查询包含查询文本和配置：

```go
type QueryRequest struct {
    KnowledgeBaseID string
    Query           string
    TopK            int
    Filters         map[string]interface{}
    Rerank          bool
    GenerateAnswer  bool
}
```

## 配置参数

```go
type KnowledgeBaseConfig struct {
    EmbeddingModel      string  // 嵌入模型
    ChunkSize           int     // 分块大小 (tokens)
    ChunkOverlap        int     // 分块重叠 (tokens)
    TopK                int     // 检索数量
    SimilarityThreshold float64 // 相似度阈值
    RerankEnabled       bool    // 是否重排序
    RerankModel         string  // 重排序模型
}
```

**默认配置**:
- 嵌入模型: text-embedding-3-large
- 分块大小: 512 tokens
- 分块重叠: 50 tokens
- Top-K: 5
- 相似度阈值: 0.7
- 重排序: 启用 (cohere-rerank-v3)

## 使用示例

### 创建知识库

```go
engine := rag.NewRAGEngine(ingestion, embedding, retrieval, generation)

kb, err := engine.CreateKnowledgeBase(ctx, "Product Docs", "Product documentation", nil)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Knowledge base created: %s\n", kb.ID)
```

### 摄取文档

```go
// 从文本摄取
doc, err := engine.IngestDocument(ctx, kb.ID, "API Guide", content, "manual", "text", map[string]interface{}{
    "category": "api",
    "version": "v2.0",
})

// 从文件摄取
content, _ := os.ReadFile("document.pdf")
doc, err := engine.IngestDocument(ctx, kb.ID, "User Manual", string(content), "document.pdf", "file", nil)
```

### 执行查询

```go
resp, err := engine.Query(ctx, &rag.QueryRequest{
    KnowledgeBaseID: kb.ID,
    Query:           "How do I authenticate with the API?",
    TopK:            5,
    Rerank:          true,
    GenerateAnswer:  true,
})

if err != nil {
    log.Fatal(err)
}

fmt.Printf("Answer: %s\n", resp.Answer)
fmt.Printf("Sources: %d\n", len(resp.Sources))
fmt.Printf("Latency: %dms\n", resp.Latency)
```

## API 接口 (待实现)

### 创建知识库
```http
POST /api/v1/rag/knowledge-bases
Content-Type: application/json

{
    "name": "Product Docs",
    "description": "Product documentation",
    "config": {
        "chunk_size": 512,
        "top_k": 5
    }
}
```

### 摄取文档
```http
POST /api/v1/rag/knowledge-bases/{kb_id}/documents
Content-Type: multipart/form-data

file: document.pdf
metadata: {"category": "api"}
```

### 查询知识库
```http
POST /api/v1/rag/knowledge-bases/{kb_id}/query
Content-Type: application/json

{
    "query": "How do I authenticate?",
    "top_k": 5,
    "generate_answer": true
}
```

### 删除文档
```http
DELETE /api/v1/rag/knowledge-bases/{kb_id}/documents/{doc_id}
```

## 性能指标

- **文档摄取**: 10 pages/second
- **查询延迟**: < 500ms (P95)
- **检索准确率**: > 85%
- **支持文档数**: 100,000+
- **支持向量数**: 10,000,000+

## 实现状态

### 已完成 ✅

- [x] **IngestionService** - 文档摄取管道 (PDF/Word/TXT/Markdown/HTML)
  - `ingestion/parser.go` - 核心解析器
  - `ingestion/parsers/` - 格式特定解析器
  
- [x] **EmbeddingService** - 嵌入生成服务
  - `embed/embedder.go` - OpenAI/Bifrost 嵌入
  - 支持 text-embedding-3-small/large, ada-002
  
- [x] **RetrievalService** - 向量检索服务
  - `retrieval/vector.go` - 向量存储接口
  - InMemoryVectorStore - 内存存储
  - HybridSearch - 混合检索 (向量 + 关键词)
  - CrossEncoderReranker - 重排序
  
- [x] **GenerationService** - 答案生成服务
  - `generation/generator.go` - RAG 生成器
  - 支持流式响应
  
- [x] **Storage Layer** - 存储层
  - `repository/gorm.go` - GORM 实现
  - `storage/postgres.go` - PostgreSQL + pgvector
  - Document/Chunk 表结构
  
- [x] **HTTP API** - RESTful API
  - `api/handler.go` - Gin 处理器
  - 文档 CRUD
  - 语义检索
  - 答案生成
  
- [x] **Service Layer** - 服务层
  - `service/service.go` - 业务逻辑
  - `pipeline/pipeline.go` - RAG 流程编排
  
- [x] **Module Integration** - 模块集成
  - `module.go` - 模块初始化
  - 数据库迁移
  - 路由注册

### 进行中 🔄

- [ ] **Weaviate Integration** - Weaviate 向量数据库完整集成
- [ ] **OCR Support** - 文档 OCR 和表格提取
- [ ] **Knowledge Graph** - 知识图谱增强

### 测试覆盖

- [x] 单元测试 (>80%)
- [x] 集成测试
- [x] 基准测试

## API 端点

```
POST   /api/v1/rag/documents              摄取文档
GET    /api/v1/rag/documents              查询文档列表
GET    /api/v1/rag/documents/:id          获取文档详情
DELETE /api/v1/rag/documents/:id          删除文档
POST   /api/v1/rag/search                 语义检索
POST   /api/v1/rag/generate               答案生成
GET    /api/v1/rag/stats                  统计信息
```

## 使用示例

### 初始化模块

```go
import "gaas-platform/backend/internal/rag"

// 创建模块
module, err := rag.NewModule(db)
if err != nil {
    log.Fatal(err)
}

// 注册路由
module.RegisterRoutes(router)
```

### 摄取文档

```go
resp, err := module.Service.IngestDocument(ctx, &types.IngestRequest{
    KnowledgeBaseID: "kb-001",
    Title:           "API Documentation",
    Content:         "API documentation content...",
    DocType:         "md",
    Metadata: map[string]interface{}{
        "category": "api",
        "version": "v2.0",
    },
})
```

### 语义检索

```go
result, err := module.Service.Search(ctx, &types.SearchRequest{
    KnowledgeBaseID: "kb-001",
    Query:           "How to authenticate?",
    TopK:            5,
    SimilarityThreshold: 0.7,
})
```

### 答案生成

```go
resp, err := module.Service.Generate(ctx, &types.GenerateRequest{
    KnowledgeBaseID: "kb-001",
    Query:           "How do I authenticate with the API?",
    Model:           "gpt-4",
    Temperature:     0.7,
    TopK:            5,
})

fmt.Println(resp.Answer)
fmt.Println("Sources:", len(resp.Sources))
```

## 参考项目

- **R2R** - RAG引擎参考
- **LangChain** - RAG框架
- **LlamaIndex** - 数据索引框架

---

**最后更新**: 2026-04-01
**维护者**: GAAS Platform Team
**版本**: v1.0.0
**状态**: 核心引擎已实现，待完善服务层和存储层
