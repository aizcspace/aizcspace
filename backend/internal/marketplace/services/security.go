// Package services provides business logic for the marketplace security system.
package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"gaas-platform/backend/internal/marketplace/models"
)

var (
	// ErrScanFailed is returned when the security scan fails
	ErrScanFailed = errors.New("security scan failed")
	// ErrVulnerabilitiesFound is returned when vulnerabilities are found
	ErrVulnerabilitiesFound = errors.New("vulnerabilities found")
	// ErrSecurityReportNotFound is returned when the security report is not found
	ErrSecurityReportNotFound = errors.New("security report not found")
)

// SecurityReportRepository defines the interface for security report data access
type SecurityReportRepository interface {
	Create(ctx context.Context, report *models.SecurityReport) error
	GetByID(ctx context.Context, id string) (*models.SecurityReport, error)
	GetByResource(ctx context.Context, resourceID string) (*models.SecurityReport, error)
	Update(ctx context.Context, report *models.SecurityReport) error
	ListByStatus(ctx context.Context, status string, offset, limit int) ([]*models.SecurityReport, int64, error)
}

// ResourceRepositoryForSecurity defines the interface for resource data access
type ResourceRepositoryForSecurity interface {
	GetByID(ctx context.Context, id string) (*models.Resource, error)
	UpdateSecurityScore(ctx context.Context, resourceID string, score int) error
	UpdateSecurityReportID(ctx context.Context, resourceID, reportID string) error
}

// Scanner defines the interface for security scanning
type Scanner interface {
	ScanCode(ctx context.Context, content []byte, resourceType models.ResourceType) (*models.CodeScanResult, error)
	CheckDependencies(ctx context.Context, dependencies []string) (*models.DependencyScanResult, error)
	ScanSecrets(ctx context.Context, content []byte) (*models.SecretScanResult, error)
}

// SecurityService handles security operations in the marketplace
type SecurityService struct {
	reportRepo   SecurityReportRepository
	resourceRepo ResourceRepositoryForSecurity
	scanner      Scanner
}

// NewSecurityService creates a new security service
func NewSecurityService(
	reportRepo SecurityReportRepository,
	resourceRepo ResourceRepositoryForSecurity,
	scanner Scanner,
) *SecurityService {
	return &SecurityService{
		reportRepo:   reportRepo,
		resourceRepo: resourceRepo,
		scanner:      scanner,
	}
}

// ScanResource performs a security scan on a resource
func (s *SecurityService) ScanResource(
	ctx context.Context,
	resourceID string,
	resourceType models.ResourceType,
	content []byte,
) (*models.SecurityReport, error) {
	// 1. Get resource info
	resource, err := s.resourceRepo.GetByID(ctx, resourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get resource: %w", err)
	}
	if resource == nil {
		return nil, errors.New("resource not found")
	}

	// 2. Create security report
	report := &models.SecurityReport{
		ResourceID:   resourceID,
		ResourceType: string(resource.Type),
		Status:       "scanning",
	}

	if err := s.reportRepo.Create(ctx, report); err != nil {
		return nil, fmt.Errorf("failed to create security report: %w", err)
	}

	// 3. Perform scans
	startTime := time.Now()

	// Code scan
	var codeResult *models.CodeScanResult
	if content != nil {
		codeResult, err = s.scanner.ScanCode(ctx, content, resourceType)
		if err != nil {
			s.markScanFailed(ctx, report, err)
			return nil, fmt.Errorf("code scan failed: %w", err)
		}
		report.CodeScanResult = codeResult
	}

	// Secret scan
	var secretResult *models.SecretScanResult
	if content != nil {
		secretResult, err = s.scanner.ScanSecrets(ctx, content)
		if err != nil {
			s.markScanFailed(ctx, report, err)
			return nil, fmt.Errorf("secret scan failed: %w", err)
		}
		report.SecretScanResult = secretResult
	}

	// 4. Process results and calculate summary
	s.processScanResults(report, codeResult, nil, secretResult)

	// 5. Calculate score and risk level
	report.Score = s.calculateScore(report)
	report.RiskLevel = s.calculateRiskLevel(report)

	// 6. Update report
	report.Status = "completed"
	report.ScanDuration = time.Since(startTime).Milliseconds()
	completedAt := time.Now()
	report.CompletedAt = &completedAt
	report.ScannerVersion = "1.0.0"

	if err := s.reportRepo.Update(ctx, report); err != nil {
		return nil, fmt.Errorf("failed to update security report: %w", err)
	}

	// 7. Update resource security info
	if err := s.resourceRepo.UpdateSecurityScore(ctx, resourceID, report.Score); err != nil {
		return nil, fmt.Errorf("failed to update resource security score: %w", err)
	}

	return report, nil
}

// GetReport gets a security report by ID
func (s *SecurityService) GetReport(ctx context.Context, reportID string) (*models.SecurityReport, error) {
	report, err := s.reportRepo.GetByID(ctx, reportID)
	if err != nil {
		return nil, fmt.Errorf("failed to get security report: %w", err)
	}
	if report == nil {
		return nil, ErrSecurityReportNotFound
	}
	return report, nil
}

// GetResourceSecurityReport gets the security report for a resource
func (s *SecurityService) GetResourceSecurityReport(ctx context.Context, resourceID string) (*models.SecurityReport, error) {
	report, err := s.reportRepo.GetByResource(ctx, resourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get security report: %w", err)
	}
	if report == nil {
		return nil, ErrSecurityReportNotFound
	}
	return report, nil
}

// ApproveReport approves a security report
func (s *SecurityService) ApproveReport(
	ctx context.Context,
	reportID string,
	approvedBy string,
	notes string,
) error {
	report, err := s.reportRepo.GetByID(ctx, reportID)
	if err != nil {
		return fmt.Errorf("failed to get security report: %w", err)
	}
	if report == nil {
		return ErrSecurityReportNotFound
	}

	if report.Status != "completed" {
		return errors.New("report is not completed")
	}

	report.Approved = true
	report.ApprovedBy = approvedBy
	approvedAt := time.Now()
	report.ApprovedAt = &approvedAt
	report.ApprovalNotes = notes

	return s.reportRepo.Update(ctx, report)
}

// RejectReport rejects a security report
func (s *SecurityService) RejectReport(
	ctx context.Context,
	reportID string,
	rejectedBy string,
	reason string,
) error {
	report, err := s.reportRepo.GetByID(ctx, reportID)
	if err != nil {
		return fmt.Errorf("failed to get security report: %w", err)
	}
	if report == nil {
		return ErrSecurityReportNotFound
	}

	report.Approved = false
	report.ApprovalNotes = reason

	return s.reportRepo.Update(ctx, report)
}

// ListPendingReports lists pending security reports
func (s *SecurityService) ListPendingReports(
	ctx context.Context,
	offset int,
	limit int,
) ([]*models.SecurityReport, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	reports, total, err := s.reportRepo.ListByStatus(ctx, "completed", offset, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list pending reports: %w", err)
	}

	return reports, total, nil
}

// CalculateChecksum calculates the SHA256 checksum of content
func (s *SecurityService) CalculateChecksum(content []byte) string {
	hash := sha256.Sum256(content)
	return hex.EncodeToString(hash[:])
}

// ValidateChecksum validates the checksum of content
func (s *SecurityService) ValidateChecksum(content []byte, expectedChecksum string) bool {
	actualChecksum := s.CalculateChecksum(content)
	return actualChecksum == expectedChecksum
}

// processScanResults processes scan results and updates the report
func (s *SecurityService) processScanResults(
	report *models.SecurityReport,
	codeResult *models.CodeScanResult,
	depResult *models.DependencyScanResult,
	secretResult *models.SecretScanResult,
) {
	// Process code findings
	if codeResult != nil {
		for _, finding := range codeResult.Findings {
			report.IssuesFound++
			switch finding.Severity {
			case "critical":
				report.CriticalIssues++
			case "high":
				report.HighIssues++
			case "medium":
				report.MediumIssues++
			case "low":
				report.LowIssues++
			}
		}
	}

	// Process dependency vulnerabilities
	if depResult != nil {
		for _, vuln := range depResult.Vulnerabilities {
			report.IssuesFound++
			switch vuln.Severity {
			case "critical":
				report.CriticalIssues++
			case "high":
				report.HighIssues++
			case "medium":
				report.MediumIssues++
			case "low":
				report.LowIssues++
			}
		}
	}

	// Process secret findings
	if secretResult != nil {
		for range secretResult.Secrets {
			report.IssuesFound++
			report.HighIssues++ // Secrets are always high severity
		}
	}
}

// calculateScore calculates the security score (0-100)
func (s *SecurityService) calculateScore(report *models.SecurityReport) int {
	// Base score
	score := 100

	// Deduct points for issues
	score -= report.CriticalIssues * 20
	score -= report.HighIssues * 10
	score -= report.MediumIssues * 5
	score -= report.LowIssues * 1

	if score < 0 {
		score = 0
	}

	return score
}

// calculateRiskLevel calculates the risk level based on issues
func (s *SecurityService) calculateRiskLevel(report *models.SecurityReport) string {
	if report.CriticalIssues > 0 {
		return "critical"
	}
	if report.HighIssues > 0 {
		return "high"
	}
	if report.MediumIssues > 0 {
		return "medium"
	}
	if report.LowIssues > 0 {
		return "low"
	}
	return "info"
}

// markScanFailed marks a scan as failed
func (s *SecurityService) markScanFailed(ctx context.Context, report *models.SecurityReport, err error) {
	report.Status = "failed"
	report.Approved = false
	completedAt := time.Now()
	report.CompletedAt = &completedAt
	_ = s.reportRepo.Update(ctx, report)
}
