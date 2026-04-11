package api

import "time"

// KYCApplyRequest KYC申请请求
type KYCApplyRequest struct {
	Level       string `json:"level" binding:"required"`        // KYC级别
	CountryCode string `json:"country_code" binding:"required"` // 国家代码
	Name        string `json:"name" binding:"required"`        // 姓名
	IDCardType  string `json:"id_card_type"`                    // 证件类型
	IDCardNumber string `json:"id_card_number"`                 // 证件号码
	Provider    string `json:"provider"`                        // 提供商 (可选，自动选择)
}

// KYCApplyResponse KYC申请响应
type KYCApplyResponse struct {
	ApplyID     string `json:"apply_id"`      // 申请ID
	RedirectURL string `json:"redirect_url"`  // 跳转URL
	ExpiresAt   int64  `json:"expires_at"`    // 过期时间
}

// KYCStatusResponse KYC状态响应
type KYCStatusResponse struct {
	Status      string `json:"status"`        // 状态
	Level       string `json:"level"`        // KYC级别
	ApplyID     string `json:"apply_id"`     // 申请ID
	ApprovedAt  int64  `json:"approved_at,omitempty"`  // 通过时间
	ExpiresAt   int64  `json:"expires_at,omitempty"`  // 过期时间
}

// KYCVerifyURLResponse 获取验证URL响应
type KYCVerifyURLResponse struct {
	URL         string `json:"url"`           // 验证URL
	ApplyID     string `json:"apply_id"`     // 申请ID
	ExpiresAt   int64  `json:"expires_at"`    // 过期时间
}

// KYCCallbackRequest 回调请求
type KYCCallbackRequest struct {
	ApplyID  string                 `json:"apply_id"`
	Provider string                 `json:"provider"`
	Data     map[string]interface{} `json:"data"`
}

// KYCCallbackResponse 回调响应
type KYCCallbackResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// AdminKYCListRequest 管理后台KYC列表请求
type AdminKYCListRequest struct {
	Page     int    `form:"page" binding:"min=1"`      // 页码
	PageSize int    `form:"page_size" binding:"min=1"` // 每页数量
	Status   string `form:"status"`                   // 状态筛选
	Provider string `form:"provider"`                 // 提供商筛选
	Keyword  string `form:"keyword"`                   // 关键字搜索
}

// AdminKYCListResponse 管理后台KYC列表响应
type AdminKYCListResponse struct {
	List       []*KYCListItem `json:"list"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
}

// KYCListItem KYC列表项
type KYCListItem struct {
	ID          int64     `json:"id"`
	UserID      string    `json:"user_id"`
	Provider    string    `json:"provider"`
	Level       string    `json:"level"`
	CountryCode string    `json:"country_code"`
	Status      string    `json:"status"`
	Name        string    `json:"name"`
	IDCardType  string    `json:"id_card_type"`
	RiskLevel   string    `json:"risk_level"`
	RiskScore   int       `json:"risk_score"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AdminKYCReviewRequest 人工审核请求
type AdminKYCReviewRequest struct {
	ApplyID     string `json:"apply_id" binding:"required"`  // 申请ID
	Action      string `json:"action" binding:"required"`    // 操作: approve/reject
	Reason      string `json:"reason"`                       // 原因
}

// AdminKYCDetailRequest KYC详情请求
type AdminKYCDetailRequest struct {
	ID int64 `form:"id" binding:"required"` // KYC记录ID
}
