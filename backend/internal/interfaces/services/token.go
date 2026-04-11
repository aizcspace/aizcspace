package interfaces

import (
	"context"
	"math/big"
)

// TokenService 代币服务接口
// 定义 billing, miner, marketplace 等模块与 token 模块的交互契约
type TokenService interface {
	// GetAIZCBalance 获取 AIZC 余额
	GetAIZCBalance(ctx context.Context, address string) (*big.Int, error)

	// GetAITBalance 获取 AIT 余额
	GetAITBalance(ctx context.Context, address string) (*big.Int, error)

	// TransferAIZC 转账 AIZC
	TransferAIZC(ctx context.Context, from, to string, amount *big.Int) (string, error)

	// TransferAIT 转账 AIT
	TransferAIT(ctx context.Context, from, to string, amount *big.Int) (string, error)

	// LockTokens 锁定代币
	LockTokens(ctx context.Context, address string, tokenType string, amount *big.Int, duration int64) (string, error)

	// UnlockTokens 解锁代币
	UnlockTokens(ctx context.Context, address string, lockID string) error

	// GetLockedTokens 获取锁定代币列表
	GetLockedTokens(ctx context.Context, address string) ([]*LockInfo, error)

	// MintAIT 铸造 AIT（仅系统调用）
	MintAIT(ctx context.Context, to string, amount *big.Int) (string, error)

	// BurnAIT 销毁 AIT
	BurnAIT(ctx context.Context, from string, amount *big.Int) (string, error)
}

// LockInfo 锁定信息
type LockInfo struct {
	ID         string
	TokenType  string // AIZC, AIT
	Amount     *big.Int
	LockedAt   int64
	UnlockAt   int64
	Released   bool
}

// TokenInfo 代币信息
type TokenInfo struct {
	Name     string
	Symbol   string
	Decimals int
	Supply   *big.Int
}
