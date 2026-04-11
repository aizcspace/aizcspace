// Package registry provides miner registration and management
package registry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
)

// Manager manages miner registration and lifecycle
type Manager struct {
	db     *gorm.DB
	logger *slog.Logger
	config *Config

	mu      sync.RWMutex
	miners  map[string]*Miner // minerID -> Miner
	byUser  map[string]string // userID -> minerID
	byToken map[string]string // token -> minerID
}

// NewManager creates a new miner registry manager
func NewManager(db *gorm.DB, logger *slog.Logger, config *Config) (*Manager, error) {
	if config == nil {
		config = &Config{
			TokenExpiry:         24 * time.Hour,
			MaxMinersPerUser:    5,
			RequireVerification: true,
			DefaultReputation:   50.0,
		}
	}

	m := &Manager{
		db:      db,
		logger:  logger,
		config:  config,
		miners:  make(map[string]*Miner),
		byUser:  make(map[string]string),
		byToken: make(map[string]string),
	}

	// Load existing miners from database
	if err := m.loadMiners(); err != nil {
		return nil, err
	}

	return m, nil
}

// RegisterMiner registers a new miner
func (m *Manager) RegisterMiner(ctx context.Context, req *RegisterRequest) (*Miner, error) {
	// Check if user already has a miner
	m.mu.RLock()
	if _, exists := m.byUser[req.UserID]; exists {
		m.mu.RUnlock()
		return nil, errors.New("user already has a registered miner")
	}
	m.mu.RUnlock()

	// Create miner record
	miner := &Miner{
		ID:              generateMinerID(),
		UserID:          req.UserID,
		Name:            req.Name,
		Status:          string(StatusPending),
		Mode:            req.Mode,
		Email:           req.Email,
		Phone:           req.Phone,
		Hardware:        req.Hardware,
		PublicIP:        req.PublicIP,
		Region:          req.Region,
		Country:         req.Country,
		ReputationScore: m.config.DefaultReputation,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	// Save to database
	if err := m.db.Create(miner).Error; err != nil {
		return nil, fmt.Errorf("failed to create miner: %w", err)
	}

	// Add to in-memory maps
	m.mu.Lock()
	m.miners[miner.ID] = miner
	m.byUser[miner.UserID] = miner.ID
	m.mu.Unlock()

	m.logger.Info("miner registered", "miner_id", miner.ID, "user_id", miner.UserID)
	return miner, nil
}

// GetMiner returns a miner by ID
func (m *Manager) GetMiner(minerID string) (*Miner, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	miner, ok := m.miners[minerID]
	if !ok {
		return nil, errors.New("miner not found")
	}

	return miner, nil
}

// GetMinerByUser returns a miner by user ID
func (m *Manager) GetMinerByUser(userID string) (*Miner, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	minerID, ok := m.byUser[userID]
	if !ok {
		return nil, errors.New("miner not found for user")
	}

	miner, ok := m.miners[minerID]
	if !ok {
		return nil, errors.New("miner not found")
	}

	return miner, nil
}

// ListMiners returns all miners with optional filtering
func (m *Manager) ListMiners(status string, limit, offset int) ([]*Miner, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var miners []*Miner
	for _, miner := range m.miners {
		if status == "" || miner.Status == status {
			miners = append(miners, miner)
		}
	}

	// Apply pagination
	if offset >= len(miners) {
		return []*Miner{}, nil
	}
	end := offset + limit
	if end > len(miners) {
		end = len(miners)
	}

	return miners[offset:end], nil
}

// UpdateMinerStatus updates the status of a miner
func (m *Manager) UpdateMinerStatus(minerID string, status MinerStatus) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	miner, ok := m.miners[minerID]
	if !ok {
		return errors.New("miner not found")
	}

	miner.Status = string(status)
	miner.UpdatedAt = time.Now()

	// Update database
	if err := m.db.Model(&Miner{}).Where("id = ?", minerID).Update("status", string(status)).Error; err != nil {
		return err
	}

	m.logger.Info("miner status updated", "miner_id", minerID, "status", status)
	return nil
}

// UpdateProfile updates miner profile information
func (m *Manager) UpdateProfile(minerID string, req *UpdateProfileRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	miner, ok := m.miners[minerID]
	if !ok {
		return errors.New("miner not found")
	}

	updates := map[string]interface{}{}

	if req.Name != "" {
		miner.Name = req.Name
		updates["name"] = req.Name
	}
	if req.Email != "" {
		miner.Email = req.Email
		updates["email"] = req.Email
	}
	if req.Phone != "" {
		miner.Phone = req.Phone
		updates["phone"] = req.Phone
	}
	if req.Region != "" {
		miner.Region = req.Region
		updates["region"] = req.Region
	}
	if req.Country != "" {
		miner.Country = req.Country
		updates["country"] = req.Country
	}
	if req.Hardware != nil {
		miner.Hardware = *req.Hardware
		updates["hardware"] = *req.Hardware
	}

	miner.UpdatedAt = time.Now()
	updates["updated_at"] = miner.UpdatedAt

	// Update database
	if err := m.db.Model(&Miner{}).Where("id = ?", minerID).Updates(updates).Error; err != nil {
		return err
	}

	return nil
}

// GetProfile returns the public profile of a miner
func (m *Manager) GetProfile(minerID string) (*MinerProfile, error) {
	miner, err := m.GetMiner(minerID)
	if err != nil {
		return nil, err
	}

	return &MinerProfile{
		ID:              miner.ID,
		Name:            miner.Name,
		Status:          miner.Status,
		Mode:            miner.Mode,
		Hardware:        miner.Hardware,
		Region:          miner.Region,
		Country:         miner.Country,
		TotalEarnings:   miner.TotalEarnings,
		TotalTasks:      miner.TotalTasks,
		SuccessRate:     miner.SuccessRate,
		ReputationScore: miner.ReputationScore,
		AvgRating:       miner.AvgRating,
		RatingCount:     miner.RatingCount,
		CreatedAt:       miner.CreatedAt,
	}, nil
}

// HandleHeartbeat processes a heartbeat from a miner
func (m *Manager) HandleHeartbeat(req *HeartbeatRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	miner, ok := m.miners[req.MinerID]
	if !ok {
		return errors.New("miner not found")
	}

	now := time.Now()
	miner.LastSeenAt = &now

	// Update statistics
	if req.SuccessCount > 0 || req.FailureCount > 0 {
		total := req.SuccessCount + req.FailureCount
		miner.SuccessRate = float64(req.SuccessCount) / float64(total) * 100
		miner.TotalTasks += int64(total)
	}

	// Update database
	if err := m.db.Model(&Miner{}).Where("id = ?", req.MinerID).Updates(map[string]interface{}{
		"last_seen_at": now,
		"success_rate": miner.SuccessRate,
		"total_tasks":  miner.TotalTasks,
	}).Error; err != nil {
		return err
	}

	return nil
}

// GetStats returns current statistics for a miner
func (m *Manager) GetStats(minerID string) (*MinerStats, error) {
	miner, err := m.GetMiner(minerID)
	if err != nil {
		return nil, err
	}

	status := "offline"
	if miner.LastSeenAt != nil && time.Since(*miner.LastSeenAt) < 2*time.Minute {
		status = "online"
	}

	return &MinerStats{
		MinerID:       miner.ID,
		OnlineStatus:  status,
		LastHeartbeat: *miner.LastSeenAt,
	}, nil
}

// UpdateEarnings updates miner earnings
func (m *Manager) UpdateEarnings(minerID string, amount float64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	miner, ok := m.miners[minerID]
	if !ok {
		return errors.New("miner not found")
	}

	miner.TotalEarnings += amount
	miner.UpdatedAt = time.Now()

	return m.db.Model(&Miner{}).Where("id = ?", minerID).Update("total_earnings", miner.TotalEarnings).Error
}

// UpdateReputation updates miner reputation score
func (m *Manager) UpdateReputation(minerID string, score float64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	miner, ok := m.miners[minerID]
	if !ok {
		return errors.New("miner not found")
	}

	miner.ReputationScore = score
	miner.UpdatedAt = time.Now()

	return m.db.Model(&Miner{}).Where("id = ?", minerID).Update("reputation_score", score).Error
}

// DeleteMiner deletes a miner (soft delete)
func (m *Manager) DeleteMiner(minerID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	miner, ok := m.miners[minerID]
	if !ok {
		return errors.New("miner not found")
	}

	// Update status to terminated
	miner.Status = string(StatusTerminated)
	miner.UpdatedAt = time.Now()

	if err := m.db.Model(&Miner{}).Where("id = ?", minerID).Update("status", string(StatusTerminated)).Error; err != nil {
		return err
	}

	// Remove from maps
	delete(m.byUser, miner.UserID)
	delete(m.miners, minerID)

	m.logger.Info("miner deleted", "miner_id", minerID)
	return nil
}

// loadMiners loads miners from database
func (m *Manager) loadMiners() error {
	var miners []Miner
	if err := m.db.Where("status != ?", string(StatusTerminated)).Find(&miners).Error; err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for i := range miners {
		m.miners[miners[i].ID] = &miners[i]
		m.byUser[miners[i].UserID] = miners[i].ID
	}

	m.logger.Info("loaded miners from database", "count", len(miners))
	return nil
}

// generateMinerID generates a unique miner ID
func generateMinerID() string {
	return fmt.Sprintf("miner-%d-%s", time.Now().Unix(), randomHex(8))
}

// randomHex generates a random hex string
