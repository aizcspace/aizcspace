// Package domain defines the user domain model
package domain

import "time"

// User 统一用户模型
// 支持三种登录方式：Google/GitHub (KeycloakID)、MetaMask (ArbitrumAddress)、用户名密码 (KeycloakID)
type User struct {
	ID               string    `gorm:"primaryKey;type:varchar(64)" json:"id"`
	Email            string    `gorm:"type:varchar(256);uniqueIndex" json:"email"`
	Name             string    `gorm:"type:varchar(128)" json:"name"`
	AvatarURL        string    `gorm:"type:varchar(512)" json:"avatar_url,omitempty"`
	KeycloakID       string    `gorm:"type:varchar(256);uniqueIndex;column:keycloak_id" json:"keycloak_id,omitempty"`
	ArbitrumAddress  string    `gorm:"type:varchar(66);uniqueIndex;column:arbitrum_address" json:"arbitrum_address,omitempty"`
	AizcWalletID     string    `gorm:"type:varchar(64);column:aizc_wallet_id" json:"aizc_wallet_id,omitempty"`
	AizcAddress      string    `gorm:"type:varchar(66);column:aizc_address" json:"aizc_address,omitempty"`
	Status           string    `gorm:"type:varchar(16);default:active" json:"status"`
	TotpSecret       string    `gorm:"type:varchar(64);column:totp_secret" json:"-"`
	TotpEnabled      bool      `gorm:"default:false;column:totp_enabled" json:"totp_enabled,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// TableName GORM 表名
func (User) TableName() string {
	return "users"
}

// IsActive 用户是否激活
func (u *User) IsActive() bool {
	return u.Status == "active"
}

// HasAizcWallet 是否已有 AIZC 私链钱包
func (u *User) HasAizcWallet() bool {
	return u.AizcWalletID != ""
}
