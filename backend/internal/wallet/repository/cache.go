package repository

import (
	"sync"
	"time"
)

// CacheEntry 缓存条目
type CacheEntry struct {
	Value      interface{}
	ExpireAt   time.Time
	expiration time.Duration
}

// Cache 内存缓存
type Cache struct {
	mu    sync.RWMutex
	items map[string]*CacheEntry
}

// NewCache 创建缓存
func NewCache() *Cache {
	c := &Cache{items: make(map[string]*CacheEntry)}
	// 启动清理goroutine
	go c.cleanup()
	return c
}

// Set 设置缓存
func (c *Cache) Set(key string, value interface{}, expiration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = &CacheEntry{
		Value:      value,
		ExpireAt:   time.Now().Add(expiration),
		expiration: expiration,
	}
}

// Get 获取缓存
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.items[key]
	if !ok {
		return nil, false
	}

	if time.Now().After(entry.ExpireAt) {
		return nil, false
	}

	return entry.Value, true
}

// Delete 删除缓存
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.items, key)
}

// cleanup 清理过期缓存
func (c *Cache) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, entry := range c.items {
			if now.After(entry.ExpireAt) {
				delete(c.items, key)
			}
		}
		c.mu.Unlock()
	}
}
