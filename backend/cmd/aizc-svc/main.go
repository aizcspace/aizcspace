package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"gaas-platform/backend/internal/aizc"
	"gaas-platform/backend/internal/auth/jwt"
	"gaas-platform/backend/internal/realtime"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	log.Println("Starting AIZC Service...")

	// Initialize database
	db, err := initDatabase()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize JWT validator for WebSocket auth
	jwtSecret := []byte(getEnv("JWT_SECRET", "gaas-jwt-secret-key-2024"))
	validator := jwt.NewValidatorWithSecret(jwtSecret)

	// Initialize realtime WebSocket Hub (Multica-inspired)
	hub := realtime.NewHubWithJWT(validator)
	go hub.Run()
	logger.Info("WebSocket Hub started")

	// Initialize AIZC module with Hub injection
	module, err := aizc.NewModule(db, hub)
	if err != nil {
		log.Fatalf("Failed to initialize AIZC module: %v", err)
	}

	// Start background tasks (monitor, health checks, daemon stale checker)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	module.StartBackgroundTasks(ctx)

	// Setup router
	if os.Getenv("GO_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())

	// CORS
	router.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}
		c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Health checks
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "aizc-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "alive"})
	})
	router.GET("/health/ready", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.Ping() != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	module.RegisterRoutes(v1)

	// WebSocket routes (Multica dual-auth pattern)
	ws := router.Group("/ws")
	{
		// Cookie-auth WebSocket for web clients
		ws.GET("/workspace/:id", func(c *gin.Context) {
			workspaceID := c.Param("id")
			hub.HandleWebSocket(c, workspaceID)
		})
		// Token-auth WebSocket for desktop/CLI clients
		ws.GET("/workspace/:id/connect", func(c *gin.Context) {
			workspaceID := c.Param("id")
			hub.HandleTokenAuthWebSocket(c, workspaceID)
		})
	}

	// Start HTTP server
	port := getEnv("PORT", "8052")
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		logger.Info("AIZC Service started", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down AIZC Service...")
	module.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
	}
	logger.Info("AIZC Service stopped")
}

func initDatabase() (*gorm.DB, error) {
	dsn := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/gaas?sslmode=disable")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	return db, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
