package jwt

import (
	"github.com/golang-jwt/jwt/v5"
)

// GAASClaims represents custom JWT claims for GAAS platform
type GAASClaims struct {
	jwt.RegisteredClaims
	UserID          string   `json:"user_id"`
	Email           string   `json:"email"`
	Username        string   `json:"username"`
	Roles           []string `json:"roles"`
	Wallet          string   `json:"wallet,omitempty"`           // 兼容旧字段
	AizcAddress     string   `json:"aizc_address,omitempty"`     // AIZC 私链钱包地址
	ArbitrumAddress string   `json:"arbitrum_address,omitempty"` // Arbitrum EVM 地址
}

// HasRole checks if the user has a specific role
func (c *GAASClaims) HasRole(role string) bool {
	for _, r := range c.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// IsAdmin checks if the user is an admin
// Supports "admin", "gaas-backend", "realm-admin", "superuser", "super_admin", "super-admin"
func (c *GAASClaims) IsAdmin() bool {
	adminRoles := []string{"admin", "gaas-backend", "realm-admin", "superuser", "super_admin", "super-admin"}
	for _, role := range adminRoles {
		if c.HasRole(role) {
			return true
		}
	}
	return false
}
