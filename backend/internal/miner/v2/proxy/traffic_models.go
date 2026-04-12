// Package proxy provides traffic-based proxy management
package proxy

import (
	"time"
)

// ProxyProvider represents a residential IP provider configuration
// 代理服务商配置（Bright Data, Oxylabs等）
type ProxyProvider struct {
	ID                string    `json:"id" gorm:"primaryKey"`
	Name              string    `json:"name" gorm:"not null"`              // 服务商名称：Bright Data
	Type              string    `json:"type" gorm:"not null"`              // 类型：brightdata, oxylabs, ipidea等
	Host              string    `json:"host" gorm:"not null"`              // 代理主机：brd.superproxy.io
	Port              int       `json:"port" gorm:"default:22225"`         // 代理端口
	Username          string    `json:"username"`                          // 服务商用户名
	Password          string    `json:"password"`                          // 服务商密码（加密存储）
	APIKey            string    `json:"api_key"`                           // 服务商API Key
	APIEndpoint       string    `json:"api_endpoint"`                      // 服务商API端点
	CostPerGB         int64     `json:"cost_per_gb" gorm:"not null"`       // 每GB成本（单位：分）
	Status            string    `json:"status" gorm:"default:'active'"`    // 状态：active, inactive
	Priority          int       `json:"priority" gorm:"default:0"`         // 优先级，数字越小优先级越高
	SessionSticky     bool      `json:"session_sticky" gorm:"default:true"` // 是否会话保持
	SessionTTLMinutes int       `json:"session_ttl_minutes" gorm:"default:10"` // 会话保持时间（分钟）
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// ProxyTrafficPlan represents a traffic-based subscription plan
// 流量套餐（替代原来的订阅计划）
type ProxyTrafficPlan struct {
	ID                string    `json:"id" gorm:"primaryKey"`
	Name              string    `json:"name" gorm:"not null"`              // 套餐名称：基础版、专业版等
	Description       string    `json:"description"`                       // 套餐描述
	MonthlyFee        int64     `json:"monthly_fee" gorm:"not null"`       // 月费（单位：分）
	IncludedTrafficGB int64     `json:"included_traffic_gb" gorm:"not null"` // 包含流量（GB）
	OveragePricePerGB int64     `json:"overage_price_per_gb" gorm:"not null"` // 超出流量单价（分/GB）
	MaxConcurrentIPs  int       `json:"max_concurrent_ips" gorm:"default:1"` // 最大并发IP数
	MaxBandwidthMbps  int       `json:"max_bandwidth_mbps" gorm:"default:100"` // 最大带宽（Mbps）
	Status            string    `json:"status" gorm:"default:'active'"`    // 状态：active, inactive
	IsDefault         bool      `json:"is_default" gorm:"default:false"`   // 是否默认套餐
	SortOrder         int       `json:"sort_order" gorm:"default:0"`       // 排序顺序
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// ProxyTrafficUsage tracks traffic usage for each miner
// 矿工流量使用记录
type ProxyTrafficUsage struct {
	ID                string    `json:"id" gorm:"primaryKey"`
	MinerID           string    `json:"miner_id" gorm:"index;not null"`
	SubscriptionID    string    `json:"subscription_id" gorm:"index"`
	ProviderID        string    `json:"provider_id" gorm:"index"`
	PodID             string    `json:"pod_id" gorm:"index"`
	SessionID         string    `json:"session_id" gorm:"index"`

	// 流量统计
	RequestCount      int64     `json:"request_count" gorm:"default:0"`
	RequestSizeBytes  int64     `json:"request_size_bytes" gorm:"default:0"`
	ResponseSizeBytes int64     `json:"response_size_bytes" gorm:"default:0"`
	TotalBytes        int64     `json:"total_bytes" gorm:"default:0"` // 总流量（字节）
	TotalGB           float64   `json:"total_gb" gorm:"default:0"`    // 总流量（GB）

	// 目标信息
	TargetHost        string    `json:"target_host"`
	TargetCountry     string    `json:"target_country"`
	ProxyIP           string    `json:"proxy_ip"`          // 使用的代理IP

	// 时间和状态
	StartedAt         time.Time `json:"started_at"`
	EndedAt           *time.Time `json:"ended_at"`
	DurationMs        int64     `json:"duration_ms"`
	StatusCode        int       `json:"status_code"`
	Status            string    `json:"status" gorm:"default:'completed'"` // completed, failed

	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// ProxyTrafficBill represents monthly traffic billing for miners
// 流量月度账单
type ProxyTrafficBill struct {
	ID                  string    `json:"id" gorm:"primaryKey"`
	MinerID             string    `json:"miner_id" gorm:"index;not null"`
	SubscriptionID      string    `json:"subscription_id" gorm:"index"`
	BillingPeriod       string    `json:"billing_period" gorm:"index;not null"` // 计费周期：2026-04

	// 流量统计
	IncludedTrafficGB   int64     `json:"included_traffic_gb"`               // 套餐包含流量
	UsedTrafficGB       float64   `json:"used_traffic_gb" gorm:"default:0"`  // 已用流量
	OverageTrafficGB    float64   `json:"overage_traffic_gb" gorm:"default:0"` // 超出流量

	// 费用计算
	BaseFee             int64     `json:"base_fee"`                          // 基础月费
	OverageFee          int64     `json:"overage_fee" gorm:"default:0"`      // 超出流量费用
	TotalFee            int64     `json:"total_fee" gorm:"default:0"`        // 总费用

	// 支付状态
	Status              string    `json:"status" gorm:"default:'pending'"`   // pending, paid, overdue, waived
	PaidAt              *time.Time `json:"paid_at"`
	PaymentTxHash       string    `json:"payment_tx_hash"`

	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// ProxyTrafficQuota tracks real-time traffic quota for miners
// 实时流量额度跟踪
type ProxyTrafficQuota struct {
	ID                  string    `json:"id" gorm:"primaryKey"`
	MinerID             string    `json:"miner_id" gorm:"uniqueIndex;not null"`
	SubscriptionID      string    `json:"subscription_id"`
	PlanID              string    `json:"plan_id"`

	// 额度信息
	TotalQuotaGB        int64     `json:"total_quota_gb"`                    // 总流量额度
	UsedQuotaGB         float64   `json:"used_quota_gb" gorm:"default:0"`    // 已用流量
	RemainingQuotaGB    float64   `json:"remaining_quota_gb" gorm:"default:0"` // 剩余流量

	// 周期信息
	BillingCycle        string    `json:"billing_cycle"`                     // monthly, yearly
	PeriodStart         time.Time `json:"period_start"`
	PeriodEnd           time.Time `json:"period_end"`
	ResetAt             *time.Time `json:"reset_at"`                         // 下次重置时间

	// 超额配置
	AllowOverage        bool      `json:"allow_overage" gorm:"default:true"`
	OveragePricePerGB   int64     `json:"overage_price_per_gb"`
	MaxOverageGB        int64     `json:"max_overage_gb" gorm:"default:100"` // 最大超额流量

	// 状态
	Status              string    `json:"status" gorm:"default:'active'"`    // active, suspended, exhausted
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// MinerProxyAssignment tracks current proxy assignment for miners
// 矿工代理分配记录
type MinerProxyAssignment struct {
	ID              string    `json:"id" gorm:"primaryKey"`
	MinerID         string    `json:"miner_id" gorm:"uniqueIndex;not null"`
	ProviderID      string    `json:"provider_id" gorm:"index"`
	SessionID       string    `json:"session_id"`
	ProxyIP         string    `json:"proxy_ip"`
	ProxyPort       int       `json:"proxy_port"`
	ProxyUsername   string    `json:"proxy_username"`
	ProxyPassword   string    `json:"proxy_password"`
	Country         string    `json:"country"`
	Region          string    `json:"region"`
	AssignedAt      time.Time `json:"assigned_at"`
	ExpiresAt       time.Time `json:"expires_at"`
	LastUsedAt      time.Time `json:"last_used_at"`
	RequestCount    int64     `json:"request_count" gorm:"default:0"`
	Status          string    `json:"status" gorm:"default:'active'"` // active, expired, revoked
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// TableName specifies table names
func (ProxyProvider) TableName() string       { return "proxy_providers" }
func (ProxyTrafficPlan) TableName() string    { return "proxy_traffic_plans" }
func (ProxyTrafficUsage) TableName() string   { return "proxy_traffic_usage" }
func (ProxyTrafficBill) TableName() string    { return "proxy_traffic_bills" }
func (ProxyTrafficQuota) TableName() string   { return "proxy_traffic_quotas" }
func (MinerProxyAssignment) TableName() string { return "miner_proxy_assignments" }
