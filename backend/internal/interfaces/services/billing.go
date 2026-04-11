package interfaces

import (
	"context"
	"math/big"
)

// BillingService 计费服务接口
// 定义 workspace, miner, marketplace 等模块与 billing 模块的交互契约
type BillingService interface {
	// CreateInvoice 创建账单
	CreateInvoice(ctx context.Context, req *InvoiceRequest) (*Invoice, error)

	// GetInvoice 获取账单详情
	GetInvoice(ctx context.Context, invoiceID string) (*Invoice, error)

	// ListInvoices 列出用户的账单
	ListInvoices(ctx context.Context, userID string, status string) ([]*Invoice, error)

	// ProcessPayment 处理支付
	ProcessPayment(ctx context.Context, invoiceID string, paymentMethod string) (*PaymentResult, error)

	// GetUsage 获取用量统计
	GetUsage(ctx context.Context, userID string, startTime, endTime int64) (*UsageReport, error)

	// RecordUsage 记录用量（内部调用）
	RecordUsage(ctx context.Context, req *UsageRecord) error

	// GetSubscription 获取订阅信息
	GetSubscription(ctx context.Context, userID string) (*Subscription, error)

	// UpdateSubscription 更新订阅
	UpdateSubscription(ctx context.Context, userID string, planID string) (*Subscription, error)
}

// InvoiceRequest 账单请求
type InvoiceRequest struct {
	UserID      string
	Items       []InvoiceItem
	DueDate     int64
	Description string
}

// InvoiceItem 账单项
type InvoiceItem struct {
	Description string
	Quantity    int64
	UnitPrice   *big.Int
	Amount      *big.Int
	ResourceID  string
	ResourceType string // model, storage, compute, etc.
}

// Invoice 账单
type Invoice struct {
	ID          string
	UserID      string
	Items       []InvoiceItem
	TotalAmount *big.Int
	Status      string // pending, paid, overdue, cancelled
	CreatedAt   int64
	DueDate     int64
	PaidAt      int64
}

// PaymentResult 支付结果
type PaymentResult struct {
	Success     bool
	InvoiceID   string
	Amount      *big.Int
	TxHash      string
	PaidAt      int64
}

// UsageRecord 用量记录
type UsageRecord struct {
	UserID       string
	ResourceID   string
	ResourceType string
	Quantity     int64
	UnitPrice    *big.Int
	Amount       *big.Int
	Timestamp    int64
}

// UsageReport 用量报告
type UsageReport struct {
	UserID    string
	StartTime int64
	EndTime   int64
	TotalCost *big.Int
	Breakdown map[string]*big.Int // resource type -> cost
}

// Subscription 订阅
type Subscription struct {
	ID        string
	UserID    string
	PlanID    string
	PlanName  string
	Status    string // active, cancelled, expired
	Price     *big.Int
	Period    string // monthly, yearly
	StartDate int64
	EndDate   int64
}
