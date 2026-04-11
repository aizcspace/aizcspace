package payment

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"gaas-platform/backend/internal/talent/types"
)

// MockLogger is a mock logger for testing
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Info(msg string, args ...interface{}) {
	m.Called(msg, args)
}

func (m *MockLogger) Error(msg string, args ...interface{}) {
	m.Called(msg, args)
}

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	// Migrate tables
	err = db.AutoMigrate(
		&types.Hire{},
		&OverdueRecord{},
	)
	if err != nil {
		t.Fatalf("failed to migrate database: %v", err)
	}

	return db
}

func TestOverdueRecord_IsActive(t *testing.T) {
	tests := []struct {
		name   string
		status OverdueStatus
		want   bool
	}{
		{"none status", OverdueStatusNone, false},
		{"warning status", OverdueStatusWarning, true},
		{"overdue status", OverdueStatusOverdue, true},
		{"collecting status", OverdueStatusCollecting, true},
		{"resolved status", OverdueStatusResolved, false},
		{"written off status", OverdueStatusWrittenOff, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := &OverdueRecord{Status: tt.status}
			assert.Equal(t, tt.want, record.IsActive())
		})
	}
}

func TestOverdueRecord_DaysOverdue(t *testing.T) {
	tests := []struct {
		name    string
		status  OverdueStatus
		dueDate time.Time
		want    int
	}{
		{"not overdue - none", OverdueStatusNone, time.Now().Add(-24 * time.Hour), 0},
		{"not overdue - warning", OverdueStatusWarning, time.Now().Add(-24 * time.Hour), 0},
		{"overdue 1 day", OverdueStatusOverdue, time.Now().Add(-24 * time.Hour), 1},
		{"overdue 7 days", OverdueStatusOverdue, time.Now().Add(-7 * 24 * time.Hour), 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := &OverdueRecord{
				Status:  tt.status,
				DueDate: tt.dueDate,
			}
			got := record.DaysOverdue()
			// Allow for some timing variance
			if tt.want == 0 {
				assert.Equal(t, tt.want, got)
			} else {
				assert.True(t, got >= tt.want-1 && got <= tt.want+1)
			}
		})
	}
}

func TestOverdueDetector_DetectOverduePayments(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// Create test hires
	hires := []types.Hire{
		{
			ID:            1,
			ProjectID:     "project-1",
			UserID:        "talent-1",
			SalaryAmount:  1000,
			PaymentStatus: "pending",
			NextPayment:   time.Now().Add(2 * 24 * time.Hour), // Due in 2 days
		},
		{
			ID:            2,
			ProjectID:     "project-2",
			UserID:        "talent-2",
			SalaryAmount:  2000,
			PaymentStatus: "pending",
			NextPayment:   time.Now().Add(-10 * 24 * time.Hour), // Overdue by 10 days
		},
	}

	for _, h := range hires {
		err := db.Create(&h).Error
		assert.NoError(t, err)
	}

	detector := NewOverdueDetector(db, nil)

	err := detector.DetectOverduePayments(ctx)
	assert.NoError(t, err)

	// Check that warning was created for first hire
	var warning OverdueRecord
	err = db.Where("hire_id = ?", 1).First(&warning).Error
	assert.NoError(t, err)
	assert.Equal(t, OverdueStatusWarning, warning.Status)

	// Check that overdue was created for second hire
	var overdue OverdueRecord
	err = db.Where("hire_id = ?", 2).First(&overdue).Error
	assert.NoError(t, err)
	assert.Equal(t, OverdueStatusOverdue, overdue.Status)
}

func TestOverdueDetector_ResolveOverdue(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// Create overdue record
	record := &OverdueRecord{
		ID:       "test-overdue-1",
		HireID:   1,
		Status:   OverdueStatusOverdue,
		DueDate:  time.Now().Add(-7 * 24 * time.Hour),
		Amount:   1000,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := db.Create(record).Error
	assert.NoError(t, err)

	detector := NewOverdueDetector(db, nil)

	// Resolve the overdue
	err = detector.ResolveOverdue(ctx, record.ID, "payment", 1000, "Payment received")
	assert.NoError(t, err)

	// Check that record was updated
	var resolved OverdueRecord
	err = db.First(&resolved, "id = ?", record.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, OverdueStatusResolved, resolved.Status)
	assert.Equal(t, "payment", resolved.ResolutionType)
	assert.Equal(t, int64(1000), resolved.ResolutionAmount)
	assert.NotNil(t, resolved.ResolvedAt)
}

func TestOverdueDetector_GetOverdueStats(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	// Create test records
	records := []OverdueRecord{
		{ID: "1", Status: OverdueStatusWarning, Amount: 1000, CreatedAt: time.Now()},
		{ID: "2", Status: OverdueStatusOverdue, Amount: 2000, CreatedAt: time.Now()},
		{ID: "3", Status: OverdueStatusCollecting, Amount: 3000, CreatedAt: time.Now()},
		{ID: "4", Status: OverdueStatusResolved, Amount: 4000, CreatedAt: time.Now()},
	}

	for _, r := range records {
		err := db.Create(&r).Error
		assert.NoError(t, err)
	}

	detector := NewOverdueDetector(db, nil)
	stats, err := detector.GetOverdueStats(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, stats)
}

func TestOverdueDetector_SetThresholds(t *testing.T) {
	db := setupTestDB(t)
	detector := NewOverdueDetector(db, nil)

	// Test default thresholds
	assert.Equal(t, 3*24*time.Hour, detector.warningThreshold)
	assert.Equal(t, 7*24*time.Hour, detector.overdueThreshold)

	// Set custom thresholds
	detector.SetThresholds(24*time.Hour, 48*time.Hour, 72*time.Hour)
	assert.Equal(t, 24*time.Hour, detector.warningThreshold)
	assert.Equal(t, 48*time.Hour, detector.overdueThreshold)
	assert.Equal(t, 72*time.Hour, detector.collectionInterval)
}
