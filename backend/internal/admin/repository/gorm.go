// Package repository provides GORM implementation for admin repositories
package repository

import (
	"context"
	"errors"
	"time"

	"gaas-platform/backend/internal/admin/types"

	"gorm.io/gorm"
)

// GormAdminRepository implements AdminRepository using GORM
type GormAdminRepository struct {
	db *gorm.DB
}

// NewGormAdminRepository creates a new GORM admin repository
func NewGormAdminRepository(db *gorm.DB) *GormAdminRepository {
	return &GormAdminRepository{db: db}
}

// Create creates a new admin
func (r *GormAdminRepository) Create(ctx context.Context, admin *types.Admin) error {
	return r.db.WithContext(ctx).Create(admin).Error
}

// GetByID retrieves an admin by ID
func (r *GormAdminRepository) GetByID(ctx context.Context, id string) (*types.Admin, error) {
	var admin types.Admin
	err := r.db.WithContext(ctx).First(&admin, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &admin, nil
}

// GetByUsername retrieves an admin by username
func (r *GormAdminRepository) GetByUsername(ctx context.Context, username string) (*types.Admin, error) {
	var admin types.Admin
	err := r.db.WithContext(ctx).First(&admin, "username = ?", username).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &admin, nil
}

// GetByEmail retrieves an admin by email
func (r *GormAdminRepository) GetByEmail(ctx context.Context, email string) (*types.Admin, error) {
	var admin types.Admin
	err := r.db.WithContext(ctx).First(&admin, "email = ?", email).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &admin, nil
}

// Update updates an admin
func (r *GormAdminRepository) Update(ctx context.Context, admin *types.Admin) error {
	return r.db.WithContext(ctx).Save(admin).Error
}

// Delete soft deletes an admin
func (r *GormAdminRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Admin{}, "id = ?", id).Error
}

// List retrieves admins with pagination
func (r *GormAdminRepository) List(ctx context.Context, offset, limit int) ([]types.Admin, int64, error) {
	var admins []types.Admin
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Admin{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&admins).Error; err != nil {
		return nil, 0, err
	}

	return admins, total, nil
}

// UpdateLastLogin updates last login info
func (r *GormAdminRepository) UpdateLastLogin(ctx context.Context, id string, ip string) error {
	return r.db.WithContext(ctx).Model(&types.Admin{}).Where("id = ?", id).Updates(map[string]interface{}{
		"last_login_at": time.Now(),
		"last_login_ip": ip,
		"login_attempts": 0,
	}).Error
}

// IncrementLoginAttempts increments login attempts
func (r *GormAdminRepository) IncrementLoginAttempts(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&types.Admin{}).Where("id = ?", id).Update("login_attempts", gorm.Expr("login_attempts + 1")).Error
}

// LockAdmin locks an admin account
func (r *GormAdminRepository) LockAdmin(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&types.Admin{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":    types.AdminStatusLocked,
		"locked_at": time.Now(),
	}).Error
}

// UnlockAdmin unlocks an admin account
func (r *GormAdminRepository) UnlockAdmin(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&types.Admin{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":         types.AdminStatusActive,
		"login_attempts": 0,
		"locked_at":      nil,
	}).Error
}

// GormPermissionRepository implements PermissionRepository using GORM
type GormPermissionRepository struct {
	db *gorm.DB
}

// NewGormPermissionRepository creates a new GORM permission repository
func NewGormPermissionRepository(db *gorm.DB) *GormPermissionRepository {
	return &GormPermissionRepository{db: db}
}

// Create creates a new permission
func (r *GormPermissionRepository) Create(ctx context.Context, permission *types.Permission) error {
	return r.db.WithContext(ctx).Create(permission).Error
}

// GetByID retrieves a permission by ID
func (r *GormPermissionRepository) GetByID(ctx context.Context, id string) (*types.Permission, error) {
	var permission types.Permission
	err := r.db.WithContext(ctx).First(&permission, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &permission, nil
}

// GetByCode retrieves a permission by code
func (r *GormPermissionRepository) GetByCode(ctx context.Context, code string) (*types.Permission, error) {
	var permission types.Permission
	err := r.db.WithContext(ctx).First(&permission, "code = ?", code).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &permission, nil
}

// Update updates a permission
func (r *GormPermissionRepository) Update(ctx context.Context, permission *types.Permission) error {
	return r.db.WithContext(ctx).Save(permission).Error
}

// Delete deletes a permission
func (r *GormPermissionRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Permission{}, "id = ?", id).Error
}

// List retrieves permissions with pagination
func (r *GormPermissionRepository) List(ctx context.Context, offset, limit int) ([]types.Permission, int64, error) {
	var permissions []types.Permission
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Permission{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("category, code").Find(&permissions).Error; err != nil {
		return nil, 0, err
	}

	return permissions, total, nil
}

// ListByCategory retrieves permissions by category
func (r *GormPermissionRepository) ListByCategory(ctx context.Context, category string) ([]types.Permission, error) {
	var permissions []types.Permission
	err := r.db.WithContext(ctx).Where("category = ?", category).Order("code").Find(&permissions).Error
	return permissions, err
}

// GormRolePermissionRepository implements RolePermissionRepository using GORM
type GormRolePermissionRepository struct {
	db *gorm.DB
}

// NewGormRolePermissionRepository creates a new GORM role permission repository
func NewGormRolePermissionRepository(db *gorm.DB) *GormRolePermissionRepository {
	return &GormRolePermissionRepository{db: db}
}

// AssignPermission assigns a permission to a role
func (r *GormRolePermissionRepository) AssignPermission(ctx context.Context, role string, permissionID string) error {
	rp := &types.RolePermission{
		Role:         role,
		PermissionID: permissionID,
		CreatedAt:    time.Now(),
	}
	return r.db.WithContext(ctx).Create(rp).Error
}

// RevokePermission revokes a permission from a role
func (r *GormRolePermissionRepository) RevokePermission(ctx context.Context, role string, permissionID string) error {
	return r.db.WithContext(ctx).Delete(&types.RolePermission{}, "role = ? AND permission_id = ?", role, permissionID).Error
}

// GetRolePermissions retrieves all permissions for a role
func (r *GormRolePermissionRepository) GetRolePermissions(ctx context.Context, role string) ([]types.Permission, error) {
	var permissions []types.Permission
	err := r.db.WithContext(ctx).
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Where("role_permissions.role = ?", role).
		Find(&permissions).Error
	return permissions, err
}

// HasPermission checks if a role has a specific permission
func (r *GormRolePermissionRepository) HasPermission(ctx context.Context, role string, permissionCode string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Where("role_permissions.role = ? AND permissions.code = ?", role, permissionCode).
		Count(&count).Error
	return count > 0, err
}

// GormAuditLogRepository implements AuditLogRepository using GORM
type GormAuditLogRepository struct {
	db *gorm.DB
}

// NewGormAuditLogRepository creates a new GORM audit log repository
func NewGormAuditLogRepository(db *gorm.DB) *GormAuditLogRepository {
	return &GormAuditLogRepository{db: db}
}

// Create creates a new audit log
func (r *GormAuditLogRepository) Create(ctx context.Context, log *types.AuditLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

// GetByID retrieves an audit log by ID
func (r *GormAuditLogRepository) GetByID(ctx context.Context, id uint64) (*types.AuditLog, error) {
	var log types.AuditLog
	err := r.db.WithContext(ctx).First(&log, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &log, nil
}

// List retrieves audit logs with filters and pagination
func (r *GormAuditLogRepository) List(ctx context.Context, filters AuditLogFilters, offset, limit int) ([]types.AuditLog, int64, error) {
	var logs []types.AuditLog
	var total int64

	db := r.db.WithContext(ctx).Model(&types.AuditLog{})

	if filters.AdminID != "" {
		db = db.Where("admin_id = ?", filters.AdminID)
	}
	if filters.Action != "" {
		db = db.Where("action = ?", filters.Action)
	}
	if filters.TargetType != "" {
		db = db.Where("target_type = ?", filters.TargetType)
	}
	if filters.TargetID != "" {
		db = db.Where("target_id = ?", filters.TargetID)
	}
	if filters.Status != "" {
		db = db.Where("status = ?", filters.Status)
	}
	if filters.StartTime != nil {
		db = db.Where("created_at >= ?", filters.StartTime)
	}
	if filters.EndTime != nil {
		db = db.Where("created_at <= ?", filters.EndTime)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// ListByAdmin retrieves audit logs by admin
func (r *GormAuditLogRepository) ListByAdmin(ctx context.Context, adminID string, offset, limit int) ([]types.AuditLog, int64, error) {
	return r.List(ctx, AuditLogFilters{AdminID: adminID}, offset, limit)
}

// ListByTarget retrieves audit logs by target
func (r *GormAuditLogRepository) ListByTarget(ctx context.Context, targetType, targetID string, offset, limit int) ([]types.AuditLog, int64, error) {
	return r.List(ctx, AuditLogFilters{TargetType: targetType, TargetID: targetID}, offset, limit)
}

// GormSystemConfigRepository implements SystemConfigRepository using GORM
type GormSystemConfigRepository struct {
	db *gorm.DB
}

// NewGormSystemConfigRepository creates a new GORM system config repository
func NewGormSystemConfigRepository(db *gorm.DB) *GormSystemConfigRepository {
	return &GormSystemConfigRepository{db: db}
}

// Create creates a new system config
func (r *GormSystemConfigRepository) Create(ctx context.Context, config *types.SystemConfig) error {
	return r.db.WithContext(ctx).Create(config).Error
}

// GetByID retrieves a system config by ID
func (r *GormSystemConfigRepository) GetByID(ctx context.Context, id string) (*types.SystemConfig, error) {
	var config types.SystemConfig
	err := r.db.WithContext(ctx).First(&config, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &config, nil
}

// GetByKey retrieves a system config by category and key
func (r *GormSystemConfigRepository) GetByKey(ctx context.Context, category, key string) (*types.SystemConfig, error) {
	var config types.SystemConfig
	err := r.db.WithContext(ctx).First(&config, "category = ? AND key = ?", category, key).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &config, nil
}

// Update updates a system config
func (r *GormSystemConfigRepository) Update(ctx context.Context, config *types.SystemConfig) error {
	return r.db.WithContext(ctx).Save(config).Error
}

// Delete deletes a system config
func (r *GormSystemConfigRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.SystemConfig{}, "id = ?", id).Error
}

// List retrieves system configs by category with pagination
func (r *GormSystemConfigRepository) List(ctx context.Context, category string, offset, limit int) ([]types.SystemConfig, int64, error) {
	var configs []types.SystemConfig
	var total int64

	db := r.db.WithContext(ctx).Model(&types.SystemConfig{}).Where("category = ?", category)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("key").Find(&configs).Error; err != nil {
		return nil, 0, err
	}

	return configs, total, nil
}

// ListAll retrieves all system configs
func (r *GormSystemConfigRepository) ListAll(ctx context.Context) ([]types.SystemConfig, error) {
	var configs []types.SystemConfig
	err := r.db.WithContext(ctx).Order("category, key").Find(&configs).Error
	return configs, err
}

// GormUserOperationRepository implements UserOperationRepository using GORM
type GormUserOperationRepository struct {
	db *gorm.DB
}

// NewGormUserOperationRepository creates a new GORM user operation repository
func NewGormUserOperationRepository(db *gorm.DB) *GormUserOperationRepository {
	return &GormUserOperationRepository{db: db}
}

// Create creates a new user operation
func (r *GormUserOperationRepository) Create(ctx context.Context, operation *types.UserOperation) error {
	return r.db.WithContext(ctx).Create(operation).Error
}

// GetByID retrieves a user operation by ID
func (r *GormUserOperationRepository) GetByID(ctx context.Context, id uint64) (*types.UserOperation, error) {
	var operation types.UserOperation
	err := r.db.WithContext(ctx).First(&operation, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &operation, nil
}

// ListByUser retrieves user operations by user
func (r *GormUserOperationRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]types.UserOperation, int64, error) {
	var operations []types.UserOperation
	var total int64

	db := r.db.WithContext(ctx).Model(&types.UserOperation{}).Where("user_id = ?", userID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&operations).Error; err != nil {
		return nil, 0, err
	}

	return operations, total, nil
}

// ListByAdmin retrieves user operations by admin
func (r *GormUserOperationRepository) ListByAdmin(ctx context.Context, adminID string, offset, limit int) ([]types.UserOperation, int64, error) {
	var operations []types.UserOperation
	var total int64

	db := r.db.WithContext(ctx).Model(&types.UserOperation{}).Where("admin_id = ?", adminID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&operations).Error; err != nil {
		return nil, 0, err
	}

	return operations, total, nil
}

// GormLoginAttemptRepository implements LoginAttemptRepository using GORM
type GormLoginAttemptRepository struct {
	db *gorm.DB
}

// NewGormLoginAttemptRepository creates a new GORM login attempt repository
func NewGormLoginAttemptRepository(db *gorm.DB) *GormLoginAttemptRepository {
	return &GormLoginAttemptRepository{db: db}
}

// Create creates a new login attempt
func (r *GormLoginAttemptRepository) Create(ctx context.Context, attempt *types.LoginAttempt) error {
	return r.db.WithContext(ctx).Create(attempt).Error
}

// ListByUsername retrieves recent login attempts by username
func (r *GormLoginAttemptRepository) ListByUsername(ctx context.Context, username string, limit int) ([]types.LoginAttempt, error) {
	var attempts []types.LoginAttempt
	err := r.db.WithContext(ctx).
		Where("username = ?", username).
		Order("created_at DESC").
		Limit(limit).
		Find(&attempts).Error
	return attempts, err
}

// CountRecentFailures counts recent failed login attempts
func (r *GormLoginAttemptRepository) CountRecentFailures(ctx context.Context, username string, since time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&types.LoginAttempt{}).
		Where("username = ? AND success = ? AND created_at >= ?", username, false, since).
		Count(&count).Error
	return count, err
}
