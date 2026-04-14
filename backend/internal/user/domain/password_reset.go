package domain

import "time"

// PasswordResetToken represents a password reset token
type PasswordResetToken struct {
	ID        string    `gorm:"primaryKey;type:varchar(64)" json:"id"`
	UserID    string    `gorm:"type:varchar(64);index;not null;column:user_id" json:"user_id"`
	Email     string    `gorm:"type:varchar(256);index;not null" json:"email"`
	TokenHash string    `gorm:"type:varchar(256);not null;column:token_hash" json:"-"`
	ExpiresAt time.Time `gorm:"not null;column:expires_at" json:"expires_at"`
	UsedAt    *time.Time `gorm:"column:used_at" json:"used_at,omitempty"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

// TableName specifies the database table name
func (PasswordResetToken) TableName() string {
	return "password_reset_tokens"
}
