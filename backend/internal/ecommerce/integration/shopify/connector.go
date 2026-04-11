// Package shopify provides Shopify platform integration
package shopify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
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
		baseURL:    "https://" + shopName + ".myshopify.com/admin/api/2024-01",
		apiKey:     apiKey,
		apiSecret:  apiSecret,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// GetPlatformName returns the platform name
func (c *ShopifyConnector) GetPlatformName() string {
	return "shopify"
}

// makeRequest makes HTTP request to Shopify API
func (c *ShopifyConnector) makeRequest(method, endpoint string, body interface{}) ([]byte, error) {
	url := c.baseURL + endpoint
	
	var bodyJSON []byte
	var err error
	if body != nil {
		bodyJSON, err = json.Marshal(body)
		if err != nil {
			return nil, err
		}
	}
	
	req, err := http.NewRequest(method, url, bytes.NewBuffer(bodyJSON))
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("X-Shopify-Access-Token", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("shopify API error: %s", resp.Status)
	}
	
	var result bytes.Buffer
	_, err = result.ReadFrom(resp.Body)
	if err != nil {
		return nil, err
	}
	
	return result.Bytes(), nil
}

// FetchProducts fetches products from Shopify
func (c *ShopifyConnector) FetchProducts(page, pageSize int) (*sync.ProductList, error) {
	endpoint := fmt.Sprintf("/products.json?limit=%d&page=%d", pageSize, page)
	data, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	
	var result struct {
		Products []ShopifyProduct `json:"products"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	
	products := make([]*sync.Product, len(result.Products))
	for i, p := range result.Products {
		products[i] = c.mapProduct(&p)
	}
	
	return &sync.ProductList{
		Items:      products,
		TotalCount: len(products),
		HasMore:    len(products) == pageSize,
	}, nil
}

// FetchProductDetail fetches product detail
func (c *ShopifyConnector) FetchProductDetail(productID string) (*sync.Product, error) {
	endpoint := fmt.Sprintf("/products/%s.json", productID)
	data, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	
	var result struct {
		Product ShopifyProduct `json:"product"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	
	return c.mapProduct(&result.Product), nil
}

// PushProduct pushes product to Shopify
func (c *ShopifyConnector) PushProduct(product *sync.Product) error {
	shopifyProduct := c.unmapProduct(product)
	body := map[string]interface{}{"product": shopifyProduct}
	
	_, err := c.makeRequest("POST", "/products.json", body)
	return err
}

// UpdateProduct updates product
func (c *ShopifyConnector) UpdateProduct(productID string, product *sync.Product) error {
	shopifyProduct := c.unmapProduct(product)
	shopifyProduct.ID, _ = strconv.ParseInt(productID, 10, 64)
	body := map[string]interface{}{"product": shopifyProduct}
	
	endpoint := fmt.Sprintf("/products/%s.json", productID)
	_, err := c.makeRequest("PUT", endpoint, body)
	return err
}

// DeleteProduct deletes product
func (c *ShopifyConnector) DeleteProduct(productID string) error {
	endpoint := fmt.Sprintf("/products/%s.json", productID)
	_, err := c.makeRequest("DELETE", endpoint, nil)
	return err
}

// FetchOrders fetches orders
func (c *ShopifyConnector) FetchOrders(page, pageSize int) (*sync.OrderList, error) {
	endpoint := fmt.Sprintf("/orders.json?limit=%d&page=%d", pageSize, page)
	data, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	
	var result struct {
		Orders []ShopifyOrder `json:"orders"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	
	orders := make([]*sync.Order, len(result.Orders))
	for i, o := range result.Orders {
		orders[i] = c.mapOrder(&o)
	}
	
	return &sync.OrderList{
		Items:      orders,
		TotalCount: len(orders),
		HasMore:    len(orders) == pageSize,
	}, nil
}

// UpdateOrderStatus updates order status
func (c *ShopifyConnector) UpdateOrderStatus(orderID string, status string) error {
	endpoint := fmt.Sprintf("/orders/%s.json", orderID)
	body := map[string]interface{}{
		"order": map[string]interface{}{
			"fulfillment_status": status,
		},
	}
	_, err := c.makeRequest("PUT", endpoint, body)
	return err
}

// FetchInventory fetches inventory
func (c *ShopifyConnector) FetchInventory(sku string) (*sync.Inventory, error) {
	// Shopify uses inventory_item_id, not SKU directly
	// This is a simplified implementation
	return &sync.Inventory{
		SKU:      sku,
		Quantity: 0,
		UpdatedAt: time.Now(),
	}, nil
}

// UpdateInventory updates inventory
func (c *ShopifyConnector) UpdateInventory(sku string, quantity int) error {
	// Shopify inventory update requires inventory_item_id
	// This is a placeholder implementation
	return nil
}

// ShopifyProduct represents Shopify product structure
type ShopifyProduct struct {
	ID          int64                  `json:"id"`
	Title       string                 `json:"title"`
	BodyHTML    string                 `json:"body_html"`
	Vendor      string                 `json:"vendor"`
	ProductType string                 `json:"product_type"`
	Tags        string                 `json:"tags"`
	Variants    []ShopifyVariant       `json:"variants"`
	Images      []ShopifyImage         `json:"images"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// ShopifyVariant represents product variant
type ShopifyVariant struct {
	ID        int64   `json:"id"`
	ProductID int64   `json:"product_id"`
	Title     string  `json:"title"`
	SKU       string  `json:"sku"`
	Price     string  `json:"price"`
	Inventory int     `json:"inventory_quantity"`
}

// ShopifyImage represents product image
type ShopifyImage struct {
	ID       int64  `json:"id"`
	ProductID int64 `json:"product_id"`
	Src      string `json:"src"`
}

// ShopifyOrder represents Shopify order
type ShopifyOrder struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	TotalPrice string   `json:"total_price"`
	Currency  string    `json:"currency"`
	FinancialStatus string `json:"financial_status"`
	FulfillmentStatus string `json:"fulfillment_status"`
	CreatedAt time.Time `json:"created_at"`
}

// mapProduct converts Shopify product to sync.Product
func (c *ShopifyConnector) mapProduct(p *ShopifyProduct) *sync.Product {
	product := &sync.Product{
		ID:          strconv.FormatInt(p.ID, 10),
		Name:        p.Title,
		Description: p.BodyHTML,
		Brand:       p.Vendor,
		Category:    p.ProductType,
		Tags:        []string{},
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
	
	// Parse tags
	if p.Tags != "" {
		// Tags are comma-separated in Shopify
		product.Tags = []string{p.Tags}
	}
	
	// Map variants
	for _, v := range p.Variants {
		variant := &sync.ProductVariant{
			ID:        strconv.FormatInt(v.ID, 10),
			SKU:       v.SKU,
			Price:     int64(parsePrice(v.Price) * 100),
			Inventory: v.Inventory,
		}
		product.Variants = append(product.Variants, *variant)
	}
	
	// Map images
	for _, img := range p.Images {
		product.Images = append(product.Images, img.Src)
	}
	
	return product
}

// unmapProduct converts sync.Product to Shopify product
func (c *ShopifyConnector) unmapProduct(p *sync.Product) *ShopifyProduct {
	shopifyProduct := &ShopifyProduct{
		Title:       p.Name,
		BodyHTML:    p.Description,
		Vendor:      p.Brand,
		ProductType: p.Category,
	}
	
	if len(p.Tags) > 0 {
		shopifyProduct.Tags = p.Tags[0]
	}
	
	// Map variants
	for _, v := range p.Variants {
		variant := ShopifyVariant{
			SKU:   v.SKU,
			Price: fmt.Sprintf("%.2f", float64(v.Price)/100),
		}
		if id, err := strconv.ParseInt(v.ID, 10, 64); err == nil {
			variant.ID = id
		}
		shopifyProduct.Variants = append(shopifyProduct.Variants, variant)
	}
	
	return shopifyProduct
}

// mapOrder converts Shopify order to sync.Order
func (c *ShopifyConnector) mapOrder(o *ShopifyOrder) *sync.Order {
	return &sync.Order{
		ID:         strconv.FormatInt(o.ID, 10),
		OrderNumber: o.Name,
		Email:      o.Email,
		Total:      int64(parsePrice(o.TotalPrice) * 100),
		Currency:   o.Currency,
		Status:     o.FinancialStatus,
		CreatedAt:  o.CreatedAt,
	}
}

// parsePrice parses price string to float64
func parsePrice(price string) float64 {
	var result float64
	fmt.Sscanf(price, "%f", &result)
	return result
}
