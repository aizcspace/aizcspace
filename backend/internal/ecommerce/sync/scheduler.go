package sync

import (
	"context"
	"time"
)

// 同步调度器
type Scheduler struct {
	collectors   map[string]PlatformCollector
	productSync  *ProductSyncer
	orderSync    *OrderSyncer
	inventorySync *InventorySyncer
	reviewSync   *ReviewSyncer
}

func NewScheduler(
	collectors map[string]PlatformCollector,
	productSync *ProductSyncer,
	orderSync *OrderSyncer,
	inventorySync *InventorySyncer,
	reviewSync *ReviewSyncer,
) *Scheduler {
	return &Scheduler{
		collectors:    collectors,
		productSync:   productSync,
		orderSync:     orderSync,
		inventorySync: inventorySync,
		reviewSync:    reviewSync,
	}
}

// 启动定时同步任务
func (s *Scheduler) Start(ctx context.Context) error {
	// 商品同步: 每5分钟
	s.scheduleTask(ctx, "product-sync", 5*time.Minute, s.runProductSync)

	// 库存同步: 每1分钟
	s.scheduleTask(ctx, "inventory-sync", 1*time.Minute, s.runInventorySync)

	// 订单同步: 每分钟 (Webhook实时+Cron兜底)
	s.scheduleTask(ctx, "order-sync", 1*time.Minute, s.runOrderSync)

	// 评价同步: 每10分钟
	s.scheduleTask(ctx, "review-sync", 10*time.Minute, s.runReviewSync)

	return nil
}

func (s *Scheduler) scheduleTask(ctx context.Context, name string, interval time.Duration, fn func(context.Context) error) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		// 立即执行一次
		fn(ctx)

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				fn(ctx)
			}
		}
	}()
}

func (s *Scheduler) runProductSync(ctx context.Context) error {
	for platform, collector := range s.collectors {
		products, err := collector.FetchProducts(1, 100)
		if err != nil {
			continue
		}
		s.productSync.Process(ctx, platform, products)
	}
	return nil
}

func (s *Scheduler) runInventorySync(ctx context.Context) error {
	for platform, collector := range s.collectors {
		s.inventorySync.Process(ctx, platform, collector)
	}
	return nil
}

func (s *Scheduler) runOrderSync(ctx context.Context) error {
	for platform, collector := range s.collectors {
		orders, err := collector.FetchOrders("any", time.Now().Add(-24*time.Hour))
		if err != nil {
			continue
		}
		s.orderSync.Process(ctx, platform, orders)
	}
	return nil
}

func (s *Scheduler) runReviewSync(ctx context.Context) error {
	for platform, collector := range s.collectors {
		reviews, err := collector.FetchReviews("")
		if err != nil {
			continue
		}
		s.reviewSync.Process(ctx, platform, reviews)
	}
	return nil
}

// 触发手动同步
func (s *Scheduler) TriggerSync(ctx context.Context, platform string, syncType string) error {
	collector, ok := s.collectors[platform]
	if !ok {
		return nil
	}

	switch syncType {
	case "product":
		products, err := collector.FetchProducts(1, 250)
		if err != nil {
			return err
		}
		return s.productSync.Process(ctx, platform, products)
	case "order":
		orders, err := collector.FetchOrders("any", time.Now().Add(-7*24*time.Hour))
		if err != nil {
			return err
		}
		return s.orderSync.Process(ctx, platform, orders)
	case "inventory":
		return s.inventorySync.Process(ctx, platform, collector)
	case "full":
		// 全量同步
		if err := s.triggerFullSync(ctx, platform); err != nil {
			return err
		}
	}

	return nil
}

func (s *Scheduler) triggerFullSync(ctx context.Context, platform string) error {
	collector := s.collectors[platform]
	if collector == nil {
		return nil
	}

	page := 1
	pageSize := 100

	for {
		products, err := collector.FetchProducts(page, pageSize)
		if err != nil {
			return err
		}

		if len(products.Items) == 0 {
			break
		}

		s.productSync.Process(ctx, platform, products)

		if len(products.Items) < pageSize {
			break
		}
		page++
	}

	return nil
}
