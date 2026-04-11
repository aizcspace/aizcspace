// Package domain provides tests for project domain models
package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewProject(t *testing.T) {
	project := NewProject("Test Project", "user_123")

	assert.NotEqual(t, uuid.Nil, project.ID)
	assert.Equal(t, "Test Project", project.Name)
	assert.Equal(t, "user_123", project.OwnerID)
	assert.Equal(t, string(ProjectStatusPending), project.Status)
	assert.Equal(t, "main", project.DefaultBranch)
	assert.NotZero(t, project.CreatedAt)
	assert.NotZero(t, project.UpdatedAt)
}

func TestProjectUpdate(t *testing.T) {
	project := NewProject("Original Name", "user_123")
	originalUpdatedAt := project.UpdatedAt

	description := "Updated description"
	category := "AI"
	project.Update("Updated Name", &description, &category, string(ProjectStatusActive))

	assert.Equal(t, "Updated Name", project.Name)
	assert.Equal(t, &description, project.Description)
	assert.Equal(t, &category, project.Category)
	assert.Equal(t, string(ProjectStatusActive), project.Status)
	assert.True(t, project.UpdatedAt.After(originalUpdatedAt))
}

func TestProjectUpdateGitlabInfo(t *testing.T) {
	project := NewProject("Test", "user_123")

	gitlabID := int64(12345)
	repoURL := "https://gitlab.com/test/repo"
	project.UpdateGitlabInfo(&gitlabID, &repoURL, "develop")

	assert.Equal(t, &gitlabID, project.GitlabProjectID)
	assert.Equal(t, &repoURL, project.GitlabRepoURL)
	assert.Equal(t, "develop", project.DefaultBranch)
}

func TestProjectAddMember(t *testing.T) {
	project := NewProject("Test", "user_123")

	member := project.AddMember("user_456", "admin")

	assert.NotEqual(t, uuid.Nil, member.ID)
	assert.Equal(t, project.ID, member.ProjectID)
	assert.Equal(t, "user_456", member.KeycloakID)
	assert.Equal(t, "admin", member.Role)
	assert.Len(t, project.Members, 1)
}

func TestProjectRemoveMember(t *testing.T) {
	project := NewProject("Test", "user_123")
	project.AddMember("user_456", "admin")
	project.AddMember("user_789", "member")

	removed := project.RemoveMember("user_456")

	assert.True(t, removed)
	assert.Len(t, project.Members, 1)
	assert.Equal(t, "user_789", project.Members[0].KeycloakID)
}

func TestProjectRemoveMember_NotFound(t *testing.T) {
	project := NewProject("Test", "user_123")
	project.AddMember("user_456", "admin")

	removed := project.RemoveMember("user_not_exist")

	assert.False(t, removed)
	assert.Len(t, project.Members, 1)
}

func TestProjectHasMember(t *testing.T) {
	project := NewProject("Test", "user_123")
	project.AddMember("user_456", "admin")

	assert.True(t, project.HasMember("user_456"))
	assert.False(t, project.HasMember("user_not_exist"))
}

func TestProjectIsOwner(t *testing.T) {
	project := NewProject("Test", "user_123")

	assert.True(t, project.IsOwner("user_123"))
	assert.False(t, project.IsOwner("user_456"))
}

func TestNewMember(t *testing.T) {
	projectID := uuid.New()
	member := NewMember(projectID, "user_123", "admin")

	assert.NotEqual(t, uuid.Nil, member.ID)
	assert.Equal(t, projectID, member.ProjectID)
	assert.Equal(t, "user_123", member.KeycloakID)
	assert.Equal(t, "admin", member.Role)
}

func TestNewMember_DefaultRole(t *testing.T) {
	projectID := uuid.New()
	member := NewMember(projectID, "user_123", "")

	assert.Equal(t, "member", member.Role)
}

func TestMemberUpdateRole(t *testing.T) {
	projectID := uuid.New()
	member := NewMember(projectID, "user_123", "member")

	member.UpdateRole("admin")

	assert.Equal(t, "admin", member.Role)
}

func TestTableNames(t *testing.T) {
	project := Project{}
	assert.Equal(t, "projects", project.TableName())

	member := Member{}
	assert.Equal(t, "project_members", member.TableName())
}
