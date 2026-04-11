// Package manager provides workspace management functionality
package manager

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/workspace/repository"
	"gaas-platform/backend/internal/workspace/types"
)

// Service provides workspace management operations
type Service struct {
	workspaceRepo   repository.FullWorkspaceRepository
	cliConfigRepo   repository.CLIConfigRepository
	ragConfigRepo   repository.RAGConfigRepository
	mcpServerRepo   repository.MCPServerRepository
	skillRepo       repository.SkillRepository
}

// NewService creates a new workspace manager service
func NewService(
	workspaceRepo repository.FullWorkspaceRepository,
	cliConfigRepo repository.CLIConfigRepository,
	ragConfigRepo repository.RAGConfigRepository,
	mcpServerRepo repository.MCPServerRepository,
	skillRepo repository.SkillRepository,
) *Service {
	return &Service{
		workspaceRepo: workspaceRepo,
		cliConfigRepo: cliConfigRepo,
		ragConfigRepo: ragConfigRepo,
		mcpServerRepo: mcpServerRepo,
		skillRepo:     skillRepo,
	}
}

// CreateWorkspaceRequest contains workspace creation parameters
type CreateWorkspaceRequest struct {
	Name        string                `json:"name" binding:"required,max=256"`
	OwnerID     string                `json:"owner_id" binding:"required"`
	Description string                `json:"description" binding:"max=1024"`
	Settings    types.WorkspaceSettings `json:"settings"`
}

// CreateWorkspace creates a new workspace
func (s *Service) CreateWorkspace(ctx context.Context, req *CreateWorkspaceRequest) (*types.Workspace, error) {
	workspace := &types.Workspace{
		ID:          generateID("ws"),
		Name:        req.Name,
		OwnerID:     req.OwnerID,
		Description: req.Description,
		Settings:    req.Settings,
		Status:      types.WorkspaceStatusActive,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Apply default settings
	if workspace.Settings.MaxMembers == 0 {
		workspace.Settings.MaxMembers = 10
	}
	if workspace.Settings.MaxStorageGB == 0 {
		workspace.Settings.MaxStorageGB = 100
	}

	if err := s.workspaceRepo.Create(ctx, workspace); err != nil {
		return nil, fmt.Errorf("failed to create workspace: %w", err)
	}

	// Add owner as admin member
	member := &types.WorkspaceMember{
		ID:          generateID("wsm"),
		WorkspaceID: workspace.ID,
		UserID:      req.OwnerID,
		Role:        types.WorkspaceRoleOwner,
		JoinedAt:    time.Now(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.workspaceRepo.AddMember(ctx, member); err != nil {
		return nil, fmt.Errorf("failed to add owner as member: %w", err)
	}

	return workspace, nil
}

// GetWorkspace retrieves a workspace by ID
func (s *Service) GetWorkspace(ctx context.Context, id string) (*types.Workspace, error) {
	workspace, err := s.workspaceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get workspace: %w", err)
	}
	if workspace == nil {
		return nil, fmt.Errorf("workspace not found")
	}
	return workspace, nil
}

// ListWorkspaces lists workspaces for an owner
func (s *Service) ListWorkspaces(ctx context.Context, ownerID string, offset, limit int) ([]types.Workspace, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.workspaceRepo.GetByOwner(ctx, ownerID, offset, limit)
}

// UpdateWorkspaceRequest contains workspace update parameters
type UpdateWorkspaceRequest struct {
	Name        *string                `json:"name,omitempty" binding:"omitempty,max=256"`
	Description *string                `json:"description,omitempty" binding:"omitempty,max=1024"`
	Settings    *types.WorkspaceSettings `json:"settings,omitempty"`
}

// UpdateWorkspace updates a workspace
func (s *Service) UpdateWorkspace(ctx context.Context, id string, req *UpdateWorkspaceRequest) (*types.Workspace, error) {
	workspace, err := s.workspaceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get workspace: %w", err)
	}
	if workspace == nil {
		return nil, fmt.Errorf("workspace not found")
	}

	if req.Name != nil {
		workspace.Name = *req.Name
	}
	if req.Description != nil {
		workspace.Description = *req.Description
	}
	if req.Settings != nil {
		workspace.Settings = *req.Settings
	}

	workspace.UpdatedAt = time.Now()

	if err := s.workspaceRepo.Update(ctx, workspace); err != nil {
		return nil, fmt.Errorf("failed to update workspace: %w", err)
	}

	return workspace, nil
}

// DeleteWorkspace deletes a workspace
func (s *Service) DeleteWorkspace(ctx context.Context, id string) error {
	if err := s.workspaceRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete workspace: %w", err)
	}
	return nil
}

// AddMemberRequest contains member addition parameters
type AddMemberRequest struct {
	UserID string              `json:"user_id" binding:"required"`
	Role   types.WorkspaceRole `json:"role" binding:"required"`
}

// AddMember adds a member to a workspace
func (s *Service) AddMember(ctx context.Context, workspaceID string, req *AddMemberRequest) (*types.WorkspaceMember, error) {
	// Check workspace exists
	workspace, err := s.workspaceRepo.GetByID(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get workspace: %w", err)
	}
	if workspace == nil {
		return nil, fmt.Errorf("workspace not found")
	}

	// Check member limit
	members, err := s.workspaceRepo.GetMembers(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get members: %w", err)
	}
	if len(members) >= workspace.Settings.MaxMembers {
		return nil, fmt.Errorf("workspace member limit reached")
	}

	// Check if already a member
	existing, err := s.workspaceRepo.GetMember(ctx, workspaceID, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing member: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("user is already a member of this workspace")
	}

	member := &types.WorkspaceMember{
		ID:          generateID("wsm"),
		WorkspaceID: workspaceID,
		UserID:      req.UserID,
		Role:        req.Role,
		JoinedAt:    time.Now(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.workspaceRepo.AddMember(ctx, member); err != nil {
		return nil, fmt.Errorf("failed to add member: %w", err)
	}

	return member, nil
}

// RemoveMember removes a member from a workspace
func (s *Service) RemoveMember(ctx context.Context, workspaceID, userID string) error {
	// Cannot remove owner
	member, err := s.workspaceRepo.GetMember(ctx, workspaceID, userID)
	if err != nil {
		return fmt.Errorf("failed to get member: %w", err)
	}
	if member == nil {
		return fmt.Errorf("member not found")
	}
	if member.Role == types.WorkspaceRoleOwner {
		return fmt.Errorf("cannot remove workspace owner")
	}

	if err := s.workspaceRepo.RemoveMember(ctx, workspaceID, userID); err != nil {
		return fmt.Errorf("failed to remove member: %w", err)
	}
	return nil
}

// UpdateMemberRole updates a member's role
func (s *Service) UpdateMemberRole(ctx context.Context, workspaceID, userID string, role types.WorkspaceRole) error {
	// Cannot change owner's role
	member, err := s.workspaceRepo.GetMember(ctx, workspaceID, userID)
	if err != nil {
		return fmt.Errorf("failed to get member: %w", err)
	}
	if member == nil {
		return fmt.Errorf("member not found")
	}
	if member.Role == types.WorkspaceRoleOwner {
		return fmt.Errorf("cannot change owner's role")
	}

	if err := s.workspaceRepo.UpdateMemberRole(ctx, workspaceID, userID, role); err != nil {
		return fmt.Errorf("failed to update member role: %w", err)
	}
	return nil
}

// GetMembers retrieves all members of a workspace
func (s *Service) GetMembers(ctx context.Context, workspaceID string) ([]types.WorkspaceMember, error) {
	return s.workspaceRepo.GetMembers(ctx, workspaceID)
}

// CheckPermission checks if a user has a specific permission in a workspace
func (s *Service) CheckPermission(ctx context.Context, workspaceID, userID string, requiredRole types.WorkspaceRole) (bool, error) {
	member, err := s.workspaceRepo.GetMember(ctx, workspaceID, userID)
	if err != nil {
		return false, err
	}
	if member == nil {
		return false, nil
	}

	// Owner has all permissions
	if member.Role == types.WorkspaceRoleOwner {
		return true, nil
	}

	// Admin has all permissions except owner-only actions
	if member.Role == types.WorkspaceRoleAdmin && requiredRole != types.WorkspaceRoleOwner {
		return true, nil
	}

	// Member only has member permissions
	return member.Role == requiredRole, nil
}

// generateID generates a unique ID with prefix
func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
