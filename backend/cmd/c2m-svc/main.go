// GAAS Platform C2M Service - C2M供需撮合服务
// Consumer-to-Manufacturer Supply-Demand Matching Service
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

	"gaas-platform/backend/internal/c2m"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting C2M Service...")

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

	// Initialize C2M module
	c2mModule := c2m.NewModule(db, router.Group("/api/v1/c2m"))
	if err := c2mModule.Init(); err != nil {
		log.Fatalf("Failed to initialize C2M module: %v", err)
	}

	// Register routes
	c2mModule.RegisterRoutes()

	// Health checks
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "c2m-svc"})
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
		c.String(200, "# C2M service metrics\nc2m_svc_up 1\n")
	})

	// API routes - C2M specific routes
	v1 := router.Group("/api/v1")
	{
		// Direct C2M sub-routes for convenience
		v1.GET("/c2m/demands", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/demands"
			router.HandleContext(c)
		})
		v1.POST("/c2m/demands", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/demands"
			router.HandleContext(c)
		})
		v1.GET("/c2m/demands/:id", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/demands/" + c.Param("id")
			router.HandleContext(c)
		})
		v1.GET("/c2m/capacities", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/capacities"
			router.HandleContext(c)
		})
		v1.POST("/c2m/capacities", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/capacities"
			router.HandleContext(c)
		})
		v1.GET("/c2m/capacities/:id", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/capacities/" + c.Param("id")
			router.HandleContext(c)
		})
		v1.POST("/c2m/matches", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/matches"
			router.HandleContext(c)
		})
		v1.PUT("/c2m/matches/:id/negotiate", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/matches/" + c.Param("id") + "/negotiate"
			router.HandleContext(c)
		})
		v1.POST("/c2m/matches/:id/confirm", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/matches/" + c.Param("id") + "/confirm"
			router.HandleContext(c)
		})
		v1.GET("/c2m/orders/:id", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/orders/" + c.Param("id")
			router.HandleContext(c)
		})
		v1.POST("/c2m/orders/:id/fund", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/orders/" + c.Param("id") + "/fund"
			router.HandleContext(c)
		})
		v1.POST("/c2m/orders/:orderId/milestones/:milestoneId/complete", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/orders/" + c.Param("orderId") + "/milestones/" + c.Param("milestoneId") + "/complete"
			router.HandleContext(c)
		})
		v1.POST("/c2m/orders/:orderId/milestones/:milestoneIndex/release", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/orders/" + c.Param("orderId") + "/milestones/" + c.Param("milestoneIndex") + "/release"
			router.HandleContext(c)
		})
		v1.POST("/c2m/orders/:id/complete", func(c *gin.Context) {
			c.Request.URL.Path = "/api/v1/c2m/orders/" + c.Param("id") + "/complete"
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

	logger.Info("C2M service starting",
		"http_port", httpPort,
		"grpc_port", grpcPort,
	)

	// Start HTTP server
	if err := router.Run(":" + httpPort); err != nil {
		log.Fatalf("Failed to start C2M service: %v", err)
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
