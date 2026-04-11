# Matching Engine - 营销触发器

> 版本: v1.0 | 更新: 2026-03-28

## 模块职责

营销触发器监控商品/用户行为数据，自动触发营销动作。

## 触发类型

| 触发器 | 条件 | 动作 |
|--------|------|------|
| **NewProductTrigger** | 新商品上架 | 通知潜在用户 + 生成推广内容 |
| **HotProductTrigger** | 商品销量突增 | 加大推广 + 缺货预警 |
| **LowStockTrigger** | 库存不足 | 停止推广 + 补货提醒 |
| **PriceChangeTrigger** | 价格变动 | 通知关注用户 |
| **CampaignTrigger** | 营销活动 | 全渠道分发 |

## 新品触发

```go
// trigger/new_product.go
type NewProductTrigger struct {
    engine       *MatchingEngine
    notifier     *Notifier
    contentGen   *ContentGenerator
}

func (t *NewProductTrigger) OnNewProduct(ctx context.Context, product *Product) error {
    // 1. 找到可能感兴趣的用户
    similarUsers, err := t.findPotentialBuyers(ctx, product)
    if err != nil {
        return err
    }
    
    // 2. 生成个性化通知内容
    for _, user := range similarUsers {
        content, err := t.contentGen.GenerateForUser(ctx, user, product)
        if err != nil {
            continue
        }
        
        // 3. 发送通知
        err = t.notifier.Notify(ctx, &Notification{
            UserID:   user.ID,
            Type:     "new_product_recommend",
            Title:    "新品推荐: " + product.Name,
            Content:  content,
            ProductID: product.ID,
        })
        if err != nil {
            log.Printf("notify failed: %v", err)
        }
    }
    
    // 4. 触发营销工作台生成推广内容
    err = t.engine.TriggerMarketing(ctx, product, MarketingTypeNewProduct)
    if err != nil {
        log.Printf("marketing trigger failed: %v", err)
    }
    
    // 5. 记录触发日志
    return t.logTrigger(ctx, product.ID, len(similarUsers))
}

func (t *NewProductTrigger) findPotentialBuyers(ctx context.Context, product *Product) ([]*User, error) {
    // 使用商品向量找相似用户
    return t.engine.FindSimilarUsersByInterest(ctx, product.Embedding, 100)
}
```

## 爆品触发

```go
// trigger/hot_product.go
type HotProductTrigger struct {
    engine       *MatchingEngine
    analytics    *Analytics
}

func (t *HotProductTrigger) OnProductHot(ctx context.Context, productID string) error {
    // 1. 获取商品详情
    product, err := t.engine.GetProduct(ctx, productID)
    if err != nil {
        return err
    }
    
    // 2. 分析热度原因
    insights, err := t.analytics.AnalyzeHotTrend(ctx, productID)
    if err != nil {
        log.Printf("analyze failed: %v", err)
    }
    
    // 3. 调整推荐权重
    err = t.engine.AdjustProductWeight(ctx, productID, WeightBoostHot)
    if err != nil {
        return err
    }
    
    // 4. 触发加大推广
    if product.Stock > 0 {
        err = t.engine.TriggerMarketing(ctx, product, MarketingTypeHotBoost)
    }
    
    // 5. 库存预警
    if product.Stock < 10 {
        err = t.engine.NotifySeller(ctx, product.ShopID, &Notification{
            Type:    "low_stock_warning",
            Title:   "爆品库存不足",
            Content: fmt.Sprintf("%s 库存仅剩 %d 件，建议立即补货", product.Name, product.Stock),
        })
    }
    
    return nil
}
```

## 库存触发

```go
// trigger/inventory.go
type LowStockTrigger struct {
    engine *MatchingEngine
    notifier *Notifier
}

func (t *LowStockTrigger) OnLowStock(ctx context.Context, productID string, quantity int) error {
    // 1. 获取商品
    product, err := t.engine.GetProduct(ctx, productID)
    if err != nil {
        return err
    }
    
    // 2. 停止推广
    err = t.engine.StopProductPromotion(ctx, productID)
    if err != nil {
        log.Printf("stop promotion failed: %v", err)
    }
    
    // 3. 通知卖家
    return t.notifier.NotifySeller(ctx, product.ShopID, &Notification{
        Type:    "low_stock_critical",
        Title:   "库存不足",
        Content: fmt.Sprintf("%s 库存仅剩 %d 件，请及时补货", product.Name, quantity),
    })
}

func (t *LowStockTrigger) OnRestocked(ctx context.Context, productID string) error {
    // 1. 获取商品
    product, err := t.engine.GetProduct(ctx, productID)
    if err != nil {
        return err
    }
    
    // 2. 恢复推广
    err = t.engine.ResumeProductPromotion(ctx, productID)
    if err != nil {
        return err
    }
    
    // 3. 通知之前关注的用户
    interestedUsers, _ := t.engine.GetInterestedUsers(ctx, productID)
    for _, user := range interestedUsers {
        t.notifier.Notify(ctx, &Notification{
            UserID:   user.ID,
            Type:     "product_restocked",
            Title:    "商品到货",
            Content:  product.Name + " 已补货，点击查看",
            ProductID: product.ID,
        })
    }
    
    return nil
}
```

## 触发器配置

```go
type TriggerConfig struct {
    // 新品触发
    NewProductNotifyLimit   int // 最多通知多少用户
    NewProductMinQuality   float64 // 最低商品质量分
    
    // 爆品触发
    HotProductThreshold    float64 // 热度阈值
    HotProductBoostWeight  float64 // 热度加权系数
    
    // 库存触发
    LowStockThreshold      int // 低库存阈值
    LowStockNotifySeller   bool // 是否通知卖家
}

var DefaultTriggerConfig = &TriggerConfig{
    NewProductNotifyLimit:  100,
    NewProductMinQuality:   0.6,
    HotProductThreshold:    2.0,   // 销量/平均销量 > 2倍
    HotProductBoostWeight:  1.5,
    LowStockThreshold:      10,
    LowStockNotifySeller:   true,
}
```

## 数据库表

```sql
CREATE TABLE marketing_triggers (
    id UUID PRIMARY KEY,
    trigger_type VARCHAR(50) NOT NULL,
    product_id UUID NOT NULL,
    shop_id UUID NOT NULL,
    target_users UUID[],
    notification_content TEXT,
    marketing_content_id UUID,
    status VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_triggers_product ON marketing_triggers(product_id);
CREATE INDEX idx_triggers_type ON marketing_triggers(trigger_type);
CREATE INDEX idx_triggers_status ON marketing_triggers(status);
```
