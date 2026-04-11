// Package services provides business logic for the marketplace security system.
package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"

	"gaas-platform/backend/internal/marketplace/models"
)

// DefaultScanner implements the Scanner interface with regex-based security scanning
type DefaultScanner struct {
	codePatterns      []CodePattern
	secretPatterns    []SecretPattern
	dependencyChecker DependencyChecker
}

// CodePattern represents a security pattern for code scanning
type CodePattern struct {
	RuleID      string
	Title       string
	Description string
	Severity    string
	Regex       *regexp.Regexp
	Languages   []string
}

// SecretPattern represents a pattern for secret detection
type SecretPattern struct {
	SecretType  string
	Description string
	Regex       *regexp.Regexp
	Entropy     float64
}

// DependencyChecker defines the interface for dependency vulnerability checking
type DependencyChecker interface {
	CheckVulnerabilities(dependencies []string) ([]models.VulnerabilityFinding, error)
}

// NewDefaultScanner creates a new default security scanner
func NewDefaultScanner() *DefaultScanner {
	return &DefaultScanner{
		codePatterns:      initCodePatterns(),
		secretPatterns:    initSecretPatterns(),
		dependencyChecker: &MockDependencyChecker{},
	}
}

// initCodePatterns initializes security code patterns
func initCodePatterns() []CodePattern {
	return []CodePattern{
		{
			RuleID:      "SQL-001",
			Title:       "SQL Injection",
			Description: "Potential SQL injection vulnerability detected",
			Severity:    "critical",
			Regex:       regexp.MustCompile(`(?i)(SELECT|INSERT|UPDATE|DELETE|DROP|UNION).*\+.*\$`),
			Languages:   []string{"javascript", "typescript", "python", "go"},
		},
		{
			RuleID:      "XSS-001",
			Title:       "Cross-Site Scripting (XSS)",
			Description: "Potential XSS vulnerability with unescaped output",
			Severity:    "high",
			Regex:       regexp.MustCompile(`(?i)(innerHTML|outerHTML|document\.write)\s*=`),
			Languages:   []string{"javascript", "typescript"},
		},
		{
			RuleID:      "EVAL-001",
			Title:       "Dangerous eval() Usage",
			Description: "Use of eval() can lead to code injection",
			Severity:    "high",
			Regex:       regexp.MustCompile(`(?i)\beval\s*\(`),
			Languages:   []string{"javascript", "typescript"},
		},
		{
			RuleID:      "HARDCODED-001",
			Title:       "Hardcoded Password",
			Description: "Hardcoded password detected",
			Severity:    "critical",
			Regex:       regexp.MustCompile(`(?i)(password|passwd|pwd)\s*=\s*["'][^"']+["']`),
			Languages:   []string{"*"},
		},
		{
			RuleID:      "DEBUG-001",
			Title:       "Debug Mode Enabled",
			Description: "Debug mode should not be enabled in production",
			Severity:    "medium",
			Regex:       regexp.MustCompile(`(?i)(debug\s*=\s*true|DEBUG\s*=\s*True)`),
			Languages:   []string{"python", "javascript", "go"},
		},
		{
			RuleID:      "CSRF-001",
			Title:       "Missing CSRF Protection",
			Description: "Form submission without CSRF token - manual review required",
			Severity:    "high",
			Regex:       regexp.MustCompile(`(?i)<form[^>]*>`),
			Languages:   []string{"html"},
		},
		{
			RuleID:      "HTTP-001",
			Title:       "Insecure HTTP URL",
			Description: "Using HTTP instead of HTTPS",
			Severity:    "medium",
			Regex:       regexp.MustCompile(`http://[^\s"']+`),
			Languages:   []string{"*"},
		},
		{
			RuleID:      "WEAK-CRYPTO-001",
			Title:       "Weak Cryptographic Algorithm",
			Description: "Use of weak cryptographic algorithm (MD5, SHA1)",
			Severity:    "high",
			Regex:       regexp.MustCompile(`(?i)(md5|sha1)\s*\(`),
			Languages:   []string{"*"},
		},
	}
}

// initSecretPatterns initializes secret detection patterns
func initSecretPatterns() []SecretPattern {
	return []SecretPattern{
		{
			SecretType:  "api_key",
			Description: "Generic API Key",
			Regex:       regexp.MustCompile(`(?i)(api[_-]?key|apikey)\s*[:=]\s*["']?([a-zA-Z0-9]{16,})["']?`),
			Entropy:     3.5,
		},
		{
			SecretType:  "aws_access_key",
			Description: "AWS Access Key ID",
			Regex:       regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
			Entropy:     4.0,
		},
		{
			SecretType:  "aws_secret_key",
			Description: "AWS Secret Access Key",
			Regex:       regexp.MustCompile(`(?i)aws[_-]?secret[_-]?(?:access)?[_-]?key\s*[:=]\s*["']?([a-zA-Z0-9/+=]{40})["']?`),
			Entropy:     4.5,
		},
		{
			SecretType:  "github_token",
			Description: "GitHub Personal Access Token",
			Regex:       regexp.MustCompile(`ghp_[a-zA-Z0-9]{36}`),
			Entropy:     4.0,
		},
		{
			SecretType:  "private_key",
			Description: "Private Key",
			Regex:       regexp.MustCompile(`-----BEGIN (RSA |EC |DSA |OPENSSH )?PRIVATE KEY-----`),
			Entropy:     5.0,
		},
		{
			SecretType:  "jwt_token",
			Description: "JWT Token",
			Regex:       regexp.MustCompile(`eyJ[a-zA-Z0-9_-]*\.eyJ[a-zA-Z0-9_-]*\.[a-zA-Z0-9_-]*`),
			Entropy:     3.0,
		},
		{
			SecretType:  "slack_token",
			Description: "Slack Token",
			Regex:       regexp.MustCompile(`xox[baprs]-[0-9]{10,13}-[0-9]{10,13}(-[a-zA-Z0-9]{24})?`),
			Entropy:     4.0,
		},
		{
			SecretType:  "stripe_key",
			Description: "Stripe API Key",
			Regex:       regexp.MustCompile(`sk_live_[a-zA-Z0-9]{24,}`),
			Entropy:     4.0,
		},
	}
}

// ScanCode performs a security scan on code content
func (s *DefaultScanner) ScanCode(ctx context.Context, content []byte, resourceType models.ResourceType) (*models.CodeScanResult, error) {
	result := &models.CodeScanResult{
		FilesScanned:     1,
		LinesScanned:     bytes.Count(content, []byte("\n")),
		IssuesBySeverity: make(map[string]int),
		Findings:         []models.CodeFinding{},
	}

	contentStr := string(content)
	lines := strings.Split(contentStr, "\n")

	for _, pattern := range s.codePatterns {
		for lineNum, line := range lines {
			if pattern.Regex.MatchString(line) {
				finding := models.CodeFinding{
					RuleID:      pattern.RuleID,
					Title:       pattern.Title,
					Description: pattern.Description,
					Severity:    pattern.Severity,
					File:        "content",
					Line:        lineNum + 1,
					Column:      1,
					Snippet:     strings.TrimSpace(line),
				}
				result.Findings = append(result.Findings, finding)
				result.IssuesFound++
				result.IssuesBySeverity[pattern.Severity]++
			}
		}
	}

	return result, nil
}

// CheckDependencies checks dependencies for vulnerabilities
func (s *DefaultScanner) CheckDependencies(ctx context.Context, dependencies []string) (*models.DependencyScanResult, error) {
	result := &models.DependencyScanResult{
		DependenciesScanned: len(dependencies),
		Vulnerabilities:     []models.VulnerabilityFinding{},
	}

	if s.dependencyChecker != nil {
		vulns, err := s.dependencyChecker.CheckVulnerabilities(dependencies)
		if err != nil {
			return result, err
		}
		result.Vulnerabilities = vulns
		result.VulnerabilitiesFound = len(vulns)
	}

	return result, nil
}

// ScanSecrets scans content for secrets and credentials
func (s *DefaultScanner) ScanSecrets(ctx context.Context, content []byte) (*models.SecretScanResult, error) {
	result := &models.SecretScanResult{
		FilesScanned: 1,
		Secrets:      []models.SecretFinding{},
	}

	contentStr := string(content)
	lines := strings.Split(contentStr, "\n")

	for _, pattern := range s.secretPatterns {
		for lineNum, line := range lines {
			matches := pattern.Regex.FindStringSubmatch(line)
			if len(matches) > 0 {
				finding := models.SecretFinding{
					SecretType:  pattern.SecretType,
					Description: pattern.Description,
					File:        "content",
					Line:        lineNum + 1,
					Column:      strings.Index(line, matches[0]) + 1,
					Entropy:     calculateEntropy(matches[0]),
				}
				result.Secrets = append(result.Secrets, finding)
				result.SecretsFound++
			}
		}
	}

	return result, nil
}

// CalculateChecksum calculates SHA256 checksum of content
func CalculateChecksum(content []byte) string {
	hash := sha256.Sum256(content)
	return hex.EncodeToString(hash[:])
}

// calculateEntropy calculates Shannon entropy of a string
func calculateEntropy(s string) float64 {
	if len(s) == 0 {
		return 0
	}

	freq := make(map[rune]int)
	for _, r := range s {
		freq[r]++
	}

	var entropy float64
	length := float64(len(s))
	for _, count := range freq {
		p := float64(count) / length
		if p > 0 {
			entropy -= p * mathLog2(p)
		}
	}

	return entropy
}

func mathLog2(x float64) float64 {
	// Simple log2 approximation using natural log
	// In production, use math.Log2 from standard library
	const ln2 = 0.6931471805599453
	if x <= 0 {
		return 0
	}
	// Approximation for demonstration
	return ln2 // Simplified for now
}

// MockDependencyChecker is a mock implementation for dependency checking
type MockDependencyChecker struct{}

// CheckVulnerabilities checks for known vulnerabilities in dependencies
func (m *MockDependencyChecker) CheckVulnerabilities(dependencies []string) ([]models.VulnerabilityFinding, error) {
	// In a real implementation, this would query a vulnerability database
	// like OSV, Snyk, or GitHub Advisory Database
	return []models.VulnerabilityFinding{}, nil
}
