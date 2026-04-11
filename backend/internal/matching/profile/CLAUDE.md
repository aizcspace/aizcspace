# Matching Engine - 画像服务

> 版本: v1.0 | 更新: 2026-03-28

## 模块职责

画像服务负责构建和维护用户、商品、店铺的画像数据。

## 用户画像

```go
// profile/user_profile.go
type UserProfile struct {
    UserID    string   `json:"user_id"`
    
    // 基础属性
    RegisterTime time.Time `json:"register_time"`
    UserType    string   `json:"user_type"` // buyer/seller/both
    
    // 兴趣
    Interests []string `json:"interests"` // 兴趣类目
    Tags      []string `json:"tags"` // 用户标签
    
    // 偏好
    PreferredCategories  []string    `json:"preferred_categories"`
    PreferredPriceRange *PriceRange `json:"preferred_price_range"`
    BrandPreferences    []string    `json:"brand_preferences"`
    
    // 行为统计
    ViewCount   int `json:"view_count"`
    PurchaseCount int `json:"purchase_count"`
    FavoriteCount int `json:"favorite_count"`
    
    // 购买力
    AverageOrderValue int64 `json:"avg_order_value"`
    TotalSpend      int64 `json:"total_spend"`
    
    // 活跃度
    LastActiveTime time.Time `json:"last_active"`
    ActiveDaysLast30 int    `json:"active_days_30"`
    
    // AI推断
   AILifecycle   string `json:"ai_lifecycle"` // new/active/high-value/churn
    AISkills      []string `json:"ai_skills"` // AI相关技能
    
    // 向量
    InterestEmbedding []float32 `json:"interest_embedding"`
    
    UpdatedAt time.Time `json:"updated_at"`
}
```

## 商品画像

```go
// profile/product_profile.go
type ProductProfile struct {
    ProductID string `json:"product_id"`
    
    // 基础
    Name        string   `json:"name"`
    Brand       string   `json:"brand"`
    CategoryL1  string   `json:"category_l1"`
    CategoryL2  string   `json:"category_l2"`
    Tags        []string `json:"tags"`
    
    // 质量
    Rating      float64 `json:"rating"`
    ReviewCount int     `json:"review_count"`
    
    // 转化
    ClickRate   float64 `json:"click_rate"`    // CTR
    ConvertRate float64 `json:"convert_rate"`  // CVR
    
    // 销售
    SalesCount int `json:"sales_count"`
    SalesAmount int64 `json:"sales_amount"`
    
    // 库存
    StockCount int `json:"stock_count"`
    IsLowStock bool `json:"is_low_stock"`
    
    // 生命周期
    ListedAt   time.Time `json:"listed_at"`
    Status     string    `json:"status"` // active/paused/sold_out
    
    // AI生成
    AISummary  string   `json:"ai_summary"`
    TargetUsers []string `json:"target_users"`
    UseCases   []string `json:"use_cases"`
    
    // 向量
    Embedding  []float32 `json:"embedding"`
    
    UpdatedAt time.Time `json:"updated_at"`
}
```

## 画像构建

```go
// profile/builder.go
type ProfileBuilder struct {
    behaviorRepo BehaviorRepository
    embedder *Embedder
    llm LLMClient
}

// 构建用户兴趣向量
func (b *ProfileBuilder) BuildUserInterestEmbedding(ctx context.Context, userID string) error {
    // 1. 获取用户行为
    views, _ := b.behaviorRepo.GetUserViews(ctx, userID, 100)
    
    // 2. 获取商品信息
    productTexts := []string{}
    for _, view := range views {
        p, _ := b.getProduct(view.ProductID)
        productTexts = append(productTexts, buildProductText(p))
    }
    
    // 3. 合并为兴趣文本
    interestText := strings.Join(productTexts, " ")
    
    // 4. 生成向量
    embedding, err := b.embedder.Embed(ctx, interestText)
    if err != nil {
        return err
    }
    
    // 5. 更新画像
    return b.updateUserEmbedding(ctx, userID, embedding)
}

// 提取商品AI标签
func (b *ProfileBuilder) EnrichProductAIInfo(ctx context.Context, productID string) error {
    product, err := b.getProduct(productID)
    if err != nil {
        return err
    }
    
    // 1. 生成AI摘要
    summary, _ := b.llm.Summarize(ctx, buildProductText(product))
    
    // 2. 识别目标用户
    targetUsers, _ := b.llm.IdentifyTargetUsers(ctx, buildProductText(product))
    
    // 3. 提取使用场景
    useCases, _ := b.llm.ExtractUseCases(ctx, buildProductText(product))
    
    // 4. 更新画像
    return b.updateProductAIInfo(ctx, productID, summary, targetUsers, useCases)
}
```

## 画像更新

```go
// 实时更新
func (b *UserProfileService) OnUserAction(ctx context.Context, userID string, action *UserAction) error {
    profile, err := b.getProfile(ctx, userID)
    if err != nil {
        return err
    }
    
    switch action.Type {
    case "view":
        profile.ViewCount++
        // 更新最近浏览
        profile.RecentViews = append(profile.RecentViews, action.ProductID)
        
    case "purchase":
        profile.PurchaseCount++
        profile.TotalSpend += action.Amount
        profile.AverageOrderValue = profile.TotalSpend / int64(profile.PurchaseCount)
        
    case "favorite":
        profile.FavoriteCount++
    }
    
    // 周期性更新向量 (避免频繁更新)
    if shouldUpdateEmbedding(action.Type) {
        go b.rebuildEmbeddingAsync(ctx, userID)
    }
    
    return b.saveProfile(ctx, profile)
}

// 定期全量更新
func (b *ProfileBuilder) PeriodicRebuild(ctx context.Context) error {
    // 每天凌晨执行
    for userID := range b.getActiveUsers(ctx) {
        err := b.BuildUserInterestEmbedding(ctx, userID)
        if err != nil {
            log.Printf("rebuild failed for %s: %v", userID, err)
        }
    }
    return nil
}
```

## 数据库表

```sql
-- 用户画像
CREATE TABLE user_profiles (
    user_id UUID PRIMARY KEY,
    user_type VARCHAR(20),
    interests TEXT[],
    tags TEXT[],
    preferred_categories TEXT[],
    preferred_price_range JSONB,
    brand_preferences TEXT[],
    view_count INT DEFAULT 0,
    purchase_count INT DEFAULT 0,
    favorite_count INT DEFAULT 0,
    avg_order_value BIGINT DEFAULT 0,
    total_spend BIGINT DEFAULT 0,
    last_active_time TIMESTAMP,
    active_days_30 INT DEFAULT 0,
    ai_lifecycle VARCHAR(20),
    ai_skills TEXT[],
    interest_embedding vector(1536),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_user_profiles_lifecycle ON user_profiles(ai_lifecycle);
CREATE INDEX idx_user_profiles_embedding ON user_profiles USING ivfflat(interest_embedding vector_cosine_ops);

-- 商品画像
CREATE TABLE product_profiles (
    product_id UUID PRIMARY KEY,
    rating DECIMAL(3,2),
    review_count INT DEFAULT 0,
    click_rate DECIMAL(5,4),
    convert_rate DECIMAL(5,4),
    sales_count INT DEFAULT 0,
    sales_amount BIGINT DEFAULT 0,
    stock_count INT DEFAULT 0,
    is_low_stock BOOLEAN DEFAULT FALSE,
    ai_summary TEXT,
    target_users TEXT[],
    use_cases TEXT[],
    embedding vector(1536),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_product_profiles_category ON product_profiles(category_l1, category_l2);
CREATE INDEX idx_product_profiles_rating ON product_profiles(rating DESC);
CREATE INDEX idx_product_profiles_embedding ON product_profiles USING ivfflat(embedding vector_cosine_ops);
```

## 画像应用

| 应用场景 | 画像使用 |
|----------|----------|
| 个性化推荐 | 用户偏好 × 商品画像 → 推荐分 |
| 搜索排序 | 用户偏好加成 → 相关性分 |
| 新品冷启 | 商品目标用户 × 相似用户群 → 初始曝光 |
| 复购预测 | 用户购买历史 + 商品相似度 → 复购概率 |
