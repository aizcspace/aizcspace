// VPhone Agent - 边缘节点虚拟手机代理
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"

)

// AgentConfig Agent配置
type AgentConfig struct {
	ID           string
	GatewayURL   string
	NATSURL      string
	AutoGLMURL   string
	ADBPath      string
	DataDir      string
	Region       string
	NodeType     string // edge, on-premise, cloud
	MaxDevices   int
	Labels       map[string]string
}

// loadConfig 从环境变量加载配置
func loadConfig() *AgentConfig {
	labels := make(map[string]string)
	if labelsEnv := os.Getenv("VPHONE_AGENT_LABELS"); labelsEnv != "" {
		_ = json.Unmarshal([]byte(labelsEnv), &labels)
	}

	return &AgentConfig{
		ID:         getEnv("VPHONE_AGENT_ID", ""),
		GatewayURL: getEnv("VPHONE_GATEWAY_URL", "http://gaas-vphone-svc:8080"),
		NATSURL:    getEnv("NATS_URL", "nats://gaas-nats:4222"),
		AutoGLMURL: getEnv("AUTOGLM_URL", "http://autoglm-server:8080"),
		ADBPath:    getEnv("ADB_PATH", "/usr/bin/adb"),
		DataDir:    getEnv("VPHONE_DATA_DIR", "/var/lib/vphone"),
		Region:     getEnv("VPHONE_REGION", "default"),
		NodeType:   getEnv("VPHONE_NODE_TYPE", "edge"),
		MaxDevices: getEnvInt("VPHONE_MAX_DEVICES", 10),
		Labels:     labels,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var result int
		fmt.Sscanf(value, "%d", &result)
		return result
	}
	return defaultValue
}

// EdgeAgent 边缘代理结构
type EdgeAgent struct {
	config     *AgentConfig
	logger     *slog.Logger
	natsConn   *nats.Conn
	js         nats.JetStreamContext
	taskSub    *nats.Subscription
	eventSub   *nats.Subscription
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewEdgeAgent 创建边缘代理
func NewEdgeAgent(config *AgentConfig, logger *slog.Logger) (*EdgeAgent, error) {
	ctx, cancel := context.WithCancel(context.Background())

	return &EdgeAgent{
		config: config,
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

// Start 启动边缘代理
func (ea *EdgeAgent) Start() error {
	ea.logger.Info("Starting VPhone Edge Agent",
		"agent_id", ea.config.ID,
		"region", ea.config.Region,
		"node_type", ea.config.NodeType,
		"max_devices", ea.config.MaxDevices,
	)

	// 1. 连接 NATS
	ea.logger.Info("Connecting to NATS", "url", ea.config.NATSURL)
	natsConn, err := nats.Connect(ea.config.NATSURL,
		nats.Name("vphone-agent-"+ea.config.ID),
		nats.ReconnectWait(time.Second*5),
		nats.MaxReconnects(-1),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			ea.logger.Warn("NATS disconnected", "error", err)
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			ea.logger.Info("NATS reconnected", "url", nc.ConnectedUrl())
		}),
	)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}
	ea.natsConn = natsConn

	// 2. 初始化 JetStream
	js, err := natsConn.JetStream()
	if err != nil {
		return fmt.Errorf("failed to create JetStream context: %w", err)
	}
	ea.js = js

	// 3. 创建或更新 Agent 注册信息
	if err := ea.registerAgent(); err != nil {
		ea.logger.Warn("Failed to register agent", "error", err)
	}

	// 4. 订阅任务队列
	if err := ea.subscribeTasks(); err != nil {
		return fmt.Errorf("failed to subscribe tasks: %w", err)
	}

	// 5. 订阅事件流
	if err := ea.subscribeEvents(); err != nil {
		return fmt.Errorf("failed to subscribe events: %w", err)
	}

	// 6. 启动心跳
	go ea.heartbeatLoop()

	// 7. 启动设备发现
	go ea.deviceDiscoveryLoop()

	ea.logger.Info("VPhone Edge Agent started successfully",
		"agent_id", ea.config.ID,
	)

	return nil
}

// Stop 停止边缘代理
func (ea *EdgeAgent) Stop() error {
	ea.logger.Info("Stopping VPhone Edge Agent...")

	ea.cancel()

	// 取消订阅
	if ea.taskSub != nil {
		ea.taskSub.Unsubscribe()
	}
	if ea.eventSub != nil {
		ea.eventSub.Unsubscribe()
	}

	// 发送下线通知
	ea.unregisterAgent()

	// 关闭 NATS 连接
	if ea.natsConn != nil {
		ea.natsConn.Close()
	}

	ea.logger.Info("VPhone Edge Agent stopped")
	return nil
}

// registerAgent 注册 Agent 到中心服务
func (ea *EdgeAgent) registerAgent() error {
	registration := map[string]interface{}{
		"id":          ea.config.ID,
		"region":      ea.config.Region,
		"node_type":   ea.config.NodeType,
		"max_devices": ea.config.MaxDevices,
		"labels":      ea.config.Labels,
		"status":      "online",
		"timestamp":   time.Now().Unix(),
	}

	data, _ := json.Marshal(registration)

	// 发布 Agent 注册事件
	_, err := ea.js.Publish("vphone.agents.register", data)
	if err != nil {
		return err
	}

	ea.logger.Info("Agent registered", "agent_id", ea.config.ID)
	return nil
}

// unregisterAgent 注销 Agent
func (ea *EdgeAgent) unregisterAgent() {
	data, _ := json.Marshal(map[string]interface{}{
		"id":        ea.config.ID,
		"status":    "offline",
		"timestamp": time.Now().Unix(),
	})

	ea.js.Publish("vphone.agents.unregister", data)
}

// subscribeTasks 订阅任务队列
func (ea *EdgeAgent) subscribeTasks() error {
	// 创建消费者
	consumerName := fmt.Sprintf("agent-%s-tasks", ea.config.ID)

	sub, err := ea.js.Subscribe(
		fmt.Sprintf("vphone.agents.%s.tasks", ea.config.ID),
		ea.handleTask,
		nats.Durable(consumerName),
		nats.DeliverNew(),
		nats.AckExplicit(),
		nats.MaxDeliver(3),
	)
	if err != nil {
		return err
	}

	ea.taskSub = sub
	ea.logger.Info("Subscribed to task queue", "consumer", consumerName)
	return nil
}

// subscribeEvents 订阅控制事件
func (ea *EdgeAgent) subscribeEvents() error {
	sub, err := ea.js.Subscribe(
		fmt.Sprintf("vphone.agents.%s.events", ea.config.ID),
		ea.handleEvent,
		nats.DeliverNew(),
	)
	if err != nil {
		return err
	}

	ea.eventSub = sub
	ea.logger.Info("Subscribed to event stream")
	return nil
}

// handleTask 处理任务消息
func (ea *EdgeAgent) handleTask(msg *nats.Msg) {
	var task Task
	if err := json.Unmarshal(msg.Data, &task); err != nil {
		ea.logger.Error("Failed to unmarshal task", "error", err)
		msg.Ack()
		return
	}

	ea.logger.Info("Received task",
		"task_id", task.ID,
		"task_type", task.Type,
		"device_id", task.DeviceID,
	)

	// 执行任务的 goroutine
	go func() {
		result := ea.executeTask(&task)

		// 发布任务结果
		resultData, _ := json.Marshal(result)
		ea.js.Publish("vphone.tasks.results", resultData)
	}()

	msg.Ack()
}

// handleEvent 处理控制事件
func (ea *EdgeAgent) handleEvent(msg *nats.Msg) {
	var event ControlEvent
	if err := json.Unmarshal(msg.Data, &event); err != nil {
		ea.logger.Error("Failed to unmarshal event", "error", err)
		return
	}

	ea.logger.Debug("Received control event",
		"event_type", event.Type,
		"device_id", event.DeviceID,
	)

	// 处理事件
	switch event.Type {
	case "device_connect":
		ea.handleDeviceConnect(event.DeviceID)
	case "device_disconnect":
		ea.handleDeviceDisconnect(event.DeviceID)
	case "screen_stream_start":
		ea.handleScreenStreamStart(event.DeviceID)
	case "screen_stream_stop":
		ea.handleScreenStreamStop(event.DeviceID)
	case "input":
		ea.handleInput(event.DeviceID, event.Data)
	}
}

// executeTask 执行任务
func (ea *EdgeAgent) executeTask(task *Task) *TaskResult {
	result := &TaskResult{
		TaskID:    task.ID,
		DeviceID:  task.DeviceID,
		AgentID:   ea.config.ID,
		Status:    "executing",
		StartTime: time.Now(),
	}

	// 根据任务类型执行
	switch task.Type {
	case "autoglm":
		result = ea.executeAutoGLMTask(task)
	case "control":
		result = ea.executeControlTask(task)
	case "script":
		result = ea.executeScriptTask(task)
	default:
		result.Status = "failed"
		result.Error = fmt.Sprintf("unknown task type: %s", task.Type)
	}

	result.EndTime = time.Now()
	return result
}

// executeAutoGLMTask 执行 AutoGLM 任务
func (ea *EdgeAgent) executeAutoGLMTask(task *Task) *TaskResult {
	ea.logger.Info("Executing AutoGLM task", "task_id", task.ID)

	// 这里调用 AutoGLM 服务
	// 实际实现需要调用 AutoGLM API

	return &TaskResult{
		TaskID:   task.ID,
		DeviceID: task.DeviceID,
		AgentID:  ea.config.ID,
		Status:   "completed",
		Result:   "AutoGLM task executed successfully",
	}
}

// executeControlTask 执行控制任务
func (ea *EdgeAgent) executeControlTask(task *Task) *TaskResult {
	ea.logger.Info("Executing control task", "task_id", task.ID)

	// 调用 ADB 执行控制操作

	return &TaskResult{
		TaskID:   task.ID,
		DeviceID: task.DeviceID,
		AgentID:  ea.config.ID,
		Status:   "completed",
		Result:   "Control task executed successfully",
	}
}

// executeScriptTask 执行脚本任务
func (ea *EdgeAgent) executeScriptTask(task *Task) *TaskResult {
	ea.logger.Info("Executing script task", "task_id", task.ID)

	return &TaskResult{
		TaskID:   task.ID,
		DeviceID: task.DeviceID,
		AgentID:  ea.config.ID,
		Status:   "completed",
		Result:   "Script task executed successfully",
	}
}

// handleDeviceConnect 处理设备连接
func (ea *EdgeAgent) handleDeviceConnect(deviceID string) {
	ea.logger.Info("Device connect request", "device_id", deviceID)
}

// handleDeviceDisconnect 处理设备断开
func (ea *EdgeAgent) handleDeviceDisconnect(deviceID string) {
	ea.logger.Info("Device disconnect request", "device_id", deviceID)
}

// handleScreenStreamStart 处理屏幕流开始
func (ea *EdgeAgent) handleScreenStreamStart(deviceID string) {
	ea.logger.Info("Screen stream start request", "device_id", deviceID)
}

// handleScreenStreamStop 处理屏幕流停止
func (ea *EdgeAgent) handleScreenStreamStop(deviceID string) {
	ea.logger.Info("Screen stream stop request", "device_id", deviceID)
}

// handleInput 处理输入事件
func (ea *EdgeAgent) handleInput(deviceID string, data map[string]interface{}) {
	ea.logger.Debug("Input event", "device_id", deviceID, "data", data)
}

// heartbeatLoop 心跳循环
func (ea *EdgeAgent) heartbeatLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ea.ctx.Done():
			return
		case <-ticker.C:
			ea.sendHeartbeat()
		}
	}
}

// sendHeartbeat 发送心跳
func (ea *EdgeAgent) sendHeartbeat() {
	heartbeat := map[string]interface{}{
		"id":         ea.config.ID,
		"timestamp":  time.Now().Unix(),
		"status":     "online",
		"device_count": 0, // 实际应该从设备管理器获取
	}

	data, _ := json.Marshal(heartbeat)
	ea.js.Publish("vphone.agents.heartbeat", data)
}

// deviceDiscoveryLoop 设备发现循环
func (ea *EdgeAgent) deviceDiscoveryLoop() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ea.ctx.Done():
			return
		case <-ticker.C:
			ea.discoverDevices()
		}
	}
}

// discoverDevices 发现设备
func (ea *EdgeAgent) discoverDevices() {
	// 通过 ADB 发现设备
	ea.logger.Debug("Discovering devices...")

	// 实际实现需要调用 ADB
	// 这里只是示例
	devices := []map[string]interface{}{}

	// 发布设备发现事件
	discovery := map[string]interface{}{
		"agent_id": ea.config.ID,
		"devices":  devices,
		"timestamp": time.Now().Unix(),
	}

	data, _ := json.Marshal(discovery)
	ea.js.Publish("vphone.agents.discovery", data)
}

func main() {
	// 初始化日志
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// 加载配置
	cfg := loadConfig()

	// 如果没有指定 Agent ID，生成一个
	if cfg.ID == "" {
		hostname, _ := os.Hostname()
		cfg.ID = fmt.Sprintf("agent-%s-%d", hostname, time.Now().Unix())
	}

	logger.Info("VPhone Edge Agent starting",
		"agent_id", cfg.ID,
		"gateway_url", cfg.GatewayURL,
		"nats_url", cfg.NATSURL,
		"region", cfg.Region,
		"node_type", cfg.NodeType,
	)

	// 创建 Agent
	edgeAgent, err := NewEdgeAgent(cfg, logger)
	if err != nil {
		logger.Error("Failed to create agent", "error", err)
		os.Exit(1)
	}

	// 启动 Agent
	if err := edgeAgent.Start(); err != nil {
		logger.Error("Failed to start agent", "error", err)
		os.Exit(1)
	}

	logger.Info("VPhone Edge Agent is running", "agent_id", cfg.ID)

	// 等待中断信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	<-sigCh
	logger.Info("Shutting down VPhone Edge Agent...")

	// 优雅关闭
	if err := edgeAgent.Stop(); err != nil {
		logger.Error("Failed to stop agent", "error", err)
	}

	logger.Info("VPhone Edge Agent stopped")
}

// Task 任务定义
type Task struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	DeviceID    string                 `json:"device_id"`
	Instruction string                 `json:"instruction"`
	Params      map[string]interface{} `json:"params"`
	Timeout     int                    `json:"timeout"`
}

// TaskResult 任务结果
type TaskResult struct {
	TaskID    string        `json:"task_id"`
	DeviceID  string        `json:"device_id"`
	AgentID   string        `json:"agent_id"`
	Status    string        `json:"status"`
	Result    string        `json:"result"`
	Error     string        `json:"error"`
	StartTime time.Time     `json:"start_time"`
	EndTime   time.Time     `json:"end_time"`
}

// ControlEvent 控制事件
type ControlEvent struct {
	Type     string                 `json:"type"`
	DeviceID string                 `json:"device_id"`
	Data     map[string]interface{} `json:"data"`
}
