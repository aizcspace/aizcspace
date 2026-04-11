// Package proxy provides residential IP proxy pool management
package proxy

import (
	"time"
)

// Proxy represents a residential IP proxy
type Proxy struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	Provider    string    `json:"provider" gorm:"index"` // brightdata, oxylabs, etc.
	MinerID     string    `json:"miner_id" gorm:"index"`
	Host        string    `json:"host"`
	Port        int       `json:"port"`
	Username    string    `json:"-"`
	Password    string    `json:"-"`
	Country     string    `json:"country"`
	ISP         string    `json:"isp"`
	ProxyType   string    `json:"proxy_type"` // residential/platform
	Domain      string    `json:"domain"`
	FRPNodeID   string    `json:"frp_node_id"`
	Status      string    `json:"status" gorm:"index"` // active, rotating, blocked
	Quality     float64   `json:"quality"`             // 0-100
	SuccessRate float64   `json:"success_rate"`        // last 100 requests
	AvgLatency  int       `json:"avg_latency"`         // ms
	MonthlyFee  int64     `json:"monthly_fee"`
	LastUsed    time.Time `json:"last_used"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
