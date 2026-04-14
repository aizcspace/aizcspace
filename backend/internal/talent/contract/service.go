package contract

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Service provides contract template and management business logic
type Service struct {
	db     *gorm.DB
	logger *slog.Logger
}

// NewService creates a new contract service
func NewService(db *gorm.DB, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		db:     db,
		logger: logger,
	}
}

// CreateTemplate creates a new contract template
func (s *Service) CreateTemplate(ctx context.Context, req *CreateTemplateRequest) (*ContractTemplate, error) {
	template := &ContractTemplate{
		ID:          generateID(),
		CreatorID:   req.CreatorID,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Title:       req.Title,
		Content:     req.Content,
		Status:      TemplateStatusDraft,
		IsPublic:    req.IsPublic,
		Version:     1,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if req.ParentID != "" {
		template.ParentID = req.ParentID
	}

	if err := s.db.WithContext(ctx).Create(template).Error; err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	// Create placeholders
	for _, p := range req.Placeholders {
		placeholder := &TemplatePlaceholder{
			ID:              generateID(),
			TemplateID:      template.ID,
			Key:             p.Key,
			Label:           p.Label,
			Description:     p.Description,
			Type:            p.Type,
			Required:        p.Required,
			DefaultValue:    p.DefaultValue,
			ValidationRegex: p.ValidationRegex,
			CreatedAt:       time.Now(),
		}
		if err := s.db.WithContext(ctx).Create(placeholder).Error; err != nil {
			s.logger.Error("failed to create placeholder", "error", err)
		}
	}

	// Add clauses
	for _, clauseID := range req.ClauseIDs {
		var clause StandardClause
		if err := s.db.WithContext(ctx).First(&clause, "id = ?", clauseID).Error; err == nil {
			s.db.WithContext(ctx).Model(template).Association("Clauses").Append(&clause)
		}
	}

	s.logger.Info("template created", "template_id", template.ID, "name", template.Name)
	return template, nil
}

// ActivateTemplate activates a contract template
func (s *Service) ActivateTemplate(ctx context.Context, templateID string) error {
	var template ContractTemplate
	if err := s.db.WithContext(ctx).First(&template, "id = ?", templateID).Error; err != nil {
		return fmt.Errorf("failed to find template: %w", err)
	}

	if template.Status != TemplateStatusDraft {
		return fmt.Errorf("template must be in draft status to activate")
	}

	template.Status = TemplateStatusActive
	template.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&template).Error; err != nil {
		return fmt.Errorf("failed to activate template: %w", err)
	}

	return nil
}

// GetTemplate gets a template by ID
func (s *Service) GetTemplate(ctx context.Context, templateID string) (*ContractTemplate, error) {
	var template ContractTemplate
	if err := s.db.WithContext(ctx).
		Preload("Placeholders").
		Preload("Clauses").
		First(&template, "id = ?", templateID).Error; err != nil {
		return nil, fmt.Errorf("failed to find template: %w", err)
	}
	return &template, nil
}

// ListTemplates lists contract templates
func (s *Service) ListTemplates(ctx context.Context, category string, isPublic bool, offset, limit int) ([]*ContractTemplate, int64, error) {
	var templates []*ContractTemplate
	var total int64

	query := s.db.WithContext(ctx).Model(&ContractTemplate{}).
		Where("status = ?", TemplateStatusActive)

	if category != "" {
		query = query.Where("category = ?", category)
	}
	if isPublic {
		query = query.Where("is_public = ?", true)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("usage_count DESC, created_at DESC").Offset(offset).Limit(limit).Find(&templates).Error; err != nil {
		return nil, 0, err
	}

	return templates, total, nil
}

// CreateContractInstance creates a contract instance from a template
func (s *Service) CreateContractInstance(ctx context.Context, req *CreateInstanceRequest) (*ContractInstance, error) {
	var template *ContractTemplate
	if req.TemplateID != "" {
		t, err := s.GetTemplate(ctx, req.TemplateID)
		if err != nil {
			return nil, err
		}
		template = t
	}

	// Build contract content
	content := req.Content
	if template != nil {
		content = template.Content
		// Replace placeholders with values
		for key, value := range req.Values {
			content = strings.ReplaceAll(content, "{{"+key+"}}", value)
		}
	}

	contract := &ContractInstance{
		ID:         generateID(),
		TemplateID: req.TemplateID,
		ProjectID:  req.ProjectID,
		EmployerID: req.EmployerID,
		TalentID:   req.TalentID,
		Title:      req.Title,
		Content:    content,
		Status:     "draft",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(contract).Error; err != nil {
		return nil, fmt.Errorf("failed to create contract instance: %w", err)
	}

	// Save filled values
	for key, value := range req.Values {
		fv := &FilledValue{
			ID:             generateID(),
			ContractID:     contract.ID,
			PlaceholderKey: key,
			Value:          value,
		}
		if err := s.db.WithContext(ctx).Create(fv).Error; err != nil {
			s.logger.Error("failed to save filled value", "error", err)
		}
	}

	// Add selected clauses
	for i, clauseReq := range req.Clauses {
		sc := &SelectedClause{
			ID:            generateID(),
			ContractID:    contract.ID,
			ClauseID:      clauseReq.ClauseID,
			CustomContent: clauseReq.CustomContent,
			IsModified:    clauseReq.IsModified,
			Order:         i,
		}
		if err := s.db.WithContext(ctx).Create(sc).Error; err != nil {
			s.logger.Error("failed to save selected clause", "error", err)
		}
	}

	// Add custom terms
	for i, term := range req.CustomTerms {
		ct := &CustomTerm{
			ID:        generateID(),
			ContractID: contract.ID,
			Title:     term.Title,
			Content:   term.Content,
			Order:     i,
			CreatedAt: time.Now(),
		}
		if err := s.db.WithContext(ctx).Create(ct).Error; err != nil {
			s.logger.Error("failed to save custom term", "error", err)
		}
	}

	// Update template usage count
	if template != nil {
		template.UsageCount++
		s.db.WithContext(ctx).Save(template)
	}

	s.logger.Info("contract instance created", "contract_id", contract.ID, "template_id", req.TemplateID)
	return contract, nil
}

// GetContract gets a contract instance by ID
func (s *Service) GetContract(ctx context.Context, contractID string) (*ContractInstance, error) {
	var contract ContractInstance
	if err := s.db.WithContext(ctx).
		Preload("FilledValues").
		Preload("SelectedClauses").
		Preload("CustomTerms").
		First(&contract, "id = ?", contractID).Error; err != nil {
		return nil, fmt.Errorf("failed to find contract: %w", err)
	}
	return &contract, nil
}

// UpdateContract updates a contract instance
func (s *Service) UpdateContract(ctx context.Context, contractID string, updates *UpdateContractRequest) error {
	var contract ContractInstance
	if err := s.db.WithContext(ctx).First(&contract, "id = ?", contractID).Error; err != nil {
		return fmt.Errorf("failed to find contract: %w", err)
	}

	if contract.Status != "draft" {
		return fmt.Errorf("only draft contracts can be updated")
	}

	if updates.Title != "" {
		contract.Title = updates.Title
	}
	if updates.Content != "" {
		contract.Content = updates.Content
	}
	contract.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&contract).Error; err != nil {
		return fmt.Errorf("failed to update contract: %w", err)
	}

	return nil
}

// SignContract signs a contract
func (s *Service) SignContract(ctx context.Context, req *SignContractRequest) error {
	var contract ContractInstance
	if err := s.db.WithContext(ctx).First(&contract, "id = ?", req.ContractID).Error; err != nil {
		return fmt.Errorf("failed to find contract: %w", err)
	}

	// Verify signer is a party
	if req.SignerID != contract.EmployerID && req.SignerID != contract.TalentID {
		return fmt.Errorf("not authorized to sign this contract")
	}

	// Check if already signed
	if req.SignerID == contract.EmployerID && contract.EmployerSignedAt != nil {
		return fmt.Errorf("already signed as employer")
	}
	if req.SignerID == contract.TalentID && contract.TalentSignedAt != nil {
		return fmt.Errorf("already signed as talent")
	}

	// Create signature record
	signatureHash := s.generateSignatureHash(contract.ID, req.SignerID, req.SignatureData)

	signature := &ESignature{
		ID:            generateID(),
		ContractID:    req.ContractID,
		SignerID:      req.SignerID,
		SignatureType: req.SignatureType,
		SignatureData: req.SignatureData,
		SignatureHash: signatureHash,
		IPAddress:     req.IPAddress,
		UserAgent:     req.UserAgent,
		SignedAt:      time.Now(),
		ConsentText:   req.ConsentText,
		ConsentGiven:  req.ConsentGiven,
		CreatedAt:     time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(signature).Error; err != nil {
		return fmt.Errorf("failed to create signature: %w", err)
	}

	// Update contract
	now := time.Now()
	if req.SignerID == contract.EmployerID {
		contract.EmployerSignedAt = &now
		contract.EmployerSignature = signatureHash
	} else {
		contract.TalentSignedAt = &now
		contract.TalentSignature = signatureHash
	}

	// Check if fully signed
	if contract.IsFullySigned() {
		contract.Status = "active"
		// In production, store on blockchain
		contract.BlockchainTxHash = s.generateBlockchainHash(contract.ID)
	} else {
		contract.Status = "pending_signature"
	}

	contract.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&contract).Error; err != nil {
		return fmt.Errorf("failed to update contract: %w", err)
	}

	s.logger.Info("contract signed", "contract_id", req.ContractID, "signer_id", req.SignerID)
	return nil
}

// generateSignatureHash generates a hash for a signature
func (s *Service) generateSignatureHash(contractID, signerID, signatureData string) string {
	data := fmt.Sprintf("%s:%s:%s:%d", contractID, signerID, signatureData, time.Now().Unix())
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// generateBlockchainHash generates a mock blockchain hash
func (s *Service) generateBlockchainHash(contractID string) string {
	data := fmt.Sprintf("contract:%s:%d", contractID, time.Now().Unix())
	hash := sha256.Sum256([]byte(data))
	return "0x" + hex.EncodeToString(hash[:])
}

// ArchiveContract archives a contract
func (s *Service) ArchiveContract(ctx context.Context, contractID string, archivedBy string) (*ContractArchive, error) {
	var contract ContractInstance
	if err := s.db.WithContext(ctx).First(&contract, "id = ?", contractID).Error; err != nil {
		return nil, fmt.Errorf("failed to find contract: %w", err)
	}

	// Generate archive hash
	contentHash := s.generateContentHash(contract.Content)

	archive := &ContractArchive{
		ID:               generateID(),
		ContractID:       contractID,
		FileHash:         contentHash,
		Format:           "pdf", // Assuming PDF conversion
		BlockchainTxHash: contract.BlockchainTxHash,
		Version:          1,
		ArchivedBy:       archivedBy,
		ArchivedAt:       time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(archive).Error; err != nil {
		return nil, fmt.Errorf("failed to create archive: %w", err)
	}

	// Update contract
	now := time.Now()
	contract.ArchivedAt = &now
	contract.Status = "completed"
	contract.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&contract).Error; err != nil {
		s.logger.Error("failed to update contract", "error", err)
	}

	s.logger.Info("contract archived", "contract_id", contractID, "archive_id", archive.ID)
	return archive, nil
}

// generateContentHash generates a hash of contract content
func (s *Service) generateContentHash(content string) string {
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])
}

// GetContractArchive gets the archive for a contract
func (s *Service) GetContractArchive(ctx context.Context, contractID string) (*ContractArchive, error) {
	var archive ContractArchive
	if err := s.db.WithContext(ctx).First(&archive, "contract_id = ?", contractID).Error; err != nil {
		return nil, err
	}

	// Update access stats
	now := time.Now()
	archive.AccessCount++
	archive.LastAccessedAt = &now
	s.db.WithContext(ctx).Save(&archive)

	return &archive, nil
}

// CreateStandardClause creates a standard clause
func (s *Service) CreateStandardClause(ctx context.Context, req *CreateClauseRequest) (*StandardClause, error) {
	clause := &StandardClause{
		ID:          generateID(),
		Name:        req.Name,
		Category:    req.Category,
		Title:       req.Title,
		Content:     req.Content,
		Description: req.Description,
		IsOptional:  req.IsOptional,
		IsEditable:  req.IsEditable,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(clause).Error; err != nil {
		return nil, fmt.Errorf("failed to create clause: %w", err)
	}

	return clause, nil
}

// GetStandardClauses gets standard clauses by category
func (s *Service) GetStandardClauses(ctx context.Context, category string) ([]*StandardClause, error) {
	var clauses []*StandardClause
	query := s.db.WithContext(ctx).Model(&StandardClause{})

	if category != "" {
		query = query.Where("category = ?", category)
	}

	if err := query.Order("usage_count DESC").Find(&clauses).Error; err != nil {
		return nil, err
	}

	return clauses, nil
}

// ListUserContracts lists contracts for a user
func (s *Service) ListUserContracts(ctx context.Context, userID string, role string, offset, limit int) ([]*ContractInstance, int64, error) {
	var contracts []*ContractInstance
	var total int64

	query := s.db.WithContext(ctx).Model(&ContractInstance{})

	switch role {
	case "employer":
		query = query.Where("employer_id = ?", userID)
	case "talent":
		query = query.Where("talent_id = ?", userID)
	default:
		query = query.Where("employer_id = ? OR talent_id = ?", userID, userID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&contracts).Error; err != nil {
		return nil, 0, err
	}

	return contracts, total, nil
}

// Request types

// CreateTemplateRequest represents a request to create a template
type CreateTemplateRequest struct {
	CreatorID     string
	Name          string
	Description   string
	Category      string
	Title         string
	Content       string
	Placeholders  []PlaceholderRequest
	ClauseIDs     []string
	IsPublic      bool
	ParentID      string
}

// PlaceholderRequest represents a placeholder request
type PlaceholderRequest struct {
	Key             string
	Label           string
	Description     string
	Type            string
	Required        bool
	DefaultValue    string
	ValidationRegex string
}

// CreateInstanceRequest represents a request to create a contract instance
type CreateInstanceRequest struct {
	TemplateID   string
	ProjectID    string
	EmployerID   string
	TalentID     string
	Title        string
	Content      string
	Values       map[string]string
	Clauses      []ClauseRequest
	CustomTerms  []CustomTermRequest
}

// ClauseRequest represents a clause selection request
type ClauseRequest struct {
	ClauseID      string
	CustomContent string
	IsModified    bool
}

// CustomTermRequest represents a custom term request
type CustomTermRequest struct {
	Title   string
	Content string
}

// UpdateContractRequest represents a request to update a contract
type UpdateContractRequest struct {
	Title   string
	Content string
}

// SignContractRequest represents a request to sign a contract
type SignContractRequest struct {
	ContractID    string
	SignerID      string
	SignatureType string
	SignatureData string
	IPAddress     string
	UserAgent     string
	ConsentText   string
	ConsentGiven  bool
}

// CreateClauseRequest represents a request to create a standard clause
type CreateClauseRequest struct {
	Name        string
	Category    string
	Title       string
	Content     string
	Description string
	IsOptional  bool
	IsEditable  bool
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
