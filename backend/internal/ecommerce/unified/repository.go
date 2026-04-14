package unified

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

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

type ReviewRepository interface {
	Create(ctx context.Context, review *UnifiedReview) error
	GetByID(ctx context.Context, id string) (*UnifiedReview, error)
	GetByProductID(ctx context.Context, productID string, page, pageSize int) ([]*UnifiedReview, int64, error)
	GetBySource(ctx context.Context, platform, sourceReviewID string) (*UnifiedReview, error)
	Update(ctx context.Context, review *UnifiedReview) error
	UpdateVendorResponse(ctx context.Context, id, response string) error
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

// ============ ReviewRepository实现 ============

type reviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) ReviewRepository {
	return &reviewRepository{db: db}
}

func (r *reviewRepository) Create(ctx context.Context, review *UnifiedReview) error {
	return r.db.WithContext(ctx).Create(review).Error
}

func (r *reviewRepository) GetByID(ctx context.Context, id string) (*UnifiedReview, error) {
	var review UnifiedReview
	err := r.db.WithContext(ctx).First(&review, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &review, nil
}

func (r *reviewRepository) GetByProductID(ctx context.Context, productID string, page, pageSize int) ([]*UnifiedReview, int64, error) {
	var reviews []*UnifiedReview
	var total int64

	offset := (page - 1) * pageSize

	query := r.db.WithContext(ctx).Model(&UnifiedReview{}).Where("product_id = ?", productID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&reviews).Error; err != nil {
		return nil, 0, err
	}

	return reviews, total, nil
}

func (r *reviewRepository) GetBySource(ctx context.Context, platform, sourceReviewID string) (*UnifiedReview, error) {
	var review UnifiedReview
	err := r.db.WithContext(ctx).Where("source_platform = ? AND source_review_id = ?", platform, sourceReviewID).First(&review).Error
	if err != nil {
		return nil, err
	}
	return &review, nil
}

func (r *reviewRepository) Update(ctx context.Context, review *UnifiedReview) error {
	return r.db.WithContext(ctx).Save(review).Error
}

func (r *reviewRepository) UpdateVendorResponse(ctx context.Context, id, response string) error {
	return r.db.WithContext(ctx).Model(&UnifiedReview{}).Where("id = ?", id).Update("vendor_response", response).Error
}

// ============ Service ============

type UnifiedService struct {
	productRepo   ProductRepository
	orderRepo     OrderRepository
	inventoryRepo InventoryRepository
	reviewRepo    ReviewRepository
}

func NewUnifiedService(productRepo ProductRepository, orderRepo OrderRepository, inventoryRepo InventoryRepository, reviewRepo ReviewRepository) *UnifiedService {
	return &UnifiedService{
		productRepo:   productRepo,
		orderRepo:     orderRepo,
		inventoryRepo: inventoryRepo,
		reviewRepo:    reviewRepo,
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
	var raw struct {
		ID          int64  `json:"id"`
		Title       string `json:"title"`
		BodyHTML    string `json:"body_html"`
		ProductType string `json:"product_type"`
		Tags        string `json:"tags"`
		Status      string `json:"status"`
		Images      []struct {
			Src string `json:"src"`
		} `json:"images"`
		Variants []struct {
			ID    int64  `json:"id"`
			SKU   string `json:"sku"`
			Price string `json:"price"`
		} `json:"variants"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	product := &UnifiedProduct{
		Name:        raw.Title,
		Description: raw.BodyHTML,
		CategoryL1:  raw.ProductType,
		Status:      raw.Status,
		Sources: []ProductSource{{
			Platform:     "shopify",
			ProductID:    fmt.Sprintf("%d", raw.ID),
			RawData:      data,
			LastSyncedAt: time.Now(),
		}},
	}

	if raw.Tags != "" {
		product.Tags = StringArray(strings.Split(raw.Tags, ", "))
	}

	for _, img := range raw.Images {
		product.Images = append(product.Images, Image{URL: img.Src})
	}

	for _, v := range raw.Variants {
		variant := Variant{
			ID:  fmt.Sprintf("%d", v.ID),
			SKU: v.SKU,
		}
		if v.Price != "" {
			var price float64
			fmt.Sscanf(v.Price, "%f", &price)
			variant.Prices = map[string]int64{"shopify": int64(price * 100)}
		}
		product.Variants = append(product.Variants, variant)
	}

	return product, nil
}

func (s *UnifiedService) normalizeAmazonProduct(data json.RawMessage) (*UnifiedProduct, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	product := &UnifiedProduct{
		Name:        getString(raw, "item_name"),
		Description: getString(raw, "product_description"),
		CategoryL1:  getString(raw, "item_type_keyword"),
		Status:      "active",
		Sources: []ProductSource{{
			Platform:     "amazon",
			ProductID:    getString(raw, "asin"),
			RawData:      data,
			LastSyncedAt: time.Now(),
		}},
	}

	if bullets, ok := raw["bullet_point"].([]interface{}); ok {
		for _, b := range bullets {
			product.Tags = append(product.Tags, fmt.Sprintf("%v", b))
		}
	}

	if images, ok := raw["main_image_url"].(string); ok && images != "" {
		product.Images = append(product.Images, Image{URL: images})
	}

	return product, nil
}

func (s *UnifiedService) normalizeShopeeProduct(data json.RawMessage) (*UnifiedProduct, error) {
	var raw struct {
		ItemID      int64  `json:"item_id"`
		ItemName    string `json:"item_name"`
		Description string `json:"description"`
		CategoryID  int64  `json:"category_id"`
		Image       struct {
			ImageURLList []string `json:"image_url_list"`
		} `json:"image"`
		ModelList []struct {
			ModelID   int64  `json:"model_id"`
			ModelSKU  string `json:"model_sku"`
			ModelName string `json:"model_name"`
			Price     int64  `json:"price"`
		} `json:"model_list"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	product := &UnifiedProduct{
		Name:        raw.ItemName,
		Description: raw.Description,
		CategoryL1:  fmt.Sprintf("%d", raw.CategoryID),
		Status:      "active",
		Sources: []ProductSource{{
			Platform:     "shopee",
			ProductID:    fmt.Sprintf("%d", raw.ItemID),
			RawData:      data,
			LastSyncedAt: time.Now(),
		}},
	}

	for _, url := range raw.Image.ImageURLList {
		product.Images = append(product.Images, Image{URL: url})
	}

	for _, m := range raw.ModelList {
		product.Variants = append(product.Variants, Variant{
			ID:         fmt.Sprintf("%d", m.ModelID),
			SKU:        m.ModelSKU,
			Attributes: map[string]string{"name": m.ModelName},
			Prices:     map[string]int64{"shopee": m.Price},
		})
	}

	return product, nil
}

func (s *UnifiedService) normalizeTiktokProduct(data json.RawMessage) (*UnifiedProduct, error) {
	var raw struct {
		ProductID   string `json:"product_id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		CategoryID  string `json:"category_id"`
		Status      string `json:"status"`
		Images      []struct {
			URL string `json:"url"`
		} `json:"images"`
		Skus []struct {
			SkuID   string `json:"sku_id"`
			SkuCode string `json:"sku_code"`
			Price   struct {
				SalePrice string `json:"sale_price"`
			} `json:"price"`
		} `json:"skus"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	product := &UnifiedProduct{
		Name:        raw.Title,
		Description: raw.Description,
		CategoryL1:  raw.CategoryID,
		Status:      raw.Status,
		Sources: []ProductSource{{
			Platform:     "tiktok",
			ProductID:    raw.ProductID,
			RawData:      data,
			LastSyncedAt: time.Now(),
		}},
	}

	for _, img := range raw.Images {
		product.Images = append(product.Images, Image{URL: img.URL})
	}

	for _, sku := range raw.Skus {
		variant := Variant{
			ID:  sku.SkuID,
			SKU: sku.SkuCode,
		}
		if sku.Price.SalePrice != "" {
			var price float64
			fmt.Sscanf(sku.Price.SalePrice, "%f", &price)
			variant.Prices = map[string]int64{"tiktok": int64(price * 100)}
		}
		product.Variants = append(product.Variants, variant)
	}

	return product, nil
}

func (s *UnifiedService) normalizeTaobaoProduct(data json.RawMessage) (*UnifiedProduct, error) {
	var raw struct {
		NumIID        int64  `json:"num_iid"`
		Title         string `json:"title"`
		Desc          string `json:"desc"`
		Cid           int64  `json:"cid"`
		ApproveStatus string `json:"approve_status"`
		PropImg       []struct {
			URL string `json:"url"`
		} `json:"prop_img"`
		Skus struct {
			Sku []struct {
				SkuID          string `json:"sku_id"`
				OuterID        string `json:"outer_id"`
				Price          string `json:"price"`
				PropertiesName string `json:"properties_name"`
			} `json:"sku"`
		} `json:"skus"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	status := "active"
	if raw.ApproveStatus == "instock" {
		status = "inactive"
	}

	product := &UnifiedProduct{
		Name:        raw.Title,
		Description: raw.Desc,
		CategoryL1:  fmt.Sprintf("%d", raw.Cid),
		Status:      status,
		Sources: []ProductSource{{
			Platform:     "taobao",
			ProductID:    fmt.Sprintf("%d", raw.NumIID),
			RawData:      data,
			LastSyncedAt: time.Now(),
		}},
	}

	for _, img := range raw.PropImg {
		product.Images = append(product.Images, Image{URL: img.URL})
	}

	for _, sku := range raw.Skus.Sku {
		variant := Variant{
			ID:         sku.SkuID,
			SKU:        sku.OuterID,
			Attributes: map[string]string{"properties": sku.PropertiesName},
		}
		if sku.Price != "" {
			var price float64
			fmt.Sscanf(sku.Price, "%f", &price)
			variant.Prices = map[string]int64{"taobao": int64(price * 100)}
		}
		product.Variants = append(product.Variants, variant)
	}

	return product, nil
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		return fmt.Sprintf("%v", v)
	}
	return ""
}
