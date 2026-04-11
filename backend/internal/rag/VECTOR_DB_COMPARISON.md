# 向量数据库选型对比 - PGVECTOR vs Weaviate

## 📊 技术对比

### PGVECTOR (PostgreSQL Extension)

**优势**:
- ✅ **统一数据库**: 关系数据和向量数据在同一数据库，减少系统复杂度
- ✅ **事务支持**: 完整的 ACID 事务保证，向量和元数据更新原子性
- ✅ **SQL 查询**: 可以用 SQL JOIN 向量搜索和业务数据
- ✅ **运维成本低**: 不需要额外部署和维护向量数据库
- ✅ **数据一致性**: 避免跨数据库同步问题
- ✅ **成本低**: 使用现有 PostgreSQL 基础设施

**劣势**:
- ❌ **性能瓶颈**: 大规模向量搜索性能不如专用向量数据库
- ❌ **扩展性差**: 垂直扩展为主，水平扩展困难
- ❌ **功能有限**: 缺少高级 RAG 功能（重排序、混合搜索、图检索）
- ❌ **索引类型少**: 仅支持 IVFFlat 和 HNSW，优化选项有限
- ❌ **内存占用**: 向量索引占用大量内存，影响其他查询

**性能指标**:
```
向量维度: 1536 (OpenAI Ada)
数据量: 100万条
查询延迟 (P95): 200-500ms
吞吐量: 100-200 QPS
内存占用: 10-20GB (索引)
```

### Weaviate (专用向量数据库)

**优势**:
- ✅ **高性能**: 专为向量搜索优化，查询延迟 < 50ms
- ✅ **水平扩展**: 支持分片和副本，轻松扩展到数十亿向量
- ✅ **混合搜索**: 内置 BM25 + 向量混合检索
- ✅ **多模态**: 支持文本、图片、音频向量
- ✅ **GraphQL API**: 现代化 API，易于集成
- ✅ **模块化**: 内置重排序、生成式搜索、分类等模块
- ✅ **多租户**: 原生支持多租户隔离

**劣势**:
- ❌ **额外部署**: 需要独立部署和运维
- ❌ **数据同步**: 需要同步 PostgreSQL 和 Weaviate 数据
- ❌ **学习成本**: 需要学习 GraphQL 和 Weaviate 特定概念
- ❌ **成本高**: 需要额外的计算和存储资源
- ❌ **事务弱**: 不支持跨数据库事务

**性能指标**:
```
向量维度: 1536 (OpenAI Ada)
数据量: 100万条
查询延迟 (P95): 20-50ms
吞吐量: 1000-5000 QPS
内存占用: 5-10GB (索引)
```

## 🎯 GAAS 平台推荐方案

### 推荐: **混合架构 - PGVECTOR + Weaviate**

**架构设计**:
```
┌─────────────────────────────────────────────────────────────┐
│                    GAAS Platform                             │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  PostgreSQL (PGVECTOR)          Weaviate                    │
│  ├── 用户数据                    ├── 知识库向量              │
│  ├── 工作空间元数据              ├── 文档向量                │
│  ├── 代码库元数据                ├── 代码向量                │
│  ├── 小规模向量 (<10万)          └── 大规模向量 (>10万)      │
│  └── 业务关联查询                                           │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

### 使用场景划分

#### 使用 PGVECTOR 的场景:
1. **用户个人代码片段搜索** (< 1万条)
   - 每个用户的代码片段数量有限
   - 需要与用户权限、工作空间关联查询
   - 实时性要求高，需要事务保证

2. **工作空间内部文档** (< 5万条)
   - 工作空间私有文档
   - 需要与工作空间成员权限联合查询
   - 数据量可控

3. **实时协作文档** (< 1万条)
   - 需要频繁更新
   - 需要与协作状态、版本控制联合查询
   - 强一致性要求

#### 使用 Weaviate 的场景:
1. **全局知识库** (> 100万条)
   - 平台级公共知识库
   - 技术文档、API 文档、教程
   - 高并发查询需求

2. **AI 模型市场搜索** (> 10万条)
   - 模型描述、使用案例向量化
   - 语义搜索模型
   - 需要混合搜索（关键词 + 语义）

3. **代码库全局搜索** (> 50万条)
   - 跨工作空间代码搜索
   - 代码相似度检测
   - 代码推荐系统

4. **多模态搜索**
   - 图片、音频、视频向量化
   - 跨模态检索

## 📋 实施方案

### 1. PostgreSQL PGVECTOR 配置

```sql
-- 安装 PGVECTOR 扩展
CREATE EXTENSION IF NOT EXISTS vector;

-- 用户代码片段表
CREATE TABLE user_code_snippets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    language VARCHAR(50),
    embedding vector(1536),  -- OpenAI Ada 3
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- 创建 HNSW 索引（高性能）
CREATE INDEX ON user_code_snippets
USING hnsw (embedding vector_cosine_ops)
WITH (m = 16, ef_construction = 64);

-- 工作空间文档表
CREATE TABLE workspace_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id),
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    doc_type VARCHAR(50),
    embedding vector(1536),
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX ON workspace_documents
USING hnsw (embedding vector_cosine_ops)
WITH (m = 16, ef_construction = 64);

-- 向量搜索函数
CREATE OR REPLACE FUNCTION search_user_code(
    p_user_id UUID,
    p_query_embedding vector(1536),
    p_limit INT DEFAULT 10
)
RETURNS TABLE (
    id UUID,
    title TEXT,
    content TEXT,
    similarity FLOAT
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        cs.id,
        cs.title,
        cs.content,
        1 - (cs.embedding <=> p_query_embedding) AS similarity
    FROM user_code_snippets cs
    WHERE cs.user_id = p_user_id
    ORDER BY cs.embedding <=> p_query_embedding
    LIMIT p_limit;
END;
$$ LANGUAGE plpgsql;
```

### 2. Weaviate Schema 配置

```go
// Weaviate Collection 定义
package rag

import (
    "github.com/weaviate/weaviate-go-client/v4/weaviate"
    "github.com/weaviate/weaviate/entities/models"
)

// 知识库 Collection
func CreateKnowledgeBaseSchema(client *weaviate.Client) error {
    schema := &models.Class{
        Class: "KnowledgeBase",
        Description: "全局知识库文档",
        Vectorizer: "none", // 使用自定义嵌入
        Properties: []*models.Property{
            {
                Name: "title",
                DataType: []string{"text"},
                Description: "文档标题",
            },
            {
                Name: "content",
                DataType: []string{"text"},
                Description: "文档内容",
            },
            {
                Name: "category",
                DataType: []string{"string"},
                Description: "文档分类",
            },
            {
                Name: "tags",
                DataType: []string{"string[]"},
                Description: "标签",
            },
            {
                Name: "source",
                DataType: []string{"string"},
                Description: "来源",
            },
            {
                Name: "created_at",
                DataType: []string{"date"},
                Description: "创建时间",
            },
        },
        VectorIndexConfig: map[string]interface{}{
            "distance": "cosine",
            "ef": 128,
            "efConstruction": 256,
            "maxConnections": 64,
        },
    }

    return client.Schema().ClassCreator().WithClass(schema).Do(context.Background())
}

// 代码库 Collection
func CreateCodeRepositorySchema(client *weaviate.Client) error {
    schema := &models.Class{
        Class: "CodeRepository",
        Description: "全局代码库",
        Vectorizer: "none",
        Properties: []*models.Property{
            {
                Name: "file_path",
                DataType: []string{"text"},
                Description: "文件路径",
            },
            {
                Name: "code",
                DataType: []string{"text"},
                Description: "代码内容",
            },
            {
                Name: "language",
                DataType: []string{"string"},
                Description: "编程语言",
            },
            {
                Name: "repository",
                DataType: []string{"string"},
                Description: "仓库名称",
            },
            {
                Name: "workspace_id",
                DataType: []string{"string"},
                Description: "工作空间 ID",
            },
            {
                Name: "is_public",
                DataType: []string{"boolean"},
                Description: "是否公开",
            },
        },
        VectorIndexConfig: map[string]interface{}{
            "distance": "cosine",
            "ef": 128,
            "efConstruction": 256,
            "maxConnections": 64,
        },
    }

    return client.Schema().ClassCreator().WithClass(schema).Do(context.Background())
}
```

### 3. 数据同步策略

```go
// 数据同步服务
package rag

import (
    "context"
    "time"
)

type SyncService struct {
    pgDB      *gorm.DB
    weaviate  *weaviate.Client
    embedder  Embedder
}

// 同步工作空间文档到 Weaviate（当文档数量超过阈值）
func (s *SyncService) SyncWorkspaceToWeaviate(
    ctx context.Context,
    workspaceID string,
) error {
    // 1. 检查文档数量
    var count int64
    if err := s.pgDB.Model(&WorkspaceDocument{}).
        Where("workspace_id = ?", workspaceID).
        Count(&count).Error; err != nil {
        return err
    }

    // 2. 如果超过 5 万条，迁移到 Weaviate
    if count > 50000 {
        var docs []WorkspaceDocument
        if err := s.pgDB.Where("workspace_id = ?", workspaceID).
            FindInBatches(&docs, 1000, func(tx *gorm.DB, batch int) error {
                return s.batchInsertToWeaviate(ctx, docs)
            }).Error; err != nil {
            return err
        }

        // 3. 删除 PostgreSQL 中的数据（保留元数据）
        return s.pgDB.Where("workspace_id = ?", workspaceID).
            Delete(&WorkspaceDocument{}).Error
    }

    return nil
}

// 批量插入到 Weaviate
func (s *SyncService) batchInsertToWeaviate(
    ctx context.Context,
    docs []WorkspaceDocument,
) error {
    objects := make([]*models.Object, len(docs))

    for i, doc := range docs {
        objects[i] = &models.Object{
            Class: "KnowledgeBase",
            Properties: map[string]interface{}{
                "title":      doc.Title,
                "content":    doc.Content,
                "category":   doc.DocType,
                "source":     "workspace",
                "created_at": doc.CreatedAt,
            },
            Vector: doc.Embedding,
        }
    }

    _, err := s.weaviate.Batch().ObjectsBatcher().
        WithObjects(objects...).
        Do(ctx)

    return err
}
```

## 🚀 部署步骤

### 1. PostgreSQL PGVECTOR 部署

```bash
# 安装 PGVECTOR 扩展
psql -U postgres -d gaas -c "CREATE EXTENSION IF NOT EXISTS vector;"

# 运行迁移脚本
cd backend
go run cmd/migrate/main.go up
```

### 2. Weaviate 部署

```bash
# 使用已有的部署脚本
./deploy-rag-stack.sh

# 创建 Schema
cd backend
go run cmd/tools/create-weaviate-schema.go
```

### 3. 配置数据同步

```yaml
# config/rag.yaml
rag:
  pgvector:
    enabled: true
    threshold: 50000  # 超过此数量迁移到 Weaviate

  weaviate:
    enabled: true
    url: http://weaviate.gaas.svc.cluster.local:8080

  sync:
    enabled: true
    interval: 1h  # 每小时检查一次
```

## 📊 性能对比测试

```go
// 性能测试
package rag_test

import (
    "testing"
    "time"
)

func BenchmarkPGVectorSearch(b *testing.B) {
    // 测试 PGVECTOR 搜索性能
    for i := 0; i < b.N; i++ {
        _, err := pgvectorClient.Search(ctx, queryEmbedding, 10)
        if err != nil {
            b.Fatal(err)
        }
    }
}

func BenchmarkWeaviateSearch(b *testing.B) {
    // 测试 Weaviate 搜索性能
    for i := 0; i < b.N; i++ {
        _, err := weaviateClient.Search(ctx, queryEmbedding, 10)
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

## 💡 最佳实践

1. **小规模数据用 PGVECTOR**: < 10万条向量
2. **大规模数据用 Weaviate**: > 10万条向量
3. **自动迁移**: 当数据量超过阈值自动迁移
4. **元数据保留**: PostgreSQL 保留所有元数据和关联关系
5. **缓存策略**: 热点查询结果缓存到 Redis
6. **监控告警**: 监控查询延迟和吞吐量

## 🎯 总结

**推荐方案**: 混合架构 - PGVECTOR + Weaviate

**理由**:
1. 充分利用现有 PostgreSQL 基础设施
2. 小规模数据无需额外部署
3. 大规模数据享受专用向量数据库性能
4. 灵活扩展，按需迁移
5. 成本可控，性能最优
