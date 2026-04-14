package dispute

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var testDBCounter int64

func setupTestDB(t *testing.T) *gorm.DB {
	testDBCounter++
	dbName := fmt.Sprintf("file:memdb%d?mode=memory&cache=shared", testDBCounter)
	db, err := gorm.Open(sqlite.Open(dbName), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	// Migrate tables
	err = db.AutoMigrate(
		&Dispute{},
		&DisputeEvidence{},
		&DisputeMessage{},
		&MediationSession{},
		&Arbitrator{},
	)
	if err != nil {
		t.Fatalf("failed to migrate database: %v", err)
	}

	return db
}

func TestDispute_IsActive(t *testing.T) {
	tests := []struct {
		name   string
		status DisputeStatus
		want   bool
	}{
		{"open", DisputeStatusOpen, true},
		{"under review", DisputeStatusUnderReview, true},
		{"mediation", DisputeStatusMediation, true},
		{"resolved", DisputeStatusResolved, false},
		{"closed", DisputeStatusClosed, false},
		{"appealed", DisputeStatusAppealed, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &Dispute{Status: tt.status}
			assert.Equal(t, tt.want, d.IsActive())
		})
	}
}

func TestDispute_CanRespond(t *testing.T) {
	tests := []struct {
		name   string
		status DisputeStatus
		want   bool
	}{
		{"open", DisputeStatusOpen, true},
		{"under review", DisputeStatusUnderReview, true},
		{"mediation", DisputeStatusMediation, false},
		{"resolved", DisputeStatusResolved, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &Dispute{Status: tt.status}
			assert.Equal(t, tt.want, d.CanRespond())
		})
	}
}

func TestMediationSession_IsCompleted(t *testing.T) {
	tests := []struct {
		name   string
		status MediationStatus
		want   bool
	}{
		{"scheduled", MediationStatusScheduled, false},
		{"in progress", MediationStatusInProgress, false},
		{"successful", MediationStatusSuccessful, true},
		{"failed", MediationStatusFailed, true},
		{"cancelled", MediationStatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &MediationSession{Status: tt.status}
			assert.Equal(t, tt.want, m.IsCompleted())
		})
	}
}

func TestArbitrator_CalculateFee(t *testing.T) {
	tests := []struct {
		name           string
		baseFee        int64
		percentFee     float64
		disputedAmount int64
		want           int64
	}{
		{"base fee only", 100, 0, 1000, 100},
		{"percent fee only", 0, 10, 1000, 100},
		{"combined fees", 50, 5, 1000, 100},
		{"zero amount", 100, 10, 0, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &Arbitrator{
				BaseFee:    tt.baseFee,
				PercentFee: tt.percentFee,
			}
			assert.Equal(t, tt.want, a.CalculateFee(tt.disputedAmount))
		})
	}
}

func TestService_OpenDispute(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	req := &OpenDisputeRequest{
		ContractID:  "contract-1",
		ProjectID:   "project-1",
		InitiatorID: "employer-1",
		ResponderID: "talent-1",
		Type:        DisputeTypePayment,
		Title:       "Payment not received",
		Description: "The talent has not received payment for milestone 1.",
		Amount:      5000,
	}

	dispute, err := service.OpenDispute(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, dispute)
	assert.Equal(t, req.Title, dispute.Title)
	assert.Equal(t, DisputeStatusOpen, dispute.Status)
	assert.Equal(t, DisputePriorityHigh, dispute.Priority) // Payment disputes are high priority
	assert.NotNil(t, dispute.OpenedAt)
}

func TestService_OpenDispute_MissingFields(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	tests := []struct {
		name string
		req  *OpenDisputeRequest
	}{
		{
			name: "missing contract ID",
			req: &OpenDisputeRequest{
				InitiatorID: "employer-1",
				ResponderID: "talent-1",
			},
		},
		{
			name: "missing initiator ID",
			req: &OpenDisputeRequest{
				ContractID:  "contract-1",
				ResponderID: "talent-1",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dispute, err := service.OpenDispute(ctx, tt.req)
			assert.Error(t, err)
			assert.Nil(t, dispute)
		})
	}
}

func TestService_SubmitEvidence(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create dispute
	dispute := &Dispute{
		ID:          "dispute-1",
		ContractID:  "contract-1",
		InitiatorID: "employer-1",
		ResponderID: "talent-1",
		Status:      DisputeStatusOpen,
		CreatedAt:   time.Now(),
	}
	err := db.Create(dispute).Error
	assert.NoError(t, err)

	req := &SubmitEvidenceRequest{
		DisputeID:   dispute.ID,
		SubmitterID: "employer-1",
		Type:        "document",
		Title:       "Contract Document",
		Description: "Original signed contract",
		URL:         "https://example.com/contract.pdf",
		FileHash:    "abc123",
	}

	evidence, err := service.SubmitEvidence(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, evidence)
	assert.Equal(t, req.Title, evidence.Title)
	assert.Equal(t, EvidenceStatusPending, evidence.Status)
}

func TestService_SubmitEvidence_Unauthorized(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create dispute
	dispute := &Dispute{
		ID:          "dispute-1",
		ContractID:  "contract-1",
		InitiatorID: "employer-1",
		ResponderID: "talent-1",
		Status:      DisputeStatusOpen,
		CreatedAt:   time.Now(),
	}
	err := db.Create(dispute).Error
	assert.NoError(t, err)

	req := &SubmitEvidenceRequest{
		DisputeID:   dispute.ID,
		SubmitterID: "unauthorized-user",
		Type:        "document",
		Title:       "Fake Evidence",
	}

	evidence, err := service.SubmitEvidence(ctx, req)
	assert.Error(t, err)
	assert.Nil(t, evidence)
	assert.Contains(t, err.Error(), "not authorized")
}

func TestService_AssignArbitrator(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create dispute
	dispute := &Dispute{
		ID:          "dispute-1",
		ContractID:  "contract-1",
		InitiatorID: "employer-1",
		ResponderID: "talent-1",
		Status:      DisputeStatusOpen,
		CreatedAt:   time.Now(),
	}
	err := db.Create(dispute).Error
	assert.NoError(t, err)

	// Create arbitrator
	arbitrator := &Arbitrator{
		ID:       "arbitrator-1",
		UserID:   "user-1",
		Name:     "John Doe",
		IsActive: true,
		CreatedAt: time.Now(),
	}
	err = db.Create(arbitrator).Error
	assert.NoError(t, err)

	// Assign arbitrator
	err = service.AssignArbitrator(ctx, dispute.ID, arbitrator.ID)
	assert.NoError(t, err)

	// Check dispute was updated
	var updated Dispute
	err = db.First(&updated, "id = ?", dispute.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, DisputeStatusUnderReview, updated.Status)
	assert.Equal(t, arbitrator.ID, updated.ArbitratorID)
	assert.NotNil(t, updated.ArbitratorAssignedAt)

	// Check arbitrator stats were updated
	var updatedArbitrator Arbitrator
	err = db.First(&updatedArbitrator, "id = ?", arbitrator.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, 1, updatedArbitrator.CurrentLoad)
	assert.Equal(t, 1, updatedArbitrator.TotalCases)
}

func TestService_ResolveDispute(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create dispute with arbitrator
	dispute := &Dispute{
		ID:           "dispute-1",
		ContractID:   "contract-1",
		InitiatorID:  "employer-1",
		ResponderID:  "talent-1",
		ArbitratorID: "arbitrator-1",
		Status:       DisputeStatusUnderReview,
		CreatedAt:    time.Now(),
	}
	err := db.Create(dispute).Error
	assert.NoError(t, err)

	// Create arbitrator
	arbitrator := &Arbitrator{
		ID:          "arbitrator-1",
		UserID:      "user-1",
		Name:        "John Doe",
		IsActive:    true,
		CurrentLoad: 1,
		TotalCases:  1,
		CreatedAt:   time.Now(),
	}
	err = db.Create(arbitrator).Error
	assert.NoError(t, err)

	// Resolve dispute
	req := &ResolveDisputeRequest{
		DisputeID:     dispute.ID,
		WinnerID:      "talent-1",
		AwardedAmount: 5000,
		Notes:         "Talent delivered work as agreed.",
	}

	err = service.ResolveDispute(ctx, req)
	assert.NoError(t, err)

	// Check dispute was resolved
	var resolved Dispute
	err = db.First(&resolved, "id = ?", dispute.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, DisputeStatusResolved, resolved.Status)
	assert.Equal(t, ResolutionTypeArbitration, resolved.ResolutionType)
	assert.Equal(t, "talent-1", resolved.WinnerID)
	assert.Equal(t, int64(5000), resolved.ResolutionAmount)
	assert.NotNil(t, resolved.ResolvedAt)

	// Check arbitrator stats were updated
	var updatedArbitrator Arbitrator
	err = db.First(&updatedArbitrator, "id = ?", arbitrator.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, 0, updatedArbitrator.CurrentLoad)
	assert.Equal(t, 1, updatedArbitrator.ResolvedCases)
}

func TestService_ScheduleMediation(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create dispute
	dispute := &Dispute{
		ID:          "dispute-1",
		ContractID:  "contract-1",
		InitiatorID: "employer-1",
		ResponderID: "talent-1",
		Status:      DisputeStatusOpen,
		CreatedAt:   time.Now(),
	}
	err := db.Create(dispute).Error
	assert.NoError(t, err)

	// Schedule mediation
	scheduledAt := time.Now().Add(24 * time.Hour)
	mediation, err := service.ScheduleMediation(ctx, dispute.ID, "mediator-1", scheduledAt)
	if !assert.NoError(t, err) {
		return
	}
	assert.NotNil(t, mediation)
	assert.Equal(t, "mediator-1", mediation.MediatorID)
	assert.Equal(t, MediationStatusScheduled, mediation.Status)

	// Check dispute status was updated
	var updated Dispute
	err = db.First(&updated, "id = ?", dispute.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, DisputeStatusMediation, updated.Status)
}

func TestService_CompleteMediation(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create mediation session
	mediation := &MediationSession{
		ID:          "mediation-1",
		DisputeID:   "dispute-1",
		MediatorID:  "mediator-1",
		Status:      MediationStatusInProgress,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err := db.Create(mediation).Error
	assert.NoError(t, err)

	// Complete mediation with agreement
	err = service.CompleteMediation(ctx, mediation.ID, "agreement", "Both parties agreed to 50% payment.")
	assert.NoError(t, err)

	// Check mediation was updated
	var updated MediationSession
	err = db.First(&updated, "id = ?", mediation.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, MediationStatusSuccessful, updated.Status)
	assert.Equal(t, "agreement", updated.Outcome)
	assert.NotNil(t, updated.EndedAt)
}

func TestService_RegisterArbitrator(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	req := &RegisterArbitratorRequest{
		UserID:      "user-1",
		Name:        "John Doe",
		Bio:         "Experienced arbitrator with 10+ years in tech disputes.",
		Specialties: []string{"payment", "quality"},
		BaseFee:     100,
		PercentFee:  5,
	}

	arbitrator, err := service.RegisterArbitrator(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, arbitrator)
	assert.Equal(t, req.Name, arbitrator.Name)
	assert.Equal(t, req.BaseFee, arbitrator.BaseFee)
	assert.True(t, arbitrator.IsActive)
}

func TestService_GetUserDisputes(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create disputes
	disputes := []Dispute{
		{ID: "d1", InitiatorID: "user-1", ResponderID: "user-2", Status: DisputeStatusOpen, CreatedAt: time.Now()},
		{ID: "d2", InitiatorID: "user-2", ResponderID: "user-1", Status: DisputeStatusOpen, CreatedAt: time.Now()},
		{ID: "d3", InitiatorID: "user-3", ResponderID: "user-4", Status: DisputeStatusOpen, CreatedAt: time.Now()},
	}

	for _, d := range disputes {
		err := db.Create(&d).Error
		assert.NoError(t, err)
	}

	// Get disputes for user-1
	userDisputes, err := service.GetUserDisputes(ctx, "user-1")
	assert.NoError(t, err)
	assert.Len(t, userDisputes, 2)
}
