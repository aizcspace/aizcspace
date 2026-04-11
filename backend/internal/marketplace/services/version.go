// Package services provides business logic for the marketplace version management system.
package services

import (
	"context"
	"errors"
	"fmt"

	"gaas-platform/backend/internal/marketplace/models"
)

var (
	// ErrVersionExists is returned when the version already exists
	ErrVersionExists = errors.New("version already exists")
	// ErrInvalidVersion is returned when the version is invalid
	ErrInvalidVersion = errors.New("invalid version format")
	// ErrVersionNotFound is returned when the version is not found
	ErrVersionNotFound = errors.New("version not found")
	// ErrCannotModifyPublished is returned when trying to modify a published version
	ErrCannotModifyPublished = errors.New("cannot modify published version")
	// ErrUnauthorized is returned when the user is not authorized
	ErrUnauthorizedVersion = errors.New("unauthorized")
)

// VersionRepository defines the interface for version data access
type VersionRepository interface {
	Create(ctx context.Context, version *models.ResourceVersion) error
	GetByID(ctx context.Context, id string) (*models.ResourceVersion, error)
	GetByResourceAndVersion(ctx context.Context, resourceID, version string) (*models.ResourceVersion, error)
	ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*models.ResourceVersion, int64, error)
	GetLatest(ctx context.Context, resourceID string) (*models.ResourceVersion, error)
	Update(ctx context.Context, version *models.ResourceVersion) error
	Delete(ctx context.Context, id string) error
	VersionExists(ctx context.Context, resourceID, version string) (bool, error)
}

// ResourceRepositoryForVersion defines the interface for resource data access
type ResourceRepositoryForVersion interface {
	GetByID(ctx context.Context, id string) (*models.Resource, error)
	UpdateLatestVersion(ctx context.Context, resourceID, version string) error
}

// VersionService handles version management operations in the marketplace
type VersionService struct {
	versionRepo  VersionRepository
	resourceRepo ResourceRepositoryForVersion
}

// NewVersionService creates a new version service
func NewVersionService(
	versionRepo VersionRepository,
	resourceRepo ResourceRepositoryForVersion,
) *VersionService {
	return &VersionService{
		versionRepo:  versionRepo,
		resourceRepo: resourceRepo,
	}
}

// CreateVersion creates a new version for a resource
func (s *VersionService) CreateVersion(
	ctx context.Context,
	resourceID string,
	version string,
	changelog string,
	content []byte,
	metadata []byte,
	createdBy string,
) (*models.ResourceVersion, error) {
	// 1. Validate version format
	if !models.IsValidSemver(version) {
		return nil, ErrInvalidVersion
	}

	// 2. Check if resource exists and user is owner
	resource, err := s.resourceRepo.GetByID(ctx, resourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get resource: %w", err)
	}
	if resource == nil {
		return nil, errors.New("resource not found")
	}
	if resource.OwnerID != createdBy {
		return nil, ErrUnauthorizedVersion
	}

	// 3. Check if version already exists
	exists, err := s.versionRepo.VersionExists(ctx, resourceID, version)
	if err != nil {
		return nil, fmt.Errorf("failed to check version existence: %w", err)
	}
	if exists {
		return nil, ErrVersionExists
	}

	// 4. Create version
	v, err := models.NewResourceVersion(resourceID, version, changelog, createdBy)
	if err != nil {
		return nil, fmt.Errorf("failed to create version: %w", err)
	}

	if content != nil {
		v.Content = content
	}
	if metadata != nil {
		v.Metadata = metadata
	}

	if err := s.versionRepo.Create(ctx, v); err != nil {
		return nil, fmt.Errorf("failed to save version: %w", err)
	}

	return v, nil
}

// PublishVersion publishes a version
func (s *VersionService) PublishVersion(
	ctx context.Context,
	versionID string,
	publishedBy string,
) error {
	// 1. Get version
	version, err := s.versionRepo.GetByID(ctx, versionID)
	if err != nil {
		return fmt.Errorf("failed to get version: %w", err)
	}
	if version == nil {
		return ErrVersionNotFound
	}

	// 2. Check if resource exists and user is owner
	resource, err := s.resourceRepo.GetByID(ctx, version.ResourceID)
	if err != nil {
		return fmt.Errorf("failed to get resource: %w", err)
	}
	if resource.OwnerID != publishedBy {
		return ErrUnauthorizedVersion
	}

	// 3. Check if already published
	if version.Status == models.VersionStatusPublished {
		return errors.New("version is already published")
	}

	// 4. Publish version
	version.Publish(publishedBy)

	if err := s.versionRepo.Update(ctx, version); err != nil {
		return fmt.Errorf("failed to update version: %w", err)
	}

	// 5. Update resource's latest version if this is newer
	latest, err := s.versionRepo.GetLatest(ctx, version.ResourceID)
	if err != nil {
		return fmt.Errorf("failed to get latest version: %w", err)
	}

	if latest == nil || version.Compare(latest) > 0 {
		if err := s.resourceRepo.UpdateLatestVersion(ctx, version.ResourceID, version.Version); err != nil {
			return fmt.Errorf("failed to update resource latest version: %w", err)
		}
	}

	return nil
}

// DeprecateVersion deprecates a version
func (s *VersionService) DeprecateVersion(
	ctx context.Context,
	versionID string,
	deprecatedBy string,
	reason string,
) error {
	// 1. Get version
	version, err := s.versionRepo.GetByID(ctx, versionID)
	if err != nil {
		return fmt.Errorf("failed to get version: %w", err)
	}
	if version == nil {
		return ErrVersionNotFound
	}

	// 2. Check if resource exists and user is owner
	resource, err := s.resourceRepo.GetByID(ctx, version.ResourceID)
	if err != nil {
		return fmt.Errorf("failed to get resource: %w", err)
	}
	if resource.OwnerID != deprecatedBy {
		return ErrUnauthorizedVersion
	}

	// 3. Check if published
	if version.Status != models.VersionStatusPublished {
		return errors.New("only published versions can be deprecated")
	}

	// 4. Deprecate version
	version.Deprecate()
	version.Changelog = version.Changelog + "\n\n[Deprecated] Reason: " + reason

	if err := s.versionRepo.Update(ctx, version); err != nil {
		return fmt.Errorf("failed to update version: %w", err)
	}

	return nil
}

// YankVersion yanks (removes) a version
func (s *VersionService) YankVersion(
	ctx context.Context,
	versionID string,
	yankedBy string,
) error {
	// 1. Get version
	version, err := s.versionRepo.GetByID(ctx, versionID)
	if err != nil {
		return fmt.Errorf("failed to get version: %w", err)
	}
	if version == nil {
		return ErrVersionNotFound
	}

	// 2. Check if resource exists and user is owner
	resource, err := s.resourceRepo.GetByID(ctx, version.ResourceID)
	if err != nil {
		return fmt.Errorf("failed to get resource: %w", err)
	}
	if resource.OwnerID != yankedBy {
		return ErrUnauthorizedVersion
	}

	// 3. Yank version
	version.Yank()

	if err := s.versionRepo.Update(ctx, version); err != nil {
		return fmt.Errorf("failed to update version: %w", err)
	}

	return nil
}

// GetVersion gets a version by ID
func (s *VersionService) GetVersion(ctx context.Context, versionID string) (*models.ResourceVersion, error) {
	version, err := s.versionRepo.GetByID(ctx, versionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get version: %w", err)
	}
	if version == nil {
		return nil, ErrVersionNotFound
	}
	return version, nil
}

// GetVersionByResourceAndVersion gets a version by resource ID and version string
func (s *VersionService) GetVersionByResourceAndVersion(
	ctx context.Context,
	resourceID string,
	version string,
) (*models.ResourceVersion, error) {
	v, err := s.versionRepo.GetByResourceAndVersion(ctx, resourceID, version)
	if err != nil {
		return nil, fmt.Errorf("failed to get version: %w", err)
	}
	if v == nil {
		return nil, ErrVersionNotFound
	}
	return v, nil
}

// ListVersions lists all versions for a resource
func (s *VersionService) ListVersions(
	ctx context.Context,
	resourceID string,
	offset int,
	limit int,
) ([]*models.ResourceVersion, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	versions, total, err := s.versionRepo.ListByResource(ctx, resourceID, offset, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list versions: %w", err)
	}

	return versions, total, nil
}

// GetLatestVersion gets the latest published version for a resource
func (s *VersionService) GetLatestVersion(ctx context.Context, resourceID string) (*models.ResourceVersion, error) {
	version, err := s.versionRepo.GetLatest(ctx, resourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest version: %w", err)
	}
	if version == nil {
		return nil, ErrVersionNotFound
	}
	return version, nil
}

// UpdateVersionContent updates the content of a draft version
func (s *VersionService) UpdateVersionContent(
	ctx context.Context,
	versionID string,
	content []byte,
	metadata []byte,
	updatedBy string,
) (*models.ResourceVersion, error) {
	// 1. Get version
	version, err := s.versionRepo.GetByID(ctx, versionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get version: %w", err)
	}
	if version == nil {
		return nil, ErrVersionNotFound
	}

	// 2. Check if resource exists and user is owner
	resource, err := s.resourceRepo.GetByID(ctx, version.ResourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get resource: %w", err)
	}
	if resource.OwnerID != updatedBy {
		return nil, ErrUnauthorizedVersion
	}

	// 3. Check if draft
	if version.Status != models.VersionStatusDraft {
		return nil, ErrCannotModifyPublished
	}

	// 4. Update content
	if content != nil {
		version.Content = content
	}
	if metadata != nil {
		version.Metadata = metadata
	}

	if err := s.versionRepo.Update(ctx, version); err != nil {
		return nil, fmt.Errorf("failed to update version: %w", err)
	}

	return version, nil
}

// UpdateChangelog updates the changelog of a version
func (s *VersionService) UpdateChangelog(
	ctx context.Context,
	versionID string,
	changelog string,
	updatedBy string,
) (*models.ResourceVersion, error) {
	// 1. Get version
	version, err := s.versionRepo.GetByID(ctx, versionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get version: %w", err)
	}
	if version == nil {
		return nil, ErrVersionNotFound
	}

	// 2. Check if resource exists and user is owner
	resource, err := s.resourceRepo.GetByID(ctx, version.ResourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get resource: %w", err)
	}
	if resource.OwnerID != updatedBy {
		return nil, ErrUnauthorizedVersion
	}

	// 3. Update changelog
	version.Changelog = changelog

	if err := s.versionRepo.Update(ctx, version); err != nil {
		return nil, fmt.Errorf("failed to update version: %w", err)
	}

	return version, nil
}

// CompareVersions compares two versions and returns the comparison result
func (s *VersionService) CompareVersions(version1, version2 string) (int, error) {
	if !models.IsValidSemver(version1) {
		return 0, fmt.Errorf("%w: %s", ErrInvalidVersion, version1)
	}
	if !models.IsValidSemver(version2) {
		return 0, fmt.Errorf("%w: %s", ErrInvalidVersion, version2)
	}

	return models.CompareSemver(version1, version2), nil
}

// SuggestNextVersion suggests the next version based on the change type
func (s *VersionService) SuggestNextVersion(
	ctx context.Context,
	resourceID string,
	changeType string, // "major", "minor", "patch"
) (string, error) {
	// 1. Get latest version
	latest, err := s.versionRepo.GetLatest(ctx, resourceID)
	if err != nil {
		return "", fmt.Errorf("failed to get latest version: %w", err)
	}

	latestVersion := "0.0.0"
	if latest != nil {
		latestVersion = latest.Version
	}

	// 2. Suggest next version
	switch changeType {
	case "major":
		return models.IncrementMajor(latestVersion)
	case "minor":
		return models.IncrementMinor(latestVersion)
	case "patch":
		return models.IncrementPatch(latestVersion)
	default:
		return models.IncrementPatch(latestVersion)
	}
}

// IncrementMajor increments the major version
func (s *VersionService) IncrementMajor(version string) (string, error) {
	if !models.IsValidSemver(version) {
		return "", fmt.Errorf("%w: %s", ErrInvalidVersion, version)
	}
	return models.IncrementMajor(version)
}

// IncrementMinor increments the minor version
func (s *VersionService) IncrementMinor(version string) (string, error) {
	if !models.IsValidSemver(version) {
		return "", fmt.Errorf("%w: %s", ErrInvalidVersion, version)
	}
	return models.IncrementMinor(version)
}

// IncrementPatch increments the patch version
func (s *VersionService) IncrementPatch(version string) (string, error) {
	if !models.IsValidSemver(version) {
		return "", fmt.Errorf("%w: %s", ErrInvalidVersion, version)
	}
	return models.IncrementPatch(version)
}
