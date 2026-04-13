// GAAS Platform Miner Service (AI TOKEN Arbitrage)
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

	"gaas-platform/backend/api/proto/minerpb"
	"gaas-platform/backend/internal/miner"
	minerv2 "gaas-platform/backend/internal/miner/v2"
	minergrpc "gaas-platform/backend/internal/miner/grpc"
)

func main() {
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	logger := slog.Default()
	router := gin.Default()

	// gRPC port configuration
	grpcPort := getEnv("GRPC_PORT", "9090")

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

	// Initialize database
	db, err := initDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Create gRPC server
	minerGrpcServer := minergrpc.NewServer(logger)

	// Start gRPC server
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			logger.Error("Failed to listen gRPC", "error", err)
			os.Exit(1)
		}

		s := grpc.NewServer()
		minerpb.RegisterMinerServiceServer(s, minerGrpcServer)
		grpc_health_v1.RegisterHealthServer(s, health.NewServer())
		reflection.Register(s)

		logger.Info("gRPC server starting", "port", grpcPort)
		if err := s.Serve(lis); err != nil {
			logger.Error("Failed to serve gRPC", "error", err)
		}
	}()

	// Health checks
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "miner-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) { c.JSON(200, gin.H{"status": "alive"}) })
	router.GET("/health/ready", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ready"}) })

	// Metrics endpoint for Prometheus
	router.GET("/metrics", func(c *gin.Context) {
		c.String(200, "# Miner service metrics\nminer_svc_up 1\n")
	})

	// API routes
	v1 := router.Group("/api/v1")
	v2 := router.Group("/api/v2")

	// Miner module v1
	minerModule := miner.NewModule(db)
	minerModule.RegisterRoutes(v1)

	// Miner v2 module (AI TOKEN arbitrage + POD management)
	var minerv2Module *minerv2.Module
	minerv2Module, err = minerv2.NewModule(&minerv2.Config{
		DB:     db,
		Logger: logger,
	})
	if err != nil {
		logger.Error("failed to initialize miner v2 module", "error", err)
	} else {
		minerv2Module.RegisterRoutes(v2)
	}

	httpPort := getEnv("PORT", "8080")

	// Start v2 background services
	if minerv2Module != nil {
		if err := minerv2Module.Start(); err != nil {
			logger.Error("failed to start miner v2 services", "error", err)
		}
		defer minerv2Module.Stop()
	}

	logger.Info("Miner service starting", "http_port", httpPort, "grpc_port", grpcPort)
	if err := router.Run(":" + httpPort); err != nil {
		log.Fatalf("Failed to start miner-svc: %v", err)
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
