package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gaas-platform/backend/internal/vphone/pkg/agent"
)

func main() {
	// 初始化日志
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// 加载配置
	config := agent.DefaultConfig()

	// 从环境变量覆盖配置
	if id := os.Getenv("VPHONE_AGENT_ID"); id != "" {
		config.ID = id
	}
	if gatewayURL := os.Getenv("VPHONE_GATEWAY_URL"); gatewayURL != "" {
		config.GatewayURL = gatewayURL
	}
	if natsURL := os.Getenv("NATS_URL"); natsURL != "" {
		config.NATSURL = natsURL
	}
	if autoGLMURL := os.Getenv("AUTOGLM_URL"); autoGLMURL != "" {
		config.AutoGLMURL = autoGLMURL
	}
	if adbPath := os.Getenv("ADB_PATH"); adbPath != "" {
		config.ADBPath = adbPath
	}
	if dataDir := os.Getenv("VPHONE_DATA_DIR"); dataDir != "" {
		config.DataDir = dataDir
	}

	logger.Info("VPhone Agent starting",
		"agent_id", config.ID,
		"gateway_url", config.GatewayURL,
		"nats_url", config.NATSURL,
		"autoglm_url", config.AutoGLMURL,
	)

	// 创建Agent
	vphoneAgent, err := agent.NewAgent(config, logger)
	if err != nil {
		logger.Error("Failed to create agent", "error", err)
		os.Exit(1)
	}

	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动Agent
	if err := vphoneAgent.Start(ctx); err != nil {
		logger.Error("Failed to start agent", "error", err)
		os.Exit(1)
	}

	logger.Info("VPhone Agent is running", "agent_id", config.ID)

	// 等待中断信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	<-sigCh
	logger.Info("Shutting down VPhone Agent...")

	// 优雅关闭
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	_ = shutdownCtx
	_ = fmt.Sprintf("shutdown timeout: %v", 10*time.Second)

	if err := vphoneAgent.Stop(); err != nil {
		logger.Error("Failed to stop agent", "error", err)
	}

	logger.Info("VPhone Agent stopped")
}
