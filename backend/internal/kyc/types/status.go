package types

// KYCProviderType KYC提供商类型
const (
	KYCProviderJumio  = "jumio"   // Jumio (美国/全球)
	KYCProviderAliyun  = "aliyun" // 阿里云实人认证 (中国)
	KYCProviderMock    = "mock"   // 测试实现
)

// KYCStatus 状态
const (
	KYCStatusPending    = "pending"    // 待认证
	KYCStatusProcessing = "processing" // 处理中
	KYCStatusApproved   = "approved"  // 通过
	KYCStatusRejected   = "rejected"  // 拒绝
	KYCStatusExpired    = "expired"   // 过期
)

// IDCardType 证件类型
const (
	IDCardTypeIDCard       = "id_card"       // 身份证
	IDCardTypePassport     = "passport"      // 护照
	IDCardTypeDriverLicense = "driver_license" // 驾驶证
)

// IsValidStatus 检查状态是否有效
func IsValidStatus(status string) bool {
	switch status {
	case KYCStatusPending, KYCStatusProcessing, KYCStatusApproved,
		KYCStatusRejected, KYCStatusExpired:
		return true
	}
	return false
}
