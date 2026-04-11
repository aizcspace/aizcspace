package http402

import (
	"context"
	"sync"
	"time"
)

// BatchProcessor 批量支付处理器
type BatchProcessor struct {
	middleware *Middleware
	batchSize  int
	interval   time.Duration
	queue      chan string
	mu         sync.Mutex
}

// NewBatchProcessor 创建批量处理器
func NewBatchProcessor(middleware *Middleware, batchSize int, interval time.Duration) *BatchProcessor {
	return &BatchProcessor{
		middleware: middleware,
		batchSize:  batchSize,
		interval:   interval,
		queue:      make(chan string, 1000),
	}
}

// Start 启动批量处理
func (bp *BatchProcessor) Start(ctx context.Context) {
	ticker := time.NewTicker(bp.interval)
	defer ticker.Stop()

	batch := make([]string, 0, bp.batchSize)

	for {
		select {
		case <-ctx.Done():
			return
		case txHash := <-bp.queue:
			batch = append(batch, txHash)
			if len(batch) >= bp.batchSize {
				bp.processBatch(ctx, batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				bp.processBatch(ctx, batch)
				batch = batch[:0]
			}
		}
	}
}

// processBatch 处理批量支付
func (bp *BatchProcessor) processBatch(ctx context.Context, txHashes []string) {
	results, _ := bp.middleware.BatchVerify(ctx, txHashes)
	for txHash, verified := range results {
		if verified {
			// 缓存验证结果
			cacheKey := "payment:" + txHash
			bp.middleware.redis.Set(ctx, cacheKey, "verified", bp.middleware.cacheTTL)
		}
	}
}

// Add 添加到队列
func (bp *BatchProcessor) Add(txHash string) {
	select {
	case bp.queue <- txHash:
	default:
		// 队列满，直接处理
	}
}
