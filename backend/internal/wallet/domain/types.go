package domain

import "time"

// WalletType 钱包类型
type WalletType string

const (
	WalletTypeMain WalletType = "main"
	WalletTypeSub  WalletType = "sub"
)

// WalletStatus 钱包状态
type WalletStatus string

const (
	WalletStatusActive   WalletStatus = "active"
	WalletStatusInactive WalletStatus = "inactive"
	WalletStatusFrozen   WalletStatus = "frozen"
)

// ResourceType 资源类型（子钱包）
type ResourceType string

const (
	ResourceTypeAPI      ResourceType = "api"
	ResourceTypeMCP      ResourceType = "mcp"
	ResourceTypeSkill    ResourceType = "skill"
	ResourceTypeAgent    ResourceType = "agent"
	ResourceTypeWorkflow ResourceType = "workflow"
)

// Chain 链类型
type Chain string

const (
	ChainAptos Chain = "aptos"
)

// TxType 交易类型
type TxType string

const (
	TxTypeTransfer TxType = "transfer"
	TxTypeWithdraw TxType = "withdraw"
	TxTypeDeposit  TxType = "deposit"
	TxTypeHold     TxType = "hold"
	TxTypeFee      TxType = "fee"
)

// TxStatus 交易状态
type TxStatus string

const (
	TxStatusPending   TxStatus = "pending"
	TxStatusConfirmed TxStatus = "confirmed"
	TxStatusFailed    TxStatus = "failed"
)

// Wallet 主钱包
type Wallet struct {
	ID           string       `json:"id" gorm:"primaryKey;type:varchar(64)"`
	UserID       string       `json:"user_id" gorm:"type:varchar(64);uniqueIndex;not null"`
	Address      string       `json:"address" gorm:"type:varchar(128);uniqueIndex;not null"`
	Chain        Chain        `json:"chain" gorm:"type:varchar(16);default:aptos"`
	Type         WalletType   `json:"type" gorm:"type:varchar(16);default:main"`
	Status       WalletStatus `json:"status" gorm:"type:varchar(16);default:active"`
	EncryptedKey string       `json:"-" gorm:"column:encrypted_key;type:text"`
	CreatedAt    time.Time    `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time    `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName 表名
func (Wallet) TableName() string {
	return "wallets"
}

// SubWallet 子钱包
type SubWallet struct {
	ID           string       `json:"id" gorm:"primaryKey;type:varchar(64)"`
	WalletID     string       `json:"wallet_id" gorm:"type:varchar(64);not null;index"`
	UserID       string       `json:"user_id" gorm:"type:varchar(64);not null;index"`
	Address      string       `json:"address" gorm:"type:varchar(128);uniqueIndex;not null"`
	ResourceType ResourceType `json:"resource_type" gorm:"type:varchar(32);not null;index"`
	Type         WalletType   `json:"type" gorm:"type:varchar(16);default:sub"`
	EncryptedKey string       `json:"-" gorm:"column:encrypted_key;type:text"`
	Status       WalletStatus `json:"status" gorm:"type:varchar(16);default:active"`
	CreatedAt    time.Time    `json:"created_at" gorm:"autoCreateTime"`
}

// TableName 表名
func (SubWallet) TableName() string {
	return "sub_wallets"
}

// WalletTx 交易记录
type WalletTx struct {
	ID          string     `json:"id" gorm:"primaryKey;type:varchar(64)"`
	TxHash      string     `json:"tx_hash" gorm:"type:varchar(128);uniqueIndex"`
	FromAddress string     `json:"from_address" gorm:"type:varchar(128);index;not null"`
	ToAddress   string     `json:"to_address" gorm:"type:varchar(128);index;not null"`
	Amount      int64      `json:"amount" gorm:"not null"`
	Token       string     `json:"token" gorm:"type:varchar(32);default:AIZC"`
	Fee         int64      `json:"fee" gorm:"default:0"`
	PlatformFee int64      `json:"platform_fee" gorm:"default:0"` // 10%
	Status      TxStatus   `json:"status" gorm:"type:varchar(16);default:pending;index"`
	Type        TxType     `json:"type" gorm:"type:varchar(16);not null"`
	Memo        string     `json:"memo,omitempty" gorm:"type:text"`
	CreatedAt   time.Time  `json:"created_at" gorm:"autoCreateTime"`
	ConfirmedAt *time.Time  `json:"confirmed_at,omitempty"`
}

// TableName 表名
func (WalletTx) TableName() string {
	return "wallet_txs"
}

// Balance 余额
type Balance struct {
	Available int64 `json:"available"`
	Locked    int64 `json:"locked"`
	Total     int64 `json:"total"`
}
