package http402

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

// Middleware HTTP 402 计费中间件
type Middleware struct {
	redis   *redis.Client
	aptos   AptosClient
	cacheTTL time.Duration
}

// AptosClient Aptos 客户端接口
type AptosClient interface {
	VerifyPayment(ctx context.Context, txHash string) (*Payment, error)
}

// Payment 支付信息
type Payment struct {
	TxHash    string
	Payer     string
	Recipient string
	Amount    uint64
	Token     string
	Timestamp time.Time
}

// NewMiddleware 创建中间件
func NewMiddleware(redisClient *redis.Client, aptosClient AptosClient) *Middleware {
	return &Middleware{
		redis:    redisClient,
		aptos:    aptosClient,
		cacheTTL: time.Hour,
	}
}

// Handler 中间件处理函数
func (m *Middleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查支付凭证
		txHash := c.GetHeader("X-Payment-Tx")
		if txHash == "" {
			m.requirePayment(c)
			return
		}

		// 验证支付
		if err := m.verifyPayment(c.Request.Context(), txHash); err != nil {
			c.JSON(402, gin.H{"error": "payment verification failed"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// requirePayment 返回 HTTP 402
func (m *Middleware) requirePayment(c *gin.Context) {
	c.Header("X-Payment-Required", "true")
	c.Header("X-Payment-Amount", "0.001")
	c.Header("X-Payment-Token", "AIT")
	c.JSON(402, gin.H{
		"error": "payment_required",
		"payment": gin.H{
			"amount": "0.001",
			"token":  "AIT",
		},
	})
	c.Abort()
}

// verifyPayment 验证支付
func (m *Middleware) verifyPayment(ctx context.Context, txHash string) error {
	// 检查缓存
	cacheKey := fmt.Sprintf("payment:%s", txHash)
	cached, err := m.redis.Get(ctx, cacheKey).Result()
	if err == nil && cached == "verified" {
		return nil
	}

	// 链上验证
	_, err = m.aptos.VerifyPayment(ctx, txHash)
	if err != nil {
		return err
	}

	// 缓存结果
	m.redis.Set(ctx, cacheKey, "verified", m.cacheTTL)

	return nil
}

// BatchVerify 批量验证支付
func (m *Middleware) BatchVerify(ctx context.Context, txHashes []string) (map[string]bool, error) {
	results := make(map[string]bool)
	for _, txHash := range txHashes {
		err := m.verifyPayment(ctx, txHash)
		results[txHash] = err == nil
	}
	return results, nil
}
