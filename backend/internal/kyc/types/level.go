package types

// KYCLevel KYC级别
const (
	KYCLevelBasic     = "basic"     // 基础
	KYCLevelStandard  = "standard"  // 标准
	KYCLevelAdvanced  = "advanced"  // 高级
)

// KYCLevelInfo KYC级别信息
var KYCLevelInfo = map[string]struct {
	Name        string
	Description string
}{
	KYCLevelBasic:    {"基础认证", "手机号+邮箱验证"},
	KYCLevelStandard: {"标准认证", "身份证+人脸识别"},
	KYCLevelAdvanced: {"高级认证", "护照+视频验证"},
}

// IsValidKYCLevel 检查级别是否有效
func IsValidKYCLevel(level string) bool {
	switch level {
	case KYCLevelBasic, KYCLevelStandard, KYCLevelAdvanced:
		return true
	}
	return false
}
