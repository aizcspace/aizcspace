package unified

import (
	"context"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"
)

// ============ Repository接口 ============

type ProductRepository interface {
	Create(ctx context.Context, product *UnifiedProduct) error
	GetByID(ctx context.Context, id string) (*UnifiedProduct, error)
	GetByUserID(ctx context.Context, userID string, page, pageSize int) ([]*UnifiedProduct, int64, error)
	Update(ctx context.Context, product *UnifiedProduct) error
	Delete(ctx context.Context, id string) error
	Search(ctx context.Context, userID, keyword string, category string, page, pageSize int) ([]*UnifiedProduct, int64, error)
	GetBySource(ctx context.Context, platform, sourceID string) (*UnifiedProduct, error)
}

type OrderRepository interface {
	Create(ctx context.Context, order *UnifiedOrder) error
	GetByID(ctx context.Context, id string) (*UnifiedOrder, error)
	GetByUserID(ctx context.Context, userID string, page, pageSize int) ([]*UnifiedOrder, int64, error)
	GetBySource(ctx context.Context, platform, sourceOrderID string) (*UnifiedOrder, error)
	Update(ctx context.Context, order *UnifiedOrder) error
	UpdateStatus(ctx context.Context, id, status string) error
}

type InventoryRepository interface {
	GetByProductID(ctx context.Context, productID string) (*UnifiedInventory, error)
	GetByVariantID(ctx context.Context, variantID string) (*UnifiedInventory, error)
	Update(ctx context.Context, inv *UnifiedInventory) error
	UpdateQuantity(ctx context.Context, productID, variantID, platform string, quantity int) error
}

// ============ ProductRepository实现 ============

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(ctx context.Context, product *UnifiedProduct) error {
	// 序列化Sources
	if len(product.Sources) > 0 {
		_, _ = json.Marshal(product.Sources)
		product.Sources = nil
	}

	return r.db.WithContext(ctx).Create(product).Error
}

func (r *productRepository) GetByID(ctx context.Context, id string) (*UnifiedProduct, error) {
	var product UnifiedProduct
	err := r.db.WithContext(ctx).First(&product, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) GetByUserID(ctx context.Context, userID string, page, pageSize int) ([]*UnifiedProduct, int64, error) {
	var products []*UnifiedProduct
	var total int64

	offset := (page - 1) * pageSize

	query := r.db.WithContext(ctx).Model(&UnifiedProduct{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *productRepository) Update(ctx context.Context, product *UnifiedProduct) error {
	return r.db.WithContext(ctx).Save(product).Error
}

func (r *productRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&UnifiedProduct{}, "id = ?", id).Error
}

func (r *productRepository) Search(ctx context.Context, userID, keyword string, category string, page, pageSize int) ([]*UnifiedProduct, int64, error) {
	var products []*UnifiedProduct
	var total int64

	offset := (page - 1) * pageSize
	query := r.db.WithContext(ctx).Model(&UnifiedProduct{}).Where("user_id = ?", userID)

	if keyword != "" {
		query = query.Where("name ILIKE ? OR description ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if category != "" {
		query = query.Where("category_l1 = ?", category)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *productRepository) GetBySource(ctx context.Context, platform, sourceID string) (*UnifiedProduct, error) {
	var mapItem ProductPlatformMap
	err := r.db.WithContext(ctx).Where("platform = ? AND platform_product_id = ?", platform, sourceID).First(&mapItem).Error
	if err != nil {
		return nil, err
	}

	return r.GetByID(ctx, mapItem.ProductID)
}

// ============ OrderRepository实现 ============

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, order *UnifiedOrder) error {
	// 序列化客户和商品信息
	if order.CustomerInfo == "" && (order.Customer.ID != "" || order.Customer.Email != "") {
		data, _ := json.Marshal(order.Customer)
		order.CustomerInfo = string(data)
	}
	if order.ItemsInfo == "" && len(order.Items) > 0 {
		data, _ := json.Marshal(order.Items)
		order.ItemsInfo = string(data)
	}
	if order.ShippingAddressInfo == "" && order.ShippingAddress.Address1 != "" {
		data, _ := json.Marshal(order.ShippingAddress)
		order.ShippingAddressInfo = string(data)
	}

	return r.db.WithContext(ctx).Create(order).Error
}

func (r *orderRepository) GetByID(ctx context.Context, id string) (*UnifiedOrder, error) {
	var order UnifiedOrder
	err := r.db.WithContext(ctx).First(&order, "id = ?", id).Error
	if err != nil {
		return nil, err
	}

	// 反序列化
	if order.CustomerInfo != "" {
		json.Unmarshal([]byte(order.CustomerInfo), &order.Customer)
	}
	if order.ItemsInfo != "" {
		json.Unmarshal([]byte(order.ItemsInfo), &order.Items)
	}
	if order.ShippingAddressInfo != "" {
		json.Unmarshal([]byte(order.ShippingAddressInfo), &order.ShippingAddress)
	}

	return &order, nil
}

func (r *orderRepository) GetByUserID(ctx context.Context, userID string, page, pageSize int) ([]*UnifiedOrder, int64, error) {
	var orders []*UnifiedOrder
	var total int64

	offset := (page - 1) * pageSize

	query := r.db.WithContext(ctx).Model(&UnifiedOrder{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	// 反序列化每个订单
	for _, order := range orders {
		if order.CustomerInfo != "" {
			json.Unmarshal([]byte(order.CustomerInfo), &order.Customer)
		}
		if order.ItemsInfo != "" {
			json.Unmarshal([]byte(order.ItemsInfo), &order.Items)
		}
		if order.ShippingAddressInfo != "" {
			json.Unmarshal([]byte(order.ShippingAddressInfo), &order.ShippingAddress)
		}
	}

	return orders, total, nil
}

func (r *orderRepository) GetBySource(ctx context.Context, platform, sourceOrderID string) (*UnifiedOrder, error) {
	var order UnifiedOrder
	err := r.db.WithContext(ctx).Where("source_platform = ? AND source_order_id = ?", platform, sourceOrderID).First(&order).Error
	if err != nil {
		return nil, err
	}

	if order.CustomerInfo != "" {
		json.Unmarshal([]byte(order.CustomerInfo), &order.Customer)
	}
	if order.ItemsInfo != "" {
		json.Unmarshal([]byte(order.ItemsInfo), &order.Items)
	}
	if order.ShippingAddressInfo != "" {
		json.Unmarshal([]byte(order.ShippingAddressInfo), &order.ShippingAddress)
	}

	return &order, nil
}

func (r *orderRepository) Update(ctx context.Context, order *UnifiedOrder) error {
	return r.db.WithContext(ctx).Save(order).Error
}

func (r *orderRepository) UpdateStatus(ctx context.Context, id, status string) error {
	return r.db.WithContext(ctx).Model(&UnifiedOrder{}).Where("id = ?", id).Update("status", status).Error
}

// ============ InventoryRepository实现 ============

type inventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) InventoryRepository {
	return &inventoryRepository{db: db}
}

func (r *inventoryRepository) GetByProductID(ctx context.Context, productID string) (*UnifiedInventory, error) {
	var inv UnifiedInventory
	err := r.db.WithContext(ctx).Where("product_id = ? AND variant_id = ''", productID).First(&inv).Error
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *inventoryRepository) GetByVariantID(ctx context.Context, variantID string) (*UnifiedInventory, error) {
	var inv UnifiedInventory
	err := r.db.WithContext(ctx).Where("variant_id = ?", variantID).First(&inv).Error
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *inventoryRepository) Update(ctx context.Context, inv *UnifiedInventory) error {
	return r.db.WithContext(ctx).Save(inv).Error
}

func (r *inventoryRepository) UpdateQuantity(ctx context.Context, productID, variantID, platform string, quantity int) error {
	inv, err := r.GetByProductID(ctx, productID)
	if err != nil {
		// 创建新记录
		inv = &UnifiedInventory{
			ProductID: productID,
			VariantID: variantID,
		}
		inv.SetQuantities(map[string]int{platform: quantity})
		inv.TotalQuantity = quantity
		inv.AvailableQuantity = quantity
		return r.db.WithContext(ctx).Create(inv).Error
	}

	// 更新现有记录
	quantities := inv.GetQuantities()
	quantities[platform] = quantity
	inv.SetQuantities(quantities)

	// 重新计算总库存
	total := 0
	for _, q := range quantities {
		total += q
	}
	inv.TotalQuantity = total
	inv.AvailableQuantity = total - inv.ReservedQuantity
	inv.IsLowStock = inv.AvailableQuantity < inv.LowStockThreshold

	return r.db.WithContext(ctx).Save(inv).Error
}

// ============ Service ============

type UnifiedService struct {
	productRepo   ProductRepository
	orderRepo     OrderRepository
	inventoryRepo InventoryRepository
}

func NewUnifiedService(productRepo ProductRepository, orderRepo OrderRepository, inventoryRepo InventoryRepository) *UnifiedService {
	return &UnifiedService{
		productRepo:   productRepo,
		orderRepo:     orderRepo,
		inventoryRepo: inventoryRepo,
	}
}

// SyncProductFromSource 从第三方平台同步商品
func (s *UnifiedService) SyncProductFromSource(ctx context.Context, platform string, sourceData json.RawMessage) (*UnifiedProduct, error) {
	// 根据平台解析原始数据
	var product *UnifiedProduct
	var err error

	switch platform {
	case "shopify":
		product, err = s.normalizeShopifyProduct(sourceData)
	case "amazon":
		product, err = s.normalizeAmazonProduct(sourceData)
	case "shopee":
		product, err = s.normalizeShopeeProduct(sourceData)
	case "tiktok":
		product, err = s.normalizeTiktokProduct(sourceData)
	case "taobao":
		product, err = s.normalizeTaobaoProduct(sourceData)
	default:
		return nil, fmt.Errorf("unsupported platform: %s", platform)
	}

	if err != nil {
		return nil, err
	}

	// 检查是否已存在
	existing, err := s.productRepo.GetBySource(ctx, platform, product.Sources[0].ProductID)
	if err == nil && existing != nil {
		// 更新
		product.ID = existing.ID
		product.SyncedAt = existing.SyncedAt
		if err := s.productRepo.Update(ctx, product); err != nil {
			return nil, err
		}
	} else {
		// 创建
		if err := s.productRepo.Create(ctx, product); err != nil {
			return nil, err
		}
	}

	return product, nil
}

// 平台数据标准化 - 需要集成具体连接器
func (s *UnifiedService) normalizeShopifyProduct(data json.RawMessage) (*UnifiedProduct, error) {
	// TODO: 实现Shopify数据标准化
	return nil, fmt.Errorf("not implemented")
}

func (s *UnifiedService) normalizeAmazonProduct(data json.RawMessage) (*UnifiedProduct, error) {
	// TODO: 实现Amazon数据标准化
	return nil, fmt.Errorf("not implemented")
}

func (s *UnifiedService) normalizeShopeeProduct(data json.RawMessage) (*UnifiedProduct, error) {
	// TODO: 实现Shopee数据标准化
	return nil, fmt.Errorf("not implemented")
}

func (s *UnifiedService) normalizeTiktokProduct(data json.RawMessage) (*UnifiedProduct, error) {
	// TODO: 实现TikTok数据标准化
	return nil, fmt.Errorf("not implemented")
}

func (s *UnifiedService) normalizeTaobaoProduct(data json.RawMessage) (*UnifiedProduct, error) {
	// TODO: 实现淘宝数据标准化
	return nil, fmt.Errorf("not implemented")
}
