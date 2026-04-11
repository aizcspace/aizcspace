// backend/internal/http402/x402_middleware.go
package http402

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

// X402Middleware x402 协议中间件（扩展自基础 HTTP 402）
type X402Middleware struct {
	redis       *redis.Client
	aptos       AptosClient
	facilitator *FacilitatorService
	cacheTTL    time.Duration
	network     string // "aptos-local" | "aptos-testnet" | "aptos-mainnet"
}

// X402Config x402 配置
type X402Config struct {
	ResourceID      string
	Price           *big.Int
	TokenType       string // "AIT" | "AIZC" | "USDC"
	Network         string
	FacilitatorURL  string
	MaxPaymentAge   time.Duration
	CustomValidator func(*gin.Context) error
}

// X402PaymentResponse x402 402 响应格式
type X402PaymentResponse struct {
	X402Version    string `json:"x402_version"`
	Network        string `json:"network"`
	Token          string `json:"token"`
	Amount         string `json:"amount"`
	ServiceAddress string `json:"service_address"`
	ResourceID     string `json:"resource_id"`
	PaymentID      uint64 `json:"payment_id,omitempty"`
	ExpiresAt      int64  `json:"expires_at"`
	FacilitatorURL string `json:"facilitator_url"`
	ChainID        uint8  `json:"chain_id"`
	Message        string `json:"message,omitempty"`
}

// X402PaymentProof x402 支付证明
type X402PaymentProof struct {
	PaymentID       uint64 `json:"payment_id"`
	TxHash          string `json:"tx_hash"`
	PayerSignature  string `json:"payer_signature"`
	Payer           string `json:"payer"`
	Recipient       string `json:"recipient"`
	Amount          string `json:"amount"`
	TokenType       string `json:"token_type"`
	ResourceID      string `json:"resource_id"`
	Nonce           uint64 `json:"nonce"`
	Timestamp       int64  `json:"timestamp"`
}

// NewX402Middleware 创建 x402 中间件
func NewX402Middleware(
	redisClient *redis.Client,
	aptosClient AptosClient,
	facilitator *FacilitatorService,
	network string,
) *X402Middleware {
	return &X402Middleware{
		redis:       redisClient,
		aptos:       aptosClient,
		facilitator: facilitator,
		cacheTTL:    time.Hour,
		network:     network,
	}
}

// Handler 创建 Gin 中间件处理函数
func (m *X402Middleware) Handler(config X402Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 检查是否需要支付（根据路径和方法）
		if !m.requiresPayment(c, config) {
			c.Next()
			return
		}

		// 2. 自定义验证（如果有）
		if config.CustomValidator != nil {
			if err := config.CustomValidator(c); err != nil {
				c.JSON(403, gin.H{"error": "validation failed", "message": err.Error()})
				c.Abort()
				return
			}
		}

		// 3. 检查 x402 支付证明
		proof := m.extractPaymentProof(c)

		if proof == nil {
			// 没有支付证明，返回 402
			m.requirePayment(c, config)
			return
		}

		// 4. 验证支付
		if err := m.verifyX402Payment(c.Request.Context(), proof, config); err != nil {
			c.JSON(402, gin.H{
				"error":   "payment_verification_failed",
				"message": err.Error(),
				"code":    "INVALID_PAYMENT",
			})
			c.Abort()
			return
		}

		// 5. 将支付信息存入上下文
		c.Set("x402_payment", proof)
		c.Set("x402_payer", proof.Payer)

		c.Next()
	}
}

// requiresPayment 检查是否需要支付
func (m *X402Middleware) requiresPayment(c *gin.Context, config X402Config) bool {
	// 可以根据路径、方法、用户等级等决定是否需要支付
	// 这里简化处理，所有请求都需要支付
	return true
}

// extractPaymentProof 提取支付证明
func (m *X402Middleware) extractPaymentProof(c *gin.Context) *X402PaymentProof {
	// 尝试从 Header 提取
	paymentHeader := c.GetHeader("X-Payment-Proof")
	if paymentHeader != "" {
		return m.parsePaymentProof(paymentHeader)
	}

	// 尝试从 Query 参数提取
	paymentParam := c.Query("payment_proof")
	if paymentParam != "" {
		return m.parsePaymentProof(paymentParam)
	}

	// 尝试从 Body 提取（POST/PUT）
	if c.Request.Method == "POST" || c.Request.Method == "PUT" {
		var body struct {
			PaymentProof *X402PaymentProof `json:"payment_proof"`
		}
		if err := c.ShouldBindJSON(&body); err == nil && body.PaymentProof != nil {
			return body.PaymentProof
		}
	}

	return nil
}

// parsePaymentProof 解析支付证明
func (m *X402Middleware) parsePaymentProof(data string) *X402PaymentProof {
	// 尝试 Base64 解码
	decoded, err := base64Decode(data)
	if err != nil {
		// 尝试直接 JSON 解析
		decoded = []byte(data)
	}

	var proof X402PaymentProof
	if err := json.Unmarshal(decoded, &proof); err != nil {
		return nil
	}

	return &proof
}

// requirePayment 返回 x402 402 响应
func (m *X402Middleware) requirePayment(c *gin.Context, config X402Config) {
	// 创建链上支付请求
	paymentID, err := m.facilitator.CreatePaymentRequest(c.Request.Context(), CreatePaymentRequest{
		Recipient:  m.getServiceAddress(),
		Amount:     config.Price,
		TokenType:  config.TokenType,
		ResourceID: config.ResourceID,
		ExpiresIn:  5 * time.Minute,
	})

	if err != nil {
		// 如果创建失败，返回基础 402
		m.requirePaymentBasic(c, config)
		return
	}

	response := X402PaymentResponse{
		X402Version:    "gaas-x402-1.0",
		Network:        m.network,
		Token:          config.TokenType,
		Amount:         config.Price.String(),
		ServiceAddress: m.getServiceAddress(),
		ResourceID:     config.ResourceID,
		PaymentID:      paymentID.PaymentID,
		ExpiresAt:      time.Now().Add(5 * time.Minute).Unix(),
		FacilitatorURL: config.FacilitatorURL,
		ChainID:        m.getChainID(),
		Message:        "Payment required to access this resource",
	}

	c.Header("X-Payment-Required", "true")
	c.Header("X-Payment-Version", "x402-1.0")
	c.JSON(http.StatusPaymentRequired, response)
	c.Abort()
}

// requirePaymentBasic 基础 402 响应（无链上交互）
func (m *X402Middleware) requirePaymentBasic(c *gin.Context, config X402Config) {
	response := X402PaymentResponse{
		X402Version:    "gaas-x402-1.0",
		Network:        m.network,
		Token:          config.TokenType,
		Amount:         config.Price.String(),
		ServiceAddress: m.getServiceAddress(),
		ResourceID:     config.ResourceID,
		ExpiresAt:      time.Now().Add(5 * time.Minute).Unix(),
		FacilitatorURL: config.FacilitatorURL,
		ChainID:        m.getChainID(),
		Message:        "Payment required to access this resource",
	}

	c.Header("X-Payment-Required", "true")
	c.JSON(http.StatusPaymentRequired, response)
	c.Abort()
}

// verifyX402Payment 验证 x402 支付
func (m *X402Middleware) verifyX402Payment(
	ctx context.Context,
	proof *X402PaymentProof,
	config X402Config,
) error {
	// 1. 检查缓存
	cacheKey := fmt.Sprintf("x402:payment:%d", proof.PaymentID)
	cached, err := m.redis.Get(ctx, cacheKey).Result()
	if err == nil && cached == "verified" {
		return nil
	}

	// 2. 验证支付金额
	proofAmount, ok := new(big.Int).SetString(proof.Amount, 10)
	if !ok {
		return fmt.Errorf("invalid payment amount")
	}

	if proofAmount.Cmp(config.Price) < 0 {
		return fmt.Errorf("insufficient payment amount: got %s, need %s",
			proof.Amount, config.Price.String())
	}

	// 3. 验证代币类型
	if proof.TokenType != config.TokenType {
		return fmt.Errorf("invalid token type: got %s, need %s",
			proof.TokenType, config.TokenType)
	}

	// 4. 验证接收地址
	if proof.Recipient != m.getServiceAddress() {
		return fmt.Errorf("invalid recipient: got %s, need %s",
			proof.Recipient, m.getServiceAddress())
	}

	// 5. 验证支付未过期
	if proof.Timestamp > 0 && time.Since(time.Unix(proof.Timestamp, 0)) > config.MaxPaymentAge {
		return fmt.Errorf("payment proof expired")
	}

	// 6. 链上验证（调用 Facilitator 或 Aptos 客户端）
	if err := m.facilitator.VerifyPayment(ctx, proof); err != nil {
		return fmt.Errorf("chain verification failed: %w", err)
	}

	// 7. 缓存验证结果
	m.redis.Set(ctx, cacheKey, "verified", m.cacheTTL)

	return nil
}

// getServiceAddress 获取服务钱包地址
func (m *X402Middleware) getServiceAddress() string {
	// 从配置或环境变量获取
	// 这里简化处理
	return "0x..."
}

// getChainID 获取链 ID
func (m *X402Middleware) getChainID() uint8 {
	switch m.network {
	case "aptos-local":
		return 1
	case "aptos-testnet":
		return 2
	case "aptos-mainnet":
		return 3
	default:
		return 1
	}
}

// base64Decode Base64 解码
func base64Decode(s string) ([]byte, error) {
	// 实际实现使用 encoding/base64
	return []byte(s), nil
}
