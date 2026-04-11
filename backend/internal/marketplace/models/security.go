package models

import (
	"context"
	"time"
)

// SecurityReport represents a security scan report for a marketplace resource
type SecurityReport struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ResourceID   string    `json:"resource_id" gorm:"index;not null"`
	ResourceType string    `json:"resource_type"`
	Status       string    `json:"status" gorm:"default:pending"` // pending, scanning, completed, failed
	RiskLevel    string    `json:"risk_level"`                    // low, medium, high, critical
	Score        int       `json:"score" gorm:"default:0"`        // 0-100

	// Scan results
	CodeScanResult       *CodeScanResult       `json:"code_scan_result" gorm:"type:jsonb"`
	DependencyScanResult *DependencyScanResult `json:"dependency_scan_result" gorm:"type:jsonb"`
	SecretScanResult     *SecretScanResult     `json:"secret_scan_result" gorm:"type:jsonb"`

	// Summary
	IssuesFound    int      `json:"issues_found" gorm:"default:0"`
	CriticalIssues int      `json:"critical_issues" gorm:"default:0"`
	HighIssues     int      `json:"high_issues" gorm:"default:0"`
	MediumIssues   int      `json:"medium_issues" gorm:"default:0"`
	LowIssues      int      `json:"low_issues" gorm:"default:0"`
	Details        []string `json:"details" gorm:"type:jsonb"`

	// Timestamps
	CreatedAt   time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`

	// Metadata
	ScannerVersion string `json:"scanner_version"`
	ScanDuration   int64  `json:"scan_duration"` // in milliseconds

	// Approval
	Approved     bool       `json:"approved" gorm:"default:false"`
	ApprovedBy   string     `json:"approved_by"`
	ApprovedAt   *time.Time `json:"approved_at"`
	ApprovalNotes string    `json:"approval_notes"`
}

// TableName returns the database table name for SecurityReport
func (SecurityReport) TableName() string {
	return "marketplace_security_reports"
}

// CodeScanResult represents the result of a code security scan
type CodeScanResult struct {
	FilesScanned    int              `json:"files_scanned"`
	LinesScanned    int              `json:"lines_scanned"`
	IssuesFound     int              `json:"issues_found"`
	IssuesBySeverity map[string]int  `json:"issues_by_severity"`
	Findings        []CodeFinding    `json:"findings"`
}

// CodeFinding represents a single code security finding
type CodeFinding struct {
	RuleID      string `json:"rule_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
	Snippet     string `json:"snippet"`
}

// DependencyScanResult represents the result of a dependency security scan
type DependencyScanResult struct {
	DependenciesScanned int                   `json:"dependencies_scanned"`
	VulnerabilitiesFound int                  `json:"vulnerabilities_found"`
	Vulnerabilities     []VulnerabilityFinding `json:"vulnerabilities"`
}

// VulnerabilityFinding represents a single vulnerability finding
type VulnerabilityFinding struct {
	PackageName     string `json:"package_name"`
	PackageVersion  string `json:"package_version"`
	VulnerabilityID string `json:"vulnerability_id"` // CVE ID
	Title           string `json:"title"`
	Description     string `json:"description"`
	Severity        string `json:"severity"`
	FixedVersion    string `json:"fixed_version"`
	References      []string `json:"references"`
}

// SecretScanResult represents the result of a secret detection scan
type SecretScanResult struct {
	FilesScanned int             `json:"files_scanned"`
	SecretsFound int             `json:"secrets_found"`
	Secrets      []SecretFinding `json:"secrets"`
}

// SecretFinding represents a single secret finding
type SecretFinding struct {
	SecretType  string `json:"secret_type"` // api_key, password, token, etc.
	Description string `json:"description"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
	Entropy     float64 `json:"entropy"`
}

// SecurityReportRepository defines the interface for security report data access
type SecurityReportRepository interface {
	Create(ctx context.Context, report *SecurityReport) error
	GetByID(ctx context.Context, id string) (*SecurityReport, error)
	GetByResourceID(ctx context.Context, resourceID string) (*SecurityReport, error)
	Update(ctx context.Context, report *SecurityReport) error
	ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*SecurityReport, int64, error)
	Delete(ctx context.Context, id string) error
}
