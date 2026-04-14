// GAAS Platform User Service
package main

import (
	"context"
	"log"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	goredis "github.com/go-redis/redis/v8"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"gaas-platform/backend/api/proto/userpb"
	"gaas-platform/backend/internal/admin"
	"gaas-platform/backend/internal/apikey"
	"gaas-platform/backend/internal/auth"
	"gaas-platform/backend/internal/auth/jwt"
	"gaas-platform/backend/internal/auth/keycloak"
	knowledgerepo "gaas-platform/backend/internal/knowledge/repository"
	"gaas-platform/backend/internal/marketplace"
	"gaas-platform/backend/internal/projects"
	userapi "gaas-platform/backend/internal/user/api"
	workspacerepo "gaas-platform/backend/internal/workspace/repository"
	userdomain "gaas-platform/backend/internal/user/domain"
	usergrpc "gaas-platform/backend/internal/user/grpc"
	userrepo "gaas-platform/backend/internal/user/repository"
	userservice "gaas-platform/backend/internal/user/service"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting User Service...")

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

	// Initialize Keycloak
	keycloakURL := getEnv("KEYCLOAK_URL", "http://localhost:7082")
	keycloakRealm := getEnv("KEYCLOAK_REALM", "gaas-platform")
	keycloakClientID := getEnv("KEYCLOAK_CLIENT_ID", "gaas-backend")
	keycloakClientSecret := getEnv("KEYCLOAK_CLIENT_SECRET", "gaas-backend-secret")
	keycloakClient := keycloak.NewClient(keycloakURL, keycloakRealm, keycloakClientID, keycloakClientSecret)

	// Initialize database
	db, err := initDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize knowledge repository
	knowledgeRepo := knowledgerepo.NewGormKnowledgeBaseRepository(db)
	docRepo := knowledgerepo.NewGormDocumentRepository(db)
	workspaceRepo := workspacerepo.NewGormWorkspaceRepository(db)

	// Initialize Redis (for shared nonce store)
	redisClient := initRedis()

	// Initialize auth module（含 sync-user、wallet、login 路由）
	jwtSecret := []byte(getEnv("JWT_SECRET", "gaas-jwt-secret-key-2024"))
	userRepo := userrepo.NewUserRepository(db)
	authModule := auth.NewModule(
		db,
		keycloakURL, keycloakRealm, keycloakClientID, keycloakClientSecret,
		jwtSecret,
		userRepo,
		nil, // walletSvc: nil，wallet service 需要 vault/aptos，暂用 nil 降级
		slog.Default(),
		redisClient, // 传入 Redis 客户端用于共享 nonce 存储
	)

	// Health checks
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "user-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) { c.JSON(200, gin.H{"status": "alive"}) })
	router.GET("/health/ready", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ready"}) })

	// Metrics endpoint for Prometheus
	router.GET("/metrics", func(c *gin.Context) {
		c.String(200, "# User service metrics\nuser_svc_up 1\n")
	})

	// API routes
	v1 := router.Group("/api/v1")
	{
		// Auth routes — 使用 auth module 统一注册（含 login/register/refresh/logout/sync-user/wallet）
		authModule.RegisterRoutes(v1)

		// Agent Evolution routes (stub — returns empty state so the frontend renders without errors)
		agents := v1.Group("/agents")
		{
			agents.GET("/:agent_id/evolution/status", func(c *gin.Context) {
				c.JSON(200, gin.H{
					"agent_id":          c.Param("agent_id"),
					"is_running":        false,
					"strategy":          "balanced",
					"cycle_count":       0,
					"success_rate":      0.0,
					"active_gene_count": 0,
					"total_mutations":   0,
					"last_cycle_at":     nil,
				})
			})
			agents.POST("/:agent_id/evolution/evolve", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "evolution triggered", "agent_id": c.Param("agent_id")})
			})
			agents.GET("/:agent_id/evolution/events", func(c *gin.Context) {
				c.JSON(200, gin.H{"items": []interface{}{}, "total": 0, "page": 1, "page_size": 20})
			})
			agents.GET("/:agent_id/evolution/genes", func(c *gin.Context) {
				c.JSON(200, gin.H{"genes": []interface{}{}})
			})
			agents.POST("/:agent_id/evolution/genes", func(c *gin.Context) {
				c.JSON(201, gin.H{"id": "stub", "message": "gene created"})
			})
			agents.GET("/:agent_id/evolution/capsules", func(c *gin.Context) {
				c.JSON(200, gin.H{"capsules": []interface{}{}})
			})
			agents.POST("/:agent_id/evolution/solidify", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "solidified"})
			})
			agents.GET("/:agent_id/evolution/memory", func(c *gin.Context) {
				c.JSON(200, gin.H{"nodes": []interface{}{}})
			})
			agents.GET("/:agent_id/evolution/reflections", func(c *gin.Context) {
				c.JSON(200, gin.H{"reports": []interface{}{}})
			})
			agents.PUT("/:agent_id/evolution/strategy", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "strategy updated"})
			})
			agents.POST("/:agent_id/evolution/mutations/:mutation_id/approve", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "approved"})
			})
			agents.POST("/:agent_id/evolution/mutations/:mutation_id/reject", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "rejected"})
			})
			agents.POST("/:agent_id/evolution/events/:event_id/outcome", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "outcome recorded"})
			})
		}

		// Admin routes
		adminModule := admin.NewModule(db, jwtSecret, keycloakClient)
		adminModule.RegisterRoutes(v1.Group("/admin"))
		// Initialize default data with timeout context
		initCtx, initCancel := context.WithTimeout(context.Background(), 30*time.Second)
		_ = adminModule.InitDefaultData(initCtx)
		initCancel()

		// User v2 routes
		userV2Service := userservice.NewV2Service(keycloakClient, userRepo, knowledgeRepo, docRepo, workspaceRepo, nil, nil)
		apiKeyRepo := apikey.NewGormRepository(db)
			apiKeySvc := apikey.NewService(apiKeyRepo)
			userV2Handler := userapi.NewV2Handler(userV2Service, apiKeySvc)
		v2 := router.Group("/api/v2")

		// Register real modules before user v2 stubs so they take priority
		projectsModule := projects.NewModule(db)
		projectsModule.RegisterRoutes(v2)

		marketplaceModule := marketplace.NewModule(db)
		if marketplaceModule.Handler != nil {
			v2.GET("/market/mcp/items", marketplaceModule.Handler.ListResources)
			v2.GET("/skillmarkets", marketplaceModule.Handler.ListResources)
			v2.GET("/skillmarkets/:id", marketplaceModule.Handler.GetResource)
			v2.GET("/talentmarkets", marketplaceModule.Handler.ListResources)
			v2.GET("/talentmarkets/:id", marketplaceModule.Handler.GetResource)
		}

		// Apply JWT middleware only to user v2 routes (HS256 local tokens)
		userV2 := v2.Group("", jwt.Middleware(authModule.Validator))
		userV2Handler.RegisterV2Routes(userV2)

		// Marketplace protected routes
		if marketplaceModule.Handler != nil {
			userV2.GET("/market/skill/my-items", marketplaceModule.Handler.GetMyPurchasedResources)
		}

		// Admin v2 routes — reuse the same admin module, uses its own authMiddleware
		adminModule.RegisterRoutes(v2.Group("/admin"))
	}

	// Create gRPC server
	userGrpcServer := usergrpc.NewServer(logger)

	// Start gRPC server
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			logger.Error("Failed to listen gRPC", "error", err)
			os.Exit(1)
		}

		s := grpc.NewServer()
		userpb.RegisterUserServiceServer(s, userGrpcServer)
		grpc_health_v1.RegisterHealthServer(s, health.NewServer())
		reflection.Register(s)

		logger.Info("gRPC server starting", "port", grpcPort)
		if err := s.Serve(lis); err != nil {
			logger.Error("Failed to serve gRPC", "error", err)
		}
	}()

	logger.Info("User service starting", "httpPort", httpPort, "grpcPort", grpcPort)
	if err := router.Run(":" + httpPort); err != nil {
		log.Fatalf("Failed to start user-svc: %v", err)
	}
}

func initDB() (*gorm.DB, error) {
	databaseURL := getEnv("DATABASE_URL", "postgres://aizc:YMZJerBLfRxWdCwN@localhost:35432/aizc?sslmode=disable")
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// AutoMigrate 创建/更新表结构
	if err := db.AutoMigrate(
		&userdomain.User{},
		&userdomain.UserSession{},
		&userdomain.PasswordResetToken{},
	); err != nil {
		return nil, err
	}

	return db, nil
}

// initRedis 初始化 Redis 客户端（用于共享 nonce 存储）
func initRedis() *goredis.Client {
	redisURL := getEnv("REDIS_URL", "")
	if redisURL == "" {
		log.Printf("Warning: REDIS_URL not set, using memory nonce store")
		return nil
	}

	opt, err := goredis.ParseURL(redisURL)
	if err != nil {
		log.Printf("Warning: Failed to parse REDIS_URL: %v, using memory nonce store", err)
		return nil
	}

	client := goredis.NewClient(opt)

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v, using memory nonce store", err)
		return nil
	}

	log.Printf("Connected to Redis for nonce store")
	return client
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
