// Package service provides RBAC (Role-Based Access Control) services
package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/admin/repository"
	"gaas-platform/backend/internal/admin/types"
)

// RBACService provides role-based access control functionality
type RBACService struct {
	permissionRepo     repository.PermissionRepository
	rolePermissionRepo repository.RolePermissionRepository
	adminRepo          repository.AdminRepository
}

// NewRBACService creates a new RBAC service
func NewRBACService(
	permissionRepo repository.PermissionRepository,
	rolePermissionRepo repository.RolePermissionRepository,
	adminRepo repository.AdminRepository,
) *RBACService {
	return &RBACService{
		permissionRepo:     permissionRepo,
		rolePermissionRepo: rolePermissionRepo,
		adminRepo:          adminRepo,
	}
}

// CreatePermissionRequest contains permission creation parameters
type CreatePermissionRequest struct {
	Name        string `json:"name" binding:"required,max=128"`
	Code        string `json:"code" binding:"required,max=64"`
	Description string `json:"description" binding:"max=512"`
	Category    string `json:"category" binding:"required,max=32"`
}

// CreatePermission creates a new permission
func (s *RBACService) CreatePermission(ctx context.Context, req *CreatePermissionRequest) (*types.Permission, error) {
	// Check if code exists
	existing, err := s.permissionRepo.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, fmt.Errorf("failed to check permission code: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("permission code already exists")
	}

	permission := &types.Permission{
		ID:          generateID("perm"),
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Category:    req.Category,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.permissionRepo.Create(ctx, permission); err != nil {
		return nil, fmt.Errorf("failed to create permission: %w", err)
	}

	return permission, nil
}

// GetPermission retrieves a permission by ID
func (s *RBACService) GetPermission(ctx context.Context, id string) (*types.Permission, error) {
	permission, err := s.permissionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get permission: %w", err)
	}
	if permission == nil {
		return nil, fmt.Errorf("permission not found")
	}
	return permission, nil
}

// GetPermissionByCode retrieves a permission by code
func (s *RBACService) GetPermissionByCode(ctx context.Context, code string) (*types.Permission, error) {
	permission, err := s.permissionRepo.GetByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to get permission: %w", err)
	}
	if permission == nil {
		return nil, fmt.Errorf("permission not found")
	}
	return permission, nil
}

// ListPermissions lists all permissions with pagination
func (s *RBACService) ListPermissions(ctx context.Context, offset, limit int) ([]types.Permission, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.permissionRepo.List(ctx, offset, limit)
}

// ListPermissionsByCategory lists permissions by category
func (s *RBACService) ListPermissionsByCategory(ctx context.Context, category string) ([]types.Permission, error) {
	return s.permissionRepo.ListByCategory(ctx, category)
}

// UpdatePermissionRequest contains permission update parameters
type UpdatePermissionRequest struct {
	Name        *string `json:"name,omitempty" binding:"omitempty,max=128"`
	Description *string `json:"description,omitempty" binding:"omitempty,max=512"`
	Category    *string `json:"category,omitempty" binding:"omitempty,max=32"`
}

// UpdatePermission updates a permission
func (s *RBACService) UpdatePermission(ctx context.Context, id string, req *UpdatePermissionRequest) (*types.Permission, error) {
	permission, err := s.permissionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get permission: %w", err)
	}
	if permission == nil {
		return nil, fmt.Errorf("permission not found")
	}

	if req.Name != nil {
		permission.Name = *req.Name
	}
	if req.Description != nil {
		permission.Description = *req.Description
	}
	if req.Category != nil {
		permission.Category = *req.Category
	}

	permission.UpdatedAt = time.Now()

	if err := s.permissionRepo.Update(ctx, permission); err != nil {
		return nil, fmt.Errorf("failed to update permission: %w", err)
	}

	return permission, nil
}

// DeletePermission deletes a permission
func (s *RBACService) DeletePermission(ctx context.Context, id string) error {
	permission, err := s.permissionRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get permission: %w", err)
	}
	if permission == nil {
		return fmt.Errorf("permission not found")
	}

	if err := s.permissionRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete permission: %w", err)
	}

	return nil
}

// GetRolePermissions retrieves all permissions for a role
func (s *RBACService) GetRolePermissions(ctx context.Context, role string) ([]types.Permission, error) {
	return s.rolePermissionRepo.GetRolePermissions(ctx, role)
}

// AssignPermissionRequest contains permission assignment parameters
type AssignPermissionRequest struct {
	Role         string `json:"role" binding:"required"`
	PermissionID string `json:"permission_id" binding:"required"`
}

// AssignPermission assigns a permission to a role
func (s *RBACService) AssignPermission(ctx context.Context, req *AssignPermissionRequest) error {
	// Verify permission exists
	permission, err := s.permissionRepo.GetByID(ctx, req.PermissionID)
	if err != nil {
		return fmt.Errorf("failed to get permission: %w", err)
	}
	if permission == nil {
		return fmt.Errorf("permission not found")
	}

	// Check if already assigned
	hasPermission, err := s.rolePermissionRepo.HasPermission(ctx, req.Role, permission.Code)
	if err != nil {
		return fmt.Errorf("failed to check permission: %w", err)
	}
	if hasPermission {
		return fmt.Errorf("permission already assigned to role")
	}

	if err := s.rolePermissionRepo.AssignPermission(ctx, req.Role, req.PermissionID); err != nil {
		return fmt.Errorf("failed to assign permission: %w", err)
	}

	return nil
}

// RevokePermission revokes a permission from a role
func (s *RBACService) RevokePermission(ctx context.Context, role string, permissionID string) error {
	if err := s.rolePermissionRepo.RevokePermission(ctx, role, permissionID); err != nil {
		return fmt.Errorf("failed to revoke permission: %w", err)
	}
	return nil
}

// HasPermission checks if a role has a specific permission
func (s *RBACService) HasPermission(ctx context.Context, role string, permissionCode string) (bool, error) {
	return s.rolePermissionRepo.HasPermission(ctx, role, permissionCode)
}

// AdminHasPermission checks if an admin has a specific permission
func (s *RBACService) AdminHasPermission(ctx context.Context, adminID string, permissionCode string) (bool, error) {
	admin, err := s.adminRepo.GetByID(ctx, adminID)
	if err != nil {
		return false, fmt.Errorf("failed to get admin: %w", err)
	}
	if admin == nil {
		return false, fmt.Errorf("admin not found")
	}

	// Super admin has all permissions
	if admin.Role == types.AdminRoleSuper {
		return true, nil
	}

	// Inactive or locked admins have no permissions
	if admin.Status != types.AdminStatusActive {
		return false, nil
	}

	return s.rolePermissionRepo.HasPermission(ctx, string(admin.Role), permissionCode)
}

// GetAdminPermissions retrieves all permissions for an admin
func (s *RBACService) GetAdminPermissions(ctx context.Context, adminID string) ([]types.Permission, error) {
	admin, err := s.adminRepo.GetByID(ctx, adminID)
	if err != nil {
		return nil, fmt.Errorf("failed to get admin: %w", err)
	}
	if admin == nil {
		return nil, fmt.Errorf("admin not found")
	}

	// Super admin has all permissions
	if admin.Role == types.AdminRoleSuper {
		perms, _, err := s.permissionRepo.List(ctx, 0, 1000)
		return perms, err
	}

	// Inactive or locked admins have no permissions
	if admin.Status != types.AdminStatusActive {
		return []types.Permission{}, nil
	}

	return s.rolePermissionRepo.GetRolePermissions(ctx, string(admin.Role))
}

// GetRoleList returns the list of available roles
func (s *RBACService) GetRoleList() []types.AdminRole {
	return []types.AdminRole{
		types.AdminRoleSuper,
		types.AdminRoleAdmin,
		types.AdminRoleOperator,
		types.AdminRoleFinance,
		types.AdminRoleSupport,
		types.AdminRoleAudit,
	}
}

// GetRoleDisplayName returns the display name for a role
func (s *RBACService) GetRoleDisplayName(role types.AdminRole) string {
	switch role {
	case types.AdminRoleSuper:
		return "超级管理员"
	case types.AdminRoleAdmin:
		return "管理员"
	case types.AdminRoleOperator:
		return "运营"
	case types.AdminRoleFinance:
		return "财务"
	case types.AdminRoleSupport:
		return "客服"
	case types.AdminRoleAudit:
		return "审计"
	default:
		return "未知"
	}
}

// GetDefaultRolePermissions returns the default permissions for a role
func (s *RBACService) GetDefaultRolePermissions(role types.AdminRole) []string {
	switch role {
	case types.AdminRoleSuper:
		// Super admin has all permissions
		return []string{"*"}
	case types.AdminRoleAdmin:
		return []string{
			"user:read", "user:write",
			"admin:read", "admin:write",
			"permission:read", "permission:write",
			"config:read", "config:write",
			"audit:read",
			"system:read", "system:write",
		}
	case types.AdminRoleOperator:
		return []string{
			"user:read", "user:write",
			"content:read", "content:write",
			"audit:read",
		}
	case types.AdminRoleFinance:
		return []string{
			"user:read",
			"finance:read", "finance:write",
			"audit:read",
		}
	case types.AdminRoleSupport:
		return []string{
			"user:read", "user:write",
			"ticket:read", "ticket:write",
			"audit:read",
		}
	case types.AdminRoleAudit:
		return []string{
			"audit:read", "audit:write",
			"user:read",
			"system:read",
		}
	default:
		return []string{}
	}
}

// InitDefaultRolePermissions initializes default permissions for all roles
func (s *RBACService) InitDefaultRolePermissions(ctx context.Context) error {
	roles := s.GetRoleList()

	for _, role := range roles {
		// Skip super admin (has all permissions implicitly)
		if role == types.AdminRoleSuper {
			continue
		}

		permissions := s.GetDefaultRolePermissions(role)
		for _, code := range permissions {
			// Find permission by code
			permission, err := s.permissionRepo.GetByCode(ctx, code)
			if err != nil {
				continue
			}
			if permission == nil {
				continue
			}

			// Check if already assigned
			hasPermission, _ := s.rolePermissionRepo.HasPermission(ctx, string(role), code)
			if hasPermission {
				continue
			}

			// Assign permission
			_ = s.rolePermissionRepo.AssignPermission(ctx, string(role), permission.ID)
		}
	}

	return nil
}
