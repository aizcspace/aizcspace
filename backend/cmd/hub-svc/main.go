// GAAS Platform Hub Service - 集中管理服务
// 提供技能中心、记忆中心、MCP中心、工作流中心功能
package main

import (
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

	"gaas-platform/backend/internal/hub"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting Hub Service...")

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

	// Health checks
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "hub-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) { c.JSON(200, gin.H{"status": "alive"}) })
	router.GET("/health/ready", func(c *gin.Context) {
		// Check database connection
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
		c.String(200, "# Hub service metrics\nhub_svc_up 1\n")
	})

	// Initialize Hub module
	hubModule := hub.NewModule(db, logger)

	// API routes
	v1 := router.Group("/api/v1")
	{
		// Hub routes
		hubGroup := v1.Group("/hub")
		hubModule.RegisterRoutes(hubGroup)

		// Direct hub sub-routes for convenience
		v1.Group("/skills").Any("/*path", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/hub/skills" + c.Param("path")
			router.HandleContext(c)
		})
		v1.Group("/memories").Any("/*path", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/hub/memories" + c.Param("path")
			router.HandleContext(c)
		})
		v1.Group("/mcps").Any("/*path", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/hub/mcps" + c.Param("path")
			router.HandleContext(c)
		})
		v1.Group("/workflows").Any("/*path", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/hub/workflows" + c.Param("path")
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

	logger.Info("Hub service starting",
		"http_port", httpPort,
		"grpc_port", grpcPort,
	)

	// Start HTTP server
	if err := router.Run(":" + httpPort); err != nil {
		log.Fatalf("Failed to start hub service: %v", err)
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
