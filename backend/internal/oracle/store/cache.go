package store

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// Cache 价格缓存
type Cache struct {
	client *redis.Client
	ttl    time.Duration
}

// NewCache 创建缓存
func NewCache(client *redis.Client, ttl time.Duration) *Cache {
	return &Cache{
		client: client,
		ttl:    ttl,
	}
}

// priceKey 生成价格缓存键
func (c *Cache) priceKey(provider, model string) string {
	return fmt.Sprintf("oracle:price:%s:%s", provider, model)
}

// allPricesKey 所有价格缓存键
func (c *Cache) allPricesKey() string {
	return "oracle:prices:all"
}

// SetPrice 缓存价格
func (c *Cache) SetPrice(ctx context.Context, provider, model string, price float64) error {
	return c.client.Set(ctx, c.priceKey(provider, model), price, c.ttl).Err()
}

// GetPrice 获取缓存价格
func (c *Cache) GetPrice(ctx context.Context, provider, model string) (float64, error) {
	val, err := c.client.Get(ctx, c.priceKey(provider, model)).Float64()
	if err == redis.Nil {
		return 0, nil
	}
	return val, err
}

// SetPrices 批量缓存价格
func (c *Cache) SetPrices(ctx context.Context, prices map[string]float64) error {
	pipe := c.client.Pipeline()
	for key, price := range prices {
		pipe.Set(ctx, key, price, c.ttl)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// Invalidate 使缓存失效
func (c *Cache) Invalidate(ctx context.Context, provider, model string) error {
	return c.client.Del(ctx, c.priceKey(provider, model)).Err()
}

// InvalidateAll 使所有缓存失效
func (c *Cache) InvalidateAll(ctx context.Context) error {
	keys, err := c.client.Keys(ctx, "oracle:*").Result()
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return c.client.Del(ctx, keys...).Err()
	}
	return nil
}
