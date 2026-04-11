# E-commerce Workbench - 同步引擎

> 版本: v1.0 | 更新: 2026-03-28

## 模块职责

数据同步引擎负责从第三方平台采集数据并同步到统一数据层。

## 同步策略

### 三种同步模式

| 模式 | 触发方式 | 延迟 | 场景 |
|------|----------|------|------|
| **Webhook** | 平台推送 | 秒级 | 新订单/支付/退款 |
| **Cron** | 定时任务 | 分钟级 | 商品/库存/评价 |
| **Manual** | 用户触发 | 即时 | 全量/增量导入 |

### 同步频率

```
商品同步: 每5分钟
库存同步: 每1分钟
订单同步: Webhook实时 + Cron每分钟兜底
评价同步: 每10分钟
```

## 核心组件

```go
// sync/scheduler.go
type Scheduler struct {
    collectors map[string]PlatformCollector
    processor *ProductProcessor
}

func (s *Scheduler) Start(ctx context.Context) {
    // 启动定时任务
    s.scheduleProductSync(ctx)
    s.scheduleInventorySync(ctx)
    s.scheduleOrderSync(ctx)
    s.scheduleReviewSync(ctx)
    
    // 启动Webhook服务器
    s.startWebhookServer(ctx)
}

// sync/webhook_handler.go
type WebhookHandler struct {
    handlers map[string]WebhookHandler
}

func (h *WebhookHandler) Handle(ctx context.Context, platform string, event []byte) error {
    handler, ok := h.handlers[platform]
    if !ok {
        return fmt.Errorf("unsupported platform: %s", platform)
    }
    return handler.Process(ctx, event)
}
```

## 数据采集接口

```go
type PlatformCollector interface {
    // 商品
    FetchProducts(page, pageSize int) (*ProductList, error)
    FetchProductDetail(productID string) (*Product, error)
    
    // 库存
    FetchInventory(sku string) (*Inventory, error)
    
    // 订单
    FetchOrders(status string, since time.Time) (*OrderList, error)
    FetchOrderDetail(orderID string) (*Order, error)
    
    // 评价
    FetchReviews(productID string) (*ReviewList, error)
    
    // 测试连接
    TestConnection() bool
}
```

## 增量同步策略

```go
// 使用各平台的updated_at进行增量同步
func (c *ShopifyCollector) FetchProductsSince(since time.Time) ([]*Product, error) {
    products, err := c.client.Products.List(filter.WithUpdatedAt(since))
    return c.normalizeProducts(products), err
}
```

## 错误处理

| 错误类型 | 处理策略 |
|----------|----------|
| API限流 | 指数退避重试 |
| 网络超时 | 3次重试 |
| 数据异常 | 记录日志 + 跳过 |
| 认证失效 | 发送告警 + 暂停同步 |
