// Package models provides marketplace data models
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// VersionStatus represents the status of a version
type VersionStatus string

const (
	// VersionStatusDraft - version is in draft
	VersionStatusDraft VersionStatus = "draft"
	// VersionStatusPublished - version is published
	VersionStatusPublished VersionStatus = "published"
	// VersionStatusDeprecated - version is deprecated
	VersionStatusDeprecated VersionStatus = "deprecated"
	// VersionStatusYanked - version is yanked (removed)
	VersionStatusYanked VersionStatus = "yanked"
)

// ResourceVersion represents a version of a marketplace resource
type ResourceVersion struct {
	ID          string        `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ResourceID  string        `json:"resource_id" gorm:"index:idx_version_resource_version,unique;not null"`
	Version     string        `json:"version" gorm:"index:idx_version_resource_version,not null"` // Semantic version
	Status      VersionStatus `json:"status" gorm:"default:draft"`

	// Version metadata
	Changelog   string        `json:"changelog" gorm:"type:text"`
	IsBreaking  bool          `json:"is_breaking" gorm:"default:false"`
	IsPrerelease bool         `json:"is_prerelease" gorm:"default:false"`
	ReleaseNotes string       `json:"release_notes" gorm:"type:text"`

	// Content
	Content     json.RawMessage `json:"content" gorm:"type:jsonb"`      // Version-specific content
	Metadata    json.RawMessage `json:"metadata" gorm:"type:jsonb"`     // Version metadata

	// Download
	DownloadURL string        `json:"download_url"`
	PackageSize int64         `json:"package_size"` // Size in bytes
	Checksum    string        `json:"checksum"`     // SHA256 checksum

	// Statistics
	Downloads   int64         `json:"downloads" gorm:"default:0"`

	// Created by
	CreatedBy   string        `json:"created_by"`
	PublishedBy string        `json:"published_by"`

	// Timestamps
	CreatedAt   time.Time     `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time     `json:"updated_at" gorm:"autoUpdateTime"`
	PublishedAt *time.Time    `json:"published_at"`
	DeprecatedAt *time.Time   `json:"deprecated_at"`

	// Relationships
	Resource    *Resource     `json:"resource,omitempty" gorm:"foreignKey:ResourceID"`
}

// TableName returns the table name for the version
func (ResourceVersion) TableName() string {
	return "marketplace_resource_versions"
}

// NewResourceVersion creates a new resource version
func NewResourceVersion(resourceID, version, changelog, createdBy string) (*ResourceVersion, error) {
	if resourceID == "" {
		return nil, errors.New("resource ID is required")
	}
	if version == "" {
		return nil, errors.New("version is required")
	}
	if !IsValidSemver(version) {
		return nil, fmt.Errorf("invalid semantic version: %s", version)
	}

	return &ResourceVersion{
		ID:         uuid.New().String(),
		ResourceID: resourceID,
		Version:    version,
		Changelog:  changelog,
		Status:     VersionStatusDraft,
		CreatedBy:  createdBy,
	}, nil
}

// Validate validates the version
func (v *ResourceVersion) Validate() error {
	if v.ResourceID == "" {
		return errors.New("resource ID is required")
	}
	if v.Version == "" {
		return errors.New("version is required")
	}
	if !IsValidSemver(v.Version) {
		return fmt.Errorf("invalid semantic version: %s", v.Version)
	}
	return nil
}

// Publish publishes the version
func (v *ResourceVersion) Publish(publishedBy string) {
	v.Status = VersionStatusPublished
	v.PublishedBy = publishedBy
	now := time.Now()
	v.PublishedAt = &now
	v.UpdatedAt = now
}

// Deprecate deprecates the version
func (v *ResourceVersion) Deprecate() {
	v.Status = VersionStatusDeprecated
	now := time.Now()
	v.DeprecatedAt = &now
	v.UpdatedAt = now
}

// Yank yanks (removes) the version
func (v *ResourceVersion) Yank() {
	v.Status = VersionStatusYanked
	v.UpdatedAt = time.Now()
}

// IsPublished returns true if the version is published
func (v *ResourceVersion) IsPublished() bool {
	return v.Status == VersionStatusPublished
}

// Compare compares this version with another version
// Returns -1 if v < other, 0 if v == other, 1 if v > other
func (v *ResourceVersion) Compare(other *ResourceVersion) int {
	return CompareSemver(v.Version, other.Version)
}

// Semver represents a semantic version
type Semver struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
	Metadata   string
}

// ParseSemver parses a semantic version string
func ParseSemver(version string) (*Semver, error) {
	// Remove 'v' prefix if present
	version = strings.TrimPrefix(version, "v")

	// Regex for semantic version
	re := regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)(?:-([a-zA-Z0-9.]+))?(?:\+([a-zA-Z0-9.]+))?$`)
	matches := re.FindStringSubmatch(version)

	if matches == nil {
		return nil, fmt.Errorf("invalid semantic version: %s", version)
	}

	major, _ := strconv.Atoi(matches[1])
	minor, _ := strconv.Atoi(matches[2])
	patch, _ := strconv.Atoi(matches[3])

	return &Semver{
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		Prerelease: matches[4],
		Metadata:   matches[5],
	}, nil
}

// String returns the string representation of the semantic version
func (s *Semver) String() string {
	version := fmt.Sprintf("%d.%d.%d", s.Major, s.Minor, s.Patch)
	if s.Prerelease != "" {
		version += "-" + s.Prerelease
	}
	if s.Metadata != "" {
		version += "+" + s.Metadata
	}
	return version
}

// IsValidSemver checks if a version string is valid semantic version
func IsValidSemver(version string) bool {
	_, err := ParseSemver(version)
	return err == nil
}

// CompareSemver compares two semantic version strings
// Returns -1 if v1 < v2, 0 if v1 == v2, 1 if v1 > v2
func CompareSemver(v1, v2 string) int {
	s1, err1 := ParseSemver(v1)
	s2, err2 := ParseSemver(v2)

	if err1 != nil && err2 != nil {
		return strings.Compare(v1, v2)
	}
	if err1 != nil {
		return -1
	}
	if err2 != nil {
		return 1
	}

	// Compare major
	if s1.Major != s2.Major {
		if s1.Major < s2.Major {
			return -1
		}
		return 1
	}

	// Compare minor
	if s1.Minor != s2.Minor {
		if s1.Minor < s2.Minor {
			return -1
		}
		return 1
	}

	// Compare patch
	if s1.Patch != s2.Patch {
		if s1.Patch < s2.Patch {
			return -1
		}
		return 1
	}

	// Compare prerelease (absence > presence)
	if s1.Prerelease == "" && s2.Prerelease != "" {
		return 1
	}
	if s1.Prerelease != "" && s2.Prerelease == "" {
		return -1
	}
	if s1.Prerelease != "" && s2.Prerelease != "" {
		return strings.Compare(s1.Prerelease, s2.Prerelease)
	}

	return 0
}

// IncrementMajor increments the major version
func IncrementMajor(version string) (string, error) {
	s, err := ParseSemver(version)
	if err != nil {
		return "", err
	}
	s.Major++
	s.Minor = 0
	s.Patch = 0
	s.Prerelease = ""
	return s.String(), nil
}

// IncrementMinor increments the minor version
func IncrementMinor(version string) (string, error) {
	s, err := ParseSemver(version)
	if err != nil {
		return "", err
	}
	s.Minor++
	s.Patch = 0
	s.Prerelease = ""
	return s.String(), nil
}

// IncrementPatch increments the patch version
func IncrementPatch(version string) (string, error) {
	s, err := ParseSemver(version)
	if err != nil {
		return "", err
	}
	s.Patch++
	s.Prerelease = ""
	return s.String(), nil
}

// VersionDependency represents a dependency on another resource version
type VersionDependency struct {
	ID              string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	VersionID       string    `json:"version_id" gorm:"index;not null"`
	DependencyID    string    `json:"dependency_id" gorm:"index;not null"` // Resource ID of dependency
	DependencyVersion string  `json:"dependency_version"`                    // Version constraint (e.g., "^1.0.0")
	IsRequired      bool      `json:"is_required" gorm:"default:true"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
}

// TableName returns the table name for the version dependency
func (VersionDependency) TableName() string {
	return "marketplace_version_dependencies"
}

// VersionCompatibility represents compatibility information between versions
type VersionCompatibility struct {
	ID            string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	VersionID     string    `json:"version_id" gorm:"index;not null"`
	CompatibleWith string   `json:"compatible_with" gorm:"index;not null"` // Resource ID
	MinVersion    string    `json:"min_version"`
	MaxVersion    string    `json:"max_version"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
}

// TableName returns the table name for the version compatibility
func (VersionCompatibility) TableName() string {
	return "marketplace_version_compatibility"
}

// BeforeCreate hook is called before creating a version
func (v *ResourceVersion) BeforeCreate(tx *gorm.DB) error {
	if v.ID == "" {
		v.ID = uuid.New().String()
	}
	return nil
}
