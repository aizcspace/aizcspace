// Package types provides type definitions for the harvester module
package types

import (
	"time"
)

// FirewallRule represents a firewall rule
type FirewallRule struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	NetworkID   string    `json:"network_id" gorm:"index"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Direction   string    `json:"direction"` // ingress, egress
	Protocol    string    `json:"protocol"`  // tcp, udp, icmp, all
	PortRange   string    `json:"port_range,omitempty"`
	SourceCIDR  string    `json:"source_cidr,omitempty"`
	DestCIDR    string    `json:"dest_cidr,omitempty"`
	Action      string    `json:"action"` // allow, deny
	Priority    int       `json:"priority"`
	IsEnabled   bool      `json:"is_enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// LoadBalancer represents a load balancer
type LoadBalancer struct {
	ID          string       `json:"id" gorm:"primaryKey"`
	UserID      string       `json:"user_id" gorm:"index"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	NetworkID   string       `json:"network_id"`
	VIP         string       `json:"vip"` // Virtual IP
	Algorithm   string       `json:"algorithm"` // round_robin, least_connections, source_ip
	Port        int          `json:"port"`
	Protocol    string       `json:"protocol"` // tcp, udp
	Backends    []LBBackend  `json:"backends"`
	HealthCheck *HealthCheck `json:"health_check,omitempty"`
	IsEnabled   bool         `json:"is_enabled"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// LBBackend represents a load balancer backend
type LBBackend struct {
	ID        string `json:"id"`
	VMID      string `json:"vm_id"`
	IPAddress string `json:"ip_address"`
	Port      int    `json:"port"`
	Weight    int    `json:"weight"`
	IsHealthy bool   `json:"is_healthy"`
}

// HealthCheck represents a health check configuration
type HealthCheck struct {
	Type      string `json:"type"` // tcp, http
	Interval  int    `json:"interval"`   // seconds
	Timeout   int    `json:"timeout"`    // seconds
	Threshold int    `json:"threshold"`  // failure threshold
	Path      string `json:"path,omitempty"` // for HTTP checks
}

// IPAllocationData represents IP allocation data
type IPAllocationData struct {
	ID         string
	NetworkID  string
	IPAddress  string
	MACAddress string
	VMID       string
	Status     string
	CreatedAt  time.Time
}
