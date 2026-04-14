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
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"gaas-platform/backend/api/proto/projectpb"
	"gaas-platform/backend/internal/aizc/pod"
	"gaas-platform/backend/internal/project/api"
	projectgrpc "gaas-platform/backend/internal/project/grpc"
	"gaas-platform/backend/internal/project/repository"
	"gaas-platform/backend/internal/project/service"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting Project Service...")

	// Initialize slog
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// 获取环境变量
	databaseURL := getEnv("DATABASE_URL", "postgres://gaas:gaas@localhost:5432/gaas?sslmode=disable")
	httpPort := getEnv("PORT", "8080")
	grpcPort := getEnv("GRPC_PORT", "9090")

	// 连接数据库
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// 测试数据库连接
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Connected to database")

	// 创建仓库
	projectRepo := repository.NewProjectRepository(pool)
	memberRepo := repository.NewMemberRepository(pool)
	gitlabRepo := repository.NewGitlabRepository(pool)
	aizcRepo := repository.NewAizcRepository(pool)

	// 创建服务
	projectService := service.NewProjectService(projectRepo, memberRepo, gitlabRepo, aizcRepo, nil)

	// 创建AIZC Pod管理器
	var aizcPodManager *pod.Manager
	var stateManager *pod.StateManager
	if pm, err := pod.NewManager(); err != nil {
		logger.Warn("Failed to create AIZC pod manager", "error", err)
	} else {
		aizcPodManager = pm
		if sm, err := pod.NewStateManager(pm); err != nil {
			logger.Warn("Failed to create pod state manager", "error", err)
		} else {
			stateManager = sm
			stateManager.Start()
			logger.Info("Pod state manager started")
		}
	}

	// 创建API处理器
	handler := api.NewHandler(projectService, aizcPodManager, stateManager)

	// 创建 gRPC 服务器
	projectGrpcServer := projectgrpc.NewServer(logger)

	// 启动 gRPC 服务器
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			logger.Error("Failed to listen gRPC", "error", err)
			os.Exit(1)
		}

		s := grpc.NewServer()
		projectpb.RegisterProjectServiceServer(s, projectGrpcServer)
		grpc_health_v1.RegisterHealthServer(s, health.NewServer())
		reflection.Register(s)

		logger.Info("gRPC server starting", "port", grpcPort)
		if err := s.Serve(lis); err != nil {
			logger.Error("Failed to serve gRPC", "error", err)
		}
	}()

	// 创建Gin路由
	if os.Getenv("GO_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(loggingMiddleware())

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "project-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "alive"})
	})
	router.GET("/health/ready", func(c *gin.Context) {
		pingCtx, pingCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer pingCancel()
		if err := pool.Ping(pingCtx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	// 注册API路由
	handler.RegisterRoutes(router)

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:    ":" + httpPort,
		Handler: router,
	}

	// 优雅关闭
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()
	log.Printf("Project Service started on HTTP port %s, gRPC port %s", httpPort, grpcPort)

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down Project Service...")

	// Stop state manager
	if stateManager != nil {
		stateManager.Stop()
		logger.Info("Pod state manager stopped")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Project Service stopped")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		latency := time.Since(start)
		log.Printf("[%s] %s %s %d %v",
			c.Request.Method,
			path,
			c.ClientIP(),
			c.Writer.Status(),
			latency,
		)
	}
}
