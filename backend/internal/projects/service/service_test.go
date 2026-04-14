// Package service provides tests for project service
package service

import (
	"context"
	"testing"

	"gaas-platform/backend/internal/projects/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepository is a mock implementation of repository.Repository
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Create(ctx context.Context, project *domain.Project) error {
	args := m.Called(ctx, project)
	return args.Error(0)
}

func (m *MockRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Project), args.Error(1)
}

func (m *MockRepository) ListByOwner(ctx context.Context, ownerID string, page, limit int) ([]domain.Project, int64, error) {
	args := m.Called(ctx, ownerID, page, limit)
	return args.Get(0).([]domain.Project), args.Get(1).(int64), args.Error(2)
}

func (m *MockRepository) Update(ctx context.Context, project *domain.Project) error {
	args := m.Called(ctx, project)
	return args.Error(0)
}

func (m *MockRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRepository) CountByOwner(ctx context.Context, ownerID string) (int64, error) {
	args := m.Called(ctx, ownerID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRepository) AddMember(ctx context.Context, member *domain.Member) error {
	args := m.Called(ctx, member)
	return args.Error(0)
}

func (m *MockRepository) RemoveMember(ctx context.Context, projectID uuid.UUID, keycloakID string) error {
	args := m.Called(ctx, projectID, keycloakID)
	return args.Error(0)
}

func (m *MockRepository) ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.Member, error) {
	args := m.Called(ctx, projectID)
	return args.Get(0).([]domain.Member), args.Error(1)
}

func (m *MockRepository) GetMember(ctx context.Context, projectID uuid.UUID, keycloakID string) (*domain.Member, error) {
	args := m.Called(ctx, projectID, keycloakID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Member), args.Error(1)
}

func (m *MockRepository) CountByOwnerAndStatus(ctx context.Context, ownerID string, status string) (int64, error) {
	args := m.Called(ctx, ownerID, status)
	return args.Get(0).(int64), args.Error(1)
}

func TestCreateProject(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	req := &CreateProjectRequest{
		Name:    "Test Project",
		OwnerID: "user_123",
	}

	mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.Project")).Return(nil)

	project, err := svc.CreateProject(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, project)
	assert.Equal(t, "Test Project", project.Name)
	assert.Equal(t, "user_123", project.OwnerID)
	mockRepo.AssertExpectations(t)
}

func TestGetProject(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	projectID := uuid.New()
	expectedProject := &domain.Project{
		ID:      projectID,
		Name:    "Test Project",
		OwnerID: "user_123",
	}

	mockRepo.On("GetByID", ctx, projectID).Return(expectedProject, nil)

	project, err := svc.GetProject(ctx, projectID)

	assert.NoError(t, err)
	assert.Equal(t, expectedProject, project)
	mockRepo.AssertExpectations(t)
}

func TestListProjects(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	req := &ListProjectsRequest{
		OwnerID: "user_123",
		Page:    1,
		Limit:   10,
	}

	expectedProjects := []domain.Project{
		{ID: uuid.New(), Name: "Project 1", OwnerID: "user_123"},
		{ID: uuid.New(), Name: "Project 2", OwnerID: "user_123"},
	}

	mockRepo.On("ListByOwner", ctx, "user_123", 1, 10).Return(expectedProjects, int64(2), nil)

	resp, err := svc.ListProjects(ctx, req)

	assert.NoError(t, err)
	assert.Len(t, resp.Projects, 2)
	assert.Equal(t, int64(2), resp.Total)
	assert.Equal(t, 1, resp.Page)
	assert.Equal(t, 10, resp.Limit)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProject(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	projectID := uuid.New()
	existingProject := &domain.Project{
		ID:      projectID,
		Name:    "Old Name",
		OwnerID: "user_123",
	}

	req := &UpdateProjectRequest{
		Name: "New Name",
	}

	mockRepo.On("GetByID", ctx, projectID).Return(existingProject, nil)
	mockRepo.On("Update", ctx, mock.AnythingOfType("*domain.Project")).Return(nil)

	project, err := svc.UpdateProject(ctx, projectID, req)

	assert.NoError(t, err)
	assert.Equal(t, "New Name", project.Name)
	mockRepo.AssertExpectations(t)
}

func TestUpdateProject_NotFound(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	projectID := uuid.New()
	req := &UpdateProjectRequest{
		Name: "New Name",
	}

	mockRepo.On("GetByID", ctx, projectID).Return(nil, nil)

	project, err := svc.UpdateProject(ctx, projectID, req)

	assert.Error(t, err)
	assert.Nil(t, project)
	assert.Equal(t, "project not found", err.Error())
	mockRepo.AssertExpectations(t)
}

func TestDeleteProject(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	projectID := uuid.New()

	mockRepo.On("Delete", ctx, projectID).Return(nil)

	err := svc.DeleteProject(ctx, projectID)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestCountByOwner(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	mockRepo.On("CountByOwner", ctx, "user_123").Return(int64(5), nil)

	count, err := svc.CountByOwner(ctx, "user_123")

	assert.NoError(t, err)
	assert.Equal(t, int64(5), count)
	mockRepo.AssertExpectations(t)
}

func TestAddMember(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	projectID := uuid.New()
	project := &domain.Project{
		ID:      projectID,
		Name:    "Test Project",
		OwnerID: "user_123",
	}

	req := &AddMemberRequest{
		ProjectID:  projectID,
		KeycloakID: "user_456",
		Role:       "admin",
	}

	mockRepo.On("GetByID", ctx, projectID).Return(project, nil)
	mockRepo.On("GetMember", ctx, projectID, "user_456").Return(nil, nil)
	mockRepo.On("AddMember", ctx, mock.AnythingOfType("*domain.Member")).Return(nil)

	member, err := svc.AddMember(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, member)
	assert.Equal(t, "user_456", member.KeycloakID)
	assert.Equal(t, "admin", member.Role)
	mockRepo.AssertExpectations(t)
}

func TestAddMember_AlreadyExists(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	projectID := uuid.New()
	project := &domain.Project{
		ID:      projectID,
		Name:    "Test Project",
		OwnerID: "user_123",
	}
	existingMember := &domain.Member{
		ID:         uuid.New(),
		ProjectID:  projectID,
		KeycloakID: "user_456",
		Role:       "member",
	}

	req := &AddMemberRequest{
		ProjectID:  projectID,
		KeycloakID: "user_456",
		Role:       "admin",
	}

	mockRepo.On("GetByID", ctx, projectID).Return(project, nil)
	mockRepo.On("GetMember", ctx, projectID, "user_456").Return(existingMember, nil)

	member, err := svc.AddMember(ctx, req)

	assert.Error(t, err)
	assert.Nil(t, member)
	assert.Equal(t, "member already exists", err.Error())
	mockRepo.AssertExpectations(t)
}

func TestRemoveMember(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	projectID := uuid.New()
	project := &domain.Project{
		ID:      projectID,
		Name:    "Test Project",
		OwnerID: "user_123",
	}

	mockRepo.On("GetByID", ctx, projectID).Return(project, nil)
	mockRepo.On("RemoveMember", ctx, projectID, "user_456").Return(nil)

	err := svc.RemoveMember(ctx, projectID, "user_456")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestRemoveMember_CannotRemoveOwner(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	projectID := uuid.New()
	project := &domain.Project{
		ID:      projectID,
		Name:    "Test Project",
		OwnerID: "user_123",
	}

	mockRepo.On("GetByID", ctx, projectID).Return(project, nil)

	err := svc.RemoveMember(ctx, projectID, "user_123")

	assert.Error(t, err)
	assert.Equal(t, "cannot remove project owner", err.Error())
	mockRepo.AssertExpectations(t)
}

func TestListMembers(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	ctx := context.Background()

	projectID := uuid.New()
	project := &domain.Project{
		ID:      projectID,
		Name:    "Test Project",
		OwnerID: "user_123",
	}

	expectedMembers := []domain.Member{
		{ID: uuid.New(), ProjectID: projectID, KeycloakID: "user_123", Role: "owner"},
		{ID: uuid.New(), ProjectID: projectID, KeycloakID: "user_456", Role: "admin"},
	}

	mockRepo.On("GetByID", ctx, projectID).Return(project, nil)
	mockRepo.On("ListMembers", ctx, projectID).Return(expectedMembers, nil)

	members, err := svc.ListMembers(ctx, projectID)

	assert.NoError(t, err)
	assert.Len(t, members, 2)
	mockRepo.AssertExpectations(t)
}
