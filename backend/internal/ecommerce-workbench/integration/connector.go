// Package integration provides ecommerce platform integration for workbench
package integration

import (
	"fmt"
	"strings"

	"gaas-platform/backend/internal/ecommerce-workbench/integration/amazon"
	"gaas-platform/backend/internal/ecommerce-workbench/integration/shopify"
	"gaas-platform/backend/internal/ecommerce-workbench/integration/shopee"
	"gaas-platform/backend/internal/ecommerce-workbench/integration/taobao"
	"gaas-platform/backend/internal/ecommerce-workbench/integration/tiktok"
	"gaas-platform/backend/internal/ecommerce-workbench/sync"
)

// PlatformConnector defines the interface for ecommerce platform integration
type PlatformConnector interface {
	sync.PlatformCollector
	Connect(credentials map[string]string) error
	Disconnect() error
	GetPlatformName() string
	PushProduct(product *sync.Product) error
	UpdateProduct(productID string, product *sync.Product) error
	DeleteProduct(productID string) error
	UpdateOrderStatus(orderID string, status string) error
	UpdateInventory(sku string, quantity int) error
	RegisterWebhooks() error
	HandleWebhook(event []byte) error
}

// NewConnector creates a new platform connector
func NewConnector(platform string, credentials map[string]string) (PlatformConnector, error) {
	platform = strings.ToLower(platform)

	var conn PlatformConnector
	switch platform {
	case "shopify":
		shopName := credentials["shop_name"]
		if shopName == "" {
			return nil, fmt.Errorf("shopify connector requires shop_name")
		}
		conn = shopify.NewShopifyConnector(
			credentials["api_key"],
			credentials["api_secret"],
			shopName,
		)
	case "taobao":
		conn = taobao.NewTaobaoConnector()
	case "amazon":
		conn = amazon.NewAmazonConnector()
	case "shopee":
		conn = shopee.NewShopeeConnector()
	case "tiktok":
		conn = tiktok.NewTiktokConnector()
	default:
		return nil, fmt.Errorf("unsupported platform: %s", platform)
	}

	if err := conn.Connect(credentials); err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", platform, err)
	}

	return conn, nil
}
