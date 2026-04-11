# Matching Engine - 排序服务

> 版本: v1.0 | 更新: 2026-03-28

## 模块职责

排序服务负责对候选商品进行多维度打分和混合排序。

## 排序流程

```
候选商品 (100) 
    ↓
相关性打分 (向量相似度)
    ↓
质量打分 (评分/销量/转化率)
    ↓
热度打分 (实时/历史)
    ↓
用户偏好加成
    ↓
商业策略加成
    ↓
综合排序 → Top 20
    ↓
LLM生成推荐理由
    ↓
返回 Top 10
```

## 混合排序

```go
// ranking/hybrid.go
type HybridRanker struct {
    relevanceScorer RelevanceScorer
    qualityScorer  QualityScorer
    popularityScorer PopularityScorer
}

type RankRequest struct {
    Query      string
    Candidates []Product
    UserID    string
    Context   *SearchContext
}

func (r *HybridRanker) Rank(ctx context.Context, req *RankRequest) (*RankResponse, error) {
    scores := make([]float64, len(req.Candidates))
    explains := make(map[string]string)
    
    // 获取用户偏好
    userPrefs, _ := r.getUserPreferences(ctx, req.UserID)
    
    for i, p := range req.Candidates {
        // 1. 相关性打分 (0-1)
        relevance := r.relevanceScorer.Score(req.Query, p)
        
        // 2. 质量打分 (0-1)
        quality := r.qualityScorer.Score(p)
        
        // 3. 热度打分 (0-1)
        popularity := r.popularityScorer.Score(p)
        
        // 4. 用户偏好加成 (-0.2 ~ +0.2)
        preference := r.getUserPreferenceBonus(p, userPrefs)
        
        // 5. 商业策略加成
        business := r.getBusinessBonus(p)
        
        // 综合: relevance * 40% + quality * 20% + popularity * 20% + preference * 10% + business * 10%
        total := relevance*0.4 + quality*0.2 + popularity*0.2 + preference*0.1 + business*0.1
        
        scores[i] = total
        explains[p.ID] = formatExplain(relevance, quality, popularity, preference, business)
    }
    
    // 按分数排序
    ranked := sortByScore(req.Candidates, scores)
    
    return &RankResponse{
        Items:   ranked[:min(len(ranked), 20)],
        Scores:  scores,
        Explains: explains,
    }, nil
}
```

## 相关性打分

```go
// ranking/relevance.go
type RelevanceScorer struct {
    vectorStore *VectorStore
}

func (s *RelevanceScorer) Score(query string, product *Product) float64 {
    // 向量相似度作为基础相关性
    queryVec, _ := s.embedder.Embed(ctx, query)
    productVec, _ := s.getProductEmbedding(product.ID)
    
    // 余弦相似度
    similarity := cosineSimilarity(queryVec, productVec)
    
    // 关键词匹配加成
    keywordBonus := s.keywordMatchBonus(query, product)
    
    return min(similarity+keywordBonus, 1.0)
}

func (s *RelevanceScorer) keywordMatchBonus(query string, product *Product) float64 {
    queryWords := tokenize(query)
    matchCount := 0
    
    for _, word := range queryWords {
        if strings.Contains(product.Name, word) {
            matchCount++
        }
        if strings.Contains(product.Description, word) {
            matchCount++
        }
    }
    
    return float64(matchCount) / float64(len(queryWords)) * 0.2
}
```

## 质量打分

```go
// ranking/quality.go
type QualityScorer struct {
    analyticsRepo AnalyticsRepository
}

type QualityScore struct {
    RatingWeight    float64 // 30%
    ReviewCountWeight float64 // 20%
    SalesWeight    float64 // 30%
    ConversionWeight float64 // 20%
}

func (s *QualityScorer) Score(product *Product) float64 {
    // 评分分 (5分制 → 0-1)
    ratingScore := product.Rating / 5.0
    
    // 评论数量分 (对数归一化)
    reviewScore := math.Min(math.Log(product.ReviewCount+1)/10, 1.0)
    
    // 销量分 (对数归一化)
    salesScore := math.Min(math.Log(product.SalesCount+1)/12, 1.0)
    
    // 转化率分
    conversionScore := product.ConversionRate
    
    return ratingScore*0.3 + reviewScore*0.2 + salesScore*0.3 + conversionScore*0.2
}
```

## 热度打分

```go
// ranking/popularity.go
type PopularityScorer struct {
    analyticsRepo AnalyticsRepository
}

func (s *PopularityScorer) Score(product *Product) float64 {
    // 实时热度 (近24小时)
    recentSales, _ := s.analyticsRepo.GetRecentSales(product.ID, 24*time.Hour)
    
    // 历史平均
    avgSales, _ := s.analyticsRepo.GetAverageSales(product.ID, 30*24*time.Hour)
    
    if avgSales == 0 {
        return 0.5
    }
    
    // 热度比
    hotRatio := float64(recentSales) / float64(avgSales)
    
    // 归一化: 1x=0.5, 2x=0.8, 3x+=1.0, <0.5x=0.2
    if hotRatio >= 3 {
        return 1.0
    } else if hotRatio >= 2 {
        return 0.8
    } else if hotRatio >= 1 {
        return 0.5 + (hotRatio-1)*0.3
    } else {
        return math.Max(0.1, hotRatio*0.4)
    }
}
```

## 用户偏好加成

```go
func (r *HybridRanker) getUserPreferenceBonus(product *Product, prefs *UserPreferences) float64 {
    if prefs == nil {
        return 0
    }
    
    var bonus float64
    
    // 类目偏好
    if contains(prefs.PreferredCategories, product.Category) {
        bonus += 0.1
    }
    
    // 价格偏好
    if prefs.PreferredPriceRange != nil {
        if product.Price >= prefs.PreferredPriceRange.Min && 
           product.Price <= prefs.PreferredPriceRange.Max {
            bonus += 0.05
        }
    }
    
    // 品牌偏好
    if contains(prefs.BrandPreferences, product.Brand) {
        bonus += 0.05
    }
    
    // 浏览历史加成 (看过类似商品的加分)
    if hasViewedSimilar(ctx, prefs.UserID, product.ID) {
        bonus += 0.05
    }
    
    // 购买历史加成 (买过同类商品的加分)
    if hasPurchasedSimilar(ctx, prefs.UserID, product.ID) {
        bonus += 0.1
    }
    
    return math.Min(bonus, 0.2) // 最高0.2
}
```

## 商业策略加成

```go
func (r *HybridRanker) getBusinessBonus(product *Product) float64 {
    var bonus float64
    
    // 新品加权
    if product.CreatedAt.After(time.Now().AddDate(0, 0, -7)) {
        bonus += 0.1 // 7天内新品 +0.1
    }
    
    // 平台推广商品
    if product.IsPromoted {
        bonus += 0.15
    }
    
    // 高质量商品加权
    if product.Rating >= 4.5 && product.ReviewCount > 100 {
        bonus += 0.05
    }
    
    return bonus
}
```
