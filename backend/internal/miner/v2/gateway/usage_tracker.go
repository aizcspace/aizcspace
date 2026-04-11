// Package gateway provides usage tracking for AI model requests
package gateway

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
)

// UsageTracker tracks AI model usage for billing and analytics
type UsageTracker struct {
	db     *gorm.DB
	logger *slog.Logger

	mu       sync.RWMutex
	dailyStats  map[string]*DailyUsageStat  // key: minerID:date
	hourlyStats map[string]*HourlyUsageStat // key: minerID:hour
}

// UsageRecord represents a single usage record
type UsageRecord struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	MinerID      string    `json:"miner_id" gorm:"index"`
	AccountID    string    `json:"account_id" gorm:"index"`
	RequestID    string    `json:"request_id" gorm:"index"`
	Model        string    `json:"model" gorm:"index"`
	Provider     string    `json:"provider"`
	InputTokens  int64     `json:"input_tokens"`
	OutputTokens int64     `json:"output_tokens"`
	TotalTokens  int64     `json:"total_tokens"`
	Latency      int64     `json:"latency_ms"`
	Cost         int64     `json:"cost"` // in cents
	Timestamp    time.Time `json:"timestamp" gorm:"index"`
	CreatedAt    time.Time `json:"created_at"`
}

// DailyUsageStat represents daily aggregated usage
type DailyUsageStat struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	MinerID      string    `json:"miner_id" gorm:"index"`
	Date         time.Time `json:"date" gorm:"index"`
	TotalRequests int64    `json:"total_requests"`
	TotalTokens  int64     `json:"total_tokens"`
	InputTokens  int64     `json:"input_tokens"`
	OutputTokens int64     `json:"output_tokens"`
	TotalCost    int64     `json:"total_cost"`
	AvgLatency   int64     `json:"avg_latency_ms"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// HourlyUsageStat represents hourly aggregated usage
type HourlyUsageStat struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	MinerID      string    `json:"miner_id" gorm:"index"`
	Hour         time.Time `json:"hour" gorm:"index"`
	TotalRequests int64    `json:"total_requests"`
	TotalTokens  int64     `json:"total_tokens"`
	TotalCost    int64     `json:"total_cost"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ModelUsageStat represents usage statistics per model
type ModelUsageStat struct {
	Model        string `json:"model"`
	TotalRequests int64 `json:"total_requests"`
	TotalTokens  int64 `json:"total_tokens"`
	TotalCost    int64 `json:"total_cost"`
}

// NewUsageTracker creates a new usage tracker
func NewUsageTracker(db *gorm.DB, logger *slog.Logger) *UsageTracker {
	return &UsageTracker{
		db:          db,
		logger:      logger,
		dailyStats:  make(map[string]*DailyUsageStat),
		hourlyStats: make(map[string]*HourlyUsageStat),
	}
}

// RecordUsage records a usage event
func (t *UsageTracker) RecordUsage(ctx context.Context, record *UsageRecord) error {
	if record.ID == "" {
		record.ID = generateUsageID()
	}
	if record.Timestamp.IsZero() {
		record.Timestamp = time.Now()
	}
	record.CreatedAt = time.Now()

	// Calculate total tokens
	record.TotalTokens = record.InputTokens + record.OutputTokens

	// Save to database
	if err := t.db.Create(record).Error; err != nil {
		return err
	}

	// Update in-memory stats
	t.updateStats(record)

	t.logger.Info("usage recorded",
		"miner_id", record.MinerID,
		"model", record.Model,
		"tokens", record.TotalTokens,
		"cost", record.Cost,
	)

	return nil
}

// updateStats updates in-memory statistics
func (t *UsageTracker) updateStats(record *UsageRecord) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Update daily stats
	date := record.Timestamp.Truncate(24 * time.Hour)
	dailyKey := record.MinerID + ":" + date.Format("2006-01-02")

	daily, ok := t.dailyStats[dailyKey]
	if !ok {
		daily = &DailyUsageStat{
			ID:        generateUsageID(),
			MinerID:   record.MinerID,
			Date:      date,
			CreatedAt: time.Now(),
		}
		t.dailyStats[dailyKey] = daily
	}

	daily.TotalRequests++
	daily.TotalTokens += record.TotalTokens
	daily.InputTokens += record.InputTokens
	daily.OutputTokens += record.OutputTokens
	daily.TotalCost += record.Cost
	// Update average latency
	daily.AvgLatency = (daily.AvgLatency*(daily.TotalRequests-1) + record.Latency) / daily.TotalRequests
	daily.UpdatedAt = time.Now()

	// Update hourly stats
	hour := record.Timestamp.Truncate(time.Hour)
	hourlyKey := record.MinerID + ":" + hour.Format("2006-01-02-15")

	hourly, ok := t.hourlyStats[hourlyKey]
	if !ok {
		hourly = &HourlyUsageStat{
			ID:        generateUsageID(),
			MinerID:   record.MinerID,
			Hour:      hour,
			CreatedAt: time.Now(),
		}
		t.hourlyStats[hourlyKey] = hourly
	}

	hourly.TotalRequests++
	hourly.TotalTokens += record.TotalTokens
	hourly.TotalCost += record.Cost
	hourly.UpdatedAt = time.Now()
}

// GetMinerUsage returns usage for a miner in a time range
func (t *UsageTracker) GetMinerUsage(minerID string, start, end time.Time) ([]UsageRecord, error) {
	var records []UsageRecord
	err := t.db.Where("miner_id = ? AND timestamp BETWEEN ? AND ?", minerID, start, end).
		Order("timestamp DESC").
		Find(&records).Error
	return records, err
}

// GetMinerDailyStats returns daily stats for a miner
func (t *UsageTracker) GetMinerDailyStats(minerID string, days int) ([]DailyUsageStat, error) {
	startDate := time.Now().AddDate(0, 0, -days).Truncate(24 * time.Hour)

	var stats []DailyUsageStat
	err := t.db.Where("miner_id = ? AND date >= ?", minerID, startDate).
		Order("date DESC").
		Limit(days).
		Find(&stats).Error
	return stats, err
}

// GetMinerModelStats returns usage statistics per model for a miner
func (t *UsageTracker) GetMinerModelStats(minerID string, start, end time.Time) ([]ModelUsageStat, error) {
	var results []ModelUsageStat

	err := t.db.Model(&UsageRecord{}).
		Select("model, COUNT(*) as total_requests, SUM(total_tokens) as total_tokens, SUM(cost) as total_cost").
		Where("miner_id = ? AND timestamp BETWEEN ? AND ?", minerID, start, end).
		Group("model").
		Scan(&results).Error

	return results, err
}

// GetTotalUsage returns total usage for all miners in a time range
func (t *UsageTracker) GetTotalUsage(start, end time.Time) (int64, int64, error) {
	var result struct {
		TotalRequests int64
		TotalTokens   int64
	}

	err := t.db.Model(&UsageRecord{}).
		Select("COUNT(*) as total_requests, SUM(total_tokens) as total_tokens").
		Where("timestamp BETWEEN ? AND ?", start, end).
		Scan(&result).Error

	return result.TotalRequests, result.TotalTokens, err
}

// FlushStats flushes in-memory stats to database
func (t *UsageTracker) FlushStats() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Flush daily stats
	for _, stat := range t.dailyStats {
		var existing DailyUsageStat
		err := t.db.Where("miner_id = ? AND date = ?", stat.MinerID, stat.Date).First(&existing).Error

		if err != nil {
			// Create new
			if err := t.db.Create(stat).Error; err != nil {
				t.logger.Error("failed to create daily stat", "error", err)
			}
		} else {
			// Update existing
			if err := t.db.Model(&existing).Updates(map[string]interface{}{
				"total_requests": stat.TotalRequests,
				"total_tokens":   stat.TotalTokens,
				"input_tokens":   stat.InputTokens,
				"output_tokens":  stat.OutputTokens,
				"total_cost":     stat.TotalCost,
				"avg_latency":    stat.AvgLatency,
				"updated_at":     time.Now(),
			}).Error; err != nil {
				t.logger.Error("failed to update daily stat", "error", err)
			}
		}
	}

	// Flush hourly stats
	for _, stat := range t.hourlyStats {
		var existing HourlyUsageStat
		err := t.db.Where("miner_id = ? AND hour = ?", stat.MinerID, stat.Hour).First(&existing).Error

		if err != nil {
			// Create new
			if err := t.db.Create(stat).Error; err != nil {
				t.logger.Error("failed to create hourly stat", "error", err)
			}
		} else {
			// Update existing
			if err := t.db.Model(&existing).Updates(map[string]interface{}{
				"total_requests": stat.TotalRequests,
				"total_tokens":   stat.TotalTokens,
				"total_cost":     stat.TotalCost,
				"updated_at":     time.Now(),
			}).Error; err != nil {
				t.logger.Error("failed to update hourly stat", "error", err)
			}
		}
	}

	// Clear in-memory stats
	t.dailyStats = make(map[string]*DailyUsageStat)
	t.hourlyStats = make(map[string]*HourlyUsageStat)

	return nil
}

// StartFlushJob starts a background job to periodically flush stats
func (t *UsageTracker) StartFlushJob(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			if err := t.FlushStats(); err != nil {
				t.logger.Error("failed to flush stats", "error", err)
			}
		}
	}()
}

// generateUsageID generates a unique usage ID
func generateUsageID() string {
	return fmt.Sprintf("usage-%d", time.Now().UnixNano())
}
