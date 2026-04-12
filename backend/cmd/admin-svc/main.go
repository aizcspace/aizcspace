package main

import (
	"context"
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
