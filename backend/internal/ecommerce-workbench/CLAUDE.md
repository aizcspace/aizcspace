# E-commerce Workbench - 电商工作台

> 版本: v3.0 | 更新: 2026-03-28

---

## 🎯 模块定位

**核心定位**: 去中心化多平台店铺运营中心 + AI Agent驱动

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    电商工作台核心价值                                       │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【三合一能力】                                                          │
│  ├── 🏪 虚拟店铺运营（去中心化店铺）                                   │
│  ├── 🔗 第三方平台导入（多平台统一管理）                               │
│  └── 🤖 AI Agent自动化运营                                            │
│                                                                          │
│  【核心差异】                                                            │
│  传统电商: 人找商品                                                      │
│  GAAS电商: 商品主动找人（AI撮合+自动营销）                              │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 🏗️ 系统架构

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    电商工作台架构                                           │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │                    用户层 (OpenClaw)                             │   │
│  │  每个用户 = 一个虚拟店铺 + AI Agent                              │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                      │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │                    超级店铺运营中心                               │   │
│  │                                                              │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │   │
│  │  │  商品管理    │  │  订单处理    │  │  库存管理    │      │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘      │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │   │
│  │  │  评价管理    │  │  数据分析    │  │  AI运营      │      │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘      │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                      │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │                    第三方平台集成层                               │   │
│  │                                                              │   │
│  │  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐     │   │
│  │  │Shopify│ │Amazon │ │Shopee │ │TikTok │ │Taobao │     │   │
│  │  └────────┘ └────────┘ └────────┘ └────────┘ └────────┘     │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                      │
│  ┌─────────────────────────────────────────────────────────────────┐   │
│  │                    撮合引擎 / Marketplace                         │   │
│  └─────────────────────────────────────────────────────────────────┘   │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 📁 目录结构

```
backend/internal/ecommerce-workbench/
├── module.go                    # 模块初始化
├── CLAUDE.md                   # 本文档
│
├── api/                        # HTTP接口
│   ├── handler.go              # 核心处理
│   ├── routes.go               # 路由注册
│   └── types.go                # API类型
│
├── shop/                       # 店铺管理
│   ├── storefront.go           # 店铺装修/配置
│   ├── analytics.go            # 店铺分析
│   └── settings.go             # 店铺设置
│
├── product/                    # 商品管理
│   ├── service.go              # 商品服务
│   ├── variant.go              # SKU变体
│   ├── category.go            # 分类管理
│   └── pricing.go             # 定价策略
│
├── order/                      # 订单处理
│   ├── service.go              # 订单服务
│   ├── fulfillment.go          # 发货管理
│   └── refund.go               # 退款处理
│
├── inventory/                  # 库存管理
│   ├── service.go              # 库存服务
│   ├── alert.go               # 预警提醒
│   └── sync.go                # 跨平台同步
│
├── review/                     # 评价管理
│   ├── service.go              # 评价服务
│   └── response.go             # 自动回复
│
├── integration/                # 第三方平台集成 ⭐
│   ├── connector.go            # 连接器基类
│   ├── shopify/                # Shopify
│   │   ├── api.go
│   │   ├── mapper.go           # 数据映射
│   │   └── webhooks.go         # 回调处理
│   ├── amazon/                 # Amazon Seller
│   ├── shopee/                # Shopee
│   ├── tiktok/                # TikTok Shop
│   └── taobao/                # 淘宝/天猫
│
├── sync/                       # 同步引擎
│   ├── scheduler.go            # 同步调度
│   ├── product_sync.go        # 商品同步
│   ├── order_sync.go          # 订单同步
│   └── inventory_sync.go      # 库存同步
│
├── unified/                    # 统一数据层 ⭐
│   ├── unified_product.go      # 统一商品模型
│   ├── unified_order.go        # 统一订单模型
│   └── unified_inventory.go   # 统一库存模型
│
├── agent/                      # AI Agent ⭐
│   ├── product_agent.go       # 商品运营Agent
│   ├── order_agent.go         # 订单Agent
│   ├── customer_agent.go       # 客服Agent
│   └── insights_agent.go      # 数据洞察Agent
│
└── matching/                   # 对接撮合引擎
    ├── product_index.go        # 商品索引
    └── recommendation.go       # 推荐服务
```

---

## 🔗 第三方平台集成

### 支持的平台

| 平台 | API类型 | 主要功能 |
|------|---------|----------|
| Shopify | REST Admin API | 商品/订单/客户 |
| Amazon | SP-API | 商品/订单/FBA |
| Shopee | Open Platform API | 商品/订单/物流 |
| TikTok Shop | Open API | 商品/订单/达人 |
| Taobao | 淘宝开放平台 | 商品/订单 |

### 连接器设计

```go
// connector.go - 平台连接器接口
type PlatformConnector interface {
    // 连接管理
    Connect(credentials map[string]string) error
    Disconnect() error
    TestConnection() bool
    
    // 商品同步
    FetchProducts() ([]*UnifiedProduct, error)
    PushProduct(product *UnifiedProduct) error
    UpdateInventory(sku string, quantity int) error
    
    // 订单同步
    FetchOrders(status string) ([]*UnifiedOrder, error)
    UpdateOrderStatus(orderID string, status string) error
    
    // 回调处理
    RegisterWebhooks() error
    HandleWebhook(event []byte) error
}

// 工厂函数
func NewConnector(platform string) PlatformConnector {
    switch platform {
    case "shopify": return &ShopifyConnector{}
    case "amazon": return &AmazonConnector{}
    case "shopee": return &ShopeeConnector{}
    // ...
    }
}
```

### 数据同步策略

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        同步策略                                              │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  【实时同步】Webhook - 新订单/支付/退款                                   │
│                                                                          │
│  【定时同步】Cron Job - 商品/库存/评价                                    │
│  ├── 商品上下架: 每5分钟                                                 │
│  ├── 库存变动: 每1分钟                                                   │
│  └── 评价同步: 每10分钟                                                  │
│                                                                          │
│  【手动同步】用户触发 - 全量/增量导入                                     │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 📦 统一数据模型

### 统一商品模型

```go
// unified_product.go
type UnifiedProduct struct {
    // 全局标识
    ID              string            `json:"id"` // GAAS全局ID
    UserID          string            `json:"user_id"` // 店铺所有者
    
    // 来源信息
    SourcePlatforms []string         `json:"source_platforms"` // ["shopify", "amazon"]
    SourceIDs       map[string]string `json:"source_ids"` // {shopify: "123", amazon: "B00xxx"}
    
    // 基本信息
    Name           string   `json:"name"`
    Description    string   `json:"description"`
    Category       string   `json:"category"`
    SubCategory    string   `json:"sub_category"`
    Tags           []string `json:"tags"`
    
    // 媒体
    Images         []string `json:"images"`
    Videos          []string `json:"videos"`
    
    // SKU变体
    Variants        []ProductVariant `json:"variants"`
    
    // 跨平台状态
    Prices          map[string]int64 `json:"prices"` // 各平台价格(分)
    Inventory       map[string]int  `json:"inventory"` // 各平台库存
    Status          map[string]string `json:"status"` // 各平台状态
    
    // AI增强 ⭐
    AIKeywords      []string `json:"ai_keywords"`
    AISummary       string   `json:"ai_summary"`
    MarketingCopy   string   `json:"marketing_copy"`
    Embedding       []float32 `json:"embedding"` // 向量索引
    
    // 时间戳
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
    SyncedAt        time.Time `json:"synced_at"`
}

type ProductVariant struct {
    ID           string            `json:"id"`
    SKU          string            `json:"sku"`
    Attributes   map[string]string `json:"attributes"` // {color: "red", size: "XL"}
    Prices       map[string]int64 `json:"prices"`
    Inventory    map[string]int   `json:"inventory"`
}
```

### 统一订单模型

```go
type UnifiedOrder struct {
    ID              string            `json:"id"`
    UserID          string            `json:"user_id"`
    
    // 来源
    SourcePlatform  string            `json:"source_platform"`
    SourceOrderID  string            `json:"source_order_id"`
    
    // 买家信息
    Customer       CustomerInfo      `json:"customer"`
    
    // 商品
    Items           []OrderItem       `json:"items"`
    
    // 金额
    Subtotal       int64             `json:"subtotal"` // 商品小计
    Shipping       int64             `json:"shipping"` // 运费
    Tax           int64             `json:"tax"` // 税
    Total         int64             `json:"total"` // 总计
    
    // 状态
    Status         string            `json:"status"` // pending/paid/shipped/delivered/refunded
    Fulfillment    string            `json:"fulfillment"`
    
    // 时间
    CreatedAt      time.Time         `json:"created_at"`
    PaidAt         *time.Time        `json:"paid_at,omitempty"`
    ShippedAt      *time.Time        `json:"shipped_at,omitempty"`
}
```

---

## 🤖 AI Agent能力

### 商品运营Agent

```go
type ProductAgent struct {
    llm LLMClient
}

// 核心能力
func (a *ProductAgent) GenerateDescription(ctx context.Context, product *UnifiedProduct) (string, error)
func (a *ProductAgent) ExtractKeywords(ctx context.Context, product *UnifiedProduct) ([]string, error)
func (a *ProductAgent) SuggestPricing(ctx context.Context, product *UnifiedProduct, competitors []Product) (int64, error)
func (a *ProductAgent) OptimizeInventory(ctx context.Context, product *UnifiedProduct, salesData []SalesRecord) (int, error)
```

### 客服Agent

```go
type CustomerAgent struct {
    llm LLMClient
    reviewRepo ReviewRepository
}

// 核心能力
func (a *CustomerAgent) AutoReplyReview(ctx context.Context, review *Review) (string, error)
func (a *CustomerAgent) DetectNegativeReview(ctx context.Context, review *Review) (bool, error)
func (a *CustomerAgent) GenerateFAQ(ctx context.Context, product *UnifiedProduct) ([]FAQ, error)
```

### 数据洞察Agent

```go
type InsightsAgent struct {
    llm LLMClient
    analyticsRepo AnalyticsRepository
}

// 核心能力
func (a *InsightsAgent) GenerateSalesReport(ctx context.Context, shopID string, period string) (*Report, error)
func (a *InsightsAgent) PredictDemand(ctx context.Context, productID string) (*DemandForecast, error)
func (a *InsightsAgent) AnalyzeCompetitors(ctx context.Context, category string) ([]CompetitorInsight, error)
```

---

## 📡 API接口

```yaml
# 店铺管理
GET    /api/v1/ecommerce/shops              # 店铺列表
POST   /api/v1/ecommerce/shops              # 创建店铺
GET    /api/v1/ecommerce/shops/:id          # 店铺详情
PUT    /api/v1/ecommerce/shops/:id          # 更新店铺

# 商品管理
GET    /api/v1/ecommerce/products           # 商品列表
POST   /api/v1/ecommerce/products           # 创建商品
POST   /api/v1/ecommerce/products/import    # 导入(支持多平台)
GET    /api/v1/ecommerce/products/:id      # 商品详情
PUT    /api/v1/ecommerce/products/:id      # 更新商品
DELETE /api/v1/ecommerce/products/:id      # 删除商品

# 第三方平台
POST   /api/v1/ecommerce/integrations/connect    # 连接平台
DELETE /api/v1/ecommerce/integrations/:platform   # 断开平台
POST   /api/v1/ecommerce/integrations/:platform/sync # 触发同步
GET    /api/v1/ecommerce/integrations/:platform/status # 同步状态

# 订单管理
GET    /api/v1/ecommerce/orders            # 订单列表
GET    /api/v1/ecommerce/orders/:id        # 订单详情
PUT    /api/v1/ecommerce/orders/:id/status # 更新状态
POST   /api/v1/ecommerce/orders/:id/refund # 退款

# 库存管理
GET    /api/v1/ecommerce/inventory          # 库存列表
PUT    /api/v1/ecommerce/inventory/:sku    # 更新库存
POST   /api/v1/ecommerce/inventory/sync    # 全量同步

# AI能力
POST   /api/v1/ecommerce/ai/generate-desc  # AI生成描述
POST   /api/v1/ecommerce/ai/suggest-price    # AI定价建议
POST   /api/v1/ecommerce/ai/auto-reply      # AI自动回复

# 对接撮合引擎
POST   /api/v1/ecommerce/products/:id/index # 提交到撮合引擎
DELETE /api/v1/ecommerce/products/:id/index # 从撮合引擎移除
```

---

## 🗄️ 数据库设计

### 核心表

```sql
-- 店铺表
CREATE TABLE ecommerce_shops (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    platform VARCHAR(50), -- GAAS原生店铺为空
    source_id VARCHAR(255), -- 第三方平台ID
    config JSONB, -- 店铺配置
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 统一商品表
CREATE TABLE unified_products (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    shop_id UUID,
    name VARCHAR(500) NOT NULL,
    description TEXT,
    category VARCHAR(100),
    tags TEXT[],
    images JSONB,
    ai_keywords TEXT[],
    ai_summary TEXT,
    marketing_copy TEXT,
    embedding VECTOR(1536), -- pgvector
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    synced_at TIMESTAMP
);

CREATE INDEX idx_unified_products_user ON unified_products(user_id);
CREATE INDEX idx_unified_products_category ON unified_products(category);
CREATE INDEX idx_unified_products_embedding ON unified_products USING ivfflat(embedding vector_cosine_ops);

-- SKU变体表
CREATE TABLE product_variants (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL,
    sku VARCHAR(255) NOT NULL,
    attributes JSONB, -- {color: "red", size: "XL"}
    source_data JSONB, -- 第三方平台原始数据
    created_at TIMESTAMP DEFAULT NOW()
);

-- 跨平台商品映射
CREATE TABLE product_platform_map (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL,
    variant_id UUID,
    platform VARCHAR(50) NOT NULL,
    platform_product_id VARCHAR(255) NOT NULL,
    platform_variant_id VARCHAR(255),
    config JSONB,
    last_synced_at TIMESTAMP,
    UNIQUE(platform, platform_product_id)
);

-- 统一订单表
CREATE TABLE unified_orders (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    shop_id UUID,
    source_platform VARCHAR(50),
    source_order_id VARCHAR(255),
    customer_info JSONB,
    items JSONB,
    subtotal BIGINT,
    shipping BIGINT,
    tax BIGINT,
    total BIGINT,
    status VARCHAR(50),
    fulfillment_status VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW(),
    paid_at TIMESTAMP,
    shipped_at TIMESTAMP,
    UNIQUE(source_platform, source_order_id)
);

-- 库存表
CREATE TABLE inventory (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL,
    variant_id UUID,
    platform VARCHAR(50),
    quantity INT DEFAULT 0,
    reserved INT DEFAULT 0,
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(product_id, variant_id, platform)
);

-- 平台连接配置
CREATE TABLE platform_connections (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    platform VARCHAR(50) NOT NULL,
    credentials JSONB, -- 加密存储
    status VARCHAR(50) DEFAULT 'active',
    last_synced_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(user_id, platform)
);
```

---

## 🔄 工作流程

### 商品上架流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    商品上架流程                                              │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  用户上传商品                                                           │
│       ↓                                                                 │
│  商品信息录入/导入                                                     │
│       ↓                                                                 │
│  AI增强处理                                                            │
│  ├── 生成描述                                                          │
│  ├── 提取关键词                                                        │
│  ├── 生成营销文案                                                      │
│  └── 生成向量embedding                                                 │
│       ↓                                                                 │
│  选择分发渠道                                                          │
│  ├── GAAS Marketplace (撮合引擎)                                       │
│  ├── Shopify                                                           │
│  ├── Amazon                                                            │
│  └── ...                                                               │
│       ↓                                                                 │
│  库存同步                                                              │
│       ↓                                                                 │
│  上架完成 → AI持续监控                                                 │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### 订单处理流程

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    订单处理流程                                              │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  第三方平台下单                                                        │
│       ↓                                                                 │
│  Webhook通知/定时拉取                                                  │
│       ↓                                                                 │
│  订单统一入库 (unified_orders)                                         │
│       ↓                                                                 │
│  AI自动处理                                                            │
│  ├── 异常检测                                                          │
│  ├── 自动分单                                                          │
│  └── 退款预审                                                          │
│       ↓                                                                 │
│  人工处理 (如需)                                                      │
│       ↓                                                                 │
│  状态同步回原平台                                                      │
│       ↓                                                                 │
│  触发营销Agent (复购提醒/评价请求)                                     │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## 💰 AIT代币消耗

| 操作 | AIT消耗 |
|------|---------|
| 商品导入 (per item) | 0.001 AIT |
| AI生成描述 | 0.002 AIT |
| AI关键词提取 | 0.001 AIT |
| AI营销文案 | 0.003 AIT |
| 竞品分析 | 0.005 AIT |
| 数据报告生成 | 0.01 AIT |

---

## ✅ 开发任务

- [ ] 基础CRUD (商品/订单/库存)
- [ ] 第三方平台连接器 (Shopify优先)
- [ ] 数据同步引擎
- [ ] 统一数据模型
- [ ] AI Agent能力
- [ ] 对接撮合引擎
- [ ] Webhook处理

---

## 📄 相关文档

- [撮合引擎](./matching/CLAUDE.md) - 智能撮合
- [营销工作台](../marketing/CLAUDE.md) - 营销分发
- [Marketplace](../marketplace/CLAUDE.md) - 资源市场
