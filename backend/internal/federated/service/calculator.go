package service

// ContributionTypeConversation 贡献类型 - 对话
const ContributionTypeConversation = "conversation"

// ContributionTypeAdClick 贡献类型 - 广告点击
const ContributionTypeAdClick = "ad_click"

// ContributionTypePurchase 贡献类型 - 购买
const ContributionTypePurchase = "purchase"

// Calculator 奖励计算器
type Calculator struct {
	// 贡献比例配置
	contributionRatio float64
}

const (
	// DefaultContributionRatio 默认贡献比例 80%
	DefaultContributionRatio = 0.8
)

// NewCalculator 创建计算器
func NewCalculator(contributionRatio float64) *Calculator {
	if contributionRatio <= 0 {
		contributionRatio = DefaultContributionRatio
	}
	return &Calculator{contributionRatio: contributionRatio}
}

// Calculate 贡献度计算
// 贡献度分数 = 广告费 × 贡献比例 × 质量分
func (c *Calculator) Calculate(adFee, qualityScore float64) float64 {
	return adFee * c.contributionRatio * (qualityScore / 100)
}

// CalculateFromContribution 根据贡献记录计算
func (c *Calculator) CalculateFromContribution(contrib *Contribution) float64 {
	return c.Calculate(contrib.Amount, contrib.QualityScore)
}

// ContributionType 贡献类型
func ContributionType(t string) string {
	switch t {
	case ContributionTypeConversation:
		return "conversation"
	case ContributionTypeAdClick:
		return "ad_click"
	case ContributionTypePurchase:
		return "purchase"
	default:
		return t
	}
}
