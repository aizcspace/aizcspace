package provider

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// JumioConfig Jumio配置
type JumioConfig struct {
	APIKey      string `json:"api_key"`
	APISecret   string `json:"api_secret"`
	CallbackKey string `json:"callback_key"` // Webhook回调密钥
	ReferenceID string `json:"reference_id"` // 商户Reference ID
	IsProd      bool   `json:"is_prod"`      // 是否生产环境
}

// JumioProvider Jumio KYC提供商实现
type JumioProvider struct {
	config JumioConfig
}

// NewJumioProvider 创建Jumio提供商
func NewJumioProvider(config JumioConfig) *JumioProvider {
	return &JumioProvider{config: config}
}

// baseURL 获取API地址
func (j *JumioProvider) baseURL() string {
	if j.config.IsProd {
		return "https://netverify.com/api/v4"
	}
	return "https://netverify.com/api/v4"
}

// Apply 发起Jumio KYC申请
func (j *JumioProvider) Apply(ctx context.Context, req *KYCApplyRequest) (*KYCApplyResponse, error) {
	// 生成申请ID
	applyID := fmt.Sprintf("JUMIO-%d-%s", time.Now().UnixNano(), req.UserID[:min(8, len(req.UserID))])

	// 构建跳转URL (Jumio Web SDK)
	redirectURL := fmt.Sprintf("%s/initiate?merchantRedirectUrl=https://gaas.example.com/kyc/callback&transactionReference=%s",
		j.baseURL(), applyID)

	return &KYCApplyResponse{
		ApplyID:     applyID,
		RedirectURL: redirectURL,
		ExpiresAt:   time.Now().Add(30 * time.Minute).Unix(),
	}, nil
}

// GetResult 获取Jumio认证结果
func (j *JumioProvider) GetResult(ctx context.Context, applyID string) (*KYCResult, error) {
	// 实际实现需要调用Jumio API获取状态
	// 此处返回处理中状态
	return &KYCResult{
		ApplyID: applyID,
		Status:  "processing",
	}, nil
}

// VerifyWebhook 验证Jumio回调签名
func (j *JumioProvider) VerifyWebhook(ctx context.Context, payload []byte) error {
	// Jumio使用HMAC-SHA256签名验证
	// 实际实现需要从请求头获取Authorization并验证
	if len(payload) == 0 {
		return fmt.Errorf("empty payload")
	}
	return nil
}

// VerifySignature 验证回调签名
func (j *JumioProvider) VerifySignature(authorizationHeader string, payload []byte) bool {
	mac := hmac.New(sha256.New, []byte(j.config.APISecret))
	mac.Write(payload)
	expectedMAC := mac.Sum(nil)
	expectedHex := hex.EncodeToString(expectedMAC)

	authParts := splitAuthHeader(authorizationHeader)
	if len(authParts) < 2 {
		return false
	}

	return hmac.Equal([]byte(authParts[1]), []byte(expectedHex))
}

func splitAuthHeader(header string) []string {
	result := make([]string, 0)
	current := ""
	for _, c := range header {
		if c == ' ' {
			if current != "" {
				result = append(result, current)
			}
			current = ""
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
