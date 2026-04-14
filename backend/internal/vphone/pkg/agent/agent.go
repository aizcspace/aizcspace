package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/vphone/pkg/cluster"
	"gaas-platform/backend/internal/vphone/pkg/models"
)

// Agent VPhone Agent 主结构
type Agent struct {
	ID       string
	Config   *Config
	Logger   *slog.Logger
	Bus      cluster.MessageBus

	// 设备管理
	deviceManager *DeviceManager

	// AutoGLM 集成
	autoglmClient *AutoGLMClient

	// 任务执行
	taskExecutor *TaskExecutor

	// 屏幕流
	streamManager *StreamManager

	// 运行状态
	running bool
	mu      sync.RWMutex

	// 取消函数
	cancel context.CancelFunc
}

// Config Agent配置
type Config struct {
	ID          string
	GatewayURL  string
	NATSURL     string
	AutoGLMURL  string
	ADBPath     string
	DataDir     string
}

// DefaultConfig 默认配置
func DefaultConfig() *Config {
	return &Config{
		GatewayURL: "http://localhost:8053",
		NATSURL:    "nats://localhost:4222",
		AutoGLMURL: "http://localhost:8080",
		ADBPath:    "adb",
		DataDir:    "/var/lib/vphone-agent",
	}
}

// NewAgent 创建Agent
func NewAgent(config *Config, logger *slog.Logger) (*Agent, error) {
	if config == nil {
		config = DefaultConfig()
	}

	if config.ID == "" {
		config.ID = generateAgentID()
	}

	// 创建消息总线
	bus, err := cluster.NewNATSBus(config.NATSURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create message bus: %w", err)
	}

	agent := &Agent{
		ID:     config.ID,
		Config: config,
		Logger: logger.With("agent_id", config.ID),
		Bus:    bus,
	}

	// 初始化设备管理器
	agent.deviceManager = NewDeviceManager(config.ADBPath, logger)

	// 初始化AutoGLM客户端
	agent.autoglmClient = NewAutoGLMClient(config.AutoGLMURL, logger)

	// 初始化任务执行器
	agent.taskExecutor = NewTaskExecutor(agent.deviceManager, agent.autoglmClient, logger)

	// 初始化屏幕流管理器
	agent.streamManager = NewStreamManager(agent.deviceManager, logger)

	return agent, nil
}

// Start 启动Agent
func (a *Agent) Start(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.running {
		return fmt.Errorf("agent already running")
	}

	ctx, cancel := context.WithCancel(ctx)
	a.cancel = cancel
	a.running = true

	// 注册到Gateway
	if err := a.registerToGateway(ctx); err != nil {
		a.Logger.Error("Failed to register to gateway", "error", err)
		// 继续运行，定期重试
	}

	// 启动设备发现
	go a.deviceDiscoveryLoop(ctx)

	// 启动心跳
	go a.heartbeatLoop(ctx)

	// 订阅任务
	go a.subscribeTasks(ctx)

	// 订阅屏幕流请求
	go a.subscribeStreamRequests(ctx)

	a.Logger.Info("VPhone Agent started",
		"agent_id", a.ID,
		"gateway_url", a.Config.GatewayURL,
	)

	return nil
}

// Stop 停止Agent
func (a *Agent) Stop() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.running {
		return nil
	}

	a.Logger.Info("Stopping VPhone Agent")

	// 取消上下文
	if a.cancel != nil {
		a.cancel()
	}

	// 停止所有屏幕流
	a.streamManager.StopAll()

	// 停止任务执行器
	a.taskExecutor.Stop()

	// 注销从Gateway
	a.unregisterFromGateway()

	// 关闭消息总线
	if err := a.Bus.Close(); err != nil {
		a.Logger.Error("Failed to close message bus", "error", err)
	}

	a.running = false
	a.Logger.Info("VPhone Agent stopped")

	return nil
}

// registerToGateway 注册到Gateway
func (a *Agent) registerToGateway(ctx context.Context) error {
	event := &models.Event{
		ID:        generateEventID(),
		Type:      models.EventTypeAgentJoined,
		AgentID:   a.ID,
		Timestamp: time.Now(),
		Payload: mustMarshal(models.AgentEventPayload{
			AgentID:     a.ID,
			DeviceCount: a.deviceManager.GetDeviceCount(),
			Version:     "1.0.0",
		}),
	}

	return a.Bus.Publish(ctx, fmt.Sprintf("vphone.agent.%s.joined", a.ID), event)
}

// unregisterFromGateway 从Gateway注销
func (a *Agent) unregisterFromGateway() {
	event := &models.Event{
		ID:        generateEventID(),
		Type:      models.EventTypeAgentLeft,
		AgentID:   a.ID,
		Timestamp: time.Now(),
		Payload:   mustMarshal(map[string]string{"agent_id": a.ID}),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := a.Bus.Publish(ctx, fmt.Sprintf("vphone.agent.%s.left", a.ID), event); err != nil {
		a.Logger.Error("Failed to publish agent left event", "error", err)
	}
}

// heartbeatLoop 心跳循环
func (a *Agent) heartbeatLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.sendHeartbeat(ctx)
		}
	}
}

// sendHeartbeat 发送心跳
func (a *Agent) sendHeartbeat(ctx context.Context) {
	devices := a.deviceManager.ListDevices()
	onlineCount := 0
	busyCount := 0

	for _, d := range devices {
		if d.Status == models.DeviceStatusOnline {
			onlineCount++
		}
		if d.Status == models.DeviceStatusBusy {
			busyCount++
		}
	}

	event := &models.Event{
		ID:        generateEventID(),
		Type:      models.EventTypeAgentHeartbeat,
		AgentID:   a.ID,
		Timestamp: time.Now(),
		Payload: mustMarshal(map[string]interface{}{
			"agent_id":       a.ID,
			"device_count":   len(devices),
			"online_devices": onlineCount,
			"busy_devices":   busyCount,
			"timestamp":      time.Now().Unix(),
		}),
	}

	if err := a.Bus.Publish(ctx, fmt.Sprintf("vphone.agent.%s.heartbeat", a.ID), event); err != nil {
		a.Logger.Error("Failed to send heartbeat", "error", err)
	}
}

// deviceDiscoveryLoop 设备发现循环
func (a *Agent) deviceDiscoveryLoop(ctx context.Context) {
	// 立即执行一次
	a.discoverDevices(ctx)

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.discoverDevices(ctx)
		}
	}
}

// discoverDevices 发现设备
func (a *Agent) discoverDevices(ctx context.Context) {
	devices, err := a.deviceManager.DiscoverDevices()
	if err != nil {
		a.Logger.Error("Failed to discover devices", "error", err)
		return
	}

	for _, device := range devices {
		// 更新设备AgentID
		device.AgentID = a.ID

		// 发布设备连接事件
		event := &models.Event{
			ID:        generateEventID(),
			Type:      models.EventTypeDeviceConnected,
			DeviceID:  device.ID,
			AgentID:   a.ID,
			Timestamp: time.Now(),
			Payload:   mustMarshal(device),
		}

		if err := a.Bus.Publish(ctx, cluster.DeviceSubject(device.ID, models.EventTypeDeviceConnected), event); err != nil {
			a.Logger.Error("Failed to publish device event", "device_id", device.ID, "error", err)
		}
	}
}

// subscribeTasks 订阅任务
func (a *Agent) subscribeTasks(ctx context.Context) {
	// 订阅Agent专属任务
	subject := fmt.Sprintf("vphone.agent.%s.tasks.*", a.ID)
	_, err := a.Bus.Subscribe(subject, func(event *models.Event) error {
		return a.handleTaskEvent(ctx, event)
	})
	if err != nil {
		a.Logger.Error("Failed to subscribe to tasks", "error", err)
		return
	}
	a.Logger.Info("Subscribed to tasks", "subject", subject)

	// 订阅广播任务分发（Scheduler 发送）
	broadcastSubject := "vphone.agents.tasks.*"
	_, err = a.Bus.Subscribe(broadcastSubject, func(event *models.Event) error {
		return a.handleTaskEvent(ctx, event)
	})
	if err != nil {
		a.Logger.Error("Failed to subscribe to broadcast tasks", "error", err)
		return
	}
	a.Logger.Info("Subscribed to broadcast tasks", "subject", broadcastSubject)

	<-ctx.Done()
}

// handleTaskEvent 处理任务事件
func (a *Agent) handleTaskEvent(ctx context.Context, event *models.Event) error {
	switch event.Type {
	case models.EventTypeTaskQueued:
		return a.handleNewTask(ctx, event)
	case models.EventTypeTaskCancelled:
		return a.handleTaskCancelled(ctx, event)
	default:
		return nil
	}
}

// handleNewTask 处理新任务
func (a *Agent) handleNewTask(ctx context.Context, event *models.Event) error {
	var payload models.TaskEventPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("failed to unmarshal task payload: %w", err)
	}

	a.Logger.Info("Received new task",
		"task_id", payload.TaskID,
		"device_id", payload.DeviceID,
		"workbench", payload.WorkbenchID,
	)

	// 执行任务
	go a.executeTask(payload.TaskID, payload.DeviceID, payload.WorkbenchID)

	return nil
}

// handleTaskCancelled 处理任务取消
func (a *Agent) handleTaskCancelled(ctx context.Context, event *models.Event) error {
	var payload models.TaskEventPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("failed to unmarshal task payload: %w", err)
	}

	a.Logger.Info("Task cancelled", "task_id", payload.TaskID)

	// 取消任务执行
	a.taskExecutor.CancelTask(payload.TaskID)

	return nil
}

// executeTask 执行任务
func (a *Agent) executeTask(taskID, deviceID, workbenchID string) {
	ctx := context.Background()

	// 更新设备状态为忙碌
	a.deviceManager.UpdateDeviceStatus(deviceID, models.DeviceStatusBusy)

	// 发送任务开始事件
	a.publishTaskEvent(ctx, taskID, models.EventTypeTaskStarted, "")

	// 执行任务
	result, err := a.taskExecutor.Execute(ctx, taskID, deviceID, workbenchID)

	// 更新设备状态为空闲
	a.deviceManager.UpdateDeviceStatus(deviceID, models.DeviceStatusOnline)

	// 发送任务完成/失败事件
	if err != nil {
		a.publishTaskEvent(ctx, taskID, models.EventTypeTaskFailed, err.Error())
	} else {
		a.publishTaskEvent(ctx, taskID, models.EventTypeTaskCompleted, result)
	}
}

// publishTaskEvent 发布任务事件
func (a *Agent) publishTaskEvent(ctx context.Context, taskID string, eventType models.EventType, result string) {
	event := &models.Event{
		ID:        generateEventID(),
		Type:      eventType,
		TaskID:    taskID,
		AgentID:   a.ID,
		Timestamp: time.Now(),
		Payload:   mustMarshal(map[string]string{"task_id": taskID, "result": result}),
	}

	if err := a.Bus.Publish(ctx, cluster.TaskSubject(taskID, eventType), event); err != nil {
		a.Logger.Error("Failed to publish task event", "task_id", taskID, "error", err)
	}
}

// subscribeStreamRequests 订阅屏幕流请求
func (a *Agent) subscribeStreamRequests(ctx context.Context) {
	subject := fmt.Sprintf("vphone.agent.%s.stream.*", a.ID)

	_, err := a.Bus.Subscribe(subject, func(event *models.Event) error {
		return a.handleStreamEvent(ctx, event)
	})

	if err != nil {
		a.Logger.Error("Failed to subscribe to stream requests", "error", err)
		return
	}

	a.Logger.Info("Subscribed to stream requests", "subject", subject)

	<-ctx.Done()
}

// handleStreamEvent 处理屏幕流事件
func (a *Agent) handleStreamEvent(ctx context.Context, event *models.Event) error {
	switch event.Type {
	case models.EventTypeStreamFrame:
		// 转发屏幕帧到Gateway
		return a.Bus.Publish(ctx, fmt.Sprintf("vphone.device.%s.screen", event.DeviceID), event)
	default:
		return nil
	}
}

// GetStats 获取Agent统计
func (a *Agent) GetStats() *models.AgentStats {
	devices := a.deviceManager.ListDevices()
	onlineCount := 0
	busyCount := 0

	for _, d := range devices {
		if d.Status == models.DeviceStatusOnline {
			onlineCount++
		}
		if d.Status == models.DeviceStatusBusy {
			busyCount++
		}
	}

	return &models.AgentStats{
		TotalDevices:  len(devices),
		OnlineDevices: onlineCount,
		BusyDevices:   busyCount,
	}
}

// 辅助函数

func generateAgentID() string {
	return fmt.Sprintf("agent_%d", time.Now().UnixNano())
}

func generateEventID() string {
	return fmt.Sprintf("evt_%d", time.Now().UnixNano())
}

func mustMarshal(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}
