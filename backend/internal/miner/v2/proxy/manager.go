// Package proxy provides residential IP proxy pool management
package proxy

import (
	"errors"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

// Manager manages residential IP proxies
type Manager struct {
	db     *gorm.DB
	logger *slog.Logger
	config *ManagerConfig
}

// ManagerConfig holds proxy manager configuration
type ManagerConfig struct {
	MinQuality      float64
	MaxLatency      int // ms
	RotationEnabled bool
}

// NewManager creates a new proxy manager
func NewManager(cfg *ManagerConfig, db *gorm.DB, logger *slog.Logger) *Manager {
	if cfg.MinQuality == 0 {
		cfg.MinQuality = 70.0
	}
	if cfg.MaxLatency == 0 {
		cfg.MaxLatency = 2000
	}
	return &Manager{
		db:     db,
		logger: logger,
		config: cfg,
	}
}

// AllocateProxy allocates a proxy to a miner
func (m *Manager) AllocateProxy(minerID, proxyType, country string) (*Proxy, error) {
	proxy := &Proxy{
		ID:         generateProxyID(),
		MinerID:    minerID,
		ProxyType:  proxyType,
		Country:    country,
		Status:     "active",
		MonthlyFee: 0,
	}

	if err := m.db.Create(proxy).Error; err != nil {
		return nil, err
	}

	m.logger.Info("proxy allocated", "id", proxy.ID, "miner", minerID)
	return proxy, nil
}

// ReleaseProxy releases a proxy
func (m *Manager) ReleaseProxy(proxyID string) error {
	result := m.db.Delete(&Proxy{}, "id = ?", proxyID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("proxy not found")
	}
	return nil
}

// GetProxy returns a proxy by ID
func (m *Manager) GetProxy(proxyID string) (*Proxy, error) {
	var proxy Proxy
	err := m.db.Where("id = ?", proxyID).First(&proxy).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("proxy not found")
		}
		return nil, err
	}
	return &proxy, nil
}

// ListProxies lists all proxies for a miner
func (m *Manager) ListProxies(minerID string) ([]*Proxy, error) {
	var proxies []*Proxy
	err := m.db.Where("miner_id = ?", minerID).Find(&proxies).Error
	return proxies, err
}

// UpdateProxyStatus updates proxy status
func (m *Manager) UpdateProxyStatus(proxyID, status string) error {
	return m.db.Model(&Proxy{}).Where("id = ?", proxyID).Update("status", status).Error
}

func generateProxyID() string {
	return time.Now().Format("20060102150405") + "-" + randomProxyString(8)
}

func randomProxyString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
