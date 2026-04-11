package scheduler

import (
	"context"
	"log"
	"sync"
	"time"

	"gaas-platform/backend/internal/oracle"
	"gaas-platform/backend/internal/oracle/fetcher"
)

// Scheduler 定时任务调度器
type Scheduler struct {
	manager    *fetcher.Manager
	store      Store
	chain      ChainClient
	interval   time.Duration
	stopCh     chan struct{}
	wg         sync.WaitGroup
	running    bool
	mu         sync.Mutex
}

// Store 价格存储接口
type Store interface {
	SavePrice(ctx context.Context, price *oracle.Price) error
	GetLatestPrices(ctx context.Context) ([]*oracle.Price, error)
	GetPriceHistory(ctx context.Context, provider, model string, limit int) ([]*oracle.PriceHistory, error)
}

// ChainClient 链上客户端接口
type ChainClient interface {
	UpdatePrice(ctx context.Context, price *oracle.Price) (string, error)
	IsConfigured() bool
}

// Option 配置选项
type Option func(*Scheduler)

// WithInterval 设置抓取间隔
func WithInterval(interval time.Duration) Option {
	return func(s *Scheduler) {
		s.interval = interval
	}
}

// NewScheduler 创建调度器
func NewScheduler(manager *fetcher.Manager, store Store, chain ChainClient, opts ...Option) *Scheduler {
	s := &Scheduler{
		manager:  manager,
		store:    store,
		chain:    chain,
		interval: 24 * time.Hour, // 默认每日抓取
		stopCh:   make(chan struct{}),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Start 启动调度器
func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil
	}
	s.running = true
	s.mu.Unlock()

	log.Println("[Oracle Scheduler] Started")

	// 立即执行一次
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.fetchAndUpdate(ctx)
	}()

	// 启动定时任务
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.runTicker(ctx)
	}()

	return nil
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	s.mu.Unlock()

	close(s.stopCh)
	s.wg.Wait()
	log.Println("[Oracle Scheduler] Stopped")
}

func (s *Scheduler) runTicker(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.fetchAndUpdate(ctx)
		case <-s.stopCh:
			return
		case <-ctx.Done():
			return
		}
	}
}

func (s *Scheduler) fetchAndUpdate(ctx context.Context) {
	log.Println("[Oracle Scheduler] Fetching prices...")

	// 抓取所有提供商价格
	prices, err := s.manager.FetchAll(ctx)
	if err != nil {
		log.Printf("[Oracle Scheduler] Fetch error: %v", err)
		return
	}

	log.Printf("[Oracle Scheduler] Fetched %d prices", len(prices))

	// 存储价格
	for _, price := range prices {
		if err := s.store.SavePrice(ctx, price); err != nil {
			log.Printf("[Oracle Scheduler] Save price error: %v", err)
			continue
		}
	}

	// 更新链上价格（如果配置了）
	if s.chain != nil && s.chain.IsConfigured() {
		for _, price := range prices {
			txHash, err := s.chain.UpdatePrice(ctx, price)
			if err != nil {
				log.Printf("[Oracle Scheduler] Chain update error: %v", err)
				continue
			}
			log.Printf("[Oracle Scheduler] Chain updated: %s", txHash)
		}
	}
}

// TriggerManual 手动触发抓取
func (s *Scheduler) TriggerManual(ctx context.Context) error {
	s.fetchAndUpdate(ctx)
	return nil
}
