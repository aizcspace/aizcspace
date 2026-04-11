// Package registry provides miner profile management
package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// ProfileManager manages miner profiles
type ProfileManager struct {
	db *gorm.DB
}

// NewProfileManager creates a new profile manager
func NewProfileManager(db *gorm.DB) *ProfileManager {
	return &ProfileManager{db: db}
}

// ProfileDetail represents detailed miner profile
type ProfileDetail struct {
	MinerID          string       `json:"miner_id"`
	Name             string       `json:"name"`
	Status           string       `json:"status"`
	Mode             string       `json:"mode"`
	Email            string       `json:"email"`
	Phone            string       `json:"phone"`
	Hardware         HardwareInfo `json:"hardware"`
	Region           string       `json:"region"`
	Country          string       `json:"country"`
	PublicIP         string       `json:"public_ip"`

	// Statistics
	TotalEarnings    float64   `json:"total_earnings"`
	TotalTasks       int64     `json:"total_tasks"`
	SuccessRate      float64   `json:"success_rate"`
	UptimeHours      float64   `json:"uptime_hours"`

	// Subscription
	SubscriptionStatus string    `json:"subscription_status"`
	SubscriptionEnd    *time.Time `json:"subscription_end,omitempty"`

	// Reputation
	ReputationScore  float64   `json:"reputation_score"`
	RatingCount      int       `json:"rating_count"`
	AvgRating        float64   `json:"avg_rating"`

	// Timestamps
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	LastSeenAt       *time.Time `json:"last_seen_at,omitempty"`
}

// GetProfileDetail returns detailed profile for a miner
func (p *ProfileManager) GetProfileDetail(minerID string) (*ProfileDetail, error) {
	var miner Miner
	if err := p.db.Where("id = ?", minerID).First(&miner).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("miner not found")
		}
		return nil, err
	}

	return &ProfileDetail{
		MinerID:            miner.ID,
		Name:               miner.Name,
		Status:             miner.Status,
		Mode:               miner.Mode,
		Email:              miner.Email,
		Phone:              miner.Phone,
		Hardware:           miner.Hardware,
		Region:             miner.Region,
		Country:            miner.Country,
		PublicIP:           miner.PublicIP,
		TotalEarnings:      miner.TotalEarnings,
		TotalTasks:         miner.TotalTasks,
		SuccessRate:        miner.SuccessRate,
		UptimeHours:        miner.UptimeHours,
		SubscriptionStatus: miner.SubscriptionStatus,
		SubscriptionEnd:    miner.SubscriptionEnd,
		ReputationScore:    miner.ReputationScore,
		RatingCount:        miner.RatingCount,
		AvgRating:          miner.AvgRating,
		CreatedAt:          miner.CreatedAt,
		UpdatedAt:          miner.UpdatedAt,
		LastSeenAt:         miner.LastSeenAt,
	}, nil
}

// UpdateProfileDetail updates detailed profile
func (p *ProfileManager) UpdateProfileDetail(minerID string, updates map[string]interface{}) error {
	// Validate updates
	allowedFields := map[string]bool{
		"name":    true,
		"email":   true,
		"phone":   true,
		"region":  true,
		"country": true,
	}

	filteredUpdates := make(map[string]interface{})
	for key, value := range updates {
		if allowedFields[key] {
			filteredUpdates[key] = value
		}
	}

	if len(filteredUpdates) == 0 {
		return errors.New("no valid fields to update")
	}

	filteredUpdates["updated_at"] = time.Now()

	if err := p.db.Model(&Miner{}).Where("id = ?", minerID).Updates(filteredUpdates).Error; err != nil {
		return fmt.Errorf("failed to update profile: %w", err)
	}

	return nil
}

// UpdateHardware updates miner hardware information
func (p *ProfileManager) UpdateHardware(minerID string, hardware HardwareInfo) error {
	hardwareJSON, err := json.Marshal(hardware)
	if err != nil {
		return err
	}

	updates := map[string]interface{}{
		"hardware":   hardwareJSON,
		"updated_at": time.Now(),
	}

	if err := p.db.Model(&Miner{}).Where("id = ?", minerID).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update hardware: %w", err)
	}

	return nil
}

// UpdateNetworkInfo updates miner network information
func (p *ProfileManager) UpdateNetworkInfo(minerID string, publicIP, region, country string) error {
	updates := map[string]interface{}{
		"public_ip":  publicIP,
		"region":     region,
		"country":    country,
		"updated_at": time.Now(),
	}

	if err := p.db.Model(&Miner{}).Where("id = ?", minerID).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update network info: %w", err)
	}

	return nil
}

// GetPublicProfiles returns public profiles for all active miners
func (p *ProfileManager) GetPublicProfiles(limit, offset int) ([]MinerProfile, error) {
	var miners []Miner
	err := p.db.Where("status = ?", string(StatusActive)).
		Order("reputation_score DESC").
		Limit(limit).
		Offset(offset).
		Find(&miners).Error
	if err != nil {
		return nil, err
	}

	profiles := make([]MinerProfile, len(miners))
	for i, miner := range miners {
		profiles[i] = MinerProfile{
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
		}
	}

	return profiles, nil
}

// SearchProfiles searches for miners by name or region
func (p *ProfileManager) SearchProfiles(query string, limit int) ([]MinerProfile, error) {
	var miners []Miner
	err := p.db.Where("status = ? AND (name ILIKE ? OR region ILIKE ? OR country ILIKE ?)",
		string(StatusActive), "%"+query+"%", "%"+query+"%", "%"+query+"%").
		Limit(limit).
		Find(&miners).Error
	if err != nil {
		return nil, err
	}

	profiles := make([]MinerProfile, len(miners))
	for i, miner := range miners {
		profiles[i] = MinerProfile{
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
		}
	}

	return profiles, nil
}

// ProfileStats represents aggregated profile statistics
type ProfileStats struct {
	TotalMiners      int64   `json:"total_miners"`
	ActiveMiners     int64   `json:"active_miners"`
	TotalEarnings    float64 `json:"total_earnings"`
	TotalTasks       int64   `json:"total_tasks"`
	AvgSuccessRate   float64 `json:"avg_success_rate"`
	AvgReputation    float64 `json:"avg_reputation"`
}

// GetProfileStats returns aggregated profile statistics
func (p *ProfileManager) GetProfileStats() (*ProfileStats, error) {
	var stats ProfileStats

	// Get total miners
	p.db.Model(&Miner{}).Count(&stats.TotalMiners)

	// Get active miners
	p.db.Model(&Miner{}).Where("status = ?", string(StatusActive)).Count(&stats.ActiveMiners)

	// Get total earnings
	p.db.Model(&Miner{}).Select("COALESCE(SUM(total_earnings), 0)").Scan(&stats.TotalEarnings)

	// Get total tasks
	p.db.Model(&Miner{}).Select("COALESCE(SUM(total_tasks), 0)").Scan(&stats.TotalTasks)

	// Get average success rate
	p.db.Model(&Miner{}).Where("status = ?", string(StatusActive)).
		Select("COALESCE(AVG(success_rate), 0)").Scan(&stats.AvgSuccessRate)

	// Get average reputation
	p.db.Model(&Miner{}).Where("status = ?", string(StatusActive)).
		Select("COALESCE(AVG(reputation_score), 0)").Scan(&stats.AvgReputation)

	return &stats, nil
}

// GetTopMiners returns top miners by reputation or earnings
func (p *ProfileManager) GetTopMiners(by string, limit int) ([]MinerProfile, error) {
	var miners []Miner

	orderBy := "reputation_score DESC"
	if by == "earnings" {
		orderBy = "total_earnings DESC"
	} else if by == "tasks" {
		orderBy = "total_tasks DESC"
	}

	err := p.db.Where("status = ?", string(StatusActive)).
		Order(orderBy).
		Limit(limit).
		Find(&miners).Error
	if err != nil {
		return nil, err
	}

	profiles := make([]MinerProfile, len(miners))
	for i, miner := range miners {
		profiles[i] = MinerProfile{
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
		}
	}

	return profiles, nil
}
