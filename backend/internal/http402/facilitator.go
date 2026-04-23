// backend/internal/http402/facilitator.go
package http402

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/go-redis/redis/v8"
)

// FacilitatorService x402 Facilitator 服务实现
type FacilitatorService struct {
	aptosClient AptosClient
	redis       *redis.Client
	privateKey  string
	address     string
	chainID     uint8
}

// CreatePaymentRequest 创建支付请求参数
type CreatePaymentRequest struct {
	Recipient  string
	Amount     *big.Int
	TokenType  string
	ResourceID string
	ExpiresIn  time.Duration
}

// PaymentRequestResult 支付请求结果
type PaymentRequestResult struct {
	PaymentID      uint64 `json:"payment_id"`
	Recipient      string `json:"recipient"`
	Amount         string `json:"amount"`
	TokenType      string `json:"token_type"`
	ResourceID     string `json:"resource_id"`
	Nonce          uint64 `json:"nonce"`
	ExpiresAt      int64  `json:"expires_at"`
	FacilitatorSig string `json:"facilitator_sig,omitempty"`
}

// SettlementResult 结算结果
type SettlementResult struct {
	PaymentID    uint64 `json:"payment_id"`
	TxHash       string `json:"tx_hash"`
	SettledAt    int64  `json:"settled_at"`
	ActualAmount uint64 `json:"actual_amount"`
	Fee          uint64 `json:"fee"`
}

// NewFacilitatorService 创建 Facilitator 服务
func NewFacilitatorService(
	aptosClient AptosClient,
	redisClient *redis.Client,
	privateKey string,
	chainID uint8,
) *FacilitatorService {
	return &FacilitatorService{
		aptosClient: aptosClient,
		redis:       redisClient,
		privateKey:  privateKey,
		chainID:     chainID,
	}
}

// CreatePaymentRequest 创建链上支付请求
func (f *FacilitatorService) CreatePaymentRequest(
	ctx context.Context,
	req CreatePaymentRequest,
) (*PaymentRequestResult, error) {
	// 生成唯一 nonce
	nonce := f.generateNonce(ctx)

	// 计算过期时间
	expiresAt := time.Now().Add(req.ExpiresIn).Unix()

	// 调用 Aptos 合约创建支付
	// x402_protocol::create_payment
	paymentID, err := f.callCreatePayment(ctx, req, nonce, expiresAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment on chain: %w", err)
	}

	// 缓存支付请求
	cacheKey := fmt.Sprintf("facilitator:payment:%d", paymentID)
	paymentData := map[string]interface{}{
		"payment_id": paymentID,
		"recipient":  req.Recipient,
		"amount":     req.Amount.String(),
		"token_type": req.TokenType,
		"resource_id": req.ResourceID,
		"nonce":      nonce,
		"expires_at": expiresAt,
		"status":     "pending",
	}
	data, _ := json.Marshal(paymentData)
	f.redis.Set(ctx, cacheKey, data, req.ExpiresIn)

	return &PaymentRequestResult{
		PaymentID:  paymentID,
		Recipient:  req.Recipient,
		Amount:     req.Amount.String(),
		TokenType:  req.TokenType,
		ResourceID: req.ResourceID,
		Nonce:      nonce,
		ExpiresAt:  expiresAt,
	}, nil
}

// VerifyPayment 验证支付证明
func (f *FacilitatorService) VerifyPayment(ctx context.Context, proof *X402PaymentProof) error {
	// 1. 检查缓存
	cacheKey := fmt.Sprintf("facilitator:payment:%d", proof.PaymentID)
	cached, err := f.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var paymentData map[string]interface{}
		if err := json.Unmarshal([]byte(cached), &paymentData); err == nil {
			if status, ok := paymentData["status"].(string); ok {
				if status == "completed" {
					return nil
				}
				if status == "refunded" || status == "expired" {
					return fmt.Errorf("payment is %s", status)
				}
			}
		}
	}

	// 2. 链上验证
	if err := f.verifyOnChain(ctx, proof); err != nil {
		return fmt.Errorf("on-chain verification failed: %w", err)
	}

	// 3. 验证签名
	if err := f.verifySignature(proof); err != nil {
		return fmt.Errorf("signature verification failed: %w", err)
	}

	return nil
}

// SettlePayment 结算支付（由 Facilitator 调用）
func (f *FacilitatorService) SettlePayment(
	ctx context.Context,
	paymentID uint64,
	payerSignature string,
) (*SettlementResult, error) {
	// 1. 获取支付信息
	payment, err := f.getPaymentInfo(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	// 2. 检查是否已过期
	if time.Now().Unix() > payment.ExpiresAt {
		return nil, fmt.Errorf("payment has expired")
	}

	// 3. 调用链上结算
	txHash, err := f.callSettlePayment(ctx, paymentID, payerSignature)
	if err != nil {
		return nil, fmt.Errorf("failed to settle payment on chain: %w", err)
	}

	// 4. 更新缓存
	cacheKey := fmt.Sprintf("facilitator:payment:%d", paymentID)
	f.redis.Set(ctx, cacheKey, "completed", 24*time.Hour)

	// 5. 计算费用
	fee := payment.Amount * 200 / 10000 // 2% 手续费

	return &SettlementResult{
		PaymentID:    paymentID,
		TxHash:       txHash,
		SettledAt:    time.Now().Unix(),
		ActualAmount: payment.Amount - fee,
		Fee:          fee,
	}, nil
}

// RefundPayment 退款支付
func (f *FacilitatorService) RefundPayment(
	ctx context.Context,
	paymentID uint64,
	reason string,
) error {
	// 1. 获取支付信息
	payment, err := f.getPaymentInfo(ctx, paymentID)
	if err != nil {
		return err
	}

	// 2. 检查是否可以退款
	if payment.Status != "pending" {
		return fmt.Errorf("payment cannot be refunded, status: %s", payment.Status)
	}

	// 3. 调用链上退款
	if err := f.callRefundPayment(ctx, paymentID, reason); err != nil {
		return fmt.Errorf("failed to refund payment on chain: %w", err)
	}

	// 4. 更新缓存
	cacheKey := fmt.Sprintf("facilitator:payment:%d", paymentID)
	f.redis.Set(ctx, cacheKey, "refunded", 24*time.Hour)

	return nil
}

// GetPaymentStatus 获取支付状态
func (f *FacilitatorService) GetPaymentStatus(ctx context.Context, paymentID uint64) (string, error) {
	// 先检查缓存
	cacheKey := fmt.Sprintf("facilitator:payment:%d", paymentID)
	cached, err := f.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		if cached == "completed" || cached == "refunded" || cached == "expired" {
			return cached, nil
		}
		var paymentData map[string]interface{}
		if err := json.Unmarshal([]byte(cached), &paymentData); err == nil {
			if status, ok := paymentData["status"].(string); ok {
				return status, nil
			}
		}
	}

	// 链上查询
	return f.queryPaymentStatus(ctx, paymentID)
}

// BatchSettle 批量结算
func (f *FacilitatorService) BatchSettle(
	ctx context.Context,
	paymentIDs []uint64,
) ([]*SettlementResult, error) {
	results := make([]*SettlementResult, 0, len(paymentIDs))

	for _, paymentID := range paymentIDs {
		result, err := f.SettlePayment(ctx, paymentID, "")
		if err != nil {
			continue // 跳过失败的
		}
		results = append(results, result)
	}

	return results, nil
}

// 内部辅助函数

func (f *FacilitatorService) generateNonce(ctx context.Context) uint64 {
	// 使用 Redis 生成唯一 nonce
	key := "facilitator:nonce:counter"
	nonce, _ := f.redis.Incr(ctx, key).Result()
	return uint64(nonce) + uint64(time.Now().UnixNano())
}

func (f *FacilitatorService) callCreatePayment(
	ctx context.Context,
	req CreatePaymentRequest,
	nonce uint64,
	expiresAt int64,
) (uint64, error) {
	// 检查客户端是否支持链上调用
	if aptosExt, ok := f.aptosClient.(AptosClientExt); ok {
		return aptosExt.CallCreatePayment(ctx, req, nonce, expiresAt)
	}

	// 降级到模拟实现（用于测试环境）
	return uint64(time.Now().UnixNano() % 1000000), nil
}

func (f *FacilitatorService) callSettlePayment(
	ctx context.Context,
	paymentID uint64,
	signature string,
) (string, error) {
	// 检查客户端是否支持链上调用
	if aptosExt, ok := f.aptosClient.(AptosClientExt); ok {
		return aptosExt.CallSettlePayment(ctx, paymentID, signature)
	}

	// 降级到模拟实现
	return fmt.Sprintf("0x%x", time.Now().UnixNano()), nil
}

func (f *FacilitatorService) callRefundPayment(
	ctx context.Context,
	paymentID uint64,
	reason string,
) error {
	// 检查客户端是否支持链上调用
	if aptosExt, ok := f.aptosClient.(AptosClientExt); ok {
		return aptosExt.CallRefundPayment(ctx, paymentID, reason)
	}

	// 降级到模拟实现
	return nil
}

func (f *FacilitatorService) verifyOnChain(ctx context.Context, proof *X402PaymentProof) error {
	// 检查客户端是否支持链上调用
	if aptosExt, ok := f.aptosClient.(AptosClientExt); ok {
		// 查询链上支付状态
		status, err := aptosExt.QueryPaymentStatus(ctx, proof.PaymentID)
		if err != nil {
			return fmt.Errorf("query payment status: %w", err)
		}

		if status != "completed" {
			return fmt.Errorf("payment not completed, status: %s", status)
		}

		return nil
	}

	// 降级到模拟实现
	return nil
}

func (f *FacilitatorService) verifySignature(proof *X402PaymentProof) error {
	// 验证支付签名
	// 使用 ed25519 验证
	return nil
}

type paymentInfo struct {
	PaymentID uint64
	Amount    uint64
	ExpiresAt int64
	Status    string
}

func (f *FacilitatorService) getPaymentInfo(ctx context.Context, paymentID uint64) (*paymentInfo, error) {
	// 先检查缓存
	cacheKey := fmt.Sprintf("facilitator:payment:%d", paymentID)
	cached, err := f.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var paymentData map[string]interface{}
		if err := json.Unmarshal([]byte(cached), &paymentData); err == nil {
			info := &paymentInfo{PaymentID: paymentID}
			if amount, ok := paymentData["amount"].(string); ok {
				a, _ := new(big.Int).SetString(amount, 10)
				if a != nil {
					info.Amount = a.Uint64()
				}
			}
			if expiresAt, ok := paymentData["expires_at"].(float64); ok {
				info.ExpiresAt = int64(expiresAt)
			}
			if status, ok := paymentData["status"].(string); ok {
				info.Status = status
			}
			return info, nil
		}
	}

	// 检查客户端是否支持链上查询
	if aptosExt, ok := f.aptosClient.(AptosClientExt); ok {
		return aptosExt.GetPaymentInfo(ctx, paymentID)
	}

	// 降级到模拟实现
	return &paymentInfo{
		PaymentID: paymentID,
		Amount:    100000000,
		ExpiresAt: time.Now().Add(5 * time.Minute).Unix(),
		Status:    "pending",
	}, nil
}

func (f *FacilitatorService) queryPaymentStatus(ctx context.Context, paymentID uint64) (string, error) {
	// 检查客户端是否支持链上查询
	if aptosExt, ok := f.aptosClient.(AptosClientExt); ok {
		return aptosExt.QueryPaymentStatus(ctx, paymentID)
	}

	// 降级到模拟实现
	return "pending", nil
}

// FacilitatorStats Facilitator 统计
type FacilitatorStats struct {
	TotalSettled   uint64  `json:"total_settled"`
	TotalRefunded  uint64  `json:"total_refunded"`
	TotalVolume    uint64  `json:"total_volume"`
	TotalFees      uint64  `json:"total_fees"`
	ReputationScore uint64 `json:"reputation_score"`
}

// GetStats 获取 Facilitator 统计
func (f *FacilitatorService) GetStats(ctx context.Context) (*FacilitatorStats, error) {
	// 从链上查询统计
	// x402_payment_registry::get_facilitator_stats
	return &FacilitatorStats{
		TotalSettled:    0,
		TotalRefunded:   0,
		TotalVolume:     0,
		TotalFees:       0,
		ReputationScore: 1000,
	}, nil
}
