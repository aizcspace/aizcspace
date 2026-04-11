# Marketplace Services - 市场服务层

> 版本: v2.0 | 更新: 2026-03-28

## 服务层

```go
// MarketplaceService 市场主服务
type MarketplaceService struct {
    repo MarketplaceRepository
    billing BillingService
    userService UserService
}

// PublishResource 发布资源
func (s *MarketplaceService) PublishResource(ctx context.Context, req *PublishRequest) error {
    // 1. 验证用户状态
    // 2. 资源入库
    // 3. 初始化计费配置
    // 4. 记录日志
}

// Subscribe 订阅资源
func (s *MarketplaceService) Subscribe(ctx context.Context, userID, resourceID, plan string) error
```

## 服务列表

### resource.go
资源管理服务
- `PublishResource` - 发布资源
- `UpdateResource` - 更新资源
- `DeleteResource` - 删除资源
- `GetResource` - 获取资源
- `ListResources` - 列表资源

### review.go
评价管理服务
- `SubmitReview` - 提交评价
- `ListReviews` - 列出评价
- `VoteReview` - 投票
- `GetReviewSummary` - 获取评价摘要

### search.go
搜索服务
- `SearchResources` - 搜索资源
- `GetRecommendations` - 推荐
- `GetTrending` - 热门
- `GetNewArrivals` - 最新

### version.go
版本管理服务
- `CreateVersion` - 创建版本
- `ListVersions` - 列出版本
- `GetLatestVersion` - 最新版本

### security.go
安全扫描服务
- `ScanResource` - 扫描资源
- `GetSecurityReport` - 获取安全报告
- `ApproveSecurityReport` - 批准报告
- `RejectSecurityReport` - 拒绝报告

### payment.go
支付服务
- `PurchaseResource` - 购买资源
- `CreateTransaction` - 创建交易
- `ProcessPayment` - 处理支付

### transaction.go
交易服务
- `ListTransactions` - 交易列表
- `GetTransaction` - 获取交易
