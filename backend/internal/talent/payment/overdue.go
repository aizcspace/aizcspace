// Package payment provides payment-related functionality for the talent module
package payment

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"gaas-platform/backend/internal/talent/types"
)

// OverdueStatus represents the status of an overdue payment
type OverdueStatus string

const (
	OverdueStatusNone       OverdueStatus = "none"       // No overdue
	OverdueStatusWarning    OverdueStatus = "warning"    // Warning issued
	OverdueStatusOverdue    OverdueStatus = "overdue"    // Marked as overdue
	OverdueStatusCollecting OverdueStatus = "collecting" // In collection process
	OverdueStatusResolved   OverdueStatus = "resolved"   // Resolved
	OverdueStatusWrittenOff OverdueStatus = "written_off" // Written off
)

// OverdueRecord represents an overdue payment record
type OverdueRecord struct {
	ID          string        `json:"id" gorm:"primaryKey"`
	HireID      uint64        `json:"hire_id" gorm:"index;not null"`
	EmployerID  string        `json:"employer_id" gorm:"index;not null"`
	TalentID    string        `json:"talent_id" gorm:"index;not null"`
	ProjectID   string        `json:"project_id" gorm:"index;not null"`
	Amount      int64         `json:"amount" gorm:"not null"`
	Token       string        `json:"token" gorm:"default:'AIZC'"`
	DueDate     time.Time     `json:"due_date" gorm:"not null"`
	Status      OverdueStatus `json:"status" gorm:"default:'none'"`

	// Timeline
	WarningSentAt    *time.Time `json:"warning_sent_at,omitempty"`
	MarkedOverdueAt  *time.Time `json:"marked_overdue_at,omitempty"`
	CollectionStartedAt *time.Time `json:"collection_started_at,omitempty"`
	ResolvedAt       *time.Time `json:"resolved_at,omitempty"`

	// Collection
	CollectionAttempts int        `json:"collection_attempts" gorm:"default:0"`
	LastCollectionAt   *time.Time `json:"last_collection_at,omitempty"`
	CollectionNotes    string     `json:"collection_notes,omitempty" gorm:"type:text"`

	// Resolution
	ResolutionType   string `json:"resolution_type,omitempty"` // payment, dispute, write_off
	ResolutionAmount int64  `json:"resolution_amount,omitempty"`
	ResolutionNotes  string `json:"resolution_notes,omitempty" gorm:"type:text"`

	// Credit impact
	CreditImpactScore float64 `json:"credit_impact_score" gorm:"default:0"` // Negative impact on employer's credit

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for OverdueRecord
func (OverdueRecord) TableName() string {
	return "talent_overdue_records"
}

// IsActive checks if the overdue record is still active
func (r *OverdueRecord) IsActive() bool {
	return r.Status != OverdueStatusNone && r.Status != OverdueStatusResolved && r.Status != OverdueStatusWrittenOff
}

// DaysOverdue returns the number of days the payment is overdue
func (r *OverdueRecord) DaysOverdue() int {
	if r.Status == OverdueStatusNone || r.Status == OverdueStatusWarning {
		return 0
	}
	return int(time.Since(r.DueDate).Hours() / 24)
}

// OverdueDetector handles automatic overdue detection
 type OverdueDetector struct {
	db     *gorm.DB
	logger *slog.Logger

	// Configuration
	warningThreshold   time.Duration // Time before due date to send warning
	overdueThreshold   time.Duration // Time after due date to mark as overdue
	collectionInterval time.Duration // Interval between collection attempts
}

// NewOverdueDetector creates a new overdue detector
func NewOverdueDetector(db *gorm.DB, logger *slog.Logger) *OverdueDetector {
	if logger == nil {
		logger = slog.Default()
	}
	return &OverdueDetector{
		db:                 db,
		logger:             logger,
		warningThreshold:   3 * 24 * time.Hour, // 3 days before due
		overdueThreshold:   7 * 24 * time.Hour, // 7 days after due
		collectionInterval: 7 * 24 * time.Hour, // Weekly collection attempts
	}
}

// SetThresholds configures the detection thresholds
func (d *OverdueDetector) SetThresholds(warning, overdue, collection time.Duration) {
	d.warningThreshold = warning
	d.overdueThreshold = overdue
	d.collectionInterval = collection
}

// DetectOverduePayments scans for payments that are becoming overdue or are already overdue
func (d *OverdueDetector) DetectOverduePayments(ctx context.Context) error {
	d.logger.Info("starting overdue payment detection")

	// Step 1: Send warnings for payments due soon
	if err := d.sendWarnings(ctx); err != nil {
		d.logger.Error("failed to send warnings", "error", err)
		return err
	}

	// Step 2: Mark overdue payments
	if err := d.markOverdue(ctx); err != nil {
		d.logger.Error("failed to mark overdue", "error", err)
		return err
	}

	// Step 3: Process collection for existing overdue payments
	if err := d.processCollection(ctx); err != nil {
		d.logger.Error("failed to process collection", "error", err)
		return err
	}

	d.logger.Info("overdue payment detection completed")
	return nil
}

// sendWarnings sends warning notifications for payments due soon
func (d *OverdueDetector) sendWarnings(ctx context.Context) error {
	warningTime := time.Now().Add(d.warningThreshold)

	var hires []types.Hire
	err := d.db.WithContext(ctx).
		Where("payment_status = ? AND next_payment <= ?", "pending", warningTime).
		Find(&hires).Error
	if err != nil {
		return fmt.Errorf("failed to find pending hires: %w", err)
	}

	for _, hire := range hires {
		// Check if warning already sent
		var existing OverdueRecord
		err := d.db.WithContext(ctx).
			Where("hire_id = ? AND status = ?", hire.ID, OverdueStatusWarning).
			First(&existing).Error
		if err == nil {
			// Warning already sent
			continue
		}

		// Create warning record
		now := time.Now()
		record := &OverdueRecord{
			ID:            generateID(),
			HireID:        hire.ID,
			EmployerID:    "", // Will be filled from project
			TalentID:      hire.UserID,
			ProjectID:     hire.ProjectID,
			Amount:        hire.SalaryAmount,
			Token:         "AIZC",
			DueDate:       hire.NextPayment,
			Status:        OverdueStatusWarning,
			WarningSentAt: &now,
			CreatedAt:     now,
			UpdatedAt:     now,
		}

		if err := d.db.WithContext(ctx).Create(record).Error; err != nil {
			d.logger.Error("failed to create warning record", "hire_id", hire.ID, "error", err)
			continue
		}

		d.logger.Info("sent payment warning", "hire_id", hire.ID, "due_date", hire.NextPayment)
	}

	return nil
}

// markOverdue marks payments as overdue
func (d *OverdueDetector) markOverdue(ctx context.Context) error {
	overdueTime := time.Now().Add(-d.overdueThreshold)

	var hires []types.Hire
	err := d.db.WithContext(ctx).
		Where("payment_status = ? AND next_payment <= ?", "pending", overdueTime).
		Find(&hires).Error
	if err != nil {
		return fmt.Errorf("failed to find overdue hires: %w", err)
	}

	for _, hire := range hires {
		// Update or create overdue record
		var record OverdueRecord
		err := d.db.WithContext(ctx).
			Where("hire_id = ?", hire.ID).
			First(&record).Error

		now := time.Now()
		if err == gorm.ErrRecordNotFound {
			// Create new overdue record
			record = OverdueRecord{
				ID:              generateID(),
				HireID:          hire.ID,
				EmployerID:      "",
				TalentID:        hire.UserID,
				ProjectID:       hire.ProjectID,
				Amount:          hire.SalaryAmount,
				Token:           "AIZC",
				DueDate:         hire.NextPayment,
				Status:          OverdueStatusOverdue,
				MarkedOverdueAt: &now,
				CreatedAt:       now,
				UpdatedAt:       now,
			}
			if err := d.db.WithContext(ctx).Create(&record).Error; err != nil {
				d.logger.Error("failed to create overdue record", "hire_id", hire.ID, "error", err)
				continue
			}
		} else if err != nil {
			d.logger.Error("failed to find overdue record", "hire_id", hire.ID, "error", err)
			continue
		} else if record.Status == OverdueStatusWarning {
			// Update existing warning to overdue
			record.Status = OverdueStatusOverdue
			record.MarkedOverdueAt = &now
			record.UpdatedAt = now
			if err := d.db.WithContext(ctx).Save(&record).Error; err != nil {
				d.logger.Error("failed to update overdue record", "hire_id", hire.ID, "error", err)
				continue
			}
		}

		// Update hire status
		hire.PaymentStatus = "overdue"
		if err := d.db.WithContext(ctx).Save(&hire).Error; err != nil {
			d.logger.Error("failed to update hire status", "hire_id", hire.ID, "error", err)
			continue
		}

		// Apply credit impact
		if err := d.applyCreditImpact(ctx, record.EmployerID, record.Amount); err != nil {
			d.logger.Error("failed to apply credit impact", "employer_id", record.EmployerID, "error", err)
		}

		d.logger.Info("marked payment as overdue", "hire_id", hire.ID, "amount", hire.SalaryAmount)
	}

	return nil
}

// processCollection handles collection attempts for overdue payments
func (d *OverdueDetector) processCollection(ctx context.Context) error {
	var records []OverdueRecord
	err := d.db.WithContext(ctx).
		Where("status = ?", OverdueStatusOverdue).
		Where("last_collection_at IS NULL OR last_collection_at <= ?", time.Now().Add(-d.collectionInterval)).
		Find(&records).Error
	if err != nil {
		return fmt.Errorf("failed to find collections: %w", err)
	}

	for _, record := range records {
		now := time.Now()
		record.CollectionAttempts++
		record.LastCollectionAt = &now
		record.Status = OverdueStatusCollecting
		record.UpdatedAt = now

		// Attempt collection (in production, this would call payment gateway)
		err := d.attemptCollection(ctx, &record)
		if err != nil {
			record.CollectionNotes += fmt.Sprintf("\n[%s] Collection failed: %v", now.Format(time.RFC3339), err)
		} else {
			record.CollectionNotes += fmt.Sprintf("\n[%s] Collection attempted", now.Format(time.RFC3339))
		}

		if err := d.db.WithContext(ctx).Save(&record).Error; err != nil {
			d.logger.Error("failed to update collection record", "record_id", record.ID, "error", err)
			continue
		}

		d.logger.Info("processed collection attempt", "record_id", record.ID, "attempt", record.CollectionAttempts)
	}

	return nil
}

// attemptCollection attempts to collect an overdue payment
func (d *OverdueDetector) attemptCollection(ctx context.Context, record *OverdueRecord) error {
	// In production, this would:
	// 1. Attempt to charge the employer's payment method
	// 2. Send notifications
	// 3. Update blockchain records if applicable
	// For now, just log the attempt
	d.logger.Info("attempting collection", "record_id", record.ID, "amount", record.Amount)
	return nil
}

// applyCreditImpact applies negative credit score impact to employer
func (d *OverdueDetector) applyCreditImpact(ctx context.Context, employerID string, amount int64) error {
	// Calculate impact score based on amount
	// Base impact: 5 points, plus 1 point per 1000 AIZC
	impact := 5.0 + float64(amount)/1000.0

	// In production, this would update the employer's credit score
	d.logger.Info("applied credit impact", "employer_id", employerID, "impact", impact)
	return nil
}

// ResolveOverdue resolves an overdue payment record
func (d *OverdueDetector) ResolveOverdue(ctx context.Context, recordID string, resolutionType string, amount int64, notes string) error {
	var record OverdueRecord
	if err := d.db.WithContext(ctx).First(&record, "id = ?", recordID).Error; err != nil {
		return fmt.Errorf("failed to find overdue record: %w", err)
	}

	if !record.IsActive() {
		return fmt.Errorf("overdue record is not active")
	}

	now := time.Now()
	record.Status = OverdueStatusResolved
	record.ResolvedAt = &now
	record.ResolutionType = resolutionType
	record.ResolutionAmount = amount
	record.ResolutionNotes = notes
	record.UpdatedAt = now

	if err := d.db.WithContext(ctx).Save(&record).Error; err != nil {
		return fmt.Errorf("failed to update overdue record: %w", err)
	}

	// Update hire status
	if err := d.db.WithContext(ctx).
		Model(&types.Hire{}).
		Where("id = ?", record.HireID).
		Update("payment_status", "paid").Error; err != nil {
		d.logger.Error("failed to update hire status", "hire_id", record.HireID, "error", err)
	}

	d.logger.Info("resolved overdue payment", "record_id", recordID, "type", resolutionType, "amount", amount)
	return nil
}

// GetOverdueRecords gets overdue records for an employer
func (d *OverdueDetector) GetOverdueRecords(ctx context.Context, employerID string, status OverdueStatus) ([]OverdueRecord, error) {
	var records []OverdueRecord
	query := d.db.WithContext(ctx).Where("employer_id = ?", employerID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Order("created_at DESC").Find(&records).Error; err != nil {
		return nil, err
	}

	return records, nil
}

// GetTalentOverdueRecords gets overdue records for a talent
func (d *OverdueDetector) GetTalentOverdueRecords(ctx context.Context, talentID string) ([]OverdueRecord, error) {
	var records []OverdueRecord
	if err := d.db.WithContext(ctx).
		Where("talent_id = ?", talentID).
		Order("created_at DESC").
		Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

// GetOverdueStats gets statistics about overdue payments
func (d *OverdueDetector) GetOverdueStats(ctx context.Context) (*OverdueStats, error) {
	var stats OverdueStats

	// Count by status
	if err := d.db.WithContext(ctx).
		Model(&OverdueRecord{}).
		Select("status, COUNT(*) as count, SUM(amount) as total").
		Group("status").
		Scan(&stats.ByStatus).Error; err != nil {
		return nil, err
	}

	// Total active overdue
	if err := d.db.WithContext(ctx).
		Model(&OverdueRecord{}).
		Where("status IN ?", []OverdueStatus{OverdueStatusOverdue, OverdueStatusCollecting}).
		Select("COUNT(*) as count, SUM(amount) as total").
		Scan(&stats.TotalActive).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}

// OverdueStats represents overdue payment statistics
type OverdueStats struct {
	ByStatus   []StatusStat `json:"by_status"`
	TotalActive struct {
		Count int64 `json:"count"`
		Total int64 `json:"total"`
	} `json:"total_active"`
}

// StatusStat represents statistics for a specific status
type StatusStat struct {
	Status OverdueStatus `json:"status"`
	Count  int64         `json:"count"`
	Total  int64         `json:"total"`
}

// generateID generates a unique ID
func generateID() string {
	return fmt.Sprintf("%d-%s", time.Now().UnixNano(), randomString(8))
}

// randomString generates a random string
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
