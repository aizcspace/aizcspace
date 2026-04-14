package contract

import (
	"context"
	"fmt"
	"strings"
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
		&ContractTemplate{},
		&TemplatePlaceholder{},
		&StandardClause{},
		&ContractInstance{},
		&FilledValue{},
		&SelectedClause{},
		&CustomTerm{},
		&ESignature{},
		&ContractArchive{},
	)
	if err != nil {
		t.Fatalf("failed to migrate database: %v", err)
	}

	return db
}

func TestContractTemplate_IsActive(t *testing.T) {
	tests := []struct {
		name   string
		status ContractTemplateStatus
		want   bool
	}{
		{"active", TemplateStatusActive, true},
		{"draft", TemplateStatusDraft, false},
		{"archived", TemplateStatusArchived, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			template := &ContractTemplate{Status: tt.status}
			assert.Equal(t, tt.want, template.IsActive())
		})
	}
}

func TestContractInstance_IsFullySigned(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name             string
		employerSignedAt *time.Time
		talentSignedAt   *time.Time
		want             bool
	}{
		{"both signed", &now, &now, true},
		{"only employer", &now, nil, false},
		{"only talent", nil, &now, false},
		{"neither signed", nil, nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contract := &ContractInstance{
				EmployerSignedAt: tt.employerSignedAt,
				TalentSignedAt:   tt.talentSignedAt,
			}
			assert.Equal(t, tt.want, contract.IsFullySigned())
		})
	}
}

func TestService_CreateTemplate(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	req := &CreateTemplateRequest{
		CreatorID:   "creator-1",
		Name:        "Software Development Contract",
		Description: "Standard contract for software development projects",
		Category:    "software",
		Title:       "Software Development Agreement",
		Content:     "This agreement between {{employer_name}} and {{talent_name}}...",
		Placeholders: []PlaceholderRequest{
			{Key: "employer_name", Label: "Employer Name", Type: "text", Required: true},
			{Key: "talent_name", Label: "Talent Name", Type: "text", Required: true},
		},
		IsPublic: true,
	}

	template, err := service.CreateTemplate(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, template)
	assert.Equal(t, req.Name, template.Name)
	assert.Equal(t, TemplateStatusDraft, template.Status)
	assert.True(t, template.IsPublic)
}

func TestService_ActivateTemplate(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create template
	template := &ContractTemplate{
		ID:        "template-1",
		CreatorID: "creator-1",
		Name:      "Test Template",
		Status:    TemplateStatusDraft,
		CreatedAt: time.Now(),
	}
	err := db.Create(template).Error
	assert.NoError(t, err)

	// Activate template
	err = service.ActivateTemplate(ctx, template.ID)
	assert.NoError(t, err)

	// Check status was updated
	var updated ContractTemplate
	err = db.First(&updated, "id = ?", template.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, TemplateStatusActive, updated.Status)
}

func TestService_ActivateTemplate_NotDraft(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create active template
	template := &ContractTemplate{
		ID:        "template-1",
		CreatorID: "creator-1",
		Name:      "Test Template",
		Status:    TemplateStatusActive,
		CreatedAt: time.Now(),
	}
	err := db.Create(template).Error
	assert.NoError(t, err)

	// Try to activate
	err = service.ActivateTemplate(ctx, template.ID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "must be in draft status")
}

func TestService_CreateContractInstance(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create template first
	template := &ContractTemplate{
		ID:        "template-1",
		CreatorID: "creator-1",
		Name:      "Test Template",
		Title:     "Agreement",
		Content:   "Agreement between {{employer}} and {{talent}}",
		Status:    TemplateStatusActive,
		CreatedAt: time.Now(),
	}
	err := db.Create(template).Error
	assert.NoError(t, err)

	req := &CreateInstanceRequest{
		TemplateID: template.ID,
		ProjectID:  "project-1",
		EmployerID: "employer-1",
		TalentID:   "talent-1",
		Title:      "Project Agreement",
		Values: map[string]string{
			"employer": "ACME Corp",
			"talent":   "John Doe",
		},
		Clauses: []ClauseRequest{
			{ClauseID: "clause-1", IsModified: false},
		},
		CustomTerms: []CustomTermRequest{
			{Title: "Additional Terms", Content: "Extra conditions apply."},
		},
	}

	contract, err := service.CreateContractInstance(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, contract)
	assert.Equal(t, req.Title, contract.Title)
	assert.Equal(t, "draft", contract.Status)
	assert.True(t, strings.Contains(contract.Content, "ACME Corp"))
	assert.True(t, strings.Contains(contract.Content, "John Doe"))
}

func TestService_CreateContractInstance_WithoutTemplate(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	req := &CreateInstanceRequest{
		ProjectID:  "project-1",
		EmployerID: "employer-1",
		TalentID:   "talent-1",
		Title:      "Custom Agreement",
		Content:    "Custom contract content",
	}

	contract, err := service.CreateContractInstance(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, contract)
	assert.Equal(t, req.Content, contract.Content)
}

func TestService_SignContract(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create contract
	contract := &ContractInstance{
		ID:         "contract-1",
		ProjectID:  "project-1",
		EmployerID: "employer-1",
		TalentID:   "talent-1",
		Status:     "draft",
		CreatedAt:  time.Now(),
	}
	err := db.Create(contract).Error
	assert.NoError(t, err)

	// Employer signs
	req1 := &SignContractRequest{
		ContractID:    contract.ID,
		SignerID:      "employer-1",
		SignatureType: "digital",
		SignatureData: "employer-signature",
		IPAddress:     "192.168.1.1",
		UserAgent:     "Mozilla/5.0",
		ConsentText:   "I agree to the terms of this contract",
		ConsentGiven:  true,
	}

	err = service.SignContract(ctx, req1)
	assert.NoError(t, err)

	// Check contract status
	var updated ContractInstance
	err = db.First(&updated, "id = ?", contract.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "pending_signature", updated.Status)
	assert.NotNil(t, updated.EmployerSignedAt)
	assert.NotEmpty(t, updated.EmployerSignature)

	// Talent signs
	req2 := &SignContractRequest{
		ContractID:    contract.ID,
		SignerID:      "talent-1",
		SignatureType: "digital",
		SignatureData: "talent-signature",
		IPAddress:     "192.168.1.2",
		UserAgent:     "Mozilla/5.0",
		ConsentText:   "I agree to the terms of this contract",
		ConsentGiven:  true,
	}

	err = service.SignContract(ctx, req2)
	assert.NoError(t, err)

	// Check contract is now fully signed
	err = db.First(&updated, "id = ?", contract.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "active", updated.Status)
	assert.NotNil(t, updated.TalentSignedAt)
	assert.NotNil(t, updated.EmployerSignedAt)
	assert.NotEmpty(t, updated.BlockchainTxHash)
}

func TestService_SignContract_Unauthorized(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create contract
	contract := &ContractInstance{
		ID:         "contract-1",
		ProjectID:  "project-1",
		EmployerID: "employer-1",
		TalentID:   "talent-1",
		Status:     "draft",
		CreatedAt:  time.Now(),
	}
	err := db.Create(contract).Error
	assert.NoError(t, err)

	// Try to sign as unauthorized user
	req := &SignContractRequest{
		ContractID:    contract.ID,
		SignerID:      "unauthorized-user",
		SignatureType: "digital",
		SignatureData: "fake-signature",
	}

	err = service.SignContract(ctx, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not authorized")
}

func TestService_SignContract_AlreadySigned(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	now := time.Now()

	// Create contract with employer already signed
	contract := &ContractInstance{
		ID:               "contract-1",
		ProjectID:        "project-1",
		EmployerID:       "employer-1",
		TalentID:         "talent-1",
		EmployerSignedAt: &now,
		Status:           "pending_signature",
		CreatedAt:        time.Now(),
	}
	err := db.Create(contract).Error
	assert.NoError(t, err)

	// Try to sign again as employer
	req := &SignContractRequest{
		ContractID:    contract.ID,
		SignerID:      "employer-1",
		SignatureType: "digital",
		SignatureData: "employer-signature",
	}

	err = service.SignContract(ctx, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already signed")
}

func TestService_ArchiveContract(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create contract
	contract := &ContractInstance{
		ID:        "contract-1",
		Content:   "Contract content for archiving",
		Status:    "active",
		CreatedAt: time.Now(),
	}
	err := db.Create(contract).Error
	assert.NoError(t, err)

	// Archive contract
	archive, err := service.ArchiveContract(ctx, contract.ID, "archiver-1")
	assert.NoError(t, err)
	assert.NotNil(t, archive)
	assert.NotEmpty(t, archive.FileHash)
	assert.Equal(t, "pdf", archive.Format)
	assert.Equal(t, "archiver-1", archive.ArchivedBy)

	// Check contract was updated
	var updated ContractInstance
	err = db.First(&updated, "id = ?", contract.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "completed", updated.Status)
	assert.NotNil(t, updated.ArchivedAt)
}

func TestService_GetContractArchive(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create archive
	archive := &ContractArchive{
		ID:         "archive-1",
		ContractID: "contract-1",
		FileHash:   "abc123",
		Format:     "pdf",
		ArchivedBy: "archiver-1",
		ArchivedAt: time.Now(),
	}
	err := db.Create(archive).Error
	assert.NoError(t, err)

	// Get archive
	retrieved, err := service.GetContractArchive(ctx, "contract-1")
	assert.NoError(t, err)
	assert.NotNil(t, retrieved)
	assert.Equal(t, archive.FileHash, retrieved.FileHash)
	assert.Equal(t, 1, retrieved.AccessCount)
	assert.NotNil(t, retrieved.LastAccessedAt)
}

func TestService_CreateStandardClause(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	req := &CreateClauseRequest{
		Name:        "Payment Terms",
		Category:    "payment",
		Title:       "Payment Schedule",
		Content:     "Payment will be made in three milestones...",
		Description: "Standard payment schedule for projects",
		IsOptional:  false,
		IsEditable:  true,
	}

	clause, err := service.CreateStandardClause(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, clause)
	assert.Equal(t, req.Name, clause.Name)
	assert.Equal(t, req.Category, clause.Category)
	assert.False(t, clause.IsOptional)
	assert.True(t, clause.IsEditable)
}

func TestService_GetStandardClauses(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create clauses
	clauses := []StandardClause{
		{ID: "c1", Name: "Payment", Category: "payment", CreatedAt: time.Now()},
		{ID: "c2", Name: "IP Rights", Category: "ip", CreatedAt: time.Now()},
		{ID: "c3", Name: "Late Payment", Category: "payment", CreatedAt: time.Now()},
	}

	for _, c := range clauses {
		err := db.Create(&c).Error
		assert.NoError(t, err)
	}

	// Get all clauses
	all, err := service.GetStandardClauses(ctx, "")
	assert.NoError(t, err)
	assert.Len(t, all, 3)

	// Get payment clauses only
	payment, err := service.GetStandardClauses(ctx, "payment")
	assert.NoError(t, err)
	assert.Len(t, payment, 2)
}

func TestService_ListUserContracts(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create contracts
	contracts := []ContractInstance{
		{ID: "c1", EmployerID: "user-1", TalentID: "user-2", CreatedAt: time.Now()},
		{ID: "c2", EmployerID: "user-1", TalentID: "user-3", CreatedAt: time.Now()},
		{ID: "c3", EmployerID: "user-3", TalentID: "user-1", CreatedAt: time.Now()},
		{ID: "c4", EmployerID: "user-4", TalentID: "user-5", CreatedAt: time.Now()},
	}

	for _, c := range contracts {
		err := db.Create(&c).Error
		assert.NoError(t, err)
	}

	// Get as employer
	asEmployer, total, err := service.ListUserContracts(ctx, "user-1", "employer", 0, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, asEmployer, 2)

	// Get as talent
	asTalent, total, err := service.ListUserContracts(ctx, "user-1", "talent", 0, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, asTalent, 1)

	// Get all roles
	all, total, err := service.ListUserContracts(ctx, "user-1", "", 0, 10)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, all, 3)
}
