// Package repository provides data access layer for admin module
package repository

import (
	"context"
	"time"

	"gaas-platform/backend/internal/admin/types"
)
type AdminRepository interface {
	Create(ctx context.Context, admin *types.Admin) error
	GetByID(ctx context.Context, id string) (*types.Admin, error)
	GetByUsername(ctx context.Context, username string) (*types.Admin, error)
	GetByEmail(ctx context.Context, email string) (*types.Admin, error)
	Update(ctx context.Context, admin *types.Admin) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, offset, limit int) ([]types.Admin, int64, error)
	UpdateLastLogin(ctx context.Context, id string, ip string) error
	IncrementLoginAttempts(ctx context.Context, id string) error
	LockAdmin(ctx context.Context, id string) error
	UnlockAdmin(ctx context.Context, id string) error
}

// PermissionRepository defines permission data access interface
type PermissionRepository interface {
	Create(ctx context.Context, permission *types.Permission) error
	GetByID(ctx context.Context, id string) (*types.Permission, error)
	GetByCode(ctx context.Context, code string) (*types.Permission, error)
	Update(ctx context.Context, permission *types.Permission) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, offset, limit int) ([]types.Permission, int64, error)
	ListByCategory(ctx context.Context, category string) ([]types.Permission, error)
}

// RolePermissionRepository defines role-permission mapping interface
type RolePermissionRepository interface {
	AssignPermission(ctx context.Context, role string, permissionID string) error
	RevokePermission(ctx context.Context, role string, permissionID string) error
	GetRolePermissions(ctx context.Context, role string) ([]types.Permission, error)
	HasPermission(ctx context.Context, role string, permissionCode string) (bool, error)
}

// AuditLogRepository defines audit log data access interface
type AuditLogRepository interface {
	Create(ctx context.Context, log *types.AuditLog) error
	GetByID(ctx context.Context, id uint64) (*types.AuditLog, error)
	List(ctx context.Context, filters AuditLogFilters, offset, limit int) ([]types.AuditLog, int64, error)
	ListByAdmin(ctx context.Context, adminID string, offset, limit int) ([]types.AuditLog, int64, error)
	ListByTarget(ctx context.Context, targetType, targetID string, offset, limit int) ([]types.AuditLog, int64, error)
}

// AuditLogFilters contains filters for audit log queries
type AuditLogFilters struct {
	AdminID    string
	Action     string
	TargetType string
	TargetID   string
	Status     string
	StartTime  *time.Time
	EndTime    *time.Time
}

// SystemConfigRepository defines system config data access interface
type SystemConfigRepository interface {
	Create(ctx context.Context, config *types.SystemConfig) error
	GetByID(ctx context.Context, id string) (*types.SystemConfig, error)
	GetByKey(ctx context.Context, category, key string) (*types.SystemConfig, error)
	Update(ctx context.Context, config *types.SystemConfig) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, category string, offset, limit int) ([]types.SystemConfig, int64, error)
	ListAll(ctx context.Context) ([]types.SystemConfig, error)
}

// UserOperationRepository defines user operation data access interface
type UserOperationRepository interface {
	Create(ctx context.Context, operation *types.UserOperation) error
	GetByID(ctx context.Context, id uint64) (*types.UserOperation, error)
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]types.UserOperation, int64, error)
	ListByAdmin(ctx context.Context, adminID string, offset, limit int) ([]types.UserOperation, int64, error)
}

// LoginAttemptRepository defines login attempt data access interface
type LoginAttemptRepository interface {
	Create(ctx context.Context, attempt *types.LoginAttempt) error
	ListByUsername(ctx context.Context, username string, limit int) ([]types.LoginAttempt, error)
	CountRecentFailures(ctx context.Context, username string, since time.Time) (int64, error)
}
