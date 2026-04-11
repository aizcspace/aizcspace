# Matching Engine - 撮合引擎

> 版本: v1.0 | 更新: 2026-03-28

---

## 🎯 模块定位

**核心定位**: 智能需求响应层 = 需求匹配 + 供给推荐 + 营销触发

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        撮合引擎核心价值                                    │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【从搜索到智能推荐】                                                    │
│                                                                          │
│  传统: 用户搜索 → 关键词匹配 → 排序展示                                 │
│                                                                          │
│  AI时代: 用户意图 → 向量匹配 → AI推理 → 个性化推荐                     │
│                                                                          │
│  【核心能力】                                                            │
│  ├── 🔍 语义搜索 (理解用户真实需求)                                    │
│  ├── 🎯 智能推荐 (跨店铺/跨平台)                                       │
│  ├── 🤝 供需匹配 (买家-卖家精准对接)                                   │
│  └── 📣 营销触发 (新品/爆品自动推广)                                   │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 🏗️ 技术方案选择

### 三种方案对比

| 方案 | 适用场景 | 优点 | 缺点 | 推荐度 |
|------|----------|------|------|--------|
| **向量检索 (当前)** | 商品推荐/搜索 | 部署简单/成本低/效果好 | 需要定期更新向量 | ⭐⭐⭐⭐⭐ |
| **Fine-tuned模型** | 高精度场景 | 精度高 | 成本高/周期长 | ⭐⭐⭐ |
| **LLM推理** | 复杂匹配 | 理解力强 | 延迟高/成本高 | ⭐⭐⭐⭐ |

### 推荐方案: Hybrid (向量检索 + LLM增强)

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        混合方案架构                                        │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【Tier 1: 向量检索】快速召回                                            │
│  ├── Milvus/Pinecone 向量数据库                                        │
│  ├── 商品embedding预计算                                                │
│  ├── ANN索引 (HNSW/IVF)                                              │
│  └── QPS: 1000+                                                       │
│                                                                          │
│  【Tier 2: LLM增强排序】精排                                            │
│  ├── GPT-4o-mini / Claude-haiku                                       │
│  ├── 用户意图理解                                                        │
│  ├── 商品-需求匹配打分                                                  │
│  └── 延迟: 200-500ms                                                   │
│                                                                          │
│  【Tier 3: 业务规则】兜底                                              │
│  ├── 平台抽成/资质                                                    │
│  ├── 用户偏好/历史                                                      │
│  └── 商业策略                                                          │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 📁 目录结构

```
backend/internal/matching/
├── module.go                    # 模块初始化
├── CLAUDE.md                   # 本文档
│
├── engine/                     # 撮合引擎核心
│   ├── engine.go               # 主引擎
│   ├── ranker.go              # 排序服务
│   └── selector.go             # 结果选择
│
├── vector/                     # 向量检索 ⭐
│   ├── indexer.go              # 商品索引
│   ├── searcher.go             # 向量搜索
│   ├── embedder.go            # Embedding生成
│   └── postgres.go             # pgvector实现
│
├── intent/                     # 意图理解 ⭐
│   ├── classifier.go           # 意图分类
│   ├── extractor.go            # 实体提取
│   └── parser.go               # 查询解析
│
├── profile/                    # 画像服务
│   ├── user_profile.go         # 用户画像
│   ├── product_profile.go      # 商品画像
│   └── shop_profile.go        # 店铺画像
│
├── trigger/                    # 营销触发
│   ├── new_product.go         # 新品触发
│   ├── hot_product.go         # 爆品触发
│   └── campaign.go            # 活动触发
│
├── ranking/                    # 排序服务
│   ├── relevance.go            # 相关性打分
│   ├── quality.go             # 质量打分
│   ├── popularity.py          # 热度打分
│   └── hybrid.go              # 混合排序
│
├── api/                        # API接口
│   ├── handler.go              # HTTP处理
│   ├── routes.go              # 路由
│   └── types.go               # API类型
│
└── repository/                 # 数据访问
    ├── product_index.go        # 商品索引库
    ├── user_behavior.go        # 用户行为库
    └── cache.go                # 缓存
```

---

## 🔬 核心算法设计

### 1. 向量检索 (Tier 1)

```go
// embedder.go - Embedding生成
type Embedder struct {
    model AIEmbedder // openai/text-embedding-3-small
}

// 商品向量
func (e *Embedder) EmbedProduct(ctx context.Context, p *Product) ([]float32, error) {
    text := fmt.Sprintf("%s %s %s", 
        p.Name, 
        p.Description, 
        strings.Join(p.Tags, " "))
    return e.model.Embed(ctx, text)
}

// 用户query向量
func (e *Embedder) EmbedQuery(ctx context.Context, query string) ([]float32, error) {
    return e.model.Embed(ctx, query)
}

// searcher.go - 向量搜索
type VectorSearcher struct {
    db *pgxpool.Pool
}

func (s *VectorSearcher) Search(ctx context.Context, queryEmbedding []float32, limit int) ([]ProductScore, error) {
    // pgvector相似度搜索
    sql := `
        SELECT id, name, description,
               1 - (embedding <=> $1) as similarity
        FROM products
        WHERE status = 'active'
        ORDER BY embedding <=> $1
        LIMIT $2
    `
    
    rows, err := s.db.Query(ctx, sql, queryEmbedding, limit)
    // ...
}
```

### 2. 意图理解 (Tier 2)

```go
// intent/classifier.go - 意图分类
type IntentClassifier struct {
    llm LLMClient
}

type Intent string

const (
    IntentSearch         Intent = "search"          // 搜索商品
    IntentRecommend      Intent = "recommend"       // 请求推荐
    IntentCompare       Intent = "compare"         // 比价
    IntentFindSimilar   Intent = "find_similar"    // 找相似
    IntentFindBundle    Intent = "find_bundle"     // 找组合
)

func (c *IntentClassifier) Classify(ctx context.Context, query string) (Intent, error) {
    prompt := fmt.Sprintf(`
用户查询: "%s"
判断用户的意图是：
- search: 想找特定商品
- recommend: 需要个性化推荐
- compare: 想对比商品
- find_similar: 找相似商品
- find_bundle: 找搭配商品

只返回一个词。
`, query)
    
    resp, err := c.llm.ChatCompletion(ctx, prompt)
    return Intent(strings.TrimSpace(resp)), err
}

// intent/extractor.go - 实体提取
type EntityExtractor struct {
    llm LLMClient
}

type ExtractedEntities struct {
    Categories []string `json:"categories"`
    Brands    []string `json:"brands"`
    PriceRange *PriceRange `json:"price_range,omitempty"`
    Attributes map[string][]string `json:"attributes"` // {color: ["red"], size: ["XL"]}
    Features  []string `json:"features"`
}

func (e *EntityExtractor) Extract(ctx context.Context, query string) (*ExtractedEntities, error) {
    prompt := fmt.Sprintf(`
从查询中提取商品属性：
查询: "%s"

输出JSON格式：
{
    "categories": ["类目1", "类目2"],
    "brands": ["品牌1"],
    "price_range": {"min": 100, "max": 500},
    "attributes": {"color": ["红"], "size": ["XL"]},
    "features": ["防水", "轻便"]
}
`, query)
    
    resp, err := e.llm.ChatCompletion(ctx, prompt)
    return parseJSON[ExtractedEntities](resp), err
}
```

### 3. 混合排序 (Tier 3)

```go
// ranking/hybrid.go - 混合排序
type HybridRanker struct {
    relevanceScorer RelevanceScorer
    qualityScorer   QualityScorer
    popularityScorer PopularityScorer
}

type RankRequest struct {
    Query      string
    Candidates []Product
    UserID     string
    Context    *SearchContext
}

type RankResponse struct {
    Products []RankedProduct
    Explain  map[string]string // 排序原因
}

func (r *HybridRanker) Rank(ctx context.Context, req *RankRequest) (*RankResponse, error) {
    scores := make([]float64, len(req.Candidates))
    explains := make(map[string]string)
    
    for i, p := range req.Candidates {
        // 1. 相关性打分 (向量相似度)
        relevance := r.relevanceScorer.Score(req.Query, p)
        
        // 2. 质量打分 (评分/销量/转化率)
        quality := r.qualityScorer.Score(p)
        
        // 3. 热度打分 (实时)
        popularity := r.popularityScorer.Score(p)
        
        // 4. 用户偏好加成
        userPreference := r.getUserPreferenceBonus(req.UserID, p)
        
        // 5. 商业策略加成 (新品/推广)
        businessBonus := r.getBusinessBonus(p)
        
        // 综合打分: relevance * 0.4 + quality * 0.2 + popularity * 0.2 + user * 0.1 + business * 0.1
        total := relevance*0.4 + quality*0.2 + popularity*0.2 + userPreference*0.1 + businessBonus*0.1
        
        scores[i] = total
        explains[p.ID] = fmt.Sprintf(
            "相关性:%.2f + 质量:%.2f + 热度:%.2f + 偏好:%.2f + 商业:%.2f",
            relevance, quality, popularity, userPreference, businessBonus)
    }
    
    // 按分数排序
    ranked := sortByScore(req.Candidates, scores)
    return &RankedProduct{RankedProducts: ranked, Explains: explains}, nil
}
```

---

## 🔄 撮合流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        撮合流程                                              │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【用户请求】                                                           │
│  用户query: "适合视频创作者的AI配音工具"                              │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Tier 1: 快速召回】                                                   │
│  ├── 意图分类: recommend                                               │
│  ├── 实体提取: {category: "AI配音", feature: "视频创作"}             │
│  └── 向量搜索: Top100候选                                              │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Tier 2: LLM精排】                                                    │
│  ├── 候选商品逐一匹配                                                   │
│  ├── 生成匹配理由                                                       │
│  └── 候选: 100 → 20                                                   │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【Tier 3: 业务排序】                                                   │
│  ├── 去除违规/资质不全                                                 │
│  ├── 平台抽成优先级                                                    │
│  └── 最终排序: 20 → Top10                                             │
│                                                                          │
│       ↓                                                                 │
│                                                                          │
│  【结果返回】                                                           │
│  [{                                                                   │
│    product: {...},                                                     │
│    score: 0.95,                                                        │
│    reason: "专为视频创作者设计，支持多语言配音"                      │
│  }]                                                                    │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 📊 画像系统

### 用户画像

```go
// profile/user_profile.go
type UserProfile struct {
    UserID    string `json:"user_id"`
    
    // 基础属性
    Interests []string `json:"interests"` // 兴趣类目
    Budget    *PriceRange `json:"budget,omitempty"`
    
    // 行为特征
    ViewHistory    []string `json:"view_history"` // 浏览过的商品ID
    PurchaseHistory []string `json:"purchase_history"`
    SearchHistory  []string `json:"search_history"`
    
    // 偏好
    PreferredCategories []string `json:"preferred_categories"`
    PreferredPriceRange *PriceRange `json:"preferred_price_range"`
    BrandPreferences  []string `json:"brand_preferences"`
    
    // AI推断
    AIIntent string `json:"ai_intent"` // 当前意图
    AILifecycle string `json:"ai_lifecycle"` // 用户生命周期
    
    // 向量
    InterestEmbedding []float32 `json:"interest_embedding"`
}
```

### 商品画像

```go
// profile/product_profile.go
type ProductProfile struct {
    ProductID string `json:"product_id"`
    
    // 基础
    Name        string   `json:"name"`
    Category    string   `json:"category"`
    Tags       []string `json:"tags"`
    
    // 质量
    Rating      float64 `json:"rating"`
    ReviewCount int     `json:"review_count"`
    SalesCount  int     `json:"sales_count"`
    
    // 转化
    ClickRate   float64 `json:"click_rate"`
    ConvertRate float64 `json:"convert_rate"`
    
    // 向量
    Embedding   []float32 `json:"embedding"`
    
    // AI生成
    AISummary   string `json:"ai_summary"`
    TargetUsers []string `json:"target_users"` // 目标用户
    UseCases    []string `json:"use_cases"` // 使用场景
}
```

---

## 📣 营销触发器

```go
// trigger/new_product.go - 新品触发
type NewProductTrigger struct {
    engine *Engine
}

func (t *NewProductTrigger) OnNewProduct(ctx context.Context, product *Product) error {
    // 1. 找到可能感兴趣的用户
    similarUsers, err := t.engine.FindSimilarUsers(ctx, product)
    if err != nil {
        return err
    }
    
    // 2. 生成个性化推荐语
    for _, user := range similarUsers {
        copy, err := t.engine.GeneratePromotionCopy(ctx, user, product)
        if err != nil {
            continue
        }
        
        // 3. 触发通知
        t.engine.NotifyUser(ctx, &Notification{
            UserID: user.ID,
            Type:   "new_product",
            Title:  "新品推荐",
            Content: copy,
            ProductID: product.ID,
        })
    }
    
    // 4. 触发营销工作台
    t.engine.TriggerMarketing(ctx, product, "new_product_launch")
    
    return nil
}

// trigger/hot_product.go - 爆品触发
type HotProductTrigger struct {
    engine *Engine
}

func (t *HotProductTrigger) OnProductHot(ctx context.Context, product *Product) error {
    // 检测到商品成为爆品
    // 1. 通知卖家加大库存
    // 2. 触发营销Agent加大推广
    // 3. 调整搜索排名权重
    t.engine.AdjustProductWeight(ctx, product.ID, 1.5) // 热度加权1.5倍
    t.engine.TriggerMarketing(ctx, product, "hot_product_boost")
    return nil
}
```

---

## 📡 API接口

```yaml
# 搜索与推荐
GET    /api/v1/matching/search              # 搜索商品
POST   /api/v1/matching/recommend           # 个性化推荐
GET    /api/v1/matching/similar/:product_id # 相似商品
GET    /api/v1/matching/bundle/:product_id  # 商品搭配

# 意图理解
POST   /api/v1/matching/intent             # 解析用户意图

# 画像
GET    /api/v1/matching/profile/user/:id   # 用户画像
GET    /api/v1/matching/profile/product/:id # 商品画像

# 索引管理
POST   /api/v1/matching/index/product      # 提交商品索引
DELETE /api/v1/matching/index/product/:id  # 删除商品索引
POST   /api/v1/matching/index/rebuild      # 重建索引

# 运营
POST   /api/v1/matching/trigger/new-product  # 触发新品推荐
POST   /api/v1/matching/trigger/hot-product  # 触发爆品推荐
```

---

## 🗄️ 数据库设计

```sql
-- 商品向量索引表 (使用pgvector)
CREATE TABLE product_vectors (
    product_id UUID PRIMARY KEY,
    embedding vector(1536),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_product_vectors ON product_vectors USING ivfflat(embedding vector_cosine_ops);

-- 用户向量索引表
CREATE TABLE user_vectors (
    user_id UUID PRIMARY KEY,
    interest_embedding vector(1536),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_user_vectors ON user_vectors USING ivfflat(interest_embedding vector_cosine_ops);

-- 用户行为记录
CREATE TABLE user_behaviors (
    id BIGSERIAL PRIMARY KEY,
    user_id UUID NOT NULL,
    product_id UUID,
    behavior_type VARCHAR(50), -- view/click/purchase/search
    query TEXT,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_user_behaviors_user ON user_behaviors(user_id);
CREATE INDEX idx_user_behaviors_product ON user_behaviors(product_id);
CREATE INDEX idx_user_behaviors_type ON user_behaviors(behavior_type);

-- 搜索日志
CREATE TABLE search_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id UUID,
    query TEXT NOT NULL,
    intent VARCHAR(50),
    result_count INT,
    clicked_product_id UUID,
    purchased_product_id UUID,
    latency_ms INT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 商品-用户匹配记录 (用于训练)
CREATE TABLE match_records (
    id BIGSERIAL PRIMARY KEY,
    user_id UUID NOT NULL,
    product_id UUID NOT NULL,
    score float,
    rank INT,
    clicked BOOLEAN,
    purchased BOOLEAN,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 营销触发记录
CREATE TABLE marketing_triggers (
    id BIGSERIAL PRIMARY KEY,
    trigger_type VARCHAR(50), -- new_product/hot_product/campaign
    product_id UUID NOT NULL,
    target_users UUID[],
    content TEXT,
    status VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW()
);
```

---

## 🔧 技术选型

| 组件 | 选型 | 说明 |
|------|------|------|
| 向量数据库 | **pgvector** | PostgreSQL内置，足够中小规模 |
| Embedding | text-embedding-3-small | OpenAI，便宜效果好 |
| LLM排序 | GPT-4o-mini | 成本低，效果好 |
| 意图分类 | Claude-haiku | 快速意图理解 |
| 索引算法 | HNSW | 召回率高 |

---

## 💰 成本估算

| 操作 | 单次成本 | QPS假设 | 月成本(USD) |
|------|----------|---------|-------------|
| Embedding生成 | $0.00002/1K tokens | 1000 | $60 |
| LLM精排 | $0.001/请求 | 100 | $300 |
| pgvector | $0 (自托管) | - | $0 |
| **总计** | | | **~$360/月** |

---

## ✅ 开发任务

### Phase 1: 基础能力
- [ ] 向量索引建设 (pgvector)
- [ ] Embedding生成服务
- [ ] 基础向量搜索
- [ ] API接口

### Phase 2: 智能增强
- [ ] 意图分类器
- [ ] 实体提取
- [ ] LLM精排
- [ ] 混合排序

### Phase 3: 高级功能
- [ ] 用户画像
- [ ] 营销触发器
- [ ] A/B测试框架
- [ ] 实时特征

### Phase 4: 优化
- [ ] 性能优化 (缓存/异步)
- [ ] 效果调优
- [ ] 模型更新

---

## 📄 相关文档

- [电商工作台](../ecommerce-workbench/CLAUDE.md) - 商品来源
- [营销工作台](../marketing/CLAUDE.md) - 营销分发
- [Marketplace](../marketplace/CLAUDE.md) - 交易闭环
