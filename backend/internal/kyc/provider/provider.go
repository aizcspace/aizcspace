package provider

import (
	"context"
)

// KYCApplyRequest KYC申请请求
type KYCApplyRequest struct {
	UserID      string `json:"user_id"`      // 用户ID
	Provider    string `json:"provider"`     // 提供商: jumio/aliyun
	Level       string `json:"level"`        // KYC级别
	CountryCode string `json:"country_code"` // 国家代码
	Name        string `json:"name"`        // 姓名
	IDCardType  string `json:"id_card_type"` // 证件类型
	IDCardNumber string `json:"-"`           // 证件号码 (加密存储)
}

// KYCApplyResponse KYC申请响应
type KYCApplyResponse struct {
	ApplyID      string `json:"apply_id"`       // 申请ID
	RedirectURL  string `json:"redirect_url"`   // 跳转URL
	ExpiresAt    int64  `json:"expires_at"`     // 过期时间
}

// KYCResult KYC认证结果
type KYCResult struct {
	ApplyID     string `json:"apply_id"`    // 申请ID
	Status      string `json:"status"`      // 状态
	Name        string `json:"name"`        // 姓名
	IDCardType  string `json:"id_card_type"` // 证件类型
	IDCardNumber string `json:"-"`          // 证件号码 (仅内部使用)
	RiskLevel   string `json:"risk_level"`  // 风控等级
	RiskScore   int    `json:"risk_score"`  // 风控分数
	RejectReason string `json:"reject_reason,omitempty"` // 拒绝原因
	ApprovedAt  int64  `json:"approved_at"` // 通过时间
	ExpiresAt   int64  `json:"expires_at"`  // 过期时间
}

// KYCProvider KYC提供商接口
type KYCProvider interface {
	// Apply 发起KYC申请
	Apply(ctx context.Context, req *KYCApplyRequest) (*KYCApplyResponse, error)

	// GetResult 获取认证结果
	GetResult(ctx context.Context, applyID string) (*KYCResult, error)

	// VerifyWebhook 验证回调签名
	VerifyWebhook(ctx context.Context, payload []byte) error
}
