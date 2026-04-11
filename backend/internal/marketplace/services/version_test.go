package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"gaas-platform/backend/internal/marketplace/models"
)

// Mock implementations for Version Service
type mockVersionRepository struct {
	mock.Mock
}

func (m *mockVersionRepository) Create(ctx context.Context, version *models.ResourceVersion) error {
	args := m.Called(ctx, version)
	return args.Error(0)
}

func (m *mockVersionRepository) GetByID(ctx context.Context, id string) (*models.ResourceVersion, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ResourceVersion), args.Error(1)
}

func (m *mockVersionRepository) GetByResourceAndVersion(ctx context.Context, resourceID, version string) (*models.ResourceVersion, error) {
	args := m.Called(ctx, resourceID, version)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ResourceVersion), args.Error(1)
}

func (m *mockVersionRepository) ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*models.ResourceVersion, int64, error) {
	args := m.Called(ctx, resourceID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.ResourceVersion), args.Get(1).(int64), args.Error(2)
}

func (m *mockVersionRepository) GetLatest(ctx context.Context, resourceID string) (*models.ResourceVersion, error) {
	args := m.Called(ctx, resourceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ResourceVersion), args.Error(1)
}

func (m *mockVersionRepository) Update(ctx context.Context, version *models.ResourceVersion) error {
	args := m.Called(ctx, version)
	return args.Error(0)
}

func (m *mockVersionRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockVersionRepository) VersionExists(ctx context.Context, resourceID, version string) (bool, error) {
	args := m.Called(ctx, resourceID, version)
	return args.Bool(0), args.Error(1)
}

type mockResourceRepositoryForVersion struct {
	mock.Mock
}

func (m *mockResourceRepositoryForVersion) GetByID(ctx context.Context, id string) (*models.Resource, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Resource), args.Error(1)
}

func (m *mockResourceRepositoryForVersion) UpdateLatestVersion(ctx context.Context, resourceID, version string) error {
	args := m.Called(ctx, resourceID, version)
	return args.Error(0)
}

func setupVersionService() (*VersionService, *mockVersionRepository, *mockResourceRepositoryForVersion) {
	versionRepo := new(mockVersionRepository)
	resourceRepo := new(mockResourceRepositoryForVersion)

	service := NewVersionService(versionRepo, resourceRepo)

	return service, versionRepo, resourceRepo
}

func TestVersionService_CreateVersion_Success(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	versionRepo.On("VersionExists", ctx, "resource-1", "1.0.0").Return(false, nil)
	versionRepo.On("Create", ctx, mock.AnythingOfType("*models.ResourceVersion")).Return(nil)

	version, err := service.CreateVersion(ctx, "resource-1", "1.0.0", "Initial release", []byte("content"), []byte("metadata"), "user-1")

	assert.NoError(t, err)
	assert.NotNil(t, version)
	assert.Equal(t, "resource-1", version.ResourceID)
	assert.Equal(t, "1.0.0", version.Version)
	assert.Equal(t, "Initial release", version.Changelog)
	assert.Equal(t, models.VersionStatusDraft, version.Status)

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_CreateVersion_InvalidVersion(t *testing.T) {
	service, _, _ := setupVersionService()
	ctx := context.Background()

	version, err := service.CreateVersion(ctx, "resource-1", "invalid", "", nil, nil, "user-1")

	assert.Error(t, err)
	assert.Nil(t, version)
	assert.ErrorIs(t, err, ErrInvalidVersion)
}

func TestVersionService_CreateVersion_ResourceNotFound(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	resourceRepo.On("GetByID", ctx, "resource-1").Return(nil, nil)

	version, err := service.CreateVersion(ctx, "resource-1", "1.0.0", "", nil, nil, "user-1")

	assert.Error(t, err)
	assert.Nil(t, version)
	assert.Contains(t, err.Error(), "resource not found")

	resourceRepo.AssertExpectations(t)
	versionRepo.AssertNotCalled(t, "Create")
}

func TestVersionService_CreateVersion_Unauthorized(t *testing.T) {
	service, _, resourceRepo := setupVersionService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-2", // Different owner
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)

	version, err := service.CreateVersion(ctx, "resource-1", "1.0.0", "", nil, nil, "user-1")

	assert.Error(t, err)
	assert.Nil(t, version)
	assert.ErrorIs(t, err, ErrUnauthorizedVersion)

	resourceRepo.AssertExpectations(t)
}

func TestVersionService_CreateVersion_AlreadyExists(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	versionRepo.On("VersionExists", ctx, "resource-1", "1.0.0").Return(true, nil)

	version, err := service.CreateVersion(ctx, "resource-1", "1.0.0", "", nil, nil, "user-1")

	assert.Error(t, err)
	assert.Nil(t, version)
	assert.ErrorIs(t, err, ErrVersionExists)

	resourceRepo.AssertExpectations(t)
	versionRepo.AssertExpectations(t)
}

func TestVersionService_CreateVersion_VersionCheckError(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	versionRepo.On("VersionExists", ctx, "resource-1", "1.0.0").Return(false, errors.New("database error"))

	version, err := service.CreateVersion(ctx, "resource-1", "1.0.0", "", nil, nil, "user-1")

	assert.Error(t, err)
	assert.Nil(t, version)
	assert.Contains(t, err.Error(), "failed to check version existence")

	resourceRepo.AssertExpectations(t)
	versionRepo.AssertExpectations(t)
}

func TestVersionService_PublishVersion_Success(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Version:    "1.0.0",
		Status:     models.VersionStatusDraft,
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	versionRepo.On("Update", ctx, version).Return(nil)
	versionRepo.On("GetLatest", ctx, "resource-1").Return(nil, nil)
	resourceRepo.On("UpdateLatestVersion", ctx, "resource-1", "1.0.0").Return(nil)

	err := service.PublishVersion(ctx, "version-1", "user-1")

	assert.NoError(t, err)

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_PublishVersion_NotFound(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	versionRepo.On("GetByID", ctx, "version-1").Return(nil, nil)

	err := service.PublishVersion(ctx, "version-1", "user-1")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrVersionNotFound)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_PublishVersion_Unauthorized(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Status:     models.VersionStatusDraft,
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-2", // Different owner
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)

	err := service.PublishVersion(ctx, "version-1", "user-1")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrUnauthorizedVersion)

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_PublishVersion_AlreadyPublished(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Status:     models.VersionStatusPublished,
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)

	err := service.PublishVersion(ctx, "version-1", "user-1")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already published")

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_PublishVersion_UpdateLatestVersion(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-2",
		ResourceID: "resource-1",
		Version:    "2.0.0",
		Status:     models.VersionStatusDraft,
	}

	latestVersion := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Version:    "1.0.0",
		Status:     models.VersionStatusPublished,
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	versionRepo.On("GetByID", ctx, "version-2").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	versionRepo.On("Update", ctx, version).Return(nil)
	versionRepo.On("GetLatest", ctx, "resource-1").Return(latestVersion, nil)
	resourceRepo.On("UpdateLatestVersion", ctx, "resource-1", "2.0.0").Return(nil)

	err := service.PublishVersion(ctx, "version-2", "user-1")

	assert.NoError(t, err)

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_DeprecateVersion_Success(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Version:    "1.0.0",
		Status:     models.VersionStatusPublished,
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	versionRepo.On("Update", ctx, version).Return(nil)

	err := service.DeprecateVersion(ctx, "version-1", "user-1", "Deprecated")

	assert.NoError(t, err)

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_DeprecateVersion_NotFound(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	versionRepo.On("GetByID", ctx, "version-1").Return(nil, nil)

	err := service.DeprecateVersion(ctx, "version-1", "user-1", "Deprecated")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrVersionNotFound)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_DeprecateVersion_Unauthorized(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Status:     models.VersionStatusPublished,
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-2", // Different owner
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)

	err := service.DeprecateVersion(ctx, "version-1", "user-1", "Deprecated")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrUnauthorizedVersion)

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_DeprecateVersion_NotPublished(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Status:     models.VersionStatusDraft,
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)

	err := service.DeprecateVersion(ctx, "version-1", "user-1", "Deprecated")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only published versions can be deprecated")

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_YankVersion_Success(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Version:    "1.0.0",
		Status:     models.VersionStatusPublished,
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	versionRepo.On("Update", ctx, version).Return(nil)

	err := service.YankVersion(ctx, "version-1", "user-1")

	assert.NoError(t, err)
	assert.Equal(t, models.VersionStatusYanked, version.Status)

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_YankVersion_NotFound(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	versionRepo.On("GetByID", ctx, "version-1").Return(nil, nil)

	err := service.YankVersion(ctx, "version-1", "user-1")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrVersionNotFound)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_YankVersion_Unauthorized(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Status:     models.VersionStatusPublished,
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-2", // Different owner
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)

	err := service.YankVersion(ctx, "version-1", "user-1")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrUnauthorizedVersion)

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_GetVersion_Success(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Version:    "1.0.0",
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)

	result, err := service.GetVersion(ctx, "version-1")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, version.ID, result.ID)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_GetVersion_NotFound(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	versionRepo.On("GetByID", ctx, "version-1").Return(nil, nil)

	result, err := service.GetVersion(ctx, "version-1")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrVersionNotFound)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_GetVersionByResourceAndVersion_Success(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Version:    "1.0.0",
	}

	versionRepo.On("GetByResourceAndVersion", ctx, "resource-1", "1.0.0").Return(version, nil)

	result, err := service.GetVersionByResourceAndVersion(ctx, "resource-1", "1.0.0")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, version.ID, result.ID)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_GetVersionByResourceAndVersion_NotFound(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	versionRepo.On("GetByResourceAndVersion", ctx, "resource-1", "1.0.0").Return(nil, nil)

	result, err := service.GetVersionByResourceAndVersion(ctx, "resource-1", "1.0.0")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrVersionNotFound)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_ListVersions_Success(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	versions := []*models.ResourceVersion{
		{
			ID:         "version-1",
			ResourceID: "resource-1",
			Version:    "1.0.0",
		},
		{
			ID:         "version-2",
			ResourceID: "resource-1",
			Version:    "1.1.0",
		},
	}

	versionRepo.On("ListByResource", ctx, "resource-1", 0, 20).Return(versions, int64(2), nil)

	result, total, err := service.ListVersions(ctx, "resource-1", 0, 20)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(2), total)
	assert.Equal(t, 2, len(result))

	versionRepo.AssertExpectations(t)
}

func TestVersionService_ListVersions_InvalidLimit(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	versionRepo.On("ListByResource", ctx, "resource-1", 0, 20).Return([]*models.ResourceVersion{}, int64(0), nil)

	result, total, err := service.ListVersions(ctx, "resource-1", 0, 0) // Should default to 20

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(0), total)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_ListVersions_MaxLimit(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	versionRepo.On("ListByResource", ctx, "resource-1", 0, 100).Return([]*models.ResourceVersion{}, int64(0), nil)

	result, total, err := service.ListVersions(ctx, "resource-1", 0, 200) // Should be capped at 100

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(0), total)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_GetLatestVersion_Success(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Version:    "1.0.0",
	}

	versionRepo.On("GetLatest", ctx, "resource-1").Return(version, nil)

	result, err := service.GetLatestVersion(ctx, "resource-1")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, version.ID, result.ID)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_GetLatestVersion_NotFound(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	versionRepo.On("GetLatest", ctx, "resource-1").Return(nil, nil)

	result, err := service.GetLatestVersion(ctx, "resource-1")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrVersionNotFound)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_UpdateVersionContent_Success(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Status:     models.VersionStatusDraft,
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	versionRepo.On("Update", ctx, version).Return(nil)

	updatedVersion, err := service.UpdateVersionContent(ctx, "version-1", []byte("new content"), []byte("new metadata"), "user-1")

	assert.NoError(t, err)
	assert.NotNil(t, updatedVersion)

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_UpdateVersionContent_NotDraft(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Status:     models.VersionStatusPublished,
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)

	updatedVersion, err := service.UpdateVersionContent(ctx, "version-1", []byte("content"), nil, "user-1")

	assert.Error(t, err)
	assert.Nil(t, updatedVersion)
	assert.ErrorIs(t, err, ErrCannotModifyPublished)

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_UpdateChangelog_Success(t *testing.T) {
	service, versionRepo, resourceRepo := setupVersionService()
	ctx := context.Background()

	version := &models.ResourceVersion{
		ID:         "version-1",
		ResourceID: "resource-1",
		Changelog:  "Old changelog",
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "user-1",
	}

	versionRepo.On("GetByID", ctx, "version-1").Return(version, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	versionRepo.On("Update", ctx, version).Return(nil)

	updatedVersion, err := service.UpdateChangelog(ctx, "version-1", "New changelog", "user-1")

	assert.NoError(t, err)
	assert.NotNil(t, updatedVersion)
	assert.Equal(t, "New changelog", updatedVersion.Changelog)

	versionRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestVersionService_UpdateChangelog_NotFound(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	versionRepo.On("GetByID", ctx, "version-1").Return(nil, nil)

	version, err := service.UpdateChangelog(ctx, "version-1", "New changelog", "user-1")

	assert.Error(t, err)
	assert.Nil(t, version)
	assert.ErrorIs(t, err, ErrVersionNotFound)

	versionRepo.AssertExpectations(t)
}

func TestVersionService_CompareVersions(t *testing.T) {
	service, _, _ := setupVersionService()

	tests := []struct {
		name     string
		v1       string
		v2       string
		expected int
		wantErr  bool
	}{
		{
			name:     "v1 < v2",
			v1:       "1.0.0",
			v2:       "2.0.0",
			expected: -1,
			wantErr:  false,
		},
		{
			name:     "v1 > v2",
			v1:       "2.0.0",
			v2:       "1.0.0",
			expected: 1,
			wantErr:  false,
		},
		{
			name:     "v1 = v2",
			v1:       "1.0.0",
			v2:       "1.0.0",
			expected: 0,
			wantErr:  false,
		},
		{
			name:     "invalid v1",
			v1:       "invalid",
			v2:       "1.0.0",
			expected: 0,
			wantErr:  true,
		},
		{
			name:     "invalid v2",
			v1:       "1.0.0",
			v2:       "invalid",
			expected: 0,
			wantErr:  true,
		},
		{
			name:     "patch comparison",
			v1:       "1.0.1",
			v2:       "1.0.0",
			expected: 1,
			wantErr:  false,
		},
		{
			name:     "minor comparison",
			v1:       "1.1.0",
			v2:       "1.0.0",
			expected: 1,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.CompareVersions(tt.v1, tt.v2)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestVersionService_SuggestNextVersion(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	latestVersion := &models.ResourceVersion{
		ID:      "version-1",
		Version: "1.2.3",
	}

	versionRepo.On("GetLatest", ctx, "resource-1").Return(latestVersion, nil)

	tests := []struct {
		name       string
		changeType string
		expected   string
	}{
		{
			name:       "major bump",
			changeType: "major",
			expected:   "2.0.0",
		},
		{
			name:       "minor bump",
			changeType: "minor",
			expected:   "1.3.0",
		},
		{
			name:       "patch bump",
			changeType: "patch",
			expected:   "1.2.4",
		},
		{
			name:       "default to patch",
			changeType: "unknown",
			expected:   "1.2.4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.SuggestNextVersion(ctx, "resource-1", tt.changeType)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}

	versionRepo.AssertExpectations(t)
}

func TestVersionService_SuggestNextVersion_NoExistingVersion(t *testing.T) {
	service, versionRepo, _ := setupVersionService()
	ctx := context.Background()

	versionRepo.On("GetLatest", ctx, "resource-1").Return(nil, nil)

	result, err := service.SuggestNextVersion(ctx, "resource-1", "major")

	assert.NoError(t, err)
	assert.Equal(t, "1.0.0", result) // Should start from 1.0.0

	versionRepo.AssertExpectations(t)
}

func TestVersionService_IncrementMajor(t *testing.T) {
	service, _, _ := setupVersionService()

	tests := []struct {
		name     string
		version  string
		expected string
		wantErr  bool
	}{
		{
			name:     "1.0.0 -> 2.0.0",
			version:  "1.0.0",
			expected: "2.0.0",
			wantErr:  false,
		},
		{
			name:     "0.5.3 -> 1.0.0",
			version:  "0.5.3",
			expected: "1.0.0",
			wantErr:  false,
		},
		{
			name:     "invalid version",
			version:  "invalid",
			expected: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.IncrementMajor(tt.version)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestVersionService_IncrementMinor(t *testing.T) {
	service, _, _ := setupVersionService()

	tests := []struct {
		name     string
		version  string
		expected string
		wantErr  bool
	}{
		{
			name:     "1.0.0 -> 1.1.0",
			version:  "1.0.0",
			expected: "1.1.0",
			wantErr:  false,
		},
		{
			name:     "1.5.3 -> 1.6.0",
			version:  "1.5.3",
			expected: "1.6.0",
			wantErr:  false,
		},
		{
			name:     "invalid version",
			version:  "invalid",
			expected: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.IncrementMinor(tt.version)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestVersionService_IncrementPatch(t *testing.T) {
	service, _, _ := setupVersionService()

	tests := []struct {
		name     string
		version  string
		expected string
		wantErr  bool
	}{
		{
			name:     "1.0.0 -> 1.0.1",
			version:  "1.0.0",
			expected: "1.0.1",
			wantErr:  false,
		},
		{
			name:     "1.5.3 -> 1.5.4",
			version:  "1.5.3",
			expected: "1.5.4",
			wantErr:  false,
		},
		{
			name:     "invalid version",
			version:  "invalid",
			expected: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.IncrementPatch(tt.version)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}
