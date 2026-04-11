// Package service provides admin management services
package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"gaas-platform/backend/internal/admin/repository"
	"gaas-platform/backend/internal/admin/types"
	"golang.org/x/crypto/bcrypt"
)

// AdminService provides admin management functionality
type AdminService struct {
	adminRepo          repository.AdminRepository
	permissionRepo     repository.PermissionRepository
	rolePermissionRepo repository.RolePermissionRepository
	auditLogRepo       repository.AuditLogRepository
	loginAttemptRepo   repository.LoginAttemptRepository
	tokenMap           map[string]string // token -> adminID
}

// NewAdminService creates a new admin service
func NewAdminService(
	adminRepo repository.AdminRepository,
	permissionRepo repository.PermissionRepository,
	rolePermissionRepo repository.RolePermissionRepository,
	auditLogRepo repository.AuditLogRepository,
	loginAttemptRepo repository.LoginAttemptRepository,
) *AdminService {
	return &AdminService{
		adminRepo:          adminRepo,
		permissionRepo:     permissionRepo,
		rolePermissionRepo: rolePermissionRepo,
		auditLogRepo:       auditLogRepo,
		loginAttemptRepo:   loginAttemptRepo,
		tokenMap:           make(map[string]string),
	}
}

// CreateAdminRequest contains admin creation parameters
type CreateAdminRequest struct {
	Username string        `json:"username" binding:"required,max=64"`
	Email    string        `json:"email" binding:"required,email,max=256"`
	Password string        `json:"password" binding:"required,min=8,max=128"`
	Role     types.AdminRole `json:"role" binding:"required"`
}

// CreateAdmin creates a new admin
func (s *AdminService) CreateAdmin(ctx context.Context, req *CreateAdminRequest) (*types.Admin, error) {
	// Check if username exists
	existing, err := s.adminRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("failed to check username: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("username already exists")
	}

	// Check if email exists
	existing, err = s.adminRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("email already exists")
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	admin := &types.Admin{
		ID:            generateID("admin"),
		Username:      req.Username,
		Email:         req.Email,
		PasswordHash:  string(hash),
		Role:          req.Role,
		Status:        types.AdminStatusActive,
		LoginAttempts: 0,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.adminRepo.Create(ctx, admin); err != nil {
		return nil, fmt.Errorf("failed to create admin: %w", err)
	}

	return admin, nil
}

// GetAdmin retrieves an admin by ID
func (s *AdminService) GetAdmin(ctx context.Context, id string) (*types.Admin, error) {
	admin, err := s.adminRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get admin: %w", err)
	}
	if admin == nil {
		return nil, fmt.Errorf("admin not found")
	}
	return admin, nil
}

// GetAdminByUsername retrieves an admin by username
func (s *AdminService) GetAdminByUsername(ctx context.Context, username string) (*types.Admin, error) {
	admin, err := s.adminRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get admin: %w", err)
	}
	if admin == nil {
		return nil, fmt.Errorf("admin not found")
	}
	return admin, nil
}

// ListAdmins lists admins with pagination
func (s *AdminService) ListAdmins(ctx context.Context, offset, limit int) ([]types.Admin, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.adminRepo.List(ctx, offset, limit)
}

// UpdateAdminRequest contains admin update parameters
type UpdateAdminRequest struct {
	Email   *string        `json:"email,omitempty" binding:"omitempty,email,max=256"`
	Role    *types.AdminRole `json:"role,omitempty"`
	Status  *types.AdminStatus `json:"status,omitempty"`
}

// UpdateAdmin updates an admin
func (s *AdminService) UpdateAdmin(ctx context.Context, id string, req *UpdateAdminRequest) (*types.Admin, error) {
	admin, err := s.adminRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get admin: %w", err)
	}
	if admin == nil {
		return nil, fmt.Errorf("admin not found")
	}

	if req.Email != nil {
		// Check if email exists
		existing, err := s.adminRepo.GetByEmail(ctx, *req.Email)
		if err != nil {
			return nil, fmt.Errorf("failed to check email: %w", err)
		}
		if existing != nil && existing.ID != id {
			return nil, fmt.Errorf("email already exists")
		}
		admin.Email = *req.Email
	}
	if req.Role != nil {
		admin.Role = *req.Role
	}
	if req.Status != nil {
		admin.Status = *req.Status
	}

	admin.UpdatedAt = time.Now()

	if err := s.adminRepo.Update(ctx, admin); err != nil {
		return nil, fmt.Errorf("failed to update admin: %w", err)
	}

	return admin, nil
}

// DeleteAdmin deletes an admin
func (s *AdminService) DeleteAdmin(ctx context.Context, id string) error {
	admin, err := s.adminRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get admin: %w", err)
	}
	if admin == nil {
		return fmt.Errorf("admin not found")
	}

	// Cannot delete super admin
	if admin.Role == types.AdminRoleSuper {
		return fmt.Errorf("cannot delete super admin")
	}

	if err := s.adminRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete admin: %w", err)
	}

	return nil
}

// ChangePasswordRequest contains password change parameters
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=128"`
}

// ChangePassword changes an admin's password
func (s *AdminService) ChangePassword(ctx context.Context, id string, req *ChangePasswordRequest) error {
	admin, err := s.adminRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get admin: %w", err)
	}
	if admin == nil {
		return fmt.Errorf("admin not found")
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.OldPassword)); err != nil {
		return fmt.Errorf("invalid old password")
	}

	// Hash new password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	admin.PasswordHash = string(hash)
	admin.UpdatedAt = time.Now()

	if err := s.adminRepo.Update(ctx, admin); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// ResetPassword resets an admin's password (admin only)
func (s *AdminService) ResetPassword(ctx context.Context, id string) (string, error) {
	admin, err := s.adminRepo.GetByID(ctx, id)
	if err != nil {
		return "", fmt.Errorf("failed to get admin: %w", err)
	}
	if admin == nil {
		return "", fmt.Errorf("admin not found")
	}

	// Generate random password
	newPassword := generateRandomPassword(12)

	// Hash new password
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}

	admin.PasswordHash = string(hash)
	admin.UpdatedAt = time.Now()

	if err := s.adminRepo.Update(ctx, admin); err != nil {
		return "", fmt.Errorf("failed to reset password: %w", err)
	}

	return newPassword, nil
}

// LoginRequest contains login parameters
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	IP       string `json:"ip"`
}

// LoginResponse contains login response
type LoginResponse struct {
	Admin       *types.Admin `json:"admin"`
	Token       string       `json:"token"`
	Permissions []string     `json:"permissions"`
}

// Login authenticates an admin and returns token
func (s *AdminService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Get admin by username, fallback to email
	admin, err := s.adminRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		s.recordLoginAttempt(ctx, req.Username, req.IP, false, "database error")
		return nil, fmt.Errorf("login failed")
	}
	if admin == nil {
		// Try email lookup
		admin, err = s.adminRepo.GetByEmail(ctx, req.Username)
		if err != nil {
			s.recordLoginAttempt(ctx, req.Username, req.IP, false, "database error")
			return nil, fmt.Errorf("login failed")
		}
	}
	if admin == nil {
		s.recordLoginAttempt(ctx, req.Username, req.IP, false, "user not found")
		return nil, fmt.Errorf("invalid username or password")
	}

	// Check if account is locked
	if admin.Status == types.AdminStatusLocked {
		s.recordLoginAttempt(ctx, req.Username, req.IP, false, "account locked")
		return nil, fmt.Errorf("account is locked")
	}

	// Check if account is inactive
	if admin.Status == types.AdminStatusInactive {
		s.recordLoginAttempt(ctx, req.Username, req.IP, false, "account inactive")
		return nil, fmt.Errorf("account is inactive")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		// Increment login attempts
		if err := s.adminRepo.IncrementLoginAttempts(ctx, admin.ID); err != nil {
			// Log error but don't fail login
		}

		s.recordLoginAttempt(ctx, req.Username, req.IP, false, "invalid password")

		// Check if should lock account
		if admin.LoginAttempts+1 >= 5 {
			if err := s.adminRepo.LockAdmin(ctx, admin.ID); err != nil {
				// Log error
			}
		}

		return nil, fmt.Errorf("invalid username or password")
	}

	// Update last login
	if err := s.adminRepo.UpdateLastLogin(ctx, admin.ID, req.IP); err != nil {
		// Log error but don't fail login
	}

	// Record successful login
	s.recordLoginAttempt(ctx, req.Username, req.IP, true, "")

	// Get permissions for the role
	permissions, err := s.rolePermissionRepo.GetRolePermissions(ctx, string(admin.Role))
	if err != nil {
		// Log error but don't fail login
		permissions = []types.Permission{}
	}

	// Generate token and store in memory map
	token := generateToken(admin.ID)
	s.tokenMap[token] = admin.ID

	permissionCodes := make([]string, len(permissions))
	for i, p := range permissions {
		permissionCodes[i] = p.Code
	}

	return &LoginResponse{
		Admin:       admin,
		Token:       token,
		Permissions: permissionCodes,
	}, nil
}

// recordLoginAttempt records a login attempt
func (s *AdminService) recordLoginAttempt(ctx context.Context, username, ip string, success bool, failReason string) {
	attempt := &types.LoginAttempt{
		ID:         generateUint64ID(),
		Username:   username,
		IPAddress:  ip,
		Success:    success,
		FailReason: failReason,
		CreatedAt:  time.Now(),
	}

	// Ignore error for logging
	_ = s.loginAttemptRepo.Create(ctx, attempt)
}

// LockAccount locks an admin account
func (s *AdminService) LockAccount(ctx context.Context, id string) error {
	admin, err := s.adminRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get admin: %w", err)
	}
	if admin == nil {
		return fmt.Errorf("admin not found")
	}

	if err := s.adminRepo.LockAdmin(ctx, id); err != nil {
		return fmt.Errorf("failed to lock account: %w", err)
	}

	return nil
}

// UnlockAccount unlocks an admin account
func (s *AdminService) UnlockAccount(ctx context.Context, id string) error {
	admin, err := s.adminRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get admin: %w", err)
	}
	if admin == nil {
		return fmt.Errorf("admin not found")
	}

	if err := s.adminRepo.UnlockAdmin(ctx, id); err != nil {
		return fmt.Errorf("failed to unlock account: %w", err)
	}

	return nil
}

// CheckPermission checks if an admin has a specific permission
func (s *AdminService) CheckPermission(ctx context.Context, adminID string, permissionCode string) (bool, error) {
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

	// Check role permission
	hasPermission, err := s.rolePermissionRepo.HasPermission(ctx, string(admin.Role), permissionCode)
	if err != nil {
		return false, fmt.Errorf("failed to check permission: %w", err)
	}

	return hasPermission, nil
}

// generateID generates a unique ID with prefix
func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

// generateUint64ID generates a unique uint64 ID
func generateUint64ID() uint64 {
	return uint64(time.Now().UnixNano())
}

// ValidateToken validates a token and returns the admin ID
func (s *AdminService) ValidateToken(token string) (string, bool) {
	adminID, ok := s.tokenMap[token]
	return adminID, ok
}

// generateRandomPassword generates a random password
func generateRandomPassword(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*"
	b := make([]byte, length)
	rand.Read(b)
	for i := range b {
		b[i] = charset[int(b[i])%len(charset)]
	}
	return string(b)
}

// generateToken generates a simple token (use JWT in production)
func generateToken(adminID string) string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}
