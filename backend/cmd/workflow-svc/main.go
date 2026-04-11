// GAAS Platform Workflow Service
package main

import (
	"log"
	"log/slog"
	"net"
	"os"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"gaas-platform/backend/api/proto/workflowpb"
	workflowapi "gaas-platform/backend/internal/workflow/api"
	workflowgrpc "gaas-platform/backend/internal/workflow/grpc"
	workflowservice "gaas-platform/backend/internal/workflow/service"
	workflowstorage "gaas-platform/backend/internal/workflow/storage"
	workflowtask "gaas-platform/backend/internal/workflow/task"
)

func main() {
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	logger := slog.Default()

	// Initialize database
	db, err := initDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Auto-migrate workflow models
	if err := workflowstorage.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate workflow models: %v", err)
	}

	// Initialize services
	workflowRepo := workflowstorage.NewRepository(db)
	workflowService := workflowservice.NewWorkflowService(workflowRepo)

	// Create gRPC server
	workflowGrpcServer := workflowgrpc.NewServer(logger)

	// Get gRPC port
	grpcPort := getEnv("GRPC_PORT", "9090")

	// Start gRPC server
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			logger.Error("Failed to listen gRPC", "error", err)
			os.Exit(1)
		}

		s := grpc.NewServer()
		workflowpb.RegisterWorkflowServiceServer(s, workflowGrpcServer)
		grpc_health_v1.RegisterHealthServer(s, health.NewServer())
		reflection.Register(s)

		logger.Info("gRPC server starting", "port", grpcPort)
		if err := s.Serve(lis); err != nil {
			logger.Error("Failed to serve gRPC", "error", err)
		}
	}()

	router := gin.Default()

	// CORS
	router.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		allowedOrigins := []string{
			"http://localhost:3003", "http://localhost:3004",
			"http://localhost:3005", "http://localhost:5173",
		}
		for _, allowed := range allowedOrigins {
			if origin == allowed {
				c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				break
			}
		}
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Initialize HTTP handlers
	workflowHandler := workflowapi.NewWorkflowHandler(workflowService)
	workflowV2Handler := workflowapi.NewV2WorkflowHandler(workflowService)

	// Initialize task queue
	taskStore := workflowtask.NewMemoryStore()
	taskManager := workflowtask.NewDefaultTaskManager(taskStore, logger)
	taskHandler := workflowtask.NewQueueHandler(taskManager)

	// Health checks
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "workflow-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) { c.JSON(200, gin.H{"status": "alive"}) })
	router.GET("/health/ready", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ready"}) })

	// Metrics endpoint for Prometheus
	router.GET("/metrics", func(c *gin.Context) {
		c.String(200, "# Workflow service metrics\nworkflow_svc_up 1\n")
	})

	// API routes
	v1 := router.Group("/api/v1")
	{
		workflowHandler.RegisterRoutes(v1)
		taskHandler.RegisterRoutes(v1)
	}
	v2 := router.Group("/api/v2")
	{
		workflowV2Handler.RegisterV2Routes(v2)
	}

	port := getEnv("PORT", "8080")
	logger.Info("Workflow service starting", "port", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start workflow-svc: %v", err)
	}
}

func initDB() (*gorm.DB, error) {
	databaseURL := getEnv("DATABASE_URL", "postgres://aizc:YMZJerBLfRxWdCwN@localhost:35432/aizc?sslmode=disable")
	return gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
