package events

import "math/big"

// TokensTransferred 代币转账事件
type TokensTransferred struct {
	BaseEvent
	From     string
	To       string
	Amount   *big.Int
	TokenType string // AIZC, AIT
	TxHash   string
}

// TokensLocked 代币锁定事件
type TokensLocked struct {
	BaseEvent
	LockID    string
	UserID    string
	Amount    *big.Int
	TokenType string
	Duration  int64
}

// TokensUnlocked 代币解锁事件
type TokensUnlocked struct {
	BaseEvent
	LockID    string
	UserID    string
	Amount    *big.Int
	TokenType string
}

// AITMinted AIT 铸造事件
type AITMinted struct {
	BaseEvent
	UserID   string
	Amount   *big.Int
	Reason   string // mining, reward, refund
}

// AITBurned AIT 销毁事件
type AITBurned struct {
	BaseEvent
	UserID   string
	Amount   *big.Int
	Reason   string // payment, fee
}
