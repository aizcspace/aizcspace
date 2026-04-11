package sync

import (
	"encoding/json"
	"time"

)

// 平台数据采集器接口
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

// 产品列表
type ProductList struct {
	Items      []*Product `json:"items"`
	TotalCount int        `json:"total_count"`
	HasMore    bool       `json:"has_more"`
}

// 产品
type Product struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Brand       string                 `json:"brand"`
	Category    string                 `json:"category"`
	Tags        []string               `json:"tags"`
	Images      []string               `json:"images"`
	Variants    []ProductVariant       `json:"variants"`
	Status      string                 `json:"status"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	RawData     map[string]interface{} `json:"raw_data"`
}

// SKU变体
type ProductVariant struct {
	ID         string            `json:"id"`
	SKU        string            `json:"sku"`
	Attributes map[string]string `json:"attributes"`
	Price      int64             `json:"price"`
	Inventory  int               `json:"inventory"`
}

// 库存
type Inventory struct {
	SKU             string `json:"sku"`
	Quantity        int    `json:"quantity"`
	ReservedQuantity int   `json:"reserved_quantity"`
	Available       int    `json:"available"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// 订单列表
type OrderList struct {
	Items      []*Order `json:"items"`
	TotalCount int      `json:"total_count"`
	HasMore    bool     `json:"has_more"`
}

// 订单
type Order struct {
	ID                string          `json:"id"`
	OrderNumber       string          `json:"order_number"`
	Status            string          `json:"status"`
	FinancialStatus   string          `json:"financial_status"`
	FulfillmentStatus string          `json:"fulfillment_status"`
	Customer          OrderCustomer   `json:"customer"`
	Email             string          `json:"email"`
	Currency          string            `json:"currency"`
	Items             []OrderItem     `json:"items"`
	Subtotal          int64           `json:"subtotal"`
	Shipping          int64           `json:"shipping"`
	Tax               int64           `json:"tax"`
	Discount          int64           `json:"discount"`
	Total             int64           `json:"total"`
	ShippingAddress   ShippingAddress `json:"shipping_address"`
	CreatedAt         time.Time       `json:"created_at"`
	PaidAt            *time.Time      `json:"paid_at,omitempty"`
	RawData           json.RawMessage `json:"raw_data,omitempty"`
}

type OrderCustomer struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
}

type OrderItem struct {
	ProductID   string `json:"product_id"`
	VariantID   string `json:"variant_id"`
	Name        string `json:"name"`
	SKU         string `json:"sku"`
	Quantity    int    `json:"quantity"`
	UnitPrice   int64  `json:"unit_price"`
	TotalPrice  int64  `json:"total_price"`
	ImageURL    string `json:"image_url"`
}

type ShippingAddress struct {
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

// 评价列表
type ReviewList struct {
	Items   []*Review `json:"items"`
	HasMore bool      `json:"has_more"`
}

// 评价
type Review struct {
	ID         string    `json:"id"`
	ProductID  string    `json:"product_id"`
	Customer   string    `json:"customer"`
	Rating     int       `json:"rating"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	VendorResponse string `json:"vendor_response,omitempty"`
}
