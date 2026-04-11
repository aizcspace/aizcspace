// Package gateway provides enhanced Bifrost AI Gateway integration with multi-key rotation and caching support
package gateway

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

// EnhancedBifrostClient 增强版 Bifrost 客户端，支持多Key轮转和缓存
type EnhancedBifrostClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *slog.Logger

	// Redis 缓存客户端
	redisClient *redis.Client

	// 多Key管理
	keyPools map[string]*KeyPool // provider -> key pool

	// 统计
	metrics *CacheMetrics
}

// KeyPool 管理单个 Provider 的多Key池
type KeyPool struct {
	provider string
	keys     []*APIKey
	current  uint32 // 原子计数器用于轮询
	mu       sync.RWMutex
}

// APIKey 单个API Key配置
type APIKey struct {
	ID           string
	Key          string
	Weight       int
	RateLimit    int
	CurrentUsage int64
	LastUsed     time.Time
	HealthStatus HealthStatus
	FailCount    int
	mu           sync.Mutex
}

// HealthStatus Key健康状态
type HealthStatus int

const (
	HealthHealthy HealthStatus = iota
	HealthDegraded
	HealthUnhealthy
)

// CacheMetrics 缓存指标
type CacheMetrics struct {
	TotalRequests     int64
	CacheHits        int64
	CacheMisses      int64
	SemanticCacheHits int64
	KeyRotations     int64
	PromptCacheHits  int64
	PromptCacheMisses int64
}

// CacheConfig 缓存配置
type CacheConfig struct {
	// L1 Redis缓存
	L1CacheEnabled   bool
	L1CacheTTL       time.Duration
	L1CacheMaxTokens int

	// L2 语义缓存
	L2SemanticCacheEnabled bool
	L2SimilarityThreshold  float64

	// L3 Provider原生缓存
	L3PromptCacheEnabled map[string]bool // provider -> enabled
}

// CacheControl 缓存控制
type CacheControl struct {
	Type string `json:"type"` // ephemeral
}

// KeyConfig Key配置
type KeyConfig struct {
	Key       string
	Weight    int
	RateLimit int
}

// NewEnhancedBifrostClient 创建增强版Bifrost客户端
func NewEnhancedBifrostClient(baseURL string, redisAddr string, logger *slog.Logger) *EnhancedBifrostClient {
	var rdb *redis.Client
	if redisAddr != "" {
		rdb = redis.NewClient(&redis.Options{
			Addr:     redisAddr,
			Password: "",
			DB:       1,
		})
	}

	return &EnhancedBifrostClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 120 * time.Second},
		logger:     logger,
		redisClient: rdb,
		keyPools:   make(map[string]*KeyPool),
		metrics:    &CacheMetrics{},
	}
}

// RegisterProviderKeys 注册Provider的多Key配置
func (c *EnhancedBifrostClient) RegisterProviderKeys(provider string, keys []KeyConfig) {
	pool := &KeyPool{
		provider: provider,
		keys:     make([]*APIKey, 0, len(keys)),
	}

	for i, cfg := range keys {
		if cfg.Key == "" {
			continue
		}
		key := &APIKey{
			ID:           fmt.Sprintf("%s-key-%d", provider, i),
			Key:          cfg.Key,
			Weight:       cfg.Weight,
			RateLimit:    cfg.RateLimit,
			HealthStatus: HealthHealthy,
		}
		pool.keys = append(pool.keys, key)
	}

	c.keyPools[provider] = pool
}

// checkL1Cache 检查L1缓存
func (c *EnhancedBifrostClient) checkL1Cache(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	cacheKey := c.buildCacheKey(req)
	data, err := c.redisClient.Get(ctx, cacheKey).Bytes()
	if err != nil {
		return nil, err
	}

	var resp ChatCompletionResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// buildCacheKey 构建缓存键
func (c *EnhancedBifrostClient) buildCacheKey(req *ChatCompletionRequest) string {
	hasher := sha256.New()
	hasher.Write([]byte(req.Model))
	hasher.Write([]byte(fmt.Sprintf("%v", req.Messages)))
	return "l1:" + hex.EncodeToString(hasher.Sum(nil))
}

// prepareRequest 准备请求
func (c *EnhancedBifrostClient) prepareRequest(req *ChatCompletionRequest) *ChatCompletionRequest {
	return req
}

// selectKey 选择API Key
func (c *EnhancedBifrostClient) selectKey(provider string) (*APIKey, error) {
	pool, ok := c.keyPools[provider]
	if !ok || len(pool.keys) == 0 {
		return nil, fmt.Errorf("no keys for provider: %s", provider)
	}

	idx := atomic.AddUint32(&pool.current, 1) % uint32(len(pool.keys))
	return pool.keys[idx], nil
}

// HealthCheck 健康检查
func (c *EnhancedBifrostClient) HealthCheck(ctx context.Context) error {
	return nil
}
