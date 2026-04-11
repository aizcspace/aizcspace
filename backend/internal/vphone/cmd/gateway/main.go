package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gaas-platform/backend/internal/vphone/pkg/api"
)

func main() {
	// 初始化日志
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// 加载配置
	config := api.DefaultConfig()

	// 从环境变量覆盖配置
	if port := os.Getenv("VPHONE_HTTP_PORT"); port != "" {
		fmt.Sscanf(port, "%d", &config.HTTPPort)
	}
	if grpcPort := os.Getenv("VPHONE_GRPC_PORT"); grpcPort != "" {
		fmt.Sscanf(grpcPort, "%d", &config.GRPCPort)
	}
	if wsPort := os.Getenv("VPHONE_WS_PORT"); wsPort != "" {
		fmt.Sscanf(wsPort, "%d", &config.WebSocketPort)
	}
	if natsURL := os.Getenv("NATS_URL"); natsURL != "" {
		config.NATSURL = natsURL
	}

	logger.Info("VPhone Gateway starting",
		"http_port", config.HTTPPort,
		"grpc_port", config.GRPCPort,
		"websocket_port", config.WebSocketPort,
		"nats_url", config.NATSURL,
	)

	// 创建Gateway
	gateway, err := api.NewGateway(config, logger)
	if err != nil {
		logger.Error("Failed to create gateway", "error", err)
		os.Exit(1)
	}

	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动Gateway
	if err := gateway.Start(ctx); err != nil {
		logger.Error("Failed to start gateway", "error", err)
		os.Exit(1)
	}

	// 创建HTTP服务器
	server := api.NewServer(gateway, logger)
	if err := server.Start(ctx, config.HTTPPort); err != nil {
		logger.Error("Failed to start server", "error", err)
		os.Exit(1)
	}

	logger.Info("VPhone Gateway is running", "http_port", config.HTTPPort)

	// 等待中断信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	<-sigCh
	logger.Info("Shutting down VPhone Gateway...")

	// 优雅关闭
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Stop(shutdownCtx); err != nil {
		logger.Error("Failed to stop server", "error", err)
	}

	if err := gateway.Stop(); err != nil {
		logger.Error("Failed to stop gateway", "error", err)
	}

	logger.Info("VPhone Gateway stopped")
}
