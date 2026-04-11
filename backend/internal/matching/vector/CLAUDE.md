# Matching Engine - 向量检索模块

> 版本: v1.0 | 更新: 2026-03-28

## 模块职责

向量检索模块负责商品的向量化存储和语义搜索。

## 技术方案

```
pgvector (PostgreSQL内置)
├── 表: product_vectors
├── 索引: HNSW / IVF
└── 维度: 1536 (text-embedding-3-small)
```

## 核心实现

```go
// vector/postgres.go
type PostgresVectorStore struct {
    db *pgxpool.Pool
}

// 存储向量
func (s *PostgresVectorStore) UpsertVector(ctx context.Context, productID string, embedding []float32) error {
    sql := `
        INSERT INTO product_vectors (product_id, embedding, updated_at)
        VALUES ($1, $2, NOW())
        ON CONFLICT (product_id) DO UPDATE SET
            embedding = $2,
            updated_at = NOW()
    `
    _, err := s.db.Exec(ctx, sql, productID, embedding)
    return err
}

// 搜索向量
func (s *PostgresVectorStore) Search(ctx context.Context, queryEmbedding []float32, limit int) ([]ProductScore, error) {
    sql := `
        SELECT 
            pv.product_id,
            1 - (pv.embedding <=> $1) as similarity,
            p.name,
            p.category,
            p.price
        FROM product_vectors pv
        JOIN unified_products p ON p.id = pv.product_id
        WHERE p.status = 'active'
        ORDER BY pv.embedding <=> $1
        LIMIT $2
    `
    
    rows, err := s.db.Query(ctx, sql, queryEmbedding, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var results []ProductScore
    for rows.Next() {
        var ps ProductScore
        if err := rows.Scan(&ps.ProductID, &ps.Similarity, &ps.Name, &ps.Category, &ps.Price); err != nil {
            return nil, err
        }
        results = append(results, ps)
    }
    return results, nil
}

// 混合搜索 (向量 + 过滤)
func (s *PostgresVectorStore) HybridSearch(ctx context.Context, req *HybridSearchRequest) ([]ProductScore, error) {
    sql := `
        SELECT 
            pv.product_id,
            1 - (pv.embedding <=> $1) as similarity,
            p.*
        FROM product_vectors pv
        JOIN unified_products p ON p.id = pv.product_id
        WHERE p.status = 'active'
        AND ($2::text IS NULL OR p.category_l1 = $2)
        AND ($3::int IS NULL OR p.price BETWEEN $3 AND $4)
        ORDER BY pv.embedding <=> $1
        LIMIT $5
    `
    
    rows, err := s.db.Query(ctx, sql, 
        req.Embedding, 
        req.Category,
        req.MinPrice, req.MaxPrice,
        req.Limit,
    )
    // ...
}
```

## 索引配置

```sql
-- 创建HNSW索引 (推荐，高召回率)
CREATE INDEX idx_product_vectors_hnsw 
ON product_vectors 
USING hnsw (embedding vector_cosine_ops);

-- 或创建IVF-FLAT索引 (适合大规模数据)
CREATE INDEX idx_product_vectors_ivf 
ON product_vectors 
USING ivfflat (embedding vector_cosine_ops);

-- 设置HNSW参数
CREATE INDEX idx_product_vectors_hnsw_tuned
ON product_vectors 
USING hnsw (embedding vector_cosine_ops)
WITH (m = 16, ef_construction = 64);
```

## Embedding服务

```go
// vector/embedder.go
type Embedder struct {
    client AIEmbedder
}

func NewEmbedder() *Embedder {
    return &Embedder{
        client: openai.NewEmbedder("text-embedding-3-small"),
    }
}

// 商品文本向量化
func (e *Embedder) EmbedProduct(ctx context.Context, p *Product) ([]float32, error) {
    text := e.buildProductText(p)
    return e.client.Embed(ctx, text)
}

func (e *Embedder) buildProductText(p *Product) string {
    var parts []string
    parts = append(parts, p.Name)
    parts = append(parts, p.Description)
    parts = append(parts, strings.Join(p.Tags, " "))
    parts = append(parts, p.Category)
    if p.Summary != "" {
        parts = append(parts, p.Summary)
    }
    return strings.Join(parts, " ")
}

// 查询向量化
func (e *Embedder) EmbedQuery(ctx context.Context, query string) ([]float32, error) {
    return e.client.Embed(ctx, query)
}
```

## 性能指标

| 指标 | 值 |
|------|-----|
| 召回率 | >95% |
| QPS | 1000+ |
| 延迟P99 | <50ms |
| 存储 (1M商品) | ~6GB |
