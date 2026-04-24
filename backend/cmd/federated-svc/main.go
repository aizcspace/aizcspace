// GAAS Platform Federated Learning Service
// 联邦学习服务 - 贡献度追踪、梯度聚合、模型分发
package main

import (
	"context"
	"log"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"gaas-platform/backend/internal/federated"
	"gaas-platform/backend/internal/federated/tracker"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting Federated Learning Service...")

	// Initialize slog
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	httpPort := getEnv("PORT", "8080")
	grpcPort := getEnv("GRPC_PORT", "9090")

	router := gin.Default()

	// CORS
	router.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		allowedOrigins := []string{
			"http://localhost:3003", "http://localhost:3004",
			"http://localhost:3005", "http://localhost:5173",
			"https://aizcspace.com", "https://www.aizcspace.com",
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

	// Initialize database
	db, err := initDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize Federated module
	fedConfig := &federated.ModuleConfig{
		DB:            db,
		Logger:        logger,
		EncryptionKey: []byte(getEnv("FEDERATED_ENCRYPTION_KEY", "gaas-federated-encryption-key-2024")),
		CoordinatorConfig: &federated.CoordinatorConfig{
			TaskID:         getEnv("FEDERATED_TASK_ID", "default-task"),
			MinClients:     3,
			TargetClients:  10,
			AggregationAlg: "FedAvg",
			PrivacyConfig: &tracker.PrivacyConfig{
				Epsilon:         1.0,
				Delta:           1e-5,
				NoiseType:       tracker.GaussianNoise,
				MaxGradientNorm: 1.0,
				ClipGradients:   true,
				LocalNoise:      true,
			},
		},
		ClientConfig: &federated.ClientManagerConfig{
			HeartbeatTimeout: 2 * time.Minute,
			CleanupInterval:  5 * time.Minute,
		},
	}

	fedModule, err := federated.NewModule(fedConfig)
	if err != nil {
		log.Fatalf("Failed to initialize federated module: %v", err)
	}

	// Start the module
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := fedModule.Start(ctx); err != nil {
		log.Fatalf("Failed to start federated module: %v", err)
	}
	defer fedModule.Stop()

	// Health checks
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "federated-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) { c.JSON(200, gin.H{"status": "alive"}) })
	router.GET("/health/ready", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(503, gin.H{"status": "not ready", "error": "database connection failed"})
			return
		}
		if err := sqlDB.Ping(); err != nil {
			c.JSON(503, gin.H{"status": "not ready", "error": "database ping failed"})
			return
		}
		c.JSON(200, gin.H{"status": "ready"})
	})

	// Metrics endpoint for Prometheus
	router.GET("/metrics", func(c *gin.Context) {
		stats := fedModule.GetClientStats()
		c.String(200, "# Federated service metrics\nfederated_svc_up 1\nfederated_total_clients %d\nfederated_active_clients %d\n",
			stats.TotalClients, stats.ActiveClients)
	})

	// API routes
	v1 := router.Group("/api/v1")
	{
		// Federated learning routes
		fedGroup := v1.Group("/federated")
		fedModule.RegisterRoutes(fedGroup)

		// Direct federated sub-routes
		v1.POST("/contributions", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/federated/contributions"
			router.HandleContext(c)
		})
		v1.GET("/contributions", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/federated/contributions"
			router.HandleContext(c)
		})
		v1.GET("/ranking", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/federated/ranking"
			router.HandleContext(c)
		})
		v1.GET("/rewards", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/federated/rewards"
			router.HandleContext(c)
		})
		v1.POST("/rewards/claim", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/federated/rewards/claim"
			router.HandleContext(c)
		})
		v1.POST("/gradients/upload", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/federated/gradients/upload"
			router.HandleContext(c)
		})
		v1.GET("/models/latest", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/federated/models/latest"
			router.HandleContext(c)
		})
		v1.POST("/models/sync", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/federated/models/sync"
			router.HandleContext(c)
		})
		v1.GET("/training/status", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/federated/training/status"
			router.HandleContext(c)
		})
	}

	// Start gRPC server
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			log.Fatalf("Failed to listen on gRPC port: %v", err)
		}
		grpcServer := grpc.NewServer()
		grpc_health_v1.RegisterHealthServer(grpcServer, health.NewServer())
		reflection.Register(grpcServer)
		logger.Info("gRPC server started", "port", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	logger.Info("Federated Learning service starting",
		"http_port", httpPort,
		"grpc_port", grpcPort,
	)

	// Start HTTP server
	if err := router.Run(":" + httpPort); err != nil {
		log.Fatalf("Failed to start federated service: %v", err)
	}
}

func initDB() (*gorm.DB, error) {
	dsn := getEnv("DATABASE_URL", "")
	if dsn == "" {
		host := getEnv("DB_HOST", "postgresql")
		port := getEnv("DB_PORT", "5432")
		user := getEnv("DB_USER", "gaas")
		password := getEnv("DB_PASSWORD", "changeme")
		dbname := getEnv("DB_NAME", "gaas")
		dsn = "host=" + host + " port=" + port + " user=" + user + " password=" + password + " dbname=" + dbname + " sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
