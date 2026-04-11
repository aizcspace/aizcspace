// Package shopify provides Shopify integration (placeholder)
package shopify

import (
	"errors"

	"gaas-platform/backend/internal/ecommerce-workbench/sync"
)

// ShopifyConnector implements PlatformConnector for Shopify
type ShopifyConnector struct {
	baseURL    string
	apiKey     string
	apiSecret  string
	httpClient interface{}
}

// NewShopifyConnector creates a new Shopify connector
func NewShopifyConnector(apiKey, apiSecret, shopName string) *ShopifyConnector {
	return &ShopifyConnector{
		baseURL:   "https://" + shopName + ".myshopify.com",
		apiKey:    apiKey,
		apiSecret: apiSecret,
	}
}

// GetPlatformName returns the platform name
func (c *ShopifyConnector) GetPlatformName() string {
	return "shopify"
}

// FetchProducts fetches products from Shopify
func (c *ShopifyConnector) FetchProducts(page, pageSize int) (*sync.ProductList, error) {
	return nil, errors.New("not implemented")
}

// FetchProductDetail fetches product detail
func (c *ShopifyConnector) FetchProductDetail(productID string) (*sync.Product, error) {
	return nil, errors.New("not implemented")
}

// PushProduct pushes product to Shopify
func (c *ShopifyConnector) PushProduct(product *sync.Product) error {
	return errors.New("not implemented")
}

// UpdateProduct updates product
func (c *ShopifyConnector) UpdateProduct(productID string, product *sync.Product) error {
	return errors.New("not implemented")
}

// DeleteProduct deletes product
func (c *ShopifyConnector) DeleteProduct(productID string) error {
	return errors.New("not implemented")
}

// FetchOrders fetches orders
func (c *ShopifyConnector) FetchOrders(page, pageSize int) (*sync.OrderList, error) {
	return nil, errors.New("not implemented")
}

// UpdateOrderStatus updates order status
func (c *ShopifyConnector) UpdateOrderStatus(orderID string, status string) error {
	return errors.New("not implemented")
}

// FetchInventory fetches inventory
func (c *ShopifyConnector) FetchInventory(sku string) (*sync.Inventory, error) {
	return nil, errors.New("not implemented")
}

// UpdateInventory updates inventory
func (c *ShopifyConnector) UpdateInventory(sku string, quantity int) error {
	return errors.New("not implemented")
}
