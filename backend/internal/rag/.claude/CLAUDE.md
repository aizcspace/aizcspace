# RAG 模块 - 检索增强生成

## 模块概述

RAG 模块提供检索增强生成功能，支持文档摄取、向量化、语义检索和重排序。为 AI 应用提供知识库支持，提升生成内容的准确性和相关性。

**核心特性**:
- 文档自动摄取
- 向量化和索引
- 语义检索
- 结果重排序
- 多模态支持

## 核心功能

### 1. 文档摄取
自动摄取和处理各类文档。

**技术实现**:
```go
type IngestService struct {
    vectorDB *qdrant.Client
    embedder *openai.Embedder
}

func (s *IngestService) IngestDocument(ctx context.Context, doc *Document) error {
    // 文档分块
    chunks := s.chunkDocument(doc)

    // 向量化
    vectors := make([][]float32, len(chunks))
    for i, chunk := range chunks {
        vec, err := s.embedder.Embed(chunk.Text)
        if err != nil {
            return err
        }
        vectors[i] = vec
    }

    // 存储到向量数据库
    return s.vectorDB.Upsert(doc.ID, chunks, vectors)
}
```

### 2. 语义检索
基于向量相似度的语义检索。

**技术实现**:
```go
func (s *RetrievalService) Search(ctx context.Context, query string, topK int) ([]*SearchResult, error) {
    // 查询向量化
    queryVec, err := s.embedder.Embed(query)
    if err != nil {
        return nil, err
    }

    // 向量检索
    results, err := s.vectorDB.Search(queryVec, topK)
    if err != nil {
        return nil, err
    }

    // 重排序
    return s.reranker.Rerank(query, results)
}
```

### 3. 文档管理
管理知识库中的文档。

### 4. 重排序
使用重排序模型提升检索质量。

### 5. 混合检索
结合关键词和语义检索。

## 技术架构

### 依赖模块
- domain: 文档模型
- common: 公共工具

### 被依赖模块
- aizc: AI 工作空间
- workspace: 开发工作空间

### 数据流
```
文档上传 → 分块 → 向量化 → 索引 → 检索 → 重排序 → 返回结果
```

## API 接口

### HTTP 接口
```
POST   /api/v1/rag/ingest              摄取文档
POST   /api/v1/rag/search              语义检索
GET    /api/v1/rag/documents           查询文档列表
DELETE /api/v1/rag/documents/:id      删除文档
```

### 内部接口
```go
type RAGService interface {
    IngestDocument(ctx context.Context, doc *Document) error
    Search(ctx context.Context, query string, topK int) ([]*SearchResult, error)
    DeleteDocument(ctx context.Context, docID string) error
}
```

## 配置说明

```yaml
rag:
  # 向量数据库配置
  vector_db:
    type: qdrant
    url: http://qdrant:6333
    collection: gaas_knowledge
  # 嵌入模型配置
  embedder:
    model: text-embedding-3-large
    dimensions: 1536
  # 检索配置
  retrieval:
    top_k: 10
    similarity_threshold: 0.7
  # 重排序配置
  reranker:
    enabled: true
    model: bge-reranker-large
```

## 部署要求

- 端口: 内部服务
- 副本数: 2
- 资源限制: CPU 2 核, 内存 4GB
- 向量数据库: Qdrant
- 存储: MinIO (文档存储)

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: 文档摄取、检索准确性
- 性能测试: 检索延迟 < 200ms
- 准确性测试: 检索相关性 > 85%

## 参考项目

- [references/r2r/](../../../references/r2r/) - RAG 引擎参考 ⭐
  - r2r/core/providers/embeddings/ - 嵌入模型实现
  - r2r/core/providers/vector_db/ - 向量数据库集成
  - r2r/core/pipelines/retrieval/ - 检索流程

## 相关文档

- [AIZC 模块](../aizc/.claude/CLAUDE.md)
- [工作空间模块](../workspace/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
