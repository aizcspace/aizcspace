# Marketplace API - 市场接口层

> 版本: v2.0 | 更新: 2026-03-28

## HTTP接口

### Handler 结构
```go
type Handler struct {
    resourceService *services.ResourceService
    paymentService  interface{}
    reviewService   *services.ReviewService
    searchService   *services.SearchService
    versionService  *services.VersionService
    securityService *services.SecurityService
}
```

### 请求体

```go
type CreateResourceRequest struct {
    Type        string            `json:"type"`
    Name        string            `json:"name"`
    Description string            `json:"description"`
    Category    string            `json:"category"`
    Tags        []string          `json:"tags"`
    PriceModel  string            `json:"price_model"`
    Price       float64           `json:"price"`
    Metadata    map[string]interface{} `json:"metadata"`
}
```

## 路由注册

### RegisterRoutes 注册所有路由
```go
func RegisterRoutes(router *gin.RouterGroup, handler *Handler, aiHandler *AIModelHandler, marketDataHandler *MarketDataHandler)
```

### RegisterPublicRoutes 公共路由
- GET /resources - 资源列表
- GET /resources/:id - 资源详情
- GET /resources/:id/reviews - 评价列表
- GET /resources/:id/versions - 版本列表
- GET /search - 搜索
- GET /recommend - 推荐
- GET /trending - 热门
- GET /new-arrivals - 最新
- GET /featured - 精选
- GET /categories - 分类
- GET /tags - 标签
- GET /ai-models/* - AI模型相关
- GET /marketdata/* - 市场数据

### RegisterProtectedRoutes 需要认证的路由
- POST /resources - 创建资源
- PUT /resources/:id - 更新资源
- DELETE /resources/:id - 删除资源
- POST /resources/:id/purchase - 购买
- POST /resources/:id/reviews - 提交评价
- POST /reviews/:reviewId/vote - 投票
- POST /resources/:id/versions - 创建版本
- POST /resources/:id/scan - 安全扫描
- GET /resources/:id/security-report - 安全报告

### RegisterMarketDataRoutes 市场数据路由
- GET /price/:symbol - 价格
- GET /klines/:symbol - K线
- GET /orderbook/:symbol - 订单簿
- GET /24hstats/:symbol - 24小时统计
- GET /indicators/:symbol - 技术指标
- GET /full/:symbol - 完整市场数据
- POST /prices - 批量价格
