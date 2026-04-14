package sync

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"gaas-platform/backend/internal/ecommerce-workbench/unified"
)

// ProductSyncer 商品同步处理器
type ProductSyncer struct {
	productRepo unified.ProductRepository
}

func NewProductSyncer(productRepo unified.ProductRepository) *ProductSyncer {
	return &ProductSyncer{
		productRepo: productRepo,
	}
}

// 处理商品同步
func (s *ProductSyncer) Process(ctx context.Context, platform string, productList *ProductList) error {
	for _, p := range productList.Items {
		if err := s.syncProduct(ctx, platform, p); err != nil {
			log.Printf("sync product error: %v", err)
			continue
		}
	}
	return nil
}

func (s *ProductSyncer) syncProduct(ctx context.Context, platform string, p *Product) error {
	// 转换原始数据
	rawData, _ := json.Marshal(p.RawData)

	// 构建统一商品模型
	unifiedProduct := &unified.UnifiedProduct{
		Name:        p.Name,
		Description: p.Description,
		CategoryL1:  p.Category,
		Tags:        p.Tags,
		Status:      p.Status,
		Images:      s.convertImages(p.Images),
		Sources: []unified.ProductSource{
			{
				Platform:     platform,
				ProductID:    p.ID,
				LastSyncedAt: time.Now(),
				RawData:      rawData,
			},
		},
	}

	// 转换变体
	for _, v := range p.Variants {
		variant := unified.Variant{
			ID:         v.ID,
			SKU:        v.SKU,
			Attributes: v.Attributes,
			Prices:     map[string]int64{platform: v.Price},
			Inventory:  map[string]int{platform: v.Inventory},
		}
		unifiedProduct.Variants = append(unifiedProduct.Variants, variant)
	}

	// 检查是否已存在
	existing, err := s.productRepo.GetBySource(ctx, platform, p.ID)
	if err == nil && existing != nil {
		// 更新
		unifiedProduct.ID = existing.ID
		unifiedProduct.UserID = existing.UserID
		unifiedProduct.ShopID = existing.ShopID
		unifiedProduct.CreatedAt = existing.CreatedAt
		unifiedProduct.SyncedAt = time.Now()
		return s.productRepo.Update(ctx, unifiedProduct)
	}

	// 创建
	unifiedProduct.SyncedAt = time.Now()
	return s.productRepo.Create(ctx, unifiedProduct)
}

func (s *ProductSyncer) convertImages(urls []string) []unified.Image {
	var images []unified.Image
	for i, url := range urls {
		images = append(images, unified.Image{
			URL:      url,
			Position: i,
		})
	}
	return images
}

// OrderSyncer 订单同步处理器
type OrderSyncer struct {
	orderRepo unified.OrderRepository
}

func NewOrderSyncer(orderRepo unified.OrderRepository) *OrderSyncer {
	return &OrderSyncer{
		orderRepo: orderRepo,
	}
}

// 处理订单同步
func (s *OrderSyncer) Process(ctx context.Context, platform string, orderList *OrderList) error {
	for _, o := range orderList.Items {
		if err := s.syncOrder(ctx, platform, o); err != nil {
			log.Printf("sync order error: %v", err)
			continue
		}
	}
	return nil
}

func (s *OrderSyncer) syncOrder(ctx context.Context, platform string, o *Order) error {
	// 检查是否已存在
	existing, err := s.orderRepo.GetBySource(ctx, platform, o.ID)
	if err == nil && existing != nil {
		// 更新状态
		existing.Status = o.Status
		existing.FulfillmentStatus = o.FulfillmentStatus
		return s.orderRepo.Update(ctx, existing)
	}

	// 构建统一订单模型
	unifiedOrder := &unified.UnifiedOrder{
		SourcePlatform:      platform,
		SourceOrderID:      o.ID,
		Customer:           s.convertCustomer(o.Customer),
		Items:               s.convertOrderItems(o.Items),
		Subtotal:           o.Subtotal,
		Shipping:           o.Shipping,
		Tax:                o.Tax,
		Discount:           o.Discount,
		Total:              o.Total,
		ShippingAddress:    s.convertAddress(o.ShippingAddress),
		Status:             o.Status,
		FulfillmentStatus:  o.FulfillmentStatus,
		CreatedAt:          o.CreatedAt,
		PaidAt:             o.PaidAt,
	}

	return s.orderRepo.Create(ctx, unifiedOrder)
}

func (s *OrderSyncer) convertCustomer(c OrderCustomer) unified.Customer {
	return unified.Customer{
		ID:        c.ID,
		Email:     c.Email,
		FirstName: c.FirstName,
		LastName:  c.LastName,
		Phone:     c.Phone,
	}
}

func (s *OrderSyncer) convertOrderItems(items []OrderItem) []unified.OrderItem {
	var result []unified.OrderItem
	for _, item := range items {
		result = append(result, unified.OrderItem{
			ProductID:   item.ProductID,
			VariantID:   item.VariantID,
			Name:        item.Name,
			SKU:         item.SKU,
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			TotalPrice:  item.TotalPrice,
			ImageURL:    item.ImageURL,
		})
	}
	return result
}

func (s *OrderSyncer) convertAddress(addr ShippingAddress) unified.Address {
	return unified.Address{
		FirstName:   addr.FirstName,
		LastName:    addr.LastName,
		Address1:    addr.Address1,
		Address2:    addr.Address2,
		City:        addr.City,
		Province:    addr.Province,
		PostalCode:  addr.PostalCode,
		Country:     addr.Country,
		CountryCode: addr.CountryCode,
		Phone:       addr.Phone,
	}
}

// InventorySyncer 库存同步处理器
type InventorySyncer struct {
	inventoryRepo unified.InventoryRepository
}

func NewInventorySyncer(inventoryRepo unified.InventoryRepository) *InventorySyncer {
	return &InventorySyncer{
		inventoryRepo: inventoryRepo,
	}
}

// 处理库存同步
func (s *InventorySyncer) Process(ctx context.Context, platform string, collector PlatformCollector) error {
	// 获取所有SKU进行同步
	products, err := collector.FetchProducts(1, 100)
	if err != nil {
		return err
	}

	for _, product := range products.Items {
		for _, variant := range product.Variants {
			inv, err := collector.FetchInventory(variant.SKU)
			if err != nil {
				continue
			}

			if err := s.inventoryRepo.UpdateQuantity(ctx, product.ID, variant.ID, platform, inv.Quantity); err != nil {
				log.Printf("update inventory error: %v", err)
				continue
			}
		}
	}

	return nil
}

// ReviewSyncer 评价同步处理器
type ReviewSyncer struct {
	reviewRepo unified.ReviewRepository
}

func NewReviewSyncer(reviewRepo unified.ReviewRepository) *ReviewSyncer {
	return &ReviewSyncer{
		reviewRepo: reviewRepo,
	}
}

// 处理评价同步
func (s *ReviewSyncer) Process(ctx context.Context, platform string, reviewList *ReviewList) error {
	for _, review := range reviewList.Items {
		if err := s.syncReview(ctx, platform, review); err != nil {
			log.Printf("sync review error: %v", err)
			continue
		}
	}
	return nil
}

func (s *ReviewSyncer) syncReview(ctx context.Context, platform string, review *Review) error {
	// 检查是否已存在
	existing, err := s.reviewRepo.GetBySource(ctx, platform, review.ID)
	if err == nil && existing != nil {
		// 更新
		existing.Rating = review.Rating
		existing.Title = review.Title
		existing.Content = review.Content
		existing.Status = review.Status
		existing.VendorResponse = review.VendorResponse
		existing.UpdatedAt = time.Now()
		existing.SyncedAt = time.Now()
		return s.reviewRepo.Update(ctx, existing)
	}

	// 构建统一评价模型
	unifiedReview := &unified.UnifiedReview{
		ProductID:      review.ProductID,
		SourcePlatform: platform,
		SourceReviewID: review.ID,
		CustomerName:   review.Customer,
		Rating:         review.Rating,
		Title:          review.Title,
		Content:        review.Content,
		Status:         review.Status,
		VendorResponse: review.VendorResponse,
		CreatedAt:      review.CreatedAt,
		UpdatedAt:      time.Now(),
		SyncedAt:       time.Now(),
	}

	return s.reviewRepo.Create(ctx, unifiedReview)
}
