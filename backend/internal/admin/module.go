// Package admin provides admin module initialization
package admin

import (
	"context"
	"fmt"
	"os"
	"time"

	"gaas-platform/backend/internal/admin/api"
	"gaas-platform/backend/internal/admin/repository"
	"gaas-platform/backend/internal/admin/service"
	"gaas-platform/backend/internal/admin/types"
	"gaas-platform/backend/internal/auth/jwt"
	"gaas-platform/backend/internal/auth/keycloak"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Module provides admin module components
type Module struct {
	Handler    *api.Handler
	db         *gorm.DB
	Validator  *jwt.Validator
}

// NewModule creates a new admin module
func NewModule(db *gorm.DB, jwtSecret []byte, keycloakClient *keycloak.Client) *Module {
	// Auto-migrate types
	_ = AutoMigrate(db)

	// Create repositories
	adminRepo := repository.NewGormAdminRepository(db)
	permissionRepo := repository.NewGormPermissionRepository(db)
	rolePermissionRepo := repository.NewGormRolePermissionRepository(db)
	auditLogRepo := repository.NewGormAuditLogRepository(db)
	userOperationRepo := repository.NewGormUserOperationRepository(db)
	loginAttemptRepo := repository.NewGormLoginAttemptRepository(db)
	configRepo := repository.NewGormSystemConfigRepository(db)
	aiGatewayRepo := repository.NewGormAIGatewayRepository(db)

	// Create services
	adminService := service.NewAdminService(
		adminRepo,
		permissionRepo,
		rolePermissionRepo,
		auditLogRepo,
		loginAttemptRepo,
	)
	rbacService := service.NewRBACService(
		permissionRepo,
		rolePermissionRepo,
		adminRepo,
	)
	auditService := service.NewAuditService(
		auditLogRepo,
		userOperationRepo,
	)
	configService := service.NewConfigService(configRepo)
	aiGatewayService := service.NewAIGatewayService(aiGatewayRepo)

	// Create JWT validator for local HS256 token validation (backward compatibility)
	validator := jwt.NewValidatorWithSecret(jwtSecret)

	// Create handler
	handler := api.NewHandler(
		adminService,
		rbacService,
		auditService,
		configService,
		aiGatewayService,
		validator,
		keycloakClient,
		db,
	)

	return &Module{
		Handler:   handler,
		db:        db,
		Validator: validator,
	}
}

// RegisterRoutes registers admin module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
}

// InitDefaultData initializes default data for admin module
func (m *Module) InitDefaultData(ctx context.Context) error {
	// Create repositories
	permissionRepo := repository.NewGormPermissionRepository(m.db)
	rolePermissionRepo := repository.NewGormRolePermissionRepository(m.db)
	adminRepo := repository.NewGormAdminRepository(m.db)
	configRepo := repository.NewGormSystemConfigRepository(m.db)

	// Create services
	rbacService := service.NewRBACService(
		permissionRepo,
		rolePermissionRepo,
		adminRepo,
	)
	configService := service.NewConfigService(configRepo)

	// Initialize default permissions
	if ctx == nil {
		ctx = context.Background()
	}

	// Create default permissions if they don't exist
	defaultPermissions := []service.CreatePermissionRequest{
		// User management
		{Name: "User Read", Code: "user:read", Category: "user", Description: "Read user information"},
		{Name: "User Write", Code: "user:write", Category: "user", Description: "Create, update, delete users"},
		// Admin management
		{Name: "Admin Read", Code: "admin:read", Category: "admin", Description: "Read admin information"},
		{Name: "Admin Write", Code: "admin:write", Category: "admin", Description: "Create, update, delete admins"},
		// Permission management
		{Name: "Permission Read", Code: "permission:read", Category: "permission", Description: "Read permissions"},
		{Name: "Permission Write", Code: "permission:write", Category: "permission", Description: "Manage permissions"},
		// Role management
		{Name: "Role Read", Code: "role:read", Category: "role", Description: "Read roles"},
		{Name: "Role Write", Code: "role:write", Category: "role", Description: "Manage role permissions"},
		// Config management
		{Name: "Config Read", Code: "config:read", Category: "config", Description: "Read system config"},
		{Name: "Config Write", Code: "config:write", Category: "config", Description: "Update system config"},
		// System management
		{Name: "System Read", Code: "system:read", Category: "system", Description: "Read system info"},
		{Name: "System Write", Code: "system:write", Category: "system", Description: "Manage system"},
		// Audit
		{Name: "Audit Read", Code: "audit:read", Category: "audit", Description: "Read audit logs"},
		{Name: "Audit Write", Code: "audit:write", Category: "audit", Description: "Manage audit logs"},
		// Finance
		{Name: "Finance Read", Code: "finance:read", Category: "finance", Description: "Read financial data"},
		{Name: "Finance Write", Code: "finance:write", Category: "finance", Description: "Manage financial operations"},
		// Content
		{Name: "Content Read", Code: "content:read", Category: "content", Description: "Read content"},
		{Name: "Content Write", Code: "content:write", Category: "content", Description: "Manage content"},
		// Ticket
		{Name: "Ticket Read", Code: "ticket:read", Category: "ticket", Description: "Read tickets"},
		{Name: "Ticket Write", Code: "ticket:write", Category: "ticket", Description: "Manage tickets"},
	}

	for _, perm := range defaultPermissions {
		// Check if permission exists
		existing, _ := permissionRepo.GetByCode(ctx, perm.Code)
		if existing == nil {
			// Create permission
			p := &types.Permission{
				ID:          generateID("perm"),
				Name:        perm.Name,
				Code:        perm.Code,
				Description: perm.Description,
				Category:    perm.Category,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}
			_ = permissionRepo.Create(ctx, p)
		}
	}

	// Initialize default role permissions
	_ = rbacService.InitDefaultRolePermissions(ctx)

	// Initialize default configs
	_ = configService.InitDefaultConfigs(ctx, "system")

	// Initialize default super admin
	_ = initDefaultAdmin(ctx, adminRepo)

	return nil
}

// initDefaultAdmin creates the default super admin if it doesn't exist, and unlocks it if locked
func initDefaultAdmin(ctx context.Context, adminRepo repository.AdminRepository) error {
	// Check if admin already exists
	existing, _ := adminRepo.GetByUsername(ctx, "admin")
	if existing != nil {
		// Auto-unlock default admin if it was locked due to failed login attempts
		if existing.Status == types.AdminStatusLocked {
			if err := adminRepo.UnlockAdmin(ctx, existing.ID); err != nil {
				return fmt.Errorf("failed to unlock default admin: %w", err)
			}
		}
		return nil
	}

	// Create super admin with default password
	// Note: Set ADMIN_INITIAL_PASSWORD environment variable before first deployment.
	// Change this password immediately after first login.
	initialPassword := os.Getenv("ADMIN_INITIAL_PASSWORD")
	if initialPassword == "" {
		return fmt.Errorf("ADMIN_INITIAL_PASSWORD environment variable is not set")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(initialPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash default admin password: %w", err)
	}

	admin := &types.Admin{
		ID:           generateID("admin"),
		Username:     "admin",
		Email:        "admin@aizcspace.com",
		PasswordHash: string(hash),
		Role:         types.AdminRoleSuper,
		Status:       types.AdminStatusActive,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := adminRepo.Create(ctx, admin); err != nil {
		return fmt.Errorf("failed to create default admin: %w", err)
	}

	return nil
}

// AutoMigrate performs database migration for admin module
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&types.Admin{},
		&types.Permission{},
		&types.RolePermission{},
		&types.AuditLog{},
		&types.SystemConfig{},
		&types.UserOperation{},
		&types.LoginAttempt{},
		&types.APIKey{},
		&types.AIGatewayLog{},
		&types.AIProvider{},
	)
}

// generateID generates a unique ID with prefix
func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
