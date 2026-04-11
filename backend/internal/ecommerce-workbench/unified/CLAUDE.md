# E-commerce Workbench - 统一数据层

> 版本: v1.0 | 更新: 2026-03-28

## 模块职责

统一数据层将来自不同第三方平台的商品/订单/库存等数据标准化为统一格式。

## 统一商品模型

```go
// unified_product.go
type UnifiedProduct struct {
    ID           string   `json:"id" gorm:"primaryKey"`
    UserID      string   `json:"user_id" gorm:"index"`
    ShopID      string   `json:"shop_id" gorm:"index"`
    
    // 标准化基础信息
    Name           string   `json:"name"`
    Description    string   `json:"description"` // Markdown
    CategoryL1     string   `json:"category_l1"`
    CategoryL2     string   `json:"category_l2"`
    Tags           []string `json:"tags"`
    
    // 变体
    Variants []Variant `json:"variants"`
    
    // 媒体
    Images []Image `json:"images"`
    Videos []Video `json:"videos"`
    
    // 来源追溯
    Sources []ProductSource `json:"sources"`
    
    // AI增强
    Summary       string    `json:"summary"`
    Keywords      []string  `json:"keywords"`
    MarketingCopy string    `json:"marketing_copy"`
    TargetUsers   []string  `json:"target_users"`
    Embedding     []float32 `json:"embedding" gorm:"type:vector(1536)"`
    
    // 聚合
    AggregatedID string   `json:"aggregated_id"`
    RelatedIDs   []string `json:"related_ids"`
    
    // 状态
    Status    string    `json:"status"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    SyncedAt  time.Time `json:"synced_at"`
}

type ProductSource struct {
    Platform       string    `json:"platform"`
    ProductID      string    `json:"product_id"`
    VariantIDs     []string  `json:"variant_ids"`
    RawData        JSONB     `json:"raw_data"`
    LastSyncedAt   time.Time `json:"last_synced_at"`
}
```

## 统一订单模型

```go
type UnifiedOrder struct {
    ID              string     `json:"id" gorm:"primaryKey"`
    UserID          string     `json:"user_id" gorm:"index"`
    ShopID          string     `json:"shop_id" gorm:"index"`
    
    // 来源
    SourcePlatform  string     `json:"source_platform"`
    SourceOrderID  string     `json:"source_order_id"`
    
    // 客户
    Customer        Customer   `json:"customer"`
    
    // 商品
    Items          []OrderItem `json:"items"`
    
    // 金额
    Subtotal       int64      `json:"subtotal"`
    Shipping       int64      `json:"shipping"`
    Tax            int64      `json:"tax"`
    Discount       int64      `json:"discount"`
    Total          int64      `json:"total"`
    
    // 地址
    ShippingAddress Address   `json:"shipping_address"`
    
    // 状态
    Status          string     `json:"status"`
    FulfillmentStatus string   `json:"fulfillment_status"`
    
    // 时间
    CreatedAt      time.Time  `json:"created_at"`
    PaidAt         *time.Time `json:"paid_at,omitempty"`
    ShippedAt      *time.Time `json:"shipped_at,omitempty"`
    DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
}
```

## 统一库存模型

```go
type UnifiedInventory struct {
    ID          string `json:"id" gorm:"primaryKey"`
    ProductID   string `json:"product_id" gorm:"index"`
    VariantID   string `json:"variant_id" gorm:"index"`
    
    // 跨平台库存
    Quantities map[string]int `json:"quantities"` // {shopify: 100, amazon: 50}
    
    // 聚合库存
    TotalQuantity   int `json:"total_quantity"`
    ReservedQuantity int `json:"reserved_quantity"`
    AvailableQuantity int `json:"available_quantity"`
    
    // 预警
    LowStockThreshold int `json:"low_stock_threshold"`
    IsLowStock        bool `json:"is_low_stock"`
    
    UpdatedAt time.Time `json:"updated_at"`
}
```

## 数据库表设计

```sql
-- 统一商品表
CREATE TABLE unified_products (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    shop_id UUID,
    name VARCHAR(500) NOT NULL,
    description TEXT,
    category_l1 VARCHAR(100),
    category_l2 VARCHAR(100),
    tags TEXT[],
    images JSONB,
    videos JSONB,
    
    -- AI增强
    summary TEXT,
    keywords TEXT[],
    marketing_copy TEXT,
    target_users TEXT[],
    embedding vector(1536),
    
    -- 聚合
    aggregated_id UUID,
    related_ids UUID[],
    
    -- 状态
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    synced_at TIMESTAMP
);

CREATE INDEX idx_products_user ON unified_products(user_id);
CREATE INDEX idx_products_category ON unified_products(category_l1, category_l2);
CREATE INDEX idx_products_embedding ON unified_products USING ivfflat(embedding vector_cosine_ops);

-- 跨平台商品映射
CREATE TABLE product_platform_map (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL,
    variant_id UUID,
    platform VARCHAR(50) NOT NULL,
    platform_product_id VARCHAR(255) NOT NULL,
    platform_variant_id VARCHAR(255),
    raw_data JSONB,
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
    customer JSONB,
    items JSONB,
    subtotal BIGINT,
    shipping BIGINT,
    tax BIGINT,
    discount BIGINT,
    total BIGINT,
    shipping_address JSONB,
    status VARCHAR(50),
    fulfillment_status VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW(),
    paid_at TIMESTAMP,
    shipped_at TIMESTAMP,
    UNIQUE(source_platform, source_order_id)
);

-- 统一库存表
CREATE TABLE unified_inventory (
    id UUID PRIMARY KEY,
    product_id UUID NOT NULL,
    variant_id UUID,
    quantities JSONB,
    total_quantity INT,
    reserved_quantity INT DEFAULT 0,
    available_quantity INT,
    low_stock_threshold INT DEFAULT 10,
    is_low_stock BOOLEAN DEFAULT FALSE,
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(product_id, variant_id)
);
```

## 字段映射规则

```go
// shopify/map_product.go
var shopifyToUnified = map[string]string{
    "title":        "Name",
    "body_html":    "Description",
    "product_type": "CategoryL1",
    "tags":         "Tags",
    "variants":     "Variants",
    "images":       "Images",
}

// amazon/map_product.go  
var amazonToUnified = map[string]string{
    "item_name":            "Name",
    "description":          "Description",
    "bullet_points":        "Tags",
    "manufacturer":         "Brand",
    "vivan_date":          "CategoryL1",
}

// 内容转换
func convertDescription(html string) string {
    // HTML → Markdown
    // 清理恶意脚本
    // 提取关键信息
}
```
