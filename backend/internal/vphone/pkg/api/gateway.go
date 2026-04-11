package api

import (
	"context"
	"fmt"
	"log/slog"

	"gaas-platform/backend/internal/vphone/pkg/cluster"
	"gaas-platform/backend/internal/vphone/pkg/device"
	"gaas-platform/backend/internal/vphone/pkg/models"
	"gaas-platform/backend/internal/vphone/pkg/scheduler"
)

// Gateway VPhone Gateway主结构
type Gateway struct {
	// 存储
	DeviceStore device.Store
	TaskStore   scheduler.TaskStore
	SettingsStore SettingsStore

	// 核心模块
	Scheduler *scheduler.Scheduler
	Bus       cluster.MessageBus

	// 配置
	Config *Config

	// 日志
	Logger *slog.Logger
}

// Config Gateway配置
type Config struct {
	HTTPPort    int
	GRPCPort    int
	WebSocketPort int
	NATSURL     string
}

// DefaultConfig 默认配置
func DefaultConfig() *Config {
	return &Config{
		HTTPPort:      8053,
		GRPCPort:      9090,
		WebSocketPort: 8054,
		NATSURL:       "nats://localhost:4222",
	}
}

// NewGateway 创建Gateway
func NewGateway(config *Config, logger *slog.Logger) (*Gateway, error) {
	if config == nil {
		config = DefaultConfig()
	}

	// 创建消息总线
	bus, err := cluster.NewNATSBus(config.NATSURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create message bus: %w", err)
	}

	// 创建存储 (使用内存存储作为初始实现)
	deviceStore := device.NewMemoryStore()
	taskStore := scheduler.NewMemoryTaskStore()
	settingsStore := NewMemorySettingsStore()

	// 创建调度器
	sched := scheduler.NewScheduler(deviceStore, taskStore, bus)

	return &Gateway{
		DeviceStore:   deviceStore,
		TaskStore:     taskStore,
		SettingsStore: settingsStore,
		Scheduler:     sched,
		Bus:           bus,
		Config:        config,
		Logger:        logger,
	}, nil
}

// NewGatewayWithStores 使用指定存储创建Gateway
func NewGatewayWithStores(
	config *Config,
	logger *slog.Logger,
	deviceStore device.Store,
	taskStore scheduler.TaskStore,
	settingsStore SettingsStore,
	bus cluster.MessageBus,
) *Gateway {
	if config == nil {
		config = DefaultConfig()
	}

	// 创建调度器
	sched := scheduler.NewScheduler(deviceStore, taskStore, bus)

	return &Gateway{
		DeviceStore:   deviceStore,
		TaskStore:     taskStore,
		SettingsStore: settingsStore,
		Scheduler:     sched,
		Bus:           bus,
		Config:        config,
		Logger:        logger,
	}
}

// Start 启动Gateway
func (g *Gateway) Start(ctx context.Context) error {
	// 启动调度器
	if err := g.Scheduler.Start(ctx); err != nil {
		return fmt.Errorf("failed to start scheduler: %w", err)
	}

	g.Logger.Info("VPhone Gateway started",
		"http_port", g.Config.HTTPPort,
		"grpc_port", g.Config.GRPCPort,
	)

	return nil
}

// Stop 停止Gateway
func (g *Gateway) Stop() error {
	if err := g.Bus.Close(); err != nil {
		return err
	}
	return nil
}

// SettingsStore 设置存储接口
type SettingsStore interface {
	GetByUserID(ctx context.Context, userID string) (*models.Settings, error)
	Save(ctx context.Context, settings *models.Settings) error
}

// MemorySettingsStore 内存设置存储
type MemorySettingsStore struct {
	settings map[string]*models.Settings
}

// NewMemorySettingsStore 创建内存设置存储
func NewMemorySettingsStore() *MemorySettingsStore {
	return &MemorySettingsStore{
		settings: make(map[string]*models.Settings),
	}
}

// GetByUserID 根据用户ID获取设置
func (s *MemorySettingsStore) GetByUserID(ctx context.Context, userID string) (*models.Settings, error) {
	settings, ok := s.settings[userID]
	if !ok {
		// 返回默认设置
		return models.DefaultSettings(userID), nil
	}
	return settings, nil
}

// Save 保存设置
func (s *MemorySettingsStore) Save(ctx context.Context, settings *models.Settings) error {
	s.settings[settings.UserID] = settings
	return nil
}
