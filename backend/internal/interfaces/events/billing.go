package events

import "math/big"

// InvoiceCreated 账单创建事件
type InvoiceCreated struct {
	BaseEvent
	InvoiceID   string
	UserID      string
	Amount      *big.Int
	Currency    string // AIZC, AIT
	DueDate     int64
}

// InvoicePaid 账单支付事件
type InvoicePaid struct {
	BaseEvent
	InvoiceID   string
	UserID      string
	Amount      *big.Int
	TxHash      string
}

// UsageRecorded 用量记录事件
type UsageRecorded struct {
	BaseEvent
	UserID       string
	ResourceID   string
	ResourceType string
	Quantity     int64
	Amount       *big.Int
}

// PaymentFailed 支付失败事件
type PaymentFailed struct {
	BaseEvent
	InvoiceID   string
	UserID      string
	Amount      *big.Int
	Reason      string
}

// SubscriptionCreated 订阅创建事件
type SubscriptionCreated struct {
	BaseEvent
	SubscriptionID string
	UserID         string
	PlanID         string
	PlanName       string
	Price          *big.Int
}

// SubscriptionCancelled 订阅取消事件
type SubscriptionCancelled struct {
	BaseEvent
	SubscriptionID string
	UserID         string
	Reason         string
}
