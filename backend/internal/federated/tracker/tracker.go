package tracker

import (
	"crypto/sha256"
	"encoding/hex"
)

// Tracker 贡献追踪器
type Tracker struct {
	// 是否启用隐私模式
	privacyMode bool
}

// NewTracker 创建追踪器
func NewTracker(privacyMode bool) *Tracker {
	return &Tracker{privacyMode: privacyMode}
}

// hashUserID 对用户ID进行哈希处理
func hashUserID(userID string) string {
	hash := sha256.Sum256([]byte(userID))
	return hex.EncodeToString(hash[:])[:16]
}

// Track 追踪贡献
func (t *Tracker) Track(userID, userAIID, contributionType string, amount float64) (*TrackedContribution, error) {
	if t.privacyMode {
		// 隐私模式下不记录敏感信息
		return &TrackedContribution{
			UserID:      hashUserID(userID),
			ContributionType: contributionType,
			Amount:      amount,
			Timestamp:  now(),
		}, nil
	}

	return &TrackedContribution{
		UserID:           userID,
		UserAIID:         userAIID,
		ContributionType: contributionType,
		Amount:          amount,
		Timestamp:       now(),
	}, nil
}

// TrackedContribution 已追踪的贡献
type TrackedContribution struct {
	UserID           string
	UserAIID         string
	ContributionType string
	Amount          float64
	Timestamp       int64
}
