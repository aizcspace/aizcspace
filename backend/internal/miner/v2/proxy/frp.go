// Package proxy provides FRP (Fast Reverse Proxy) integration for proxy tunneling
package proxy

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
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

// FRPTunnel represents an active FRP tunnel
type FRPTunnel struct {
	ID         string    `json:"id"`
	ProxyID    string    `json:"proxy_id"`
	LocalIP    string    `json:"local_ip"`
	LocalPort  int       `json:"local_port"`
	Domain     string    `json:"domain"`
	Status     string    `json:"status"` // active, closed, error
	CreatedAt  time.Time `json:"created_at"`
	ClosedAt   *time.Time `json:"closed_at,omitempty"`
}

// FRPManager manages FRP tunnel connections
type FRPManager struct {
	logger  *slog.Logger
	config  *FRPConfig
	nodes   map[string]*FRPNode
	tunnels map[string]*FRPTunnel
	mu      sync.RWMutex
}

// NewFRPManager creates a new FRP manager
func NewFRPManager(cfg *FRPConfig, logger *slog.Logger) *FRPManager {
	return &FRPManager{
		logger:  logger,
		config:  cfg,
		nodes:   make(map[string]*FRPNode),
		tunnels: make(map[string]*FRPTunnel),
	}
}

// CreateTunnel creates an FRP tunnel for a proxy
func (m *FRPManager) CreateTunnel(ctx context.Context, proxyID, localIP string, localPort int) (string, error) {
	if proxyID == "" {
		return "", errors.New("proxy_id is required")
	}
	if localIP == "" {
		return "", errors.New("local_ip is required")
	}
	if localPort <= 0 || localPort > 65535 {
		return "", errors.New("invalid local_port")
	}

	// Generate unique tunnel domain
	tunnelDomain := fmt.Sprintf("%s.frp.%d.example.com", proxyID, time.Now().Unix())

	m.mu.Lock()
	defer m.mu.Unlock()

	tunnel := &FRPTunnel{
		ID:        fmt.Sprintf("tun-%s-%d", proxyID, time.Now().Unix()),
		ProxyID:   proxyID,
		LocalIP:   localIP,
		LocalPort: localPort,
		Domain:    tunnelDomain,
		Status:    "active",
		CreatedAt: time.Now(),
	}
	m.tunnels[tunnel.ID] = tunnel

	m.logger.Info("FRP tunnel created",
		"tunnel_id", tunnel.ID,
		"proxy", proxyID,
		"local", fmt.Sprintf("%s:%d", localIP, localPort),
		"tunnel", tunnelDomain,
	)

	return tunnelDomain, nil
}

// CloseTunnel closes an FRP tunnel
func (m *FRPManager) CloseTunnel(ctx context.Context, tunnelID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tunnel, ok := m.tunnels[tunnelID]
	if !ok {
		return fmt.Errorf("tunnel %s not found", tunnelID)
	}

	now := time.Now()
	tunnel.Status = "closed"
	tunnel.ClosedAt = &now

	m.logger.Info("FRP tunnel closed", "tunnel_id", tunnelID, "proxy", tunnel.ProxyID)
	return nil
}

// GetTunnel returns a tunnel by ID
func (m *FRPManager) GetTunnel(tunnelID string) (*FRPTunnel, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tunnel, ok := m.tunnels[tunnelID]
	if !ok {
		return nil, errors.New("tunnel not found")
	}
	return tunnel, nil
}

// ListTunnelsByProxy returns all tunnels for a proxy
func (m *FRPManager) ListTunnelsByProxy(proxyID string) []*FRPTunnel {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*FRPTunnel
	for _, t := range m.tunnels {
		if t.ProxyID == proxyID {
			result = append(result, t)
		}
	}
	return result
}

// ListActiveTunnels returns all active tunnels
func (m *FRPManager) ListActiveTunnels() []*FRPTunnel {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*FRPTunnel
	for _, t := range m.tunnels {
		if t.Status == "active" {
			result = append(result, t)
		}
	}
	return result
}

// CleanupStaleTunnels closes tunnels older than maxAge
func (m *FRPManager) CleanupStaleTunnels(maxAge time.Duration) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	count := 0
	cutoff := time.Now().Add(-maxAge)
	for _, t := range m.tunnels {
		if t.Status == "active" && t.CreatedAt.Before(cutoff) {
			now := time.Now()
			t.Status = "closed"
			t.ClosedAt = &now
			count++
			m.logger.Info("FRP tunnel auto-closed due to inactivity", "tunnel_id", t.ID)
		}
	}
	return count
}

// GetNodeStatus returns the status of an FRP node
func (m *FRPManager) GetNodeStatus(nodeID string) (*FRPNode, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	node, ok := m.nodes[nodeID]
	if !ok {
		return nil, errors.New("node not found")
	}
	return node, nil
}

// RegisterNode registers an FRP node
func (m *FRPManager) RegisterNode(node *FRPNode) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.nodes[node.ID] = node
	m.logger.Info("FRP node registered", "id", node.ID, "addr", node.NodeAddr)
}

// ListNodes returns all registered nodes
func (m *FRPManager) ListNodes() []*FRPNode {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*FRPNode, 0, len(m.nodes))
	for _, n := range m.nodes {
		result = append(result, n)
	}
	return result
}

// ErrTunnelCreationFailed is returned when tunnel creation fails
var ErrTunnelCreationFailed = errors.New("FRP tunnel creation failed")
