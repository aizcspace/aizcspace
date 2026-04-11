# Marketplace Repository - 市场仓储层

> 版本: v1.0 | 更新: 2026-03-28

## 仓储模式
```go
type MarketplaceRepo interface {
    // 资源CRUD
    CreateResource(ctx context.Context, r *Resource) error
    GetResource(ctx context.Context, id string) (*Resource, error)
    ListResources(ctx context.Context, filter *ResourceFilter) ([]*Resource, error)
    UpdateResource(ctx context.Context, id string, r *Resource) error
    DeleteResource(ctx context.Context, id string) error
    
    // 订阅
    CreateSubscription(ctx context.Context, sub *Subscription) error
    GetSubscription(ctx context.Context, userID, resourceID string) (*Subscription, error)
    ListSubscriptions(ctx context.Context, userID string) ([]*Subscription, error)
    
    // 评价
    CreateReview(ctx context.Context, r *Review) error
    GetReviewStats(ctx context.Context, resourceID string) (*ReviewStats, error)
}
```
