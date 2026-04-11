// Package earnings provides earnings history for miner v2
package earnings

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// HistoryManager manages earnings history
type HistoryManager struct {
	db *gorm.DB
}

// NewHistoryManager creates a new history manager
func NewHistoryManager(db *gorm.DB) *HistoryManager {
	return &HistoryManager{db: db}
}

// EarningsRecord represents an earnings record
type EarningsRecord struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	MinerID      string    `json:"miner_id" gorm:"index;not null"`
	Type         string    `json:"type" gorm:"index"` // mining, referral, bonus, penalty
	Amount       int64     `json:"amount" gorm:"not null"`
	Description  string    `json:"description"`
	ReferenceID  string    `json:"reference_id,omitempty"` // Related record ID
	CreatedAt    time.Time `json:"created_at"`
}

// EarningsType represents the type of earnings
type EarningsType string

const (
	// EarningsTypeMining is from mining operations
	EarningsTypeMining EarningsType = "mining"
	// EarningsTypeReferral is from referrals
	EarningsTypeReferral EarningsType = "referral"
	// EarningsTypeBonus is a bonus
	EarningsTypeBonus EarningsType = "bonus"
	// EarningsTypePenalty is a penalty
	EarningsTypePenalty EarningsType = "penalty"
)

// RecordEarnings records earnings
func (hm *HistoryManager) RecordEarnings(minerID string, earningsType string, amount int64, description, referenceID string) (*EarningsRecord, error) {
	record := &EarningsRecord{
		ID:          generateEarningsID(),
		MinerID:     minerID,
		Type:        earningsType,
		Amount:      amount,
		Description: description,
		ReferenceID: referenceID,
		CreatedAt:   time.Now(),
	}

	if err := hm.db.Create(record).Error; err != nil {
		return nil, err
	}

	return record, nil
}

// GetEarningsHistory returns earnings history for a miner
func (hm *HistoryManager) GetEarningsHistory(minerID string, earningsType string, start, end time.Time, limit, offset int) ([]EarningsRecord, error) {
	var records []EarningsRecord
	query := hm.db.Where("miner_id = ?", minerID)

	if earningsType != "" {
		query = query.Where("type = ?", earningsType)
	}
	if !start.IsZero() {
		query = query.Where("created_at >= ?", start)
	}
	if !end.IsZero() {
		query = query.Where("created_at <= ?", end)
	}

	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&records).Error
	if err != nil {
		return nil, err
	}

	return records, nil
}

// GetTotalEarningsByType returns total earnings by type
func (hm *HistoryManager) GetTotalEarningsByType(minerID string) (map[string]int64, error) {
	var results []struct {
		Type   string
		Amount int64
	}

	err := hm.db.Model(&EarningsRecord{}).
		Where("miner_id = ?", minerID).
		Select("type, SUM(amount) as amount").
		Group("type").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	earnings := make(map[string]int64)
	for _, r := range results {
		earnings[r.Type] = r.Amount
	}

	return earnings, nil
}

// DailyEarningsRecord represents daily earnings aggregation
type DailyEarningsRecord struct {
	Date   time.Time `json:"date"`
	Type   string    `json:"type,omitempty"`
	Amount int64     `json:"amount"`
	Count  int       `json:"count"`
}

// GetDailyEarnings returns daily earnings for a date range
func (hm *HistoryManager) GetDailyEarnings(minerID string, start, end time.Time) ([]DailyEarningsRecord, error) {
	var results []struct {
		Date   time.Time
		Amount int64
		Count  int
	}

	err := hm.db.Raw(`
		SELECT
			DATE(created_at) as date,
			SUM(amount) as amount,
			COUNT(*) as count
		FROM earnings_records
		WHERE miner_id = ? AND created_at BETWEEN ? AND ?
		GROUP BY DATE(created_at)
		ORDER BY date DESC
	`, minerID, start, end).Scan(&results).Error

	if err != nil {
		return nil, err
	}

	daily := make([]DailyEarningsRecord, len(results))
	for i, r := range results {
		daily[i] = DailyEarningsRecord{
			Date:   r.Date,
			Amount: r.Amount,
			Count:  r.Count,
		}
	}

	return daily, nil
}

// GetDailyEarningsByType returns daily earnings grouped by type
func (hm *HistoryManager) GetDailyEarningsByType(minerID string, start, end time.Time) (map[string][]DailyEarningsRecord, error) {
	var results []struct {
		Date   time.Time
		Type   string
		Amount int64
		Count  int
	}

	err := hm.db.Raw(`
		SELECT
			DATE(created_at) as date,
			type,
			SUM(amount) as amount,
			COUNT(*) as count
		FROM earnings_records
		WHERE miner_id = ? AND created_at BETWEEN ? AND ?
		GROUP BY DATE(created_at), type
		ORDER BY date DESC, type
	`, minerID, start, end).Scan(&results).Error

	if err != nil {
		return nil, err
	}

	// Group by type
	grouped := make(map[string][]DailyEarningsRecord)
	for _, r := range results {
		record := DailyEarningsRecord{
			Date:   r.Date,
			Type:   r.Type,
			Amount: r.Amount,
			Count:  r.Count,
		}
		grouped[r.Type] = append(grouped[r.Type], record)
	}

	return grouped, nil
}

// EarningsSummary represents an earnings summary
type EarningsSummary struct {
	TotalEarnings   int64            `json:"total_earnings"`
	TotalByType     map[string]int64 `json:"total_by_type"`
	DailyAverage    int64            `json:"daily_average"`
	WeeklyAverage   int64            `json:"weekly_average"`
	MonthlyAverage  int64            `json:"monthly_average"`
	BestDay         *DailyEarningsRecord `json:"best_day,omitempty"`
}

// GetEarningsSummary returns an earnings summary for a miner
func (hm *HistoryManager) GetEarningsSummary(minerID string) (*EarningsSummary, error) {
	summary := &EarningsSummary{
		TotalByType: make(map[string]int64),
	}

	// Get total by type
	totalByType, err := hm.GetTotalEarningsByType(minerID)
	if err != nil {
		return nil, err
	}
	summary.TotalByType = totalByType

	// Calculate total
	for _, amount := range totalByType {
		summary.TotalEarnings += amount
	}

	// Get daily earnings for the last 30 days
	end := time.Now()
	start := end.AddDate(0, 0, -30)
	daily, err := hm.GetDailyEarnings(minerID, start, end)
	if err != nil {
		return nil, err
	}

	if len(daily) > 0 {
		// Calculate daily average
		var total int64
		for _, d := range daily {
			total += d.Amount
			if summary.BestDay == nil || d.Amount > summary.BestDay.Amount {
				summary.BestDay = &d
			}
		}
		summary.DailyAverage = total / int64(len(daily))
		summary.WeeklyAverage = summary.DailyAverage * 7
		summary.MonthlyAverage = summary.DailyAverage * 30
	}

	return summary, nil
}

// GetRecentEarnings returns recent earnings for a miner
func (hm *HistoryManager) GetRecentEarnings(minerID string, limit int) ([]EarningsRecord, error) {
	return hm.GetEarningsHistory(minerID, "", time.Time{}, time.Time{}, limit, 0)
}

// SearchEarnings searches earnings records
func (hm *HistoryManager) SearchEarnings(minerID string, query string, limit int) ([]EarningsRecord, error) {
	var records []EarningsRecord
	err := hm.db.Where("miner_id = ? AND description ILIKE ?", minerID, "%"+query+"%").
		Order("created_at DESC").
		Limit(limit).
		Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

// ExportEarnings exports earnings to a format suitable for download
func (hm *HistoryManager) ExportEarnings(minerID string, start, end time.Time) ([]byte, error) {
	records, err := hm.GetEarningsHistory(minerID, "", start, end, 10000, 0)
	if err != nil {
		return nil, err
	}

	// Simple CSV-like format
	var output string
	output += "Date,Type,Amount,Description\n"
	for _, r := range records {
		output += fmt.Sprintf("%s,%s,%d,%s\n",
			r.CreatedAt.Format("2006-01-02 15:04:05"),
			r.Type,
			r.Amount,
			r.Description,
		)
	}

	return []byte(output), nil
}

// generateEarningsID generates a unique earnings ID
func generateEarningsID() string {
	return fmt.Sprintf("earn-%d-%s", time.Now().Unix(), randomHex(8))
}

