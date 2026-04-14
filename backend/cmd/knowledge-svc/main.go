// GAAS Platform Knowledge Service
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

	"gaas-platform/backend/api/proto/knowledgepb"
	knowledgeapi "gaas-platform/backend/internal/knowledge/api"
	knowledgedomain "gaas-platform/backend/internal/knowledge/domain"
	knowledgegrpc "gaas-platform/backend/internal/knowledge/grpc"
	knowledgerepo "gaas-platform/backend/internal/knowledge/repository"
	knowledgeservice "gaas-platform/backend/internal/knowledge/service"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting Knowledge Service...")

	// Initialize slog
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	httpPort := getEnv("PORT", "8085")
	grpcPort := getEnv("GRPC_PORT", "9090")

	router := gin.Default()

	// CORS
	router.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		allowedOrigins := []string{
			"http://localhost:3003", "http://localhost:3004",
			"http://localhost:3005", "http://localhost:5173",
			"https://www.aizcspace.com", "https://aizcspace.com",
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


	// Initialize repositories
	kbRepo := knowledgerepo.NewGormKnowledgeBaseRepository(db)
	docRepo := knowledgerepo.NewGormDocumentRepository(db)
	chunkRepo := knowledgerepo.NewGormChunkRepository(db)

	// Initialize file store (using MinIO in production, memory for dev)
	fileStore := knowledgerepo.NewMemoryFileStore()

	// Initialize vector store (using Weaviate in production, memory for dev)
	vectorStore := knowledgerepo.NewMemoryVectorStore()

	// Initialize embedding service
	embeddingService := knowledgeservice.NewSimpleEmbeddingService()

	// Initialize knowledge service
	knowledgeSvc := knowledgeservice.NewKnowledgeService(
		kbRepo,
		docRepo,
		chunkRepo,
		fileStore,
		vectorStore,
		embeddingService,
	)

	// Create gRPC server
	knowledgeGrpcServer := knowledgegrpc.NewServer(logger)

	// Start gRPC server
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			logger.Error("Failed to listen gRPC", "error", err)
			os.Exit(1)
		}

		s := grpc.NewServer()
		knowledgepb.RegisterKnowledgeServiceServer(s, knowledgeGrpcServer)
		grpc_health_v1.RegisterHealthServer(s, health.NewServer())
		reflection.Register(s)

		logger.Info("gRPC server starting", "port", grpcPort)
		if err := s.Serve(lis); err != nil {
			logger.Error("Failed to serve gRPC", "error", err)
		}
	}()

	// Health checks
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "knowledge-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) { c.JSON(200, gin.H{"status": "alive"}) })
	router.GET("/health/ready", func(c *gin.Context) {
		// Check database connection
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(503, gin.H{"status": "not ready", "error": "database not available"})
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
		c.String(200, "# Knowledge service metrics\nknowledge_svc_up 1\n")
	})

	// API routes
	v1 := router.Group("/api/v1")
	{
		handler := knowledgeapi.NewHandler(knowledgeSvc)
		handler.RegisterRoutes(v1)
	}

	// v2 routes (for console compatibility)
	v2 := router.Group("/api/v2")
	{
		handler := knowledgeapi.NewHandler(knowledgeSvc)
		handler.RegisterV2Routes(v2)
	}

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
	log.Printf("Knowledge Service started on HTTP port %s, gRPC port %s", httpPort, grpcPort)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down Knowledge Service...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Knowledge Service stopped")
}

func initDB() (*gorm.DB, error) {
	databaseURL := getEnv("DATABASE_URL", "postgres://aizc:YMZJerBLfRxWdCwN@localhost:35432/aizc?sslmode=disable")
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// AutoMigrate 创建/更新表结构
	if err := db.AutoMigrate(
		&knowledgedomain.KnowledgeBase{},
		&knowledgedomain.Document{},
		&knowledgedomain.Chunk{},
	); err != nil {
		return nil, err
	}

	return db, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
