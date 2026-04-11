# ModelCache - AI 模型缓存优化

## 📋 模块职责

ModelCache 模块负责 AI 模型调用的智能缓存优化，通过多层缓存架构、语义相似匹配、提示词压缩等技术，显著降低 Token 消耗和 API 成本，提升响应速度。

**核心价值**:
1. 多层缓存架构（L1 内存 + L2 Redis + L3 语义）
2. 语义相似缓存（向量嵌入 + 相似度匹配）
3. 提示词压缩（移除冗余 + LLM 压缩）
4. 流式响应缓存（SSE 流式回放）
5. 预期效果：降低 40-70% 成本，提升 90% 响应速度

## 核心架构

```
┌─────────────────────────────────────────────────────────────┐
│                    多层缓存架构                              │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  用户请求 → 缓存查询 → 命中返回 / 未命中调用 → 缓存存储   │
│      ↓          ↓           ↓                    ↓          │
│  提示词    L1/L2/L3    模型调用              更新缓存       │
│                                                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │         三层缓存查询流程                              │  │
│  ├──────────────────────────────────────────────────────┤  │
│  │ 1. L1 内存缓存查询（精确匹配）                        │  │
│  │    命中 → 毫秒级返回                                  │  │
│  │ 2. L2 Redis 缓存查询（精确匹配）                      │  │
│  │    命中 → 秒级返回                                    │  │
│  │ 3. L3 语义缓存查询（相似度匹配）                      │  │
│  │    相似度 >= 阈值 → 返回相似结果                      │  │
│  │ 4. 未命中 → 调用模型 API                             │  │
│  │    存储到 L1/L2/L3 缓存                               │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## 目录结构

```
modelcache/
├── cache/                  # 缓存层
│   ├── l1_memory.go       # L1 内存缓存
│   ├── l2_redis.go        # L2 Redis 缓存
│   ├── l3_semantic.go     # L3 语义缓存
│   └── manager.go         # 缓存管理器
├── compression/            # 提示词压缩
│   ├── whitespace.go      # 空白压缩
│   ├── abbreviation.go    # 缩写压缩
│   ├── llm_compress.go    # LLM 语义压缩
│   └── compressor.go      # 压缩管理器
├── embedding/              # 向量嵌入
│   ├── bge.go             # BGE 模型
│   ├── openai.go          # OpenAI Ada
│   └── embedder.go        # 嵌入管理器
├── similarity/             # 相似度计算
│   ├── cosine.go          # 余弦相似度
│   ├── euclidean.go       # 欧氏距离
│   └── matcher.go         # 匹配器
├── streaming/              # 流式缓存
│   ├── chunk.go           # 分块存储
│   ├── replay.go          # 流式回放
│   └── handler.go         # 流式处理器
└── metrics/                # 指标统计
    ├── collector.go       # 指标收集
    ├── analyzer.go        # 效果分析
    └── reporter.go        # 报表生成
```

## 核心功能

### 1. 多层缓存架构

```go
// 缓存管理器
type CacheManager struct {
    l1Cache      *L1MemoryCache
    l2Cache      *L2RedisCache
    l3Cache      *L3SemanticCache
    compressor   *Compressor
    embedder     *Embedder
    metrics      *MetricsCollector
}

// 缓存配置
type CacheConfig struct {
    // L1 配置
    L1MaxSize       int           `json:"l1_max_size"`        // 最大条目数
    L1TTL           time.Duration `json:"l1_ttl"`             // 过期时间
    
    // L2 配置
    L2Prefix        string        `json:"l2_prefix"`          // Redis 前缀
    L2TTL           time.Duration `json:"l2_ttl"`             // 过期时间
    
    // L3 配置
    L3Threshold     float64       `json:"l3_threshold"`       // 相似度阈值 (0.95)
    L3MaxResults    int           `json:"l3_max_results"`     // 最大返回数
    
    // 压缩配置
    EnableCompress  bool          `json:"enable_compress"`    // 启用压缩
    CompressMethod  string        `json:"compress_method"`    // 压缩方法
    
    // 嵌入配置
    EmbedModel      string        `json:"embed_model"`        // 嵌入模型
    EmbedDimension  int           `json:"embed_dimension"`    // 向量维度
}

// 缓存查询
func (m *CacheManager) Get(
    ctx context.Context,
    prompt string,
    options *CacheOptions,
) (*CacheResult, error) {
    // 1. 生成缓存键
    key := m.generateKey(prompt, options)
    
    // 2. L1 内存缓存查询
    if result, found := m.l1Cache.Get(key); found {
        m.metrics.RecordHit("L1")
        return result, nil
    }
    
    // 3. L2 Redis 缓存查询
    if result, err := m.l2Cache.Get(ctx, key); err == nil {
        m.metrics.RecordHit("L2")
        // 回填 L1
        m.l1Cache.Set(key, result)
        return result, nil
    }
    
    // 4. L3 语义缓存查询
    if options.EnableSemantic {
        // 生成向量嵌入
        embedding, err := m.embedder.Embed(ctx, prompt)
        if err != nil {
            return nil, err
        }
        
        // 相似度搜索
        matches, err := m.l3Cache.Search(ctx, embedding, options.SimilarityThreshold)
        if err != nil {
            return nil, err
        }
        
        // 检查最佳匹配
        if len(matches) > 0 && matches[0].Score >= options.SimilarityThreshold {
            m.metrics.RecordHit("L3")
            result := matches[0].Result
            
            // 回填 L1 和 L2
            m.l1Cache.Set(key, result)
            m.l2Cache.Set(ctx, key, result)
            
            return result, nil
        }
    }
    
    // 5. 缓存未命中
    m.metrics.RecordMiss()
    return nil, ErrCacheMiss
}

// 缓存存储
func (m *CacheManager) Set(
    ctx context.Context,
    prompt string,
    result *CacheResult,
    options *CacheOptions,
) error {
    // 1. 生成缓存键
    key := m.generateKey(prompt, options)
    
    // 2. 存储到 L1
    m.l1Cache.Set(key, result)
    
    // 3. 存储到 L2
    if err := m.l2Cache.Set(ctx, key, result); err != nil {
        return err
    }
    
    // 4. 存储到 L3（语义缓存）
    if options.EnableSemantic {
        // 生成向量嵌入
        embedding, err := m.embedder.Embed(ctx, prompt)
        if err != nil {
            return err
        }
        
        // 存储向量和结果
        if err := m.l3Cache.Store(ctx, embedding, result); err != nil {
            return err
        }
    }
    
    return nil
}
```

### 2. L1 内存缓存

```go
// L1 内存缓存（LRU）
type L1MemoryCache struct {
    cache    *lru.Cache
    maxSize  int
    ttl      time.Duration
    mu       sync.RWMutex
}

// 缓存条目
type CacheEntry struct {
    Key       string        `json:"key"`
    Value     *CacheResult  `json:"value"`
    ExpiresAt time.Time     `json:"expires_at"`
}

// 获取缓存
func (c *L1MemoryCache) Get(key string) (*CacheResult, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    // 从 LRU 获取
    value, found := c.cache.Get(key)
    if !found {
        return nil, false
    }
    
    entry := value.(*CacheEntry)
    
    // 检查是否过期
    if time.Now().After(entry.ExpiresAt) {
        c.cache.Remove(key)
        return nil, false
    }
    
    return entry.Value, true
}

// 设置缓存
func (c *L1MemoryCache) Set(key string, result *CacheResult) {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    entry := &CacheEntry{
        Key:       key,
        Value:     result,
        ExpiresAt: time.Now().Add(c.ttl),
    }
    
    c.cache.Add(key, entry)
}
```

### 3. L2 Redis 缓存

```go
// L2 Redis 缓存
type L2RedisCache struct {
    client *redis.Client
    prefix string
    ttl    time.Duration
}

// 获取缓存
func (c *L2RedisCache) Get(ctx context.Context, key string) (*CacheResult, error) {
    fullKey := c.prefix + key
    
    // 从 Redis 获取
    data, err := c.client.Get(ctx, fullKey).Bytes()
    if err != nil {
        if err == redis.Nil {
            return nil, ErrCacheMiss
        }
        return nil, err
    }
    
    // 反序列化
    var result CacheResult
    if err := json.Unmarshal(data, &result); err != nil {
        return nil, err
    }
    
    return &result, nil
}

// 设置缓存
func (c *L2RedisCache) Set(ctx context.Context, key string, result *CacheResult) error {
    fullKey := c.prefix + key
    
    // 序列化
    data, err := json.Marshal(result)
    if err != nil {
        return err
    }
    
    // 存储到 Redis
    return c.client.Set(ctx, fullKey, data, c.ttl).Err()
}
```

### 4. L3 语义缓存

```go
// L3 语义缓存（向量数据库）
type L3SemanticCache struct {
    vectorDB    *weaviate.Client
    collection  string
    embedder    *Embedder
}

// 语义匹配结果
type SemanticMatch struct {
    ID          string        `json:"id"`
    Score       float64       `json:"score"`        // 相似度分数
    Prompt      string        `json:"prompt"`       // 原始提示词
    Result      *CacheResult  `json:"result"`       // 缓存结果
}

// 相似度搜索
func (c *L3SemanticCache) Search(
    ctx context.Context,
    embedding []float32,
    threshold float64,
) ([]*SemanticMatch, error) {
    // 向量搜索
    results, err := c.vectorDB.Query(ctx, &weaviate.QueryRequest{
        Collection: c.collection,
        Vector:     embedding,
        Limit:      10,
        MinScore:   threshold,
    })
    if err != nil {
        return nil, err
    }
    
    // 转换结果
    matches := make([]*SemanticMatch, 0, len(results))
    for _, r := range results {
        match := &SemanticMatch{
            ID:     r.ID,
            Score:  r.Score,
            Prompt: r.Properties["prompt"].(string),
        }
        
        // 反序列化缓存结果
        resultData := r.Properties["result"].(string)
        if err := json.Unmarshal([]byte(resultData), &match.Result); err != nil {
            continue
        }
        
        matches = append(matches, match)
    }
    
    return matches, nil
}

// 存储向量和结果
func (c *L3SemanticCache) Store(
    ctx context.Context,
    embedding []float32,
    result *CacheResult,
) error {
    // 序列化结果
    resultData, err := json.Marshal(result)
    if err != nil {
        return err
    }
    
    // 存储到向量数据库
    return c.vectorDB.Insert(ctx, &weaviate.InsertRequest{
        Collection: c.collection,
        Vector:     embedding,
        Properties: map[string]interface{}{
            "prompt": result.Prompt,
            "result": string(resultData),
        },
    })
}
```

### 5. 提示词压缩

```go
// 压缩管理器
type Compressor struct {
    whitespace   *WhitespaceCompressor
    abbreviation *AbbreviationCompressor
    llm          *LLMCompressor
}

// 压缩提示词
func (c *Compressor) Compress(
    ctx context.Context,
    prompt string,
    method string,
) (string, error) {
    switch method {
    case "whitespace":
        return c.whitespace.Compress(prompt), nil
    case "abbreviation":
        return c.abbreviation.Compress(prompt), nil
    case "llm":
        return c.llm.Compress(ctx, prompt)
    case "all":
        // 依次应用所有压缩方法
        compressed := prompt
        compressed = c.whitespace.Compress(compressed)
        compressed = c.abbreviation.Compress(compressed)
        compressed, err := c.llm.Compress(ctx, compressed)
        return compressed, err
    default:
        return prompt, nil
    }
}

// 空白压缩
type WhitespaceCompressor struct{}

func (c *WhitespaceCompressor) Compress(prompt string) string {
    // 移除多余空白
    prompt = strings.TrimSpace(prompt)
    prompt = regexp.MustCompile(`\s+`).ReplaceAllString(prompt, " ")
    
    // 移除多余换行
    prompt = regexp.MustCompile(`\n{3,}`).ReplaceAllString(prompt, "\n\n")
    
    return prompt
}

// 缩写压缩
type AbbreviationCompressor struct {
    dict map[string]string
}

func (c *AbbreviationCompressor) Compress(prompt string) string {
    // 常见短语缩写
    for long, short := range c.dict {
        prompt = strings.ReplaceAll(prompt, long, short)
    }
    return prompt
}

// LLM 语义压缩
type LLMCompressor struct {
    llm LLMClient
}

func (c *LLMCompressor) Compress(ctx context.Context, prompt string) (string, error) {
    // 使用 LLM 压缩提示词，保留关键信息
    compressPrompt := fmt.Sprintf(`
请压缩以下提示词，保留所有关键信息，但使用更简洁的表达：

原始提示词：
%s

压缩后的提示词：
`, prompt)
    
    response, err := c.llm.Complete(ctx, compressPrompt)
    if err != nil {
        return "", err
    }
    
    return response, nil
}
```

### 6. 流式响应缓存

```go
// 流式缓存处理器
type StreamingHandler struct {
    cache   *CacheManager
    chunker *ChunkStorage
}

// 流式响应分块
type StreamChunk struct {
    Index     int       `json:"index"`
    Content   string    `json:"content"`
    Timestamp time.Time `json:"timestamp"`
}

// 缓存流式响应
func (h *StreamingHandler) CacheStream(
    ctx context.Context,
    prompt string,
    stream <-chan string,
) (<-chan string, error) {
    // 创建输出通道
    output := make(chan string)
    
    go func() {
        defer close(output)
        
        chunks := make([]*StreamChunk, 0)
        index := 0
        
        // 读取流式响应
        for content := range stream {
            // 转发给用户
            output <- content
            
            // 存储分块
            chunk := &StreamChunk{
                Index:     index,
                Content:   content,
                Timestamp: time.Now(),
            }
            chunks = append(chunks, chunk)
            index++
        }
        
        // 存储完整响应到缓存
        result := &CacheResult{
            Prompt:  prompt,
            Content: h.joinChunks(chunks),
            Chunks:  chunks,
        }
        
        h.cache.Set(ctx, prompt, result, &CacheOptions{
            EnableSemantic: true,
        })
    }()
    
    return output, nil
}

// 回放流式响应
func (h *StreamingHandler) ReplayStream(
    ctx context.Context,
    result *CacheResult,
) <-chan string {
    output := make(chan string)
    
    go func() {
        defer close(output)
        
        // 模拟流式延迟
        for _, chunk := range result.Chunks {
            select {
            case <-ctx.Done():
                return
            case output <- chunk.Content:
                // 模拟原始延迟
                time.Sleep(10 * time.Millisecond)
            }
        }
    }()
    
    return output
}
```

### 7. 效果统计和分析

```go
// 指标收集器
type MetricsCollector struct {
    hits       map[string]int64  // 命中次数
    misses     int64             // 未命中次数
    tokensSaved int64            // 节省的 Token 数
    costSaved  float64           // 节省的成本
    mu         sync.RWMutex
}

// 记录命中
func (m *MetricsCollector) RecordHit(layer string) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.hits[layer]++
}

// 记录未命中
func (m *MetricsCollector) RecordMiss() {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.misses++
}

// 记录节省
func (m *MetricsCollector) RecordSavings(tokens int64, cost float64) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.tokensSaved += tokens
    m.costSaved += cost
}

// 生成报表
func (m *MetricsCollector) GenerateReport() *CacheReport {
    m.mu.RLock()
    defer m.mu.RUnlock()
    
    totalRequests := m.misses
    for _, hits := range m.hits {
        totalRequests += hits
    }
    
    hitRate := 0.0
    if totalRequests > 0 {
        totalHits := int64(0)
        for _, hits := range m.hits {
            totalHits += hits
        }
        hitRate = float64(totalHits) / float64(totalRequests)
    }
    
    return &CacheReport{
        TotalRequests: totalRequests,
        L1Hits:        m.hits["L1"],
        L2Hits:        m.hits["L2"],
        L3Hits:        m.hits["L3"],
        Misses:        m.misses,
        HitRate:       hitRate,
        TokensSaved:   m.tokensSaved,
        CostSaved:     m.costSaved,
    }
}
```

## API 端点

```
# 缓存管理
GET    /v2/miner/cache/stats              # 获取缓存统计
POST   /v2/miner/cache/clear              # 清空缓存
GET    /v2/miner/cache/report             # 获取效果报表

# 缓存配置
GET    /v2/miner/cache/config             # 获取缓存配置
PUT    /v2/miner/cache/config             # 更新缓存配置

# 压缩测试
POST   /v2/miner/cache/compress/test      # 测试压缩效果
```

## 开发要点

1. **多层缓存** - L1 内存、L2 Redis、L3 语义，逐层查询
2. **语义匹配** - 向量嵌入 + 相似度计算，智能匹配
3. **提示词压缩** - 空白、缩写、LLM 压缩，降低 Token
4. **流式缓存** - 分块存储、流式回放，支持 SSE
5. **效果统计** - 命中率、节省量、成本分析

## 预期效果

| 指标 | 优化前 | 优化后 | 提升 |
|------|--------|--------|------|
| 响应时间 | 2000ms | 200ms | 90% ↓ |
| Token 消耗 | 100% | 30-60% | 40-70% ↓ |
| API 成本 | $100/天 | $30-60/天 | 40-70% ↓ |
| 命中率 | 0% | 60-80% | - |

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-01-24
**版本**: v1.0.0
