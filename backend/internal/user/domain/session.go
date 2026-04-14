package domain

import "time"

// UserSession represents an active user session
type UserSession struct {
	ID         string    `gorm:"primaryKey;type:varchar(64)" json:"id"`
	UserID     string    `gorm:"type:varchar(64);index;not null;column:user_id" json:"user_id"`
	TokenHash  string    `gorm:"type:varchar(256);not null;column:token_hash" json:"-"`
	DeviceInfo string    `gorm:"type:text;column:device_info" json:"device_info"`
	IPAddress  string    `gorm:"type:varchar(64);column:ip_address" json:"ip_address"`
	ExpiresAt  time.Time `gorm:"not null;column:expires_at" json:"expires_at"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"created_at"`
}

// TableName specifies the database table name
func (UserSession) TableName() string {
	return "user_sessions"
}
