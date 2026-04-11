// Package proxy provides FRP (Fast Reverse Proxy) integration for proxy tunneling
package proxy

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// FRPConfig holds FRP configuration
type FRPConfig struct {
	ServerAddr string
	ServerPort int
	AuthToken  string
}

// FRPNode represents an FRP tunnel node
type FRPNode struct {
	ID       string `json:"id"`
	NodeAddr string `json:"node_addr"`
	Status   string `json:"status"` // online/offline
}

// FRPManager manages FRP tunnel connections
type FRPManager struct {
	logger *slog.Logger
	config *FRPConfig
	nodes  map[string]*FRPNode
}

// NewFRPManager creates a new FRP manager
func NewFRPManager(cfg *FRPConfig, logger *slog.Logger) *FRPManager {
	return &FRPManager{
		logger: logger,
		config: cfg,
		nodes:  make(map[string]*FRPNode),
	}
}

// CreateTunnel creates an FRP tunnel for a proxy
func (m *FRPManager) CreateTunnel(ctx context.Context, proxyID, localIP string, localPort int) (string, error) {
	// TODO: Implement actual FRP tunnel creation
	// This would call the FRP API to create a tunnel
	
	tunnelDomain := fmt.Sprintf("%s.frp.%d.example.com", proxyID, time.Now().Unix())
	
	m.logger.Info("FRP tunnel created",
		"proxy", proxyID,
		"local", fmt.Sprintf("%s:%d", localIP, localPort),
		"tunnel", tunnelDomain,
	)
	
	return tunnelDomain, nil
}

// CloseTunnel closes an FRP tunnel
func (m *FRPManager) CloseTunnel(ctx context.Context, tunnelID string) error {
	// TODO: Implement tunnel cleanup
	m.logger.Info("FRP tunnel closed", "tunnel", tunnelID)
	return nil
}

// GetNodeStatus returns the status of an FRP node
func (m *FRPManager) GetNodeStatus(nodeID string) (*FRPNode, error) {
	node, ok := m.nodes[nodeID]
	if !ok {
		return nil, errors.New("node not found")
	}
	return node, nil
}

// RegisterNode registers an FRP node
func (m *FRPManager) RegisterNode(node *FRPNode) {
	m.nodes[node.ID] = node
	m.logger.Info("FRP node registered", "id", node.ID, "addr", node.NodeAddr)
}

// ErrTunnelCreationFailed is returned when tunnel creation fails
var ErrTunnelCreationFailed = errors.New("FRP tunnel creation failed")
