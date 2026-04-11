// GAAS Platform Token Service (AIZC/AIT Token Economy)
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

	"gaas-platform/backend/api/proto/tokenpb"
	"gaas-platform/backend/internal/token"
	tokengrpc "gaas-platform/backend/internal/token/grpc"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting Token Service...")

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

	// Health checks
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "token-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) { c.JSON(200, gin.H{"status": "alive"}) })
	router.GET("/health/ready", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ready"}) })

	// Metrics endpoint for Prometheus
	router.GET("/metrics", func(c *gin.Context) {
		c.String(200, "# Token service metrics\ntoken_svc_up 1\n")
	})

	// API routes
	v1 := router.Group("/api/v1")
	{
		// Token module
		tokenModule := token.NewModule(db)
		tokenModule.RegisterRoutes(v1)
	}

	// Create gRPC server
	tokenGrpcServer := tokengrpc.NewServer(logger)

	// Start gRPC server
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			logger.Error("Failed to listen gRPC", "error", err)
			os.Exit(1)
		}

		s := grpc.NewServer()
		tokenpb.RegisterTokenServiceServer(s, tokenGrpcServer)
		grpc_health_v1.RegisterHealthServer(s, health.NewServer())
		reflection.Register(s)

		logger.Info("gRPC server starting", "port", grpcPort)
		if err := s.Serve(lis); err != nil {
			logger.Error("Failed to serve gRPC", "error", err)
		}
	}()

	logger.Info("Token service starting", "httpPort", httpPort, "grpcPort", grpcPort)
	if err := router.Run(":" + httpPort); err != nil {
		log.Fatalf("Failed to start token-svc: %v", err)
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
