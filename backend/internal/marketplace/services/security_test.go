package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"gaas-platform/backend/internal/marketplace/models"
)

// Mock implementations for Security Service
type mockSecurityReportRepository struct {
	mock.Mock
}

func (m *mockSecurityReportRepository) Create(ctx context.Context, report *models.SecurityReport) error {
	args := m.Called(ctx, report)
	return args.Error(0)
}

func (m *mockSecurityReportRepository) GetByID(ctx context.Context, id string) (*models.SecurityReport, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.SecurityReport), args.Error(1)
}

func (m *mockSecurityReportRepository) GetByResource(ctx context.Context, resourceID string) (*models.SecurityReport, error) {
	args := m.Called(ctx, resourceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.SecurityReport), args.Error(1)
}

func (m *mockSecurityReportRepository) Update(ctx context.Context, report *models.SecurityReport) error {
	args := m.Called(ctx, report)
	return args.Error(0)
}

func (m *mockSecurityReportRepository) ListByStatus(ctx context.Context, status string, offset, limit int) ([]*models.SecurityReport, int64, error) {
	args := m.Called(ctx, status, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.SecurityReport), args.Get(1).(int64), args.Error(2)
}

type mockResourceRepositoryForSecurity struct {
	mock.Mock
}

func (m *mockResourceRepositoryForSecurity) GetByID(ctx context.Context, id string) (*models.Resource, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Resource), args.Error(1)
}

func (m *mockResourceRepositoryForSecurity) UpdateSecurityScore(ctx context.Context, resourceID string, score int) error {
	args := m.Called(ctx, resourceID, score)
	return args.Error(0)
}

func (m *mockResourceRepositoryForSecurity) UpdateSecurityReportID(ctx context.Context, resourceID, reportID string) error {
	args := m.Called(ctx, resourceID, reportID)
	return args.Error(0)
}

type mockScanner struct {
	mock.Mock
}

func (m *mockScanner) ScanCode(ctx context.Context, content []byte, resourceType models.ResourceType) (*models.CodeScanResult, error) {
	args := m.Called(ctx, content, resourceType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.CodeScanResult), args.Error(1)
}

func (m *mockScanner) CheckDependencies(ctx context.Context, dependencies []string) (*models.DependencyScanResult, error) {
	args := m.Called(ctx, dependencies)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.DependencyScanResult), args.Error(1)
}

func (m *mockScanner) ScanSecrets(ctx context.Context, content []byte) (*models.SecretScanResult, error) {
	args := m.Called(ctx, content)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.SecretScanResult), args.Error(1)
}

func setupSecurityService() (*SecurityService, *mockSecurityReportRepository, *mockResourceRepositoryForSecurity, *mockScanner) {
	reportRepo := new(mockSecurityReportRepository)
	resourceRepo := new(mockResourceRepositoryForSecurity)
	scanner := new(mockScanner)

	service := NewSecurityService(reportRepo, resourceRepo, scanner)

	return service, reportRepo, resourceRepo, scanner
}

func TestSecurityService_ScanResource_Success(t *testing.T) {
	service, reportRepo, resourceRepo, scanner := setupSecurityService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:   "resource-1",
		Type: "skill",
	}

	content := []byte("package main\n\nfunc main() {}")

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	reportRepo.On("Create", ctx, mock.AnythingOfType("*models.SecurityReport")).Return(nil)
	scanner.On("ScanCode", ctx, content, models.ResourceTypeSkill).Return(&models.CodeScanResult{
		Findings: []models.CodeFinding{
			{Severity: "low", Title: "Minor issue"},
		},
	}, nil)
	scanner.On("ScanSecrets", ctx, content).Return(&models.SecretScanResult{
		Secrets: []models.SecretFinding{},
	}, nil)
	reportRepo.On("Update", ctx, mock.AnythingOfType("*models.SecurityReport")).Return(nil)
	resourceRepo.On("UpdateSecurityScore", ctx, "resource-1", mock.AnythingOfType("int")).Return(nil)

	report, err := service.ScanResource(ctx, "resource-1", models.ResourceTypeSkill, content)

	assert.NoError(t, err)
	assert.NotNil(t, report)
	assert.Equal(t, "resource-1", report.ResourceID)
	assert.Equal(t, "completed", report.Status)
	assert.True(t, report.IssuesFound > 0)
	assert.True(t, report.ScanDuration >= 0)

	reportRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
	scanner.AssertExpectations(t)
}

func TestSecurityService_ScanResource_NoContentOrDependencies(t *testing.T) {
	service, reportRepo, resourceRepo, scanner := setupSecurityService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:   "resource-1",
		Type: "skill",
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	reportRepo.On("Create", ctx, mock.AnythingOfType("*models.SecurityReport")).Return(nil)
	// No content or dependencies, so no scanning
	reportRepo.On("Update", ctx, mock.AnythingOfType("*models.SecurityReport")).Return(nil)
	resourceRepo.On("UpdateSecurityScore", ctx, "resource-1", mock.AnythingOfType("int")).Return(nil)
	resourceRepo.On("UpdateSecurityReportID", ctx, "resource-1", mock.AnythingOfType("string")).Return(nil)

	report, err := service.ScanResource(ctx, "resource-1", models.ResourceTypeSkill, nil)

	assert.NoError(t, err)
	assert.NotNil(t, report)
	assert.Equal(t, "completed", report.Status)
	assert.Equal(t, 0, report.IssuesFound)

	reportRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
	scanner.AssertNotCalled(t, "ScanCode")
	scanner.AssertNotCalled(t, "CheckDependencies")
	scanner.AssertNotCalled(t, "ScanSecrets")
}

func TestSecurityService_ScanResource_ResourceNotFound(t *testing.T) {
	service, _, resourceRepo, _ := setupSecurityService()
	ctx := context.Background()

	resourceRepo.On("GetByID", ctx, "resource-1").Return(nil, nil)

	report, err := service.ScanResource(ctx, "resource-1", models.ResourceTypeSkill, []byte("content"))

	assert.Error(t, err)
	assert.Nil(t, report)
	assert.Contains(t, err.Error(), "resource not found")

	resourceRepo.AssertExpectations(t)
}

func TestSecurityService_ScanResource_CreateReportError(t *testing.T) {
	service, reportRepo, resourceRepo, _ := setupSecurityService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:   "resource-1",
		Type: "skill",
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	reportRepo.On("Create", ctx, mock.AnythingOfType("*models.SecurityReport")).Return(errors.New("database error"))

	report, err := service.ScanResource(ctx, "resource-1", models.ResourceTypeSkill, []byte("content"))

	assert.Error(t, err)
	assert.Nil(t, report)
	assert.Contains(t, err.Error(), "failed to create security report")

	reportRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestSecurityService_ScanResource_CodeScanError(t *testing.T) {
	service, reportRepo, resourceRepo, scanner := setupSecurityService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:   "resource-1",
		Type: "skill",
	}

	content := []byte("package main")

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	reportRepo.On("Create", ctx, mock.AnythingOfType("*models.SecurityReport")).Return(nil)
	scanner.On("ScanCode", ctx, content, models.ResourceTypeSkill).Return(nil, errors.New("scan error"))
	reportRepo.On("Update", ctx, mock.AnythingOfType("*models.SecurityReport")).Return(nil)

	report, err := service.ScanResource(ctx, "resource-1", models.ResourceTypeSkill, content)

	assert.Error(t, err)
	assert.Nil(t, report)
	assert.Contains(t, err.Error(), "code scan failed")

	reportRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
	scanner.AssertExpectations(t)
}

func TestSecurityService_ScanResource_DependencyScanError(t *testing.T) {
	service, reportRepo, resourceRepo, scanner := setupSecurityService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:   "resource-1",
		Type: "skill",
	}

	content := []byte("package main")
	dependencies := []string{"dep1"}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	reportRepo.On("Create", ctx, mock.AnythingOfType("*models.SecurityReport")).Return(nil)
	scanner.On("ScanCode", ctx, content, models.ResourceTypeSkill).Return(&models.CodeScanResult{Findings: []models.CodeFinding{}}, nil)
	scanner.On("CheckDependencies", ctx, dependencies).Return(nil, errors.New("dependency scan error"))
	reportRepo.On("Update", ctx, mock.AnythingOfType("*models.SecurityReport")).Return(nil)

	report, err := service.ScanResource(ctx, "resource-1", models.ResourceTypeSkill, content)

	assert.Error(t, err)
	assert.Nil(t, report)
	assert.Contains(t, err.Error(), "dependency scan failed")

	reportRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
	scanner.AssertExpectations(t)
}

func TestSecurityService_GetSecurityReport_Success(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	expectedReport := &models.SecurityReport{
		ID:         "report-1",
		ResourceID: "resource-1",
		Status:     "completed",
		Score:      85,
	}

	reportRepo.On("GetByID", ctx, "report-1").Return(expectedReport, nil)

	report, err := service.GetReport(ctx, "report-1")

	assert.NoError(t, err)
	assert.NotNil(t, report)
	assert.Equal(t, expectedReport.ID, report.ID)
	assert.Equal(t, expectedReport.Score, report.Score)

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_GetSecurityReport_NotFound(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	reportRepo.On("GetByID", ctx, "report-1").Return(nil, nil)

	report, err := service.GetReport(ctx, "report-1")

	assert.Error(t, err)
	assert.Nil(t, report)
	assert.ErrorIs(t, err, ErrSecurityReportNotFound)

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_GetResourceSecurityReport_Success(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	expectedReport := &models.SecurityReport{
		ID:         "report-1",
		ResourceID: "resource-1",
		Status:     "completed",
		Score:      90,
	}

	reportRepo.On("GetByResource", ctx, "resource-1").Return(expectedReport, nil)

	report, err := service.GetResourceSecurityReport(ctx, "resource-1")

	assert.NoError(t, err)
	assert.NotNil(t, report)
	assert.Equal(t, expectedReport.ResourceID, report.ResourceID)

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_GetResourceSecurityReport_NotFound(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	reportRepo.On("GetByResource", ctx, "resource-1").Return(nil, nil)

	report, err := service.GetResourceSecurityReport(ctx, "resource-1")

	assert.Error(t, err)
	assert.Nil(t, report)
	assert.ErrorIs(t, err, ErrSecurityReportNotFound)

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_ApproveReport_Success(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	report := &models.SecurityReport{
		ID:     "report-1",
		Status: "completed",
		Score:  85,
	}

	reportRepo.On("GetByID", ctx, "report-1").Return(report, nil)
	reportRepo.On("Update", ctx, mock.AnythingOfType("*models.SecurityReport")).Return(nil)

	err := service.ApproveReport(ctx, "report-1", "admin-1", "Approved after review")

	assert.NoError(t, err)

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_ApproveReport_NotFound(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	reportRepo.On("GetByID", ctx, "report-1").Return(nil, nil)

	err := service.ApproveReport(ctx, "report-1", "admin-1", "")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrSecurityReportNotFound)

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_ApproveReport_NotCompleted(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	report := &models.SecurityReport{
		ID:     "report-1",
		Status: "scanning",
	}

	reportRepo.On("GetByID", ctx, "report-1").Return(report, nil)

	err := service.ApproveReport(ctx, "report-1", "admin-1", "")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "report is not completed")

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_RejectReport_Success(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	report := &models.SecurityReport{
		ID:     "report-1",
		Status: "completed",
		Score:  50,
		Approved: true,
	}

	reportRepo.On("GetByID", ctx, "report-1").Return(report, nil)
	reportRepo.On("Update", ctx, mock.AnythingOfType("*models.SecurityReport")).Return(nil)

	err := service.RejectReport(ctx, "report-1", "admin-1", "Critical vulnerabilities found")

	assert.NoError(t, err)

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_RejectReport_NotFound(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	reportRepo.On("GetByID", ctx, "report-1").Return(nil, nil)

	err := service.RejectReport(ctx, "report-1", "admin-1", "Rejected")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrSecurityReportNotFound)

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_ListPendingReports_Success(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	reports := []*models.SecurityReport{
		{
			ID:     "report-1",
			Status: "completed",
			Score:  75,
		},
		{
			ID:     "report-2",
			Status: "completed",
			Score:  90,
		},
	}

	reportRepo.On("ListByStatus", ctx, "completed", 0, 20).Return(reports, int64(2), nil)

	result, total, err := service.ListPendingReports(ctx, 0, 20)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(2), total)
	assert.Equal(t, 2, len(result))

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_ListPendingReports_InvalidLimit(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	reportRepo.On("ListByStatus", ctx, "completed", 0, 20).Return([]*models.SecurityReport{}, int64(0), nil)

	result, total, err := service.ListPendingReports(ctx, 0, 0) // Should default to 20

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(0), total)

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_ListPendingReports_MaxLimit(t *testing.T) {
	service, reportRepo, _, _ := setupSecurityService()
	ctx := context.Background()

	reportRepo.On("ListByStatus", ctx, "completed", 0, 100).Return([]*models.SecurityReport{}, int64(0), nil)

	result, total, err := service.ListPendingReports(ctx, 0, 200) // Should be capped at 100

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(0), total)

	reportRepo.AssertExpectations(t)
}

func TestSecurityService_CalculateChecksum(t *testing.T) {
	service, _, _, _ := setupSecurityService()

	content := []byte("Hello, World!")
	checksum := service.CalculateChecksum(content)

	// SHA256 of "Hello, World!"
	expectedChecksum := "dffd6021bb2bd5b0af676290809ec3a53191dd81c7f70a4b28688a362182986f"
	assert.Equal(t, expectedChecksum, checksum)
}

func TestSecurityService_ValidateChecksum(t *testing.T) {
	service, _, _, _ := setupSecurityService()

	content := []byte("Hello, World!")
	expectedChecksum := "dffd6021bb2bd5b0af676290809ec3a53191dd81c7f70a4b28688a362182986f"

	// Valid checksum
	assert.True(t, service.ValidateChecksum(content, expectedChecksum))

	// Invalid checksum
	assert.False(t, service.ValidateChecksum(content, "invalid"))

	// Different content
	assert.False(t, service.ValidateChecksum([]byte("Different"), expectedChecksum))
}

func TestSecurityService_calculateScore(t *testing.T) {
	service, _, _, _ := setupSecurityService()

	tests := []struct {
		name   string
		report *models.SecurityReport
		expected int
	}{
		{
			name: "perfect score",
			report: &models.SecurityReport{
				IssuesFound:   0,
				CriticalIssues: 0,
				HighIssues:     0,
				MediumIssues:   0,
				LowIssues:      0,
			},
			expected: 100,
		},
		{
			name: "with low issues",
			report: &models.SecurityReport{
				IssuesFound:   5,
				CriticalIssues: 0,
				HighIssues:     0,
				MediumIssues:   0,
				LowIssues:      5,
			},
			expected: 95,
		},
		{
			name: "with medium issues",
			report: &models.SecurityReport{
				IssuesFound:   2,
				CriticalIssues: 0,
				HighIssues:     0,
				MediumIssues:   2,
				LowIssues:      0,
			},
			expected: 90,
		},
		{
			name: "with high issues",
			report: &models.SecurityReport{
				IssuesFound:   1,
				CriticalIssues: 0,
				HighIssues:     1,
				MediumIssues:   0,
				LowIssues:      0,
			},
			expected: 90,
		},
		{
			name: "with critical issues",
			report: &models.SecurityReport{
				IssuesFound:   1,
				CriticalIssues: 1,
				HighIssues:     0,
				MediumIssues:   0,
				LowIssues:      0,
			},
			expected: 80,
		},
		{
			name: "multiple critical issues",
			report: &models.SecurityReport{
				IssuesFound:   5,
				CriticalIssues: 5,
				HighIssues:     0,
				MediumIssues:   0,
				LowIssues:      0,
			},
			expected: 0, // 100 - 5*20 = 0, clamped to 0
		},
		{
			name: "mixed issues",
			report: &models.SecurityReport{
				IssuesFound:   4,
				CriticalIssues: 1,
				HighIssues:     2,
				MediumIssues:   1,
				LowIssues:      0,
			},
			expected: 55, // 100 - 20 - 20 - 5 = 55
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := service.calculateScore(tt.report)
			assert.Equal(t, tt.expected, score)
		})
	}
}

func TestSecurityService_calculateRiskLevel(t *testing.T) {
	service, _, _, _ := setupSecurityService()

	tests := []struct {
		name     string
		report   *models.SecurityReport
		expected string
	}{
		{
			name: "no issues - info",
			report: &models.SecurityReport{
				CriticalIssues: 0,
				HighIssues:     0,
				MediumIssues:   0,
				LowIssues:      0,
			},
			expected: "info",
		},
		{
			name: "only low - low",
			report: &models.SecurityReport{
				CriticalIssues: 0,
				HighIssues:     0,
				MediumIssues:   0,
				LowIssues:      5,
			},
			expected: "low",
		},
		{
			name: "medium present - medium",
			report: &models.SecurityReport{
				CriticalIssues: 0,
				HighIssues:     0,
				MediumIssues:   2,
				LowIssues:      5,
			},
			expected: "medium",
		},
		{
			name: "high present - high",
			report: &models.SecurityReport{
				CriticalIssues: 0,
				HighIssues:     1,
				MediumIssues:   2,
				LowIssues:      5,
			},
			expected: "high",
		},
		{
			name: "critical present - critical",
			report: &models.SecurityReport{
				CriticalIssues: 1,
				HighIssues:     5,
				MediumIssues:   2,
				LowIssues:      5,
			},
			expected: "critical",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			riskLevel := service.calculateRiskLevel(tt.report)
			assert.Equal(t, tt.expected, riskLevel)
		})
	}
}
