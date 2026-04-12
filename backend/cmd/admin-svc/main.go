package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"gaas-platform/backend/api/proto/adminpb"
	"gaas-platform/backend/internal/admin/api"
	admingrpc "gaas-platform/backend/internal/admin/grpc"
	"gaas-platform/backend/internal/admin/repository"
	"gaas-platform/backend/internal/admin/service"
	"gaas-platform/backend/internal/admin/types"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting Admin Service...")

	// Initialize slog
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	databaseURL := getEnv("DATABASE_URL", "postgres://gaas:gaas@localhost:5432/gaas?sslmode=disable")
	httpPort := getEnv("PORT", "8080")
	grpcPort := getEnv("GRPC_PORT", "9090")

	// Connect to database
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate
	db.AutoMigrate(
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
	log.Println("Database migrated")

	// Initialize default data (admin user, permissions, etc.)
	ctx := context.Background()
	if err := initDefaultData(ctx, db); err != nil {
		log.Printf("Warning: Failed to initialize default data: %v", err)
	}

	// Create repositories
	adminRepo := repository.NewGormAdminRepository(db)
	permissionRepo := repository.NewGormPermissionRepository(db)
	rolePermissionRepo := repository.NewGormRolePermissionRepository(db)
	auditLogRepo := repository.NewGormAuditLogRepository(db)
	loginAttemptRepo := repository.NewGormLoginAttemptRepository(db)
	configRepo := repository.NewGormSystemConfigRepository(db)
	userOperationRepo := repository.NewGormUserOperationRepository(db)
	aiGatewayRepo := repository.NewGormAIGatewayRepository(db)

	// Create services
	adminService := service.NewAdminService(adminRepo, permissionRepo, rolePermissionRepo, auditLogRepo, loginAttemptRepo)
	rbacService := service.NewRBACService(permissionRepo, rolePermissionRepo, adminRepo)
	auditService := service.NewAuditService(auditLogRepo, userOperationRepo)
	configService := service.NewConfigService(configRepo)
	aiGatewayService := service.NewAIGatewayService(aiGatewayRepo)

	// Create handlers
	handler := api.NewHandler(adminService, rbacService, auditService, configService, aiGatewayService, nil, nil, db)

	// Create gRPC server
	adminGrpcServer := admingrpc.NewServer(logger)

	// Start gRPC server
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			logger.Error("Failed to listen gRPC", "error", err)
			os.Exit(1)
		}

		s := grpc.NewServer()
		adminpb.RegisterAdminServiceServer(s, adminGrpcServer)
		grpc_health_v1.RegisterHealthServer(s, health.NewServer())
		reflection.Register(s)

		logger.Info("gRPC server starting", "port", grpcPort)
		if err := s.Serve(lis); err != nil {
			logger.Error("Failed to serve gRPC", "error", err)
		}
	}()

	// Create HTTP server
	if os.Getenv("GO_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())

	// Health checks
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "admin-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "alive"})
	})
	router.GET("/health/ready", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
			return
		}
		if err := sqlDB.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	// Register API routes
	apiV1 := router.Group("/api/v1/admin")
	handler.RegisterRoutes(apiV1)

	// Create HTTP server
	srv := &http.Server{
		Addr:    ":" + httpPort,
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()
	log.Printf("Admin Service started on HTTP port %s, gRPC port %s", httpPort, grpcPort)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down Admin Service...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Admin Service stopped")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// initDefaultData initializes default data for admin module
func initDefaultData(ctx context.Context, db *gorm.DB) error {
	// Create repositories
	permissionRepo := repository.NewGormPermissionRepository(db)
	rolePermissionRepo := repository.NewGormRolePermissionRepository(db)
	adminRepo := repository.NewGormAdminRepository(db)
	configRepo := repository.NewGormSystemConfigRepository(db)

	// Create services
	rbacService := service.NewRBACService(permissionRepo, rolePermissionRepo, adminRepo)
	configService := service.NewConfigService(configRepo)

	// Create default permissions
	defaultPermissions := []struct {
		Name        string
		Code        string
		Category    string
		Description string
	}{
		{Name: "User Read", Code: "user:read", Category: "user", Description: "Read user information"},
		{Name: "User Write", Code: "user:write", Category: "user", Description: "Create, update, delete users"},
		{Name: "Admin Read", Code: "admin:read", Category: "admin", Description: "Read admin information"},
		{Name: "Admin Write", Code: "admin:write", Category: "admin", Description: "Create, update, delete admins"},
		{Name: "Permission Read", Code: "permission:read", Category: "permission", Description: "Read permissions"},
		{Name: "Permission Write", Code: "permission:write", Category: "permission", Description: "Manage permissions"},
		{Name: "Role Read", Code: "role:read", Category: "role", Description: "Read roles"},
		{Name: "Role Write", Code: "role:write", Category: "role", Description: "Manage role permissions"},
		{Name: "Config Read", Code: "config:read", Category: "config", Description: "Read system config"},
		{Name: "Config Write", Code: "config:write", Category: "config", Description: "Update system config"},
		{Name: "System Read", Code: "system:read", Category: "system", Description: "Read system info"},
		{Name: "System Write", Code: "system:write", Category: "system", Description: "Manage system"},
		{Name: "Audit Read", Code: "audit:read", Category: "audit", Description: "Read audit logs"},
		{Name: "Audit Write", Code: "audit:write", Category: "audit", Description: "Manage audit logs"},
		{Name: "Finance Read", Code: "finance:read", Category: "finance", Description: "Read financial data"},
		{Name: "Finance Write", Code: "finance:write", Category: "finance", Description: "Manage financial operations"},
		{Name: "Content Read", Code: "content:read", Category: "content", Description: "Read content"},
		{Name: "Content Write", Code: "content:write", Category: "content", Description: "Manage content"},
		{Name: "Ticket Read", Code: "ticket:read", Category: "ticket", Description: "Read tickets"},
		{Name: "Ticket Write", Code: "ticket:write", Category: "ticket", Description: "Manage tickets"},
	}

	for _, perm := range defaultPermissions {
		existing, _ := permissionRepo.GetByCode(ctx, perm.Code)
		if existing == nil {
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

// initDefaultAdmin creates the default super admin if it doesn't exist
func initDefaultAdmin(ctx context.Context, adminRepo repository.AdminRepository) error {
	// Check if admin already exists
	existing, _ := adminRepo.GetByUsername(ctx, "admin")
	if existing != nil {
		// Auto-unlock default admin if it was locked
		if existing.Status == types.AdminStatusLocked {
			_ = adminRepo.UnlockAdmin(ctx, existing.ID)
		}
		return nil
	}

	// Create super admin with default password from env
	initialPassword := os.Getenv("ADMIN_INITIAL_PASSWORD")
	if initialPassword == "" {
		return fmt.Errorf("ADMIN_INITIAL_PASSWORD not set")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(initialPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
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

	log.Println("Default admin user created successfully")
	return nil
}

// generateID generates a unique ID with prefix
func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
