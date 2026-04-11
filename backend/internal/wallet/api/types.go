package api

import (
	"gaas-platform/backend/internal/wallet/domain"
)

// Wallet 主钱包（API响应）
type Wallet struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Address   string `json:"address"`
	Chain     string `json:"chain"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// FromDomainWallet 从domain转换
func FromDomainWallet(w *domain.Wallet) *Wallet {
	if w == nil {
		return nil
	}
	return &Wallet{
		ID:        w.ID,
		UserID:    w.UserID,
		Address:   w.Address,
		Chain:     string(w.Chain),
		Type:      string(w.Type),
		Status:    string(w.Status),
		CreatedAt: w.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: w.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

// SubWallet 子钱包
type SubWallet struct {
	ID           string `json:"id"`
	WalletID     string `json:"wallet_id"`
	UserID       string `json:"user_id"`
	Address      string `json:"address"`
	ResourceType string `json:"resource_type"`
	Type         string `json:"type"`
	Status       string `json:"status"`
	CreatedAt    string `json:"created_at"`
}

// FromDomainSubWallet 从domain转换
func FromDomainSubWallet(s *domain.SubWallet) *SubWallet {
	if s == nil {
		return nil
	}
	return &SubWallet{
		ID:           s.ID,
		WalletID:     s.WalletID,
		UserID:       s.UserID,
		Address:      s.Address,
		ResourceType: string(s.ResourceType),
		Type:         string(s.Type),
		Status:       string(s.Status),
		CreatedAt:    s.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

// WalletTx 交易记录
type WalletTx struct {
	ID           string `json:"id"`
	TxHash       string `json:"tx_hash,omitempty"`
	FromAddress  string `json:"from_address"`
	ToAddress    string `json:"to_address"`
	Amount       int64  `json:"amount"`
	Token        string `json:"token"`
	Fee          int64  `json:"fee"`
	PlatformFee  int64  `json:"platform_fee"`
	Status       string `json:"status"`
	Type         string `json:"type"`
	Memo         string `json:"memo,omitempty"`
	CreatedAt    string `json:"created_at"`
	ConfirmedAt  string `json:"confirmed_at,omitempty"`
}

// FromDomainWalletTx 从domain转换
func FromDomainWalletTx(tx *domain.WalletTx) *WalletTx {
	if tx == nil {
		return nil
	}
	confirmedAt := ""
	if tx.ConfirmedAt != nil {
		confirmedAt = tx.ConfirmedAt.Format("2006-01-02T15:04:05Z")
	}
	return &WalletTx{
		ID:          tx.ID,
		TxHash:      tx.TxHash,
		FromAddress: tx.FromAddress,
		ToAddress:   tx.ToAddress,
		Amount:      tx.Amount,
		Token:       tx.Token,
		Fee:         tx.Fee,
		PlatformFee: tx.PlatformFee,
		Status:      string(tx.Status),
		Type:        string(tx.Type),
		Memo:        tx.Memo,
		CreatedAt:   tx.CreatedAt.Format("2006-01-02T15:04:05Z"),
		ConfirmedAt: confirmedAt,
	}
}

// Balance 余额
type Balance struct {
	Available int64 `json:"available"`
	Locked    int64 `json:"locked"`
	Total     int64 `json:"total"`
}

// FromDomainBalance 从domain转换
func FromDomainBalance(b *domain.Balance) *Balance {
	if b == nil {
		return &Balance{}
	}
	return &Balance{
		Available: b.Available,
		Locked:    b.Locked,
		Total:     b.Total,
	}
}

// ResourceType 资源类型（子钱包）
type ResourceType string

const (
	ResourceTypeAPI      ResourceType = "api"
	ResourceTypeMCP      ResourceType = "mcp"
	ResourceTypeSkill    ResourceType = "skill"
	ResourceTypeAgent    ResourceType = "agent"
	ResourceTypeWorkflow ResourceType = "workflow"
)

// CreateSubWalletRequest 创建子钱包请求
type CreateSubWalletRequest struct {
	ResourceType ResourceType `json:"resource_type" binding:"required"`
}

// TransferRequest 转账请求
type TransferRequest struct {
	ToAddress string `json:"to_address" binding:"required"`
	Amount    int64  `json:"amount" binding:"required,gt=0"`
	Token     string `json:"token"`
	Memo      string `json:"memo"`
}

// WithdrawRequest 提现请求
type WithdrawRequest struct {
	ToAddress string `json:"to_address" binding:"required"`
	Amount    int64  `json:"amount" binding:"required,gt=0"`
	Token     string `json:"token"`
}

// ExportKeyRequest 导出私钥请求
type ExportKeyRequest struct {
	Password string `json:"password" binding:"required"`
}

// BackupRequest 钱包备份请求
type BackupRequest struct {
	Password string `json:"password" binding:"required"`
}

// APIResponse 标准响应
type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}
