// Package shopify provides Shopify integration via REST Admin API
package shopify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"gaas-platform/backend/internal/ecommerce-workbench/sync"
)

// ShopifyConnector implements PlatformConnector for Shopify
type ShopifyConnector struct {
	baseURL    string
	apiKey     string
	apiSecret  string
	httpClient *http.Client
}

// NewShopifyConnector creates a new Shopify connector
func NewShopifyConnector(apiKey, apiSecret, shopName string) *ShopifyConnector {
	return &ShopifyConnector{
		baseURL:    "https://" + shopName + ".myshopify.com",
		apiKey:     apiKey,
		apiSecret:  apiSecret,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// GetPlatformName returns the platform name
func (c *ShopifyConnector) GetPlatformName() string {
	return "shopify"
}

// Connect initializes the connector with credentials
func (c *ShopifyConnector) Connect(credentials map[string]string) error {
	c.apiKey = credentials["api_key"]
	c.apiSecret = credentials["api_secret"]
	shopName := credentials["shop_name"]
	if shopName != "" {
		c.baseURL = "https://" + shopName + ".myshopify.com"
	}
	if c.baseURL == "" {
		return fmt.Errorf("shopify connector requires shop_name")
	}
	return nil
}

// Disconnect clears the session
func (c *ShopifyConnector) Disconnect() error {
	c.apiKey = ""
	c.apiSecret = ""
	return nil
}

// TestConnection verifies the connector is configured
func (c *ShopifyConnector) TestConnection() bool {
	return c.apiKey != "" && c.baseURL != ""
}

// FetchProducts fetches products from Shopify
func (c *ShopifyConnector) FetchProducts(page, pageSize int) (*sync.ProductList, error) {
	if pageSize <= 0 {
		pageSize = 50
	}
	if page <= 0 {
		page = 1
	}

	limit := pageSize
	if limit > 250 {
		limit = 250
	}

	u := c.baseURL + "/admin/api/2024-01/products.json?limit=" + strconv.Itoa(limit)
	if page > 1 {
		u += "&page_info=" + url.QueryEscape(strconv.Itoa(page))
	}

	var result struct {
		Products []shopifyProduct `json:"products"`
	}
	if err := c.doRequest(context.Background(), http.MethodGet, u, nil, &result); err != nil {
		return nil, err
	}

	items := make([]*sync.Product, 0, len(result.Products))
	for _, p := range result.Products {
		items = append(items, c.toSyncProduct(p))
	}

	return &sync.ProductList{
		Items:      items,
		TotalCount: len(items),
		HasMore:    len(items) >= limit,
	}, nil
}

// FetchProductDetail fetches product detail
func (c *ShopifyConnector) FetchProductDetail(productID string) (*sync.Product, error) {
	u := fmt.Sprintf("%s/admin/api/2024-01/products/%s.json", c.baseURL, productID)
	var result struct {
		Product shopifyProduct `json:"product"`
	}
	if err := c.doRequest(context.Background(), http.MethodGet, u, nil, &result); err != nil {
		return nil, err
	}
	return c.toSyncProduct(result.Product), nil
}

// PushProduct pushes product to Shopify
func (c *ShopifyConnector) PushProduct(product *sync.Product) error {
	u := c.baseURL + "/admin/api/2024-01/products.json"
	payload := map[string]interface{}{"product": c.fromSyncProduct(product)}
	var result struct {
		Product shopifyProduct `json:"product"`
	}
	return c.doRequest(context.Background(), http.MethodPost, u, payload, &result)
}

// UpdateProduct updates product
func (c *ShopifyConnector) UpdateProduct(productID string, product *sync.Product) error {
	u := fmt.Sprintf("%s/admin/api/2024-01/products/%s.json", c.baseURL, productID)
	payload := map[string]interface{}{"product": c.fromSyncProduct(product)}
	var result struct {
		Product shopifyProduct `json:"product"`
	}
	return c.doRequest(context.Background(), http.MethodPut, u, payload, &result)
}

// DeleteProduct deletes product
func (c *ShopifyConnector) DeleteProduct(productID string) error {
	u := fmt.Sprintf("%s/admin/api/2024-01/products/%s.json", c.baseURL, productID)
	return c.doRequest(context.Background(), http.MethodDelete, u, nil, nil)
}

// FetchOrders fetches orders (implements sync.PlatformCollector)
func (c *ShopifyConnector) FetchOrders(status string, since time.Time) (*sync.OrderList, error) {
	return c.fetchOrdersWithPagination(1, 250)
}

func (c *ShopifyConnector) fetchOrdersWithPagination(page, pageSize int) (*sync.OrderList, error) {
	if pageSize <= 0 {
		pageSize = 50
	}
	if page <= 0 {
		page = 1
	}
	limit := pageSize
	if limit > 250 {
		limit = 250
	}

	u := c.baseURL + "/admin/api/2024-01/orders.json?status=any&limit=" + strconv.Itoa(limit)
	if page > 1 {
		u += "&page_info=" + url.QueryEscape(strconv.Itoa(page))
	}

	var result struct {
		Orders []shopifyOrder `json:"orders"`
	}
	if err := c.doRequest(context.Background(), http.MethodGet, u, nil, &result); err != nil {
		return nil, err
	}

	items := make([]*sync.Order, 0, len(result.Orders))
	for _, o := range result.Orders {
		items = append(items, c.toSyncOrder(o))
	}

	return &sync.OrderList{
		Items:      items,
		TotalCount: len(items),
		HasMore:    len(items) >= limit,
	}, nil
}

// UpdateOrderStatus updates order status (fulfillment or cancellation)
func (c *ShopifyConnector) UpdateOrderStatus(orderID string, status string) error {
	switch status {
	case "cancelled":
		u := fmt.Sprintf("%s/admin/api/2024-01/orders/%s/cancel.json", c.baseURL, orderID)
		return c.doRequest(context.Background(), http.MethodPost, u, nil, nil)
	case "closed":
		u := fmt.Sprintf("%s/admin/api/2024-01/orders/%s/close.json", c.baseURL, orderID)
		return c.doRequest(context.Background(), http.MethodPost, u, nil, nil)
	case "open":
		u := fmt.Sprintf("%s/admin/api/2024-01/orders/%s/open.json", c.baseURL, orderID)
		return c.doRequest(context.Background(), http.MethodPost, u, nil, nil)
	default:
		return fmt.Errorf("unsupported order status transition: %s", status)
	}
}

// FetchInventory fetches inventory for a SKU
func (c *ShopifyConnector) FetchInventory(sku string) (*sync.Inventory, error) {
	u := c.baseURL + "/admin/api/2024-01/inventory_levels.json?inventory_item_ids=" + url.QueryEscape(sku)
	var result struct {
		InventoryLevels []struct {
			InventoryItemID int64 `json:"inventory_item_id"`
			Available       int   `json:"available"`
		} `json:"inventory_levels"`
	}
	if err := c.doRequest(context.Background(), http.MethodGet, u, nil, &result); err != nil {
		return nil, err
	}

	if len(result.InventoryLevels) == 0 {
		return &sync.Inventory{SKU: sku, Quantity: 0, Available: 0, UpdatedAt: time.Now()}, nil
	}

	return &sync.Inventory{
		SKU:       sku,
		Quantity:  result.InventoryLevels[0].Available,
		Available: result.InventoryLevels[0].Available,
		UpdatedAt: time.Now(),
	}, nil
}

// UpdateInventory updates inventory quantity
func (c *ShopifyConnector) UpdateInventory(sku string, quantity int) error {
	return fmt.Errorf("not implemented: Shopify inventory update requires location_id and inventory_item_id mapping")
}

func (c *ShopifyConnector) doRequest(ctx context.Context, method, url string, payload interface{}, result interface{}) error {
	var body []byte
	var err error
	if payload != nil {
		body, err = json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("failed to marshal request: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Shopify-Access-Token", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("shopify API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("shopify API returned status %d", resp.StatusCode)
	}

	if result != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}
	return nil
}

type shopifyProduct struct {
	ID          int64                  `json:"id"`
	Title       string                 `json:"title"`
	BodyHTML    string                 `json:"body_html"`
	Vendor      string                 `json:"vendor"`
	ProductType string                 `json:"product_type"`
	Tags        string                 `json:"tags"`
	Images      []struct {
		Src string `json:"src"`
	} `json:"images"`
	Variants []struct {
		ID        int64  `json:"id"`
		Title     string `json:"title"`
		SKU       string `json:"sku"`
		Price     string `json:"price"`
		Inventory int    `json:"inventory_quantity"`
	} `json:"variants"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type shopifyOrder struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	Email             string `json:"email"`
	FinancialStatus   string `json:"financial_status"`
	FulfillmentStatus string `json:"fulfillment_status"`
	Currency          string `json:"currency"`
	SubtotalPrice     string `json:"subtotal_price"`
	TotalShipping     string `json:"total_shipping"`
	TotalTax          string `json:"total_tax"`
	TotalDiscounts    string `json:"total_discounts"`
	TotalPrice        string `json:"total_price"`
	CreatedAt         time.Time `json:"created_at"`
	Customer          *struct {
		ID        int64  `json:"id"`
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Phone     string `json:"phone"`
	} `json:"customer"`
	LineItems []struct {
		ProductID int64  `json:"product_id"`
		VariantID int64  `json:"variant_id"`
		Title     string `json:"title"`
		SKU       string `json:"sku"`
		Quantity  int    `json:"quantity"`
		Price     string `json:"price"`
	} `json:"line_items"`
	ShippingAddress *struct {
		FirstName   string `json:"first_name"`
		LastName    string `json:"last_name"`
		Address1    string `json:"address1"`
		Address2    string `json:"address2"`
		City        string `json:"city"`
		Province    string `json:"province"`
		Zip         string `json:"zip"`
		Country     string `json:"country"`
		CountryCode string `json:"country_code"`
		Phone       string `json:"phone"`
	} `json:"shipping_address"`
}

func (c *ShopifyConnector) toSyncProduct(p shopifyProduct) *sync.Product {
	images := make([]string, 0, len(p.Images))
	for _, img := range p.Images {
		images = append(images, img.Src)
	}

	variants := make([]sync.ProductVariant, 0, len(p.Variants))
	for _, v := range p.Variants {
		priceFloat, _ := strconv.ParseFloat(v.Price, 64)
		variants = append(variants, sync.ProductVariant{
			ID:        strconv.FormatInt(v.ID, 10),
			SKU:       v.SKU,
			Price:     int64(priceFloat * 100),
			Inventory: v.Inventory,
		})
	}

	tags := []string{}
	if p.Tags != "" {
		tags = append(tags, p.Tags)
	}

	return &sync.Product{
		ID:          strconv.FormatInt(p.ID, 10),
		Name:        p.Title,
		Description: p.BodyHTML,
		Brand:       p.Vendor,
		Category:    p.ProductType,
		Tags:        tags,
		Images:      images,
		Variants:    variants,
		Status:      p.Status,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
		RawData: map[string]interface{}{
			"shopify_id": p.ID,
		},
	}
}

func (c *ShopifyConnector) fromSyncProduct(p *sync.Product) map[string]interface{} {
	images := make([]map[string]string, 0, len(p.Images))
	for _, img := range p.Images {
		images = append(images, map[string]string{"src": img})
	}

	variants := make([]map[string]interface{}, 0, len(p.Variants))
	for _, v := range p.Variants {
		variants = append(variants, map[string]interface{}{
			"title":             v.SKU,
			"sku":               v.SKU,
			"price":             fmt.Sprintf("%.2f", float64(v.Price)/100),
			"inventory_quantity": v.Inventory,
		})
	}

	return map[string]interface{}{
		"title":       p.Name,
		"body_html":   p.Description,
		"vendor":      p.Brand,
		"product_type": p.Category,
		"tags":        p.Tags,
		"images":      images,
		"variants":    variants,
		"status":      p.Status,
	}
}

func (c *ShopifyConnector) toSyncOrder(o shopifyOrder) *sync.Order {
	items := make([]sync.OrderItem, 0, len(o.LineItems))
	for _, li := range o.LineItems {
		priceFloat, _ := strconv.ParseFloat(li.Price, 64)
		total := int64(priceFloat * 100) * int64(li.Quantity)
		items = append(items, sync.OrderItem{
			ProductID:  strconv.FormatInt(li.ProductID, 10),
			VariantID:  strconv.FormatInt(li.VariantID, 10),
			Name:       li.Title,
			SKU:        li.SKU,
			Quantity:   li.Quantity,
			UnitPrice:  int64(priceFloat * 100),
			TotalPrice: total,
		})
	}

	subtotal, _ := strconv.ParseFloat(o.SubtotalPrice, 64)
	shipping, _ := strconv.ParseFloat(o.TotalShipping, 64)
	tax, _ := strconv.ParseFloat(o.TotalTax, 64)
	discount, _ := strconv.ParseFloat(o.TotalDiscounts, 64)
	total, _ := strconv.ParseFloat(o.TotalPrice, 64)

	var customer sync.OrderCustomer
	if o.Customer != nil {
		customer = sync.OrderCustomer{
			ID:        strconv.FormatInt(o.Customer.ID, 10),
			Email:     o.Customer.Email,
			FirstName: o.Customer.FirstName,
			LastName:  o.Customer.LastName,
			Phone:     o.Customer.Phone,
		}
	}

	var addr sync.ShippingAddress
	if o.ShippingAddress != nil {
		addr = sync.ShippingAddress{
			FirstName:   o.ShippingAddress.FirstName,
			LastName:    o.ShippingAddress.LastName,
			Address1:    o.ShippingAddress.Address1,
			Address2:    o.ShippingAddress.Address2,
			City:        o.ShippingAddress.City,
			Province:    o.ShippingAddress.Province,
			PostalCode:  o.ShippingAddress.Zip,
			Country:     o.ShippingAddress.Country,
			CountryCode: o.ShippingAddress.CountryCode,
			Phone:       o.ShippingAddress.Phone,
		}
	}

	return &sync.Order{
		ID:                strconv.FormatInt(o.ID, 10),
		OrderNumber:       o.Name,
		Status:            o.FulfillmentStatus,
		FinancialStatus:   o.FinancialStatus,
		FulfillmentStatus: o.FulfillmentStatus,
		Customer:          customer,
		Email:             o.Email,
		Currency:          o.Currency,
		Items:             items,
		Subtotal:          int64(subtotal * 100),
		Shipping:          int64(shipping * 100),
		Tax:               int64(tax * 100),
		Discount:          int64(discount * 100),
		Total:             int64(total * 100),
		ShippingAddress:   addr,
		CreatedAt:         o.CreatedAt,
	}
}

// FetchOrderDetail fetches a single order by ID
func (c *ShopifyConnector) FetchOrderDetail(orderID string) (*sync.Order, error) {
	u := fmt.Sprintf("%s/admin/api/2024-01/orders/%s.json", c.baseURL, orderID)
	var result struct {
		Order shopifyOrder `json:"order"`
	}
	if err := c.doRequest(context.Background(), http.MethodGet, u, nil, &result); err != nil {
		return nil, err
	}
	return c.toSyncOrder(result.Order), nil
}

// FetchReviews returns an empty list (Shopify does not expose reviews via Admin API)
func (c *ShopifyConnector) FetchReviews(productID string) (*sync.ReviewList, error) {
	return &sync.ReviewList{Items: []*sync.Review{}, HasMore: false}, nil
}

// RegisterWebhooks registers Shopify webhooks
func (c *ShopifyConnector) RegisterWebhooks() error {
	return fmt.Errorf("not implemented: Shopify webhook registration requires topic definitions")
}

// HandleWebhook processes a Shopify webhook payload
func (c *ShopifyConnector) HandleWebhook(event []byte) error {
	var payload struct {
		Topic string `json:"topic"`
	}
	if err := json.Unmarshal(event, &payload); err != nil {
		return fmt.Errorf("invalid webhook payload: %w", err)
	}
	return nil
}
