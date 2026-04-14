// GAAS Platform Marketplace Service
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

	"gaas-platform/backend/api/proto/marketplacepb"
	marketplaceapi "gaas-platform/backend/internal/marketplace/api"
	marketplaceblockchain "gaas-platform/backend/internal/marketplace/blockchain"
	marketplaceconfig "gaas-platform/backend/internal/marketplace/config"
	marketplacegrpc "gaas-platform/backend/internal/marketplace/grpc"
	marketplacemodels "gaas-platform/backend/internal/marketplace/models"
	"gaas-platform/backend/internal/financial/market"
	marketplacedata "gaas-platform/backend/internal/marketplace/marketdata"
	marketplacerepo "gaas-platform/backend/internal/marketplace/repository"
	marketplaceservice "gaas-platform/backend/internal/marketplace/services"
)

func main() {
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	logger := slog.Default()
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

	// Auto-migrate marketplace models
	if err := db.AutoMigrate(
		&marketplacemodels.Resource{},
		&marketplacemodels.Review{},
		&marketplacemodels.ResourceVersion{},
		&marketplacemodels.Transaction{},
		&marketplacemodels.UserPurchase{},
		&marketplacemodels.RefundRequest{},
		&marketplacemodels.Payout{},
		&marketplacemodels.SecurityReport{},
	); err != nil {
		log.Fatalf("Failed to migrate marketplace models: %v", err)
	}

	// Initialize services
	marketplaceRepo := marketplacerepo.NewGormResourceRepository(db)
	userPurchaseRepo := marketplacerepo.NewUserPurchaseRepository(db)
	resourceService := marketplaceservice.NewResourceService(marketplaceRepo, userPurchaseRepo)
	reviewRepo := marketplacerepo.NewReviewRepository(db)
	transactionRepo := marketplacerepo.NewTransactionRepository(db)
	reviewService := marketplaceservice.NewReviewService(reviewRepo, transactionRepo, marketplaceRepo)
	searchService := marketplaceservice.NewSearchService(marketplaceRepo, nil)
	versionRepo := marketplacerepo.NewVersionRepository(db)
	versionService := marketplaceservice.NewVersionService(versionRepo, marketplaceRepo)
	paymentConfig := marketplaceconfig.DefaultPaymentConfig()
	aptosClient := marketplaceblockchain.NewAptosClient(&paymentConfig.AptosConfig)
	userRepo := marketplacerepo.NewUserRepository(db)
	purchaseRepo := marketplacerepo.NewUserPurchaseRepository(db)
	paymentTransactionRepo := marketplacerepo.NewTransactionRepository(db)
	payoutRepo := marketplacerepo.NewPayoutRepository(db)
		paymentService := marketplaceservice.NewPaymentService(paymentConfig, aptosClient, marketplaceRepo, userRepo, purchaseRepo, paymentTransactionRepo, payoutRepo)
	securityReportRepo := marketplacerepo.NewSecurityReportRepository(db)
	securityScanner := marketplaceservice.NewDefaultScanner()
	securityService := marketplaceservice.NewSecurityService(securityReportRepo, marketplaceRepo, securityScanner)

	// Health checks
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "marketplace-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) { c.JSON(200, gin.H{"status": "alive"}) })
	router.GET("/health/ready", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ready"}) })

	// Metrics endpoint for Prometheus
	router.GET("/metrics", func(c *gin.Context) {
		c.String(200, "# Marketplace service metrics\nmarketplace_svc_up 1\n")
	})

	// API routes
	v1 := router.Group("/api/v1")
	{
		marketplaceHandler := marketplaceapi.NewHandler(resourceService, paymentService, reviewService, searchService, versionService, securityService)
		aiModelHandler := marketplaceapi.NewAIModelHandler(resourceService, searchService)
		marketDataHandler := marketplaceapi.NewMarketDataHandler(marketplacedata.NewService(market.NewBinanceProvider()))
		marketplaceapi.RegisterRoutes(v1, marketplaceHandler, aiModelHandler, marketDataHandler)
	}

	port := getEnv("PORT", "8080")
	grpcPort := getEnv("GRPC_PORT", "9090")

	// Start gRPC server
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			logger.Error("Failed to listen gRPC", "error", err)
			os.Exit(1)
		}

		marketplaceGrpcServer := marketplacegrpc.NewServer(logger)
		s := grpc.NewServer()
		marketplacepb.RegisterMarketplaceServiceServer(s, marketplaceGrpcServer)
		grpc_health_v1.RegisterHealthServer(s, health.NewServer())
		reflection.Register(s)

		logger.Info("gRPC server starting", "port", grpcPort)
		if err := s.Serve(lis); err != nil {
			logger.Error("Failed to serve gRPC", "error", err)
		}
	}()

	logger.Info("Marketplace service starting", "port", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start marketplace-svc: %v", err)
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
