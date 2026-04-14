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
	gormlogger "gorm.io/gorm/logger"

	"gaas-platform/backend/api/proto/workspacepb"
	ragmodule "gaas-platform/backend/internal/rag"
	"gaas-platform/backend/internal/rag/generation"
	"gaas-platform/backend/internal/workspace/api"
	workspacegrpc "gaas-platform/backend/internal/workspace/grpc"
	"gaas-platform/backend/internal/workspace/manager"
	"gaas-platform/backend/internal/workspace/mcp"
	"gaas-platform/backend/internal/workspace/rag"
	"gaas-platform/backend/internal/workspace/repository"
	"gaas-platform/backend/internal/workspace/router"
	"gaas-platform/backend/internal/workspace/skill"
	"gaas-platform/backend/internal/workspace/types"

	"gaas-platform/backend/internal/agent/subagent"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("Starting Workspace Service...")

	// Initialize slog
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	databaseURL := getEnv("DATABASE_URL", "postgres://gaas:gaas@localhost:5432/gaas?sslmode=disable")
	httpPort := getEnv("PORT", "8080")
	grpcPort := getEnv("GRPC_PORT", "9090")

	// 连接数据库
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 自动迁移
	db.AutoMigrate(
		&types.Workspace{},
		&types.WorkspaceMember{},
		&types.CLIConfig{},
		&types.RAGConfig{},
		&types.Collection{},
		&types.MCPServer{},
		&types.Skill{},
		&types.WorkspaceHome{},
		&types.RecentItem{},
		&types.QuickAccess{},
	)
	log.Println("Database migrated")

	// 创建仓库
	workspaceRepo := repository.NewGormWorkspaceRepository(db)
	cliConfigRepo := repository.NewGormCLIConfigRepository(db)
	ragConfigRepo := repository.NewGormRAGConfigRepository(db)
	mcpServerRepo := repository.NewGormMCPServerRepository(db)
	skillRepo := repository.NewGormSkillRepository(db)

	// 初始化 RAG 模块
	ragLLMProvider := generation.NewSimpleLLMProvider()
	ragMod, err := ragmodule.NewModuleWithConfig(db, ragLLMProvider, nil)
	if err != nil {
		log.Fatalf("Failed to initialize RAG module: %v", err)
	}
	defer ragMod.Close()

	// 创建服务
	workspaceManager := manager.NewService(workspaceRepo, cliConfigRepo, ragConfigRepo, mcpServerRepo, skillRepo)
	cliRouter := router.NewCLIRouter(cliConfigRepo)
	ragManager := rag.NewManager(ragConfigRepo, ragMod.Service)
	mcpManager := mcp.NewManager(mcpServerRepo)

	// Initialize sub-agent system for skill execution
	subAgentRegistry := subagent.NewRegistry()
	for _, agent := range subagent.DefaultSubAgents() {
		subAgentRegistry.Register(agent)
	}
	subAgentMgr := subagent.NewManager(subAgentRegistry)
	skillManager := skill.NewManagerWithSubAgents(skillRepo, subAgentMgr)

	// 创建处理器
	handler := api.NewHandler(workspaceManager, cliRouter, ragManager, mcpManager, skillManager)

	// 创建 gRPC 服务器实现
	grpcServerImpl := workspacegrpc.NewServer(logger)

	// 启动 gRPC 服务器
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			logger.Error("Failed to listen gRPC", "error", err)
			os.Exit(1)
		}

		s := grpc.NewServer()
		workspacepb.RegisterWorkspaceServiceServer(s, grpcServerImpl)
		grpc_health_v1.RegisterHealthServer(s, health.NewServer())
		reflection.Register(s)

		logger.Info("gRPC server starting", "port", grpcPort)
		if err := s.Serve(lis); err != nil {
			logger.Error("Failed to serve gRPC", "error", err)
		}
	}()

	if os.Getenv("GO_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "workspace-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "alive"})
	})
	router.GET("/health/ready", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
			return
		}
		if err := sqlDB.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	// 注册API路由
	apiV1 := router.Group("/api/v1")
	handler.RegisterRoutes(apiV1)

	// 工作空间首页路由（兼容现有服务接口）
	workspaceSvc := apiV1.Group("/workspace")
	{
		workspaceSvc.GET("/homes", handler.ListWorkspaces)
		workspaceSvc.POST("/homes", handler.CreateWorkspace)
		workspaceSvc.GET("/homes/:id", handler.GetWorkspace)
		workspaceSvc.PUT("/homes/:id", handler.UpdateWorkspace)
		workspaceSvc.DELETE("/homes/:id", handler.DeleteWorkspace)
	}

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
	log.Printf("Workspace Service started on HTTP port %s, gRPC port %s", httpPort, grpcPort)

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down Workspace Service...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Workspace Service stopped")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
