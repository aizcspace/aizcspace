package dispute

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

// Service provides dispute resolution business logic
type Service struct {
	db     *gorm.DB
	logger *slog.Logger
}

// NewService creates a new dispute service
func NewService(db *gorm.DB, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		db:     db,
		logger: logger,
	}
}

// OpenDispute opens a new dispute
func (s *Service) OpenDispute(ctx context.Context, req *OpenDisputeRequest) (*Dispute, error) {
	// Validate request
	if req.ContractID == "" || req.InitiatorID == "" {
		return nil, fmt.Errorf("contract_id and initiator_id are required")
	}

	dispute := &Dispute{
		ID:          generateID(),
		ContractID:  req.ContractID,
		ProjectID:   req.ProjectID,
		InitiatorID: req.InitiatorID,
		ResponderID: req.ResponderID,
		Type:        req.Type,
		Priority:    s.calculatePriority(req),
		Title:       req.Title,
		Description: req.Description,
		Amount:      req.Amount,
		Status:      DisputeStatusOpen,
		OpenedAt:    time.Now(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(dispute).Error; err != nil {
		return nil, fmt.Errorf("failed to create dispute: %w", err)
	}

	s.logger.Info("dispute opened", "dispute_id", dispute.ID, "type", dispute.Type)
	return dispute, nil
}

// calculatePriority calculates the priority based on amount and type
func (s *Service) calculatePriority(req *OpenDisputeRequest) DisputePriority {
	if req.Amount >= 100000 { // 100k AIZC
		return DisputePriorityUrgent
	}
	if req.Amount >= 10000 { // 10k AIZC
		return DisputePriorityHigh
	}
	if req.Type == DisputeTypePayment {
		return DisputePriorityHigh
	}
	return DisputePriorityMedium
}

// SubmitEvidence submits evidence for a dispute
func (s *Service) SubmitEvidence(ctx context.Context, req *SubmitEvidenceRequest) (*DisputeEvidence, error) {
	// Verify dispute exists and is active
	var dispute Dispute
	if err := s.db.WithContext(ctx).First(&dispute, "id = ?", req.DisputeID).Error; err != nil {
		return nil, fmt.Errorf("failed to find dispute: %w", err)
	}

	if !dispute.IsActive() {
		return nil, fmt.Errorf("dispute is not active")
	}

	// Verify submitter is a party to the dispute
	if req.SubmitterID != dispute.InitiatorID && req.SubmitterID != dispute.ResponderID {
		return nil, fmt.Errorf("not authorized to submit evidence for this dispute")
	}

	evidence := &DisputeEvidence{
		ID:          generateID(),
		DisputeID:   req.DisputeID,
		SubmitterID: req.SubmitterID,
		Type:        req.Type,
		Title:       req.Title,
		Description: req.Description,
		URL:         req.URL,
		FileHash:    req.FileHash,
		Status:      EvidenceStatusPending,
		CreatedAt:   time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(evidence).Error; err != nil {
		return nil, fmt.Errorf("failed to create evidence: %w", err)
	}

	s.logger.Info("evidence submitted", "evidence_id", evidence.ID, "dispute_id", req.DisputeID)
	return evidence, nil
}

// SendMessage sends a message in the dispute thread
func (s *Service) SendMessage(ctx context.Context, req *SendMessageRequest) (*DisputeMessage, error) {
	// Verify dispute exists and is active
	var dispute Dispute
	if err := s.db.WithContext(ctx).First(&dispute, "id = ?", req.DisputeID).Error; err != nil {
		return nil, fmt.Errorf("failed to find dispute: %w", err)
	}

	if !dispute.IsActive() {
		return nil, fmt.Errorf("dispute is not active")
	}

	message := &DisputeMessage{
		ID:        generateID(),
		DisputeID: req.DisputeID,
		SenderID:  req.SenderID,
		Content:   req.Content,
		IsPrivate: req.IsPrivate,
		CreatedAt: time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(message).Error; err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	return message, nil
}

// AssignArbitrator assigns an arbitrator to a dispute
func (s *Service) AssignArbitrator(ctx context.Context, disputeID string, arbitratorID string) error {
	var dispute Dispute
	if err := s.db.WithContext(ctx).First(&dispute, "id = ?", disputeID).Error; err != nil {
		return fmt.Errorf("failed to find dispute: %w", err)
	}

	if dispute.Status != DisputeStatusOpen {
		return fmt.Errorf("dispute must be in open status to assign arbitrator")
	}

	// Verify arbitrator exists and is active
	var arbitrator Arbitrator
	if err := s.db.WithContext(ctx).First(&arbitrator, "id = ?", arbitratorID).Error; err != nil {
		return fmt.Errorf("failed to find arbitrator: %w", err)
	}

	if !arbitrator.IsActive {
		return fmt.Errorf("arbitrator is not active")
	}

	now := time.Now()
	dispute.ArbitratorID = arbitratorID
	dispute.ArbitratorAssignedAt = &now
	dispute.Status = DisputeStatusUnderReview
	dispute.ReviewStartedAt = &now
	dispute.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&dispute).Error; err != nil {
		return fmt.Errorf("failed to assign arbitrator: %w", err)
	}

	// Update arbitrator load
	arbitrator.CurrentLoad++
	arbitrator.TotalCases++
	if err := s.db.WithContext(ctx).Save(&arbitrator).Error; err != nil {
		s.logger.Error("failed to update arbitrator load", "error", err)
	}

	s.logger.Info("arbitrator assigned", "dispute_id", disputeID, "arbitrator_id", arbitratorID)
	return nil
}

// ScheduleMediation schedules a mediation session
func (s *Service) ScheduleMediation(ctx context.Context, disputeID string, mediatorID string, scheduledAt time.Time) (*MediationSession, error) {
	var dispute Dispute
	if err := s.db.WithContext(ctx).First(&dispute, "id = ?", disputeID).Error; err != nil {
		return nil, fmt.Errorf("failed to find dispute: %w", err)
	}

	if dispute.Status != DisputeStatusOpen && dispute.Status != DisputeStatusUnderReview {
		return nil, fmt.Errorf("dispute must be open or under review to schedule mediation")
	}

	mediation := &MediationSession{
		ID:          generateID(),
		DisputeID:   disputeID,
		MediatorID:  mediatorID,
		ScheduledAt: scheduledAt,
		Status:      MediationStatusScheduled,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(mediation).Error; err != nil {
		return nil, fmt.Errorf("failed to create mediation session: %w", err)
	}

	// Update dispute status
	dispute.Status = DisputeStatusMediation
	dispute.UpdatedAt = time.Now()
	if err := s.db.WithContext(ctx).Save(&dispute).Error; err != nil {
		s.logger.Error("failed to update dispute status", "error", err)
	}

	s.logger.Info("mediation scheduled", "dispute_id", disputeID, "mediation_id", mediation.ID)
	return mediation, nil
}

// StartMediation starts a mediation session
func (s *Service) StartMediation(ctx context.Context, mediationID string) error {
	var mediation MediationSession
	if err := s.db.WithContext(ctx).First(&mediation, "id = ?", mediationID).Error; err != nil {
		return fmt.Errorf("failed to find mediation session: %w", err)
	}

	if mediation.Status != MediationStatusScheduled {
		return fmt.Errorf("mediation must be scheduled to start")
	}

	now := time.Now()
	mediation.Status = MediationStatusInProgress
	mediation.StartedAt = &now
	mediation.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&mediation).Error; err != nil {
		return fmt.Errorf("failed to start mediation: %w", err)
	}

	return nil
}

// CompleteMediation completes a mediation session
func (s *Service) CompleteMediation(ctx context.Context, mediationID string, outcome string, agreementTerms string) error {
	var mediation MediationSession
	if err := s.db.WithContext(ctx).First(&mediation, "id = ?", mediationID).Error; err != nil {
		return fmt.Errorf("failed to find mediation session: %w", err)
	}

	if mediation.Status != MediationStatusInProgress {
		return fmt.Errorf("mediation must be in progress to complete")
	}

	now := time.Now()
	mediation.EndedAt = &now
	mediation.Outcome = outcome
	mediation.AgreementTerms = agreementTerms
	mediation.UpdatedAt = now

	switch outcome {
	case "agreement":
		mediation.Status = MediationStatusSuccessful
	case "no_agreement":
		mediation.Status = MediationStatusFailed
	case "cancelled":
		mediation.Status = MediationStatusCancelled
	default:
		return fmt.Errorf("invalid outcome: %s", outcome)
	}

	if err := s.db.WithContext(ctx).Save(&mediation).Error; err != nil {
		return fmt.Errorf("failed to complete mediation: %w", err)
	}

	// Update dispute status if mediation was successful
	if mediation.Status == MediationStatusSuccessful {
		var dispute Dispute
		if err := s.db.WithContext(ctx).First(&dispute, "id = ?", mediation.DisputeID).Error; err == nil {
			dispute.Status = DisputeStatusResolved
			dispute.ResolutionType = ResolutionTypeMediation
			dispute.ResolvedAt = &now
			dispute.UpdatedAt = now
			s.db.WithContext(ctx).Save(&dispute)
		}
	}

	return nil
}

// ResolveDispute resolves a dispute through arbitration
func (s *Service) ResolveDispute(ctx context.Context, req *ResolveDisputeRequest) error {
	var dispute Dispute
	if err := s.db.WithContext(ctx).First(&dispute, "id = ?", req.DisputeID).Error; err != nil {
		return fmt.Errorf("failed to find dispute: %w", err)
	}

	if !dispute.IsActive() {
		return fmt.Errorf("dispute is not active")
	}

	now := time.Now()
	dispute.Status = DisputeStatusResolved
	dispute.ResolutionType = ResolutionTypeArbitration
	dispute.ResolutionNotes = req.Notes
	dispute.ResolutionAmount = req.AwardedAmount
	dispute.WinnerID = req.WinnerID
	dispute.ResolvedAt = &now
	dispute.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&dispute).Error; err != nil {
		return fmt.Errorf("failed to resolve dispute: %w", err)
	}

	// Update arbitrator stats
	if dispute.ArbitratorID != "" {
		var arbitrator Arbitrator
		if err := s.db.WithContext(ctx).First(&arbitrator, "id = ?", dispute.ArbitratorID).Error; err == nil {
			arbitrator.ResolvedCases++
			arbitrator.CurrentLoad--
			s.db.WithContext(ctx).Save(&arbitrator)
		}
	}

	s.logger.Info("dispute resolved", "dispute_id", req.DisputeID, "winner_id", req.WinnerID)
	return nil
}

// CloseDispute closes a dispute
func (s *Service) CloseDispute(ctx context.Context, disputeID string) error {
	var dispute Dispute
	if err := s.db.WithContext(ctx).First(&dispute, "id = ?", disputeID).Error; err != nil {
		return fmt.Errorf("failed to find dispute: %w", err)
	}

	now := time.Now()
	dispute.Status = DisputeStatusClosed
	dispute.ClosedAt = &now
	dispute.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&dispute).Error; err != nil {
		return fmt.Errorf("failed to close dispute: %w", err)
	}

	s.logger.Info("dispute closed", "dispute_id", disputeID)
	return nil
}

// GetDispute gets a dispute by ID
func (s *Service) GetDispute(ctx context.Context, disputeID string) (*Dispute, error) {
	var dispute Dispute
	if err := s.db.WithContext(ctx).
		Preload("Evidence").
		Preload("Messages").
		Preload("Mediation").
		First(&dispute, "id = ?", disputeID).Error; err != nil {
		return nil, fmt.Errorf("failed to find dispute: %w", err)
	}
	return &dispute, nil
}

// ListDisputes lists disputes with filters
func (s *Service) ListDisputes(ctx context.Context, status DisputeStatus, disputeType DisputeType, offset, limit int) ([]*Dispute, int64, error) {
	var disputes []*Dispute
	var total int64

	query := s.db.WithContext(ctx).Model(&Dispute{})

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if disputeType != "" {
		query = query.Where("type = ?", disputeType)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&disputes).Error; err != nil {
		return nil, 0, err
	}

	return disputes, total, nil
}

// GetUserDisputes gets disputes for a user (as initiator or responder)
func (s *Service) GetUserDisputes(ctx context.Context, userID string) ([]*Dispute, error) {
	var disputes []*Dispute
	if err := s.db.WithContext(ctx).
		Where("initiator_id = ? OR responder_id = ?", userID, userID).
		Order("created_at DESC").
		Find(&disputes).Error; err != nil {
		return nil, err
	}
	return disputes, nil
}

// ReviewEvidence reviews submitted evidence
func (s *Service) ReviewEvidence(ctx context.Context, evidenceID string, reviewerID string, status EvidenceStatus, notes string) error {
	var evidence DisputeEvidence
	if err := s.db.WithContext(ctx).First(&evidence, "id = ?", evidenceID).Error; err != nil {
		return fmt.Errorf("failed to find evidence: %w", err)
	}

	now := time.Now()
	evidence.Status = status
	evidence.ReviewedBy = reviewerID
	evidence.ReviewNotes = notes
	evidence.ReviewedAt = &now

	if err := s.db.WithContext(ctx).Save(&evidence).Error; err != nil {
		return fmt.Errorf("failed to review evidence: %w", err)
	}

	return nil
}

// RegisterArbitrator registers a new arbitrator
func (s *Service) RegisterArbitrator(ctx context.Context, req *RegisterArbitratorRequest) (*Arbitrator, error) {
	arbitrator := &Arbitrator{
		ID:          generateID(),
		UserID:      req.UserID,
		Name:        req.Name,
		Bio:         req.Bio,
		Specialties: req.Specialties,
		BaseFee:     req.BaseFee,
		PercentFee:  req.PercentFee,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(arbitrator).Error; err != nil {
		return nil, fmt.Errorf("failed to create arbitrator: %w", err)
	}

	return arbitrator, nil
}

// GetArbitrator gets an arbitrator by ID
func (s *Service) GetArbitrator(ctx context.Context, arbitratorID string) (*Arbitrator, error) {
	var arbitrator Arbitrator
	if err := s.db.WithContext(ctx).First(&arbitrator, "id = ?", arbitratorID).Error; err != nil {
		return nil, err
	}
	return &arbitrator, nil
}

// ListArbitrators lists available arbitrators
func (s *Service) ListArbitrators(ctx context.Context, specialty string, offset, limit int) ([]*Arbitrator, int64, error) {
	var arbitrators []*Arbitrator
	var total int64

	query := s.db.WithContext(ctx).Model(&Arbitrator{}).Where("is_active = ?", true)

	if specialty != "" {
		query = query.Where("? = ANY(specialties)", specialty)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("rating DESC, current_load ASC").Offset(offset).Limit(limit).Find(&arbitrators).Error; err != nil {
		return nil, 0, err
	}

	return arbitrators, total, nil
}

// GetDisputeStats gets dispute statistics
func (s *Service) GetDisputeStats(ctx context.Context) (*DisputeStats, error) {
	var stats DisputeStats

	// Total disputes
	if err := s.db.WithContext(ctx).Model(&Dispute{}).Count(&stats.TotalDisputes).Error; err != nil {
		return nil, err
	}

	// Open disputes
	if err := s.db.WithContext(ctx).Model(&Dispute{}).
		Where("status = ?", DisputeStatusOpen).
		Count(&stats.OpenDisputes).Error; err != nil {
		return nil, err
	}

	// Under review disputes
	if err := s.db.WithContext(ctx).Model(&Dispute{}).
		Where("status = ?", DisputeStatusUnderReview).
		Count(&stats.UnderReviewDisputes).Error; err != nil {
		return nil, err
	}

	// Mediation disputes
	if err := s.db.WithContext(ctx).Model(&Dispute{}).
		Where("status = ?", DisputeStatusMediation).
		Count(&stats.MediationDisputes).Error; err != nil {
		return nil, err
	}

	// Resolved disputes
	if err := s.db.WithContext(ctx).Model(&Dispute{}).
		Where("status = ?", DisputeStatusResolved).
		Count(&stats.ResolvedDisputes).Error; err != nil {
		return nil, err
	}

	// Average resolution time
	var avgHours float64
	if err := s.db.WithContext(ctx).Model(&Dispute{}).
		Where("status = ? AND resolved_at IS NOT NULL", DisputeStatusResolved).
		Select("AVG(EXTRACT(EPOCH FROM (resolved_at - opened_at)) / 3600)").
		Scan(&avgHours).Error; err != nil {
		return nil, err
	}
	stats.AverageResolutionTime = avgHours

	// Success rate (initiator wins)
	var initiatorWins int64
	if err := s.db.WithContext(ctx).Model(&Dispute{}).
		Where("status = ? AND winner_id = initiator_id", DisputeStatusResolved).
		Count(&initiatorWins).Error; err != nil {
		return nil, err
	}

	if stats.ResolvedDisputes > 0 {
		stats.SuccessRate = float64(initiatorWins) / float64(stats.ResolvedDisputes) * 100
	}

	return &stats, nil
}

// Request types

// OpenDisputeRequest represents a request to open a dispute
type OpenDisputeRequest struct {
	ContractID  string
	ProjectID   string
	InitiatorID string
	ResponderID string
	Type        DisputeType
	Title       string
	Description string
	Amount      int64
}

// SubmitEvidenceRequest represents a request to submit evidence
type SubmitEvidenceRequest struct {
	DisputeID   string
	SubmitterID string
	Type        string
	Title       string
	Description string
	URL         string
	FileHash    string
}

// SendMessageRequest represents a request to send a message
type SendMessageRequest struct {
	DisputeID string
	SenderID  string
	Content   string
	IsPrivate bool
}

// ResolveDisputeRequest represents a request to resolve a dispute
type ResolveDisputeRequest struct {
	DisputeID      string
	WinnerID       string
	AwardedAmount  int64
	Notes          string
}

// RegisterArbitratorRequest represents a request to register an arbitrator
type RegisterArbitratorRequest struct {
	UserID      string
	Name        string
	Bio         string
	Specialties []string
	BaseFee     int64
	PercentFee  float64
}

// Helper functions

func generateID() string {
	return fmt.Sprintf("%d-%s", time.Now().UnixNano(), randomString(8))
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
