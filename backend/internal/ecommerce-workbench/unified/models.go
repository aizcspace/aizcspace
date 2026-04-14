package unified

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// ============ 统一商品模型 ============

type UnifiedProduct struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID      string    `json:"user_id" gorm:"index;not null"`
	ShopID      string    `json:"shop_id" gorm:"index"`

	// 标准化基础信息
	Name        string    `json:"name"`
	Description string    `json:"description"` // Markdown
	CategoryL1  string    `json:"category_l1"`
	CategoryL2  string    `json:"category_l2"`
	Tags        StringArray `json:"tags" gorm:"type:text[]"`

	// 变体
	Variants []Variant `json:"variants" gorm:"-"`

	// 媒体
	Images []Image `json:"images" gorm:"-"`
	Videos []Video `json:"videos" gorm:"-"`

	// 来源追溯
	Sources []ProductSource `json:"sources" gorm:"-"`

	// AI增强
	Summary       string    `json:"summary"`
	Keywords      StringArray `json:"keywords" gorm:"type:text[]"`
	MarketingCopy string    `json:"marketing_copy"`
	TargetUsers   StringArray `json:"target_users" gorm:"type:text[]"`
	Embedding     []float32 `json:"embedding" gorm:"type:vector(1536)"`

	// 聚合
	AggregatedID string   `json:"aggregated_id"`
	RelatedIDs   StringArray `json:"related_ids" gorm:"type:uuid[]"`

	// 状态
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	SyncedAt  time.Time `json:"synced_at"`
}

func (UnifiedProduct) TableName() string {
	return "unified_products"
}

type Variant struct {
	ID         string            `json:"id"`
	SKU        string            `json:"sku"`
	Attributes map[string]string `json:"attributes"`
	Prices     map[string]int64  `json:"prices"`
	Inventory  map[string]int    `json:"inventory"`
}

type Image struct {
	URL         string `json:"url"`
	AltText     string `json:"alt_text"`
	Position    int    `json:"position"`
	SourceURL  string `json:"source_url,omitempty"`
}

type Video struct {
	URL       string `json:"url"`
	Thumbnail string `json:"thumbnail"`
}

type ProductSource struct {
	Platform      string          `json:"platform"`
	ProductID    string          `json:"product_id"`
	VariantIDs   []string        `json:"variant_ids"`
	RawData      json.RawMessage `json:"raw_data"`
	LastSyncedAt time.Time       `json:"last_synced_at"`
}

// ============ 统一订单模型 ============

type UnifiedOrder struct {
	ID             string     `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID         string     `json:"user_id" gorm:"index;not null"`
	ShopID         string     `json:"shop_id" gorm:"index"`

	// 来源
	SourcePlatform string     `json:"source_platform"`
	SourceOrderID string     `json:"source_order_id"`

	// 客户
	Customer Customer `json:"customer" gorm:"-"`

	// 序列化存储
	CustomerInfo string `json:"-" gorm:"column:customer;type:jsonb"`

	// 商品
	Items []OrderItem `json:"items" gorm:"-"`

	// 序列化存储
	ItemsInfo string `json:"-" gorm:"column:items;type:jsonb"`

	// 金额
	Subtotal int64 `json:"subtotal"`
	Shipping int64 `json:"shipping"`
	Tax      int64 `json:"tax"`
	Discount int64 `json:"discount"`
	Total    int64 `json:"total"`

	// 地址
	ShippingAddress Address `json:"shipping_address" gorm:"-"`

	// 序列化存储
	ShippingAddressInfo string `json:"-" gorm:"column:shipping_address;type:jsonb"`

	// 状态
	Status           string `json:"status"`
	FulfillmentStatus string `json:"fulfillment_status"`

	// 时间
	CreatedAt      time.Time  `json:"created_at"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
	ShippedAt      *time.Time `json:"shipped_at,omitempty"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
}

func (UnifiedOrder) TableName() string {
	return "unified_orders"
}

type Customer struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
}

type OrderItem struct {
	ProductID    string `json:"product_id"`
	VariantID    string `json:"variant_id"`
	Name         string `json:"name"`
	SKU          string `json:"sku"`
	Quantity     int    `json:"quantity"`
	UnitPrice    int64  `json:"unit_price"`
	TotalPrice   int64  `json:"total_price"`
	ImageURL     string `json:"image_url"`
}

type Address struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Address1    string `json:"address1"`
	Address2    string `json:"address2"`
	City        string `json:"city"`
	Province    string `json:"province"`
	PostalCode  string `json:"postal_code"`
	Country     string `json:"country"`
	CountryCode string `json:"country_code"`
	Phone       string `json:"phone"`
}

// ============ 统一评价模型 ============

type UnifiedReview struct {
	ID             string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID         string    `json:"user_id" gorm:"index;not null"`
	ShopID         string    `json:"shop_id" gorm:"index"`
	ProductID      string    `json:"product_id" gorm:"index;not null"`
	SourcePlatform string    `json:"source_platform"`
	SourceReviewID string    `json:"source_review_id"`
	CustomerName   string    `json:"customer_name"`
	Rating         int       `json:"rating"`
	Title          string    `json:"title"`
	Content        string    `json:"content"`
	Status         string    `json:"status"`
	VendorResponse string    `json:"vendor_response"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	SyncedAt       time.Time `json:"synced_at"`
}

func (UnifiedReview) TableName() string {
	return "unified_reviews"
}

// ============ 统一库存模型 ============

type UnifiedInventory struct {
	ID          string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProductID   string `json:"product_id" gorm:"index;not null"`
	VariantID   string `json:"variant_id" gorm:"index"`

	// 跨平台库存 (序列化存储)
	Quantities string `json:"-" gorm:"column:quantities;type:jsonb"`

	// 聚合库存
	TotalQuantity     int `json:"total_quantity"`
	ReservedQuantity  int `json:"reserved_quantity"`
	AvailableQuantity int `json:"available_quantity"`

	// 预警
	LowStockThreshold int  `json:"low_stock_threshold"`
	IsLowStock        bool `json:"is_low_stock"`

	UpdatedAt time.Time `json:"updated_at"`
}

func (UnifiedInventory) TableName() string {
	return "unified_inventory"
}

// GetQuantities 返回反序列化后的库存映射
func (i *UnifiedInventory) GetQuantities() map[string]int {
	var m map[string]int
	if i.Quantities != "" {
		json.Unmarshal([]byte(i.Quantities), &m)
	}
	return m
}

// SetQuantities 设置库存映射
func (i *UnifiedInventory) SetQuantities(m map[string]int) {
	data, _ := json.Marshal(m)
	i.Quantities = string(data)
}

// ============ 跨平台映射 ============

type ProductPlatformMap struct {
	ID                 string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProductID          string         `json:"product_id" gorm:"not null"`
	VariantID          string         `json:"variant_id"`
	Platform           string         `json:"platform" gorm:"not null"`
	PlatformProductID  string         `json:"platform_product_id" gorm:"not null"`
	PlatformVariantID  string         `json:"platform_variant_id"`
	RawData            string         `json:"raw_data" gorm:"type:jsonb"`
	LastSyncedAt       *time.Time     `json:"last_synced_at"`

	UniqueConstraint []string `gorm:"uniqueIndex:idx_platform_product"`
}

func (ProductPlatformMap) TableName() string {
	return "product_platform_map"
}

// ============ 辅助类型 ============

// StringArray 用于GORM自动序列化string数组
type StringArray []string

func (s *StringArray) Scan(value interface{}) error {
	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, s)
	case string:
		return json.Unmarshal([]byte(v), s)
	}
	return nil
}

func (s StringArray) Value() (interface{}, error) {
	if len(s) == 0 {
		return "[]", nil
	}
	return json.Marshal(s)
}

// ============ GORM钩子 ============

func (p *UnifiedProduct) AfterFind(tx *gorm.DB) error {
	// 反序列化Sources
	var sources []ProductSource
	if len(p.Sources) > 0 {
		data, _ := json.Marshal(p.Sources)
		json.Unmarshal(data, &sources)
	}
	p.Sources = sources

	// 反序列化Images
	var images []Image
	imgData, _ := json.Marshal(p.Images)
	json.Unmarshal(imgData, &images)
	p.Images = images

	return nil
}

func (o *UnifiedOrder) AfterFind(tx *gorm.DB) error {
	// 反序列化Customer
	if o.CustomerInfo != "" {
		json.Unmarshal([]byte(o.CustomerInfo), &o.Customer)
	}
	// 反序列化Items
	if o.ItemsInfo != "" {
		json.Unmarshal([]byte(o.ItemsInfo), &o.Items)
	}
	// 反序列化ShippingAddress
	if o.ShippingAddressInfo != "" {
		json.Unmarshal([]byte(o.ShippingAddressInfo), &o.ShippingAddress)
	}
	return nil
}
