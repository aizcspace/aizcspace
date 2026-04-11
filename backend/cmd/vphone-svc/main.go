// VPhone Service - 虚拟手机微服务
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"gaas-platform/backend/api/proto/vphonepb"
	vphonegrpc "gaas-platform/backend/internal/vphone/grpc"
)

// Config 服务配置
type Config struct {
	HTTPPort      string
	GRPCPort      string
	NATSURL       string
	DatabaseURL   string
	ADBCoreURL    string
	AutoGLMURL    string
	EnableGateway bool
}

// loadConfig 从环境变量加载配置
func loadConfig() *Config {
	return &Config{
		HTTPPort:      getEnv("PORT", "8080"),
		GRPCPort:      getEnv("GRPC_PORT", "9090"),
		NATSURL:       getEnv("NATS_URL", "nats://gaas-nats:4222"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://postgres:postgres@gaas-postgres:5432/gaas?sslmode=disable"),
		ADBCoreURL:    getEnv("ADB_CORE_URL", "http://gaas-adb-core:8080"),
		AutoGLMURL:    getEnv("AUTOGLM_URL", "http://autoglm-server:8080"),
		EnableGateway: getEnv("ENABLE_GRPC_GATEWAY", "true") == "true",
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GRPCServer gRPC 服务器包装器
type GRPCServer struct {
	server *grpc.Server
	port   string
	logger *slog.Logger
}

// NewGRPCServer 创建新的 gRPC 服务器
func NewGRPCServer(port string, logger *slog.Logger) *GRPCServer {
	// 创建 gRPC 服务器，添加拦截器
	server := grpc.NewServer(
		grpc.UnaryInterceptor(unaryInterceptor(logger)),
		grpc.StreamInterceptor(streamInterceptor(logger)),
	)

	// 注册健康检查服务
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("vphone-svc", grpc_health_v1.HealthCheckResponse_SERVING)

	return &GRPCServer{
		server: server,
		port:   port,
		logger: logger,
	}
}

// RegisterService 注册 gRPC 服务
func (g *GRPCServer) RegisterService(register func(*grpc.Server)) {
	register(g.server)
}

// Start 启动 gRPC 服务器
func (g *GRPCServer) Start() error {
	lis, err := net.Listen("tcp", ":"+g.port)
	if err != nil {
		return fmt.Errorf("failed to listen on port %s: %w", g.port, err)
	}

	// 注册反射服务（用于 grpcurl 等工具调试）
	reflection.Register(g.server)

	g.logger.Info("gRPC server starting", "port", g.port)
	go func() {
		if err := g.server.Serve(lis); err != nil {
			g.logger.Error("gRPC server error", "error", err)
		}
	}()

	return nil
}

// Stop 停止 gRPC 服务器
func (g *GRPCServer) Stop() {
	g.server.GracefulStop()
	g.logger.Info("gRPC server stopped")
}

// unaryInterceptor 一元调用拦截器
func unaryInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		md, _ := metadata.FromIncomingContext(ctx)

		resp, err := handler(ctx, req)

		logger.Debug("gRPC unary call",
			"method", info.FullMethod,
			"duration", time.Since(start),
			"metadata", md,
		)

		return resp, err
	}
}

// streamInterceptor 流式调用拦截器
func streamInterceptor(logger *slog.Logger) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()
		md, _ := metadata.FromIncomingContext(ss.Context())

		err := handler(srv, ss)

		logger.Debug("gRPC stream call",
			"method", info.FullMethod,
			"duration", time.Since(start),
			"metadata", md,
		)

		return err
	}
}

func main() {
	// 初始化日志
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 加载配置
	cfg := loadConfig()

	logger.Info("VPhone Service starting",
		"http_port", cfg.HTTPPort,
		"grpc_port", cfg.GRPCPort,
		"nats_url", cfg.NATSURL,
	)

	// 1. 连接数据库
	logger.Info("Connecting to database...")
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}

	// 2. 连接 NATS
	logger.Info("Connecting to NATS...")
	natsConn, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		logger.Error("Failed to connect to NATS", "error", err)
		os.Exit(1)
	}
	defer natsConn.Close()

	// 3. 初始化 JetStream
	js, err := natsConn.JetStream()
	if err != nil {
		logger.Error("Failed to create JetStream context", "error", err)
		os.Exit(1)
	}

	// 4. 确保流存在
	_, err = js.AddStream(&nats.StreamConfig{
		Name:     "VPHONE_EVENTS",
		Subjects: []string{"vphone.>"},
		MaxMsgs:  10000,
	})
	if err != nil && err != nats.ErrStreamNameAlreadyInUse {
		logger.Warn("Failed to add stream", "error", err)
	}

	// 5. 创建 gRPC 服务器
	grpcServer := NewGRPCServer(cfg.GRPCPort, logger)

	// 6. 创建 VPhone gRPC 服务实现
	vphoneGrpcServer := vphonegrpc.NewServer(db, js, nil, logger)
	grpcServer.RegisterService(func(s *grpc.Server) {
		vphonepb.RegisterVPhoneServiceServer(s, vphoneGrpcServer)
	})

	// 7. 启动 gRPC 服务器
	if err := grpcServer.Start(); err != nil {
		logger.Error("Failed to start gRPC server", "error", err)
		os.Exit(1)
	}

	// 8. 创建 HTTP 服务器（REST API + gRPC Gateway）
	httpServer := createHTTPServer(cfg, vphoneGrpcServer, logger)

	go func() {
		logger.Info("HTTP server starting", "port", cfg.HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server error", "error", err)
		}
	}()

	logger.Info("VPhone Service is running",
		"http_port", cfg.HTTPPort,
		"grpc_port", cfg.GRPCPort,
	)

	// 等待中断信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	<-sigCh
	logger.Info("Shutting down VPhone Service...")

	// 优雅关闭
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("Failed to shutdown HTTP server", "error", err)
	}

	grpcServer.Stop()

	logger.Info("VPhone Service stopped")
}

// createHTTPServer 创建 HTTP 服务器（包含 REST API）
func createHTTPServer(cfg *Config, vphoneSvc *vphonegrpc.Server, logger *slog.Logger) *http.Server {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// CORS
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Request-ID")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "vphone-svc"})
	})
	router.GET("/health/live", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "alive"})
	})
	router.GET("/health/ready", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ready"})
	})
	router.GET("/metrics", func(c *gin.Context) {
		c.String(200, "# VPhone metrics\nvphone_up 1\n")
	})

	// REST API v1
	v1 := router.Group("/api/v1")
	{
		// VPhone 设备管理
		devices := v1.Group("/vphone/devices")
		{
			devices.GET("", vphoneSvc.ListDevicesHandler)
			devices.POST("", vphoneSvc.CreateDeviceHandler)
			devices.GET("/:id", vphoneSvc.GetDeviceHandler)
			devices.PUT("/:id", vphoneSvc.UpdateDeviceHandler)
			devices.DELETE("/:id", vphoneSvc.DeleteDeviceHandler)
			devices.PATCH("/:id/status", vphoneSvc.UpdateDeviceStatusHandler)
			devices.GET("/:id/workbenches", vphoneSvc.GetDeviceWorkbenchesHandler)
			devices.PUT("/:id/workbenches", vphoneSvc.UpdateDeviceWorkbenchesHandler)
		}

		// VPhone 任务管理
		tasks := v1.Group("/vphone/tasks")
		{
			tasks.GET("", vphoneSvc.ListTasksHandler)
			tasks.POST("", vphoneSvc.CreateTaskHandler)
			tasks.GET("/:id", vphoneSvc.GetTaskHandler)
			tasks.PATCH("/:id/cancel", vphoneSvc.CancelTaskHandler)
		}

		// VPhone 队列状态
		v1.GET("/vphone/queue/status", vphoneSvc.GetQueueStatusHandler)

		// WebSocket 屏幕流
		v1.GET("/vphone/devices/:id/stream", vphoneSvc.StreamScreenHandler)

		// 输入控制
		v1.POST("/vphone/devices/:id/input", vphoneSvc.SendInputHandler)
	}

	return &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: router,
	}
}
