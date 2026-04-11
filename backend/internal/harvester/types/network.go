// Package types provides type definitions for the harvester module
package types

import (
	"time"
)

// NetworkType represents the type of network
type NetworkType string

const (
	NetworkTypeVLAN    NetworkType = "vlan"
	NetworkTypeBridge  NetworkType = "bridge"
	NetworkTypeNAT     NetworkType = "nat"
)

// Network represents a virtual network
type Network struct {
	ID          string `json:"id" gorm:"primaryKey"`
	UserID      string `json:"user_id" gorm:"index"`
	Name        string `json:"name"`
	Description string `json:"description"`

	// Network configuration
	Type        NetworkType `json:"type"`
	VLANID      int         `json:"vlan_id,omitempty"`
	CIDR        string      `json:"cidr"`
	Gateway     string      `json:"gateway"`
	DNSServers  []string    `json:"dns_servers" gorm:"type:text[]"`

	// DHCP configuration
	DHCPEnabled bool   `json:"dhcp_enabled"`
	DHCPStart   string `json:"dhcp_start,omitempty"`
	DHCPEnd     string `json:"dhcp_end,omitempty"`

	// Status
	IsActive    bool `json:"is_active"`

	// Timestamps
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for Network
func (Network) TableName() string {
	return "networks"
}
