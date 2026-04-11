package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/vphone/pkg/models"
)

// TaskExecutor 任务执行器
type TaskExecutor struct {
	deviceManager *DeviceManager
	autoglmClient *AutoGLMClient
	logger        *slog.Logger

	// 正在执行的任务
	runningTasks map[string]context.CancelFunc
	mu           sync.RWMutex
}

// NewTaskExecutor 创建任务执行器
func NewTaskExecutor(deviceManager *DeviceManager, autoglmClient *AutoGLMClient, logger *slog.Logger) *TaskExecutor {
	return &TaskExecutor{
		deviceManager: deviceManager,
		autoglmClient: autoglmClient,
		logger:        logger,
		runningTasks:  make(map[string]context.CancelFunc),
	}
}

// Execute 执行任务
func (e *TaskExecutor) Execute(ctx context.Context, taskID, deviceID, workbenchID string) (string, error) {
	// 检查任务是否已被取消
	e.mu.RLock()
	if _, exists := e.runningTasks[taskID]; exists {
		e.mu.RUnlock()
		return "", fmt.Errorf("task already running")
	}
	e.mu.RUnlock()

	// 创建可取消的上下文
	taskCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// 注册任务
	e.mu.Lock()
	e.runningTasks[taskID] = cancel
	e.mu.Unlock()

	// 清理任务
	defer func() {
		e.mu.Lock()
		delete(e.runningTasks, taskID)
		e.mu.Unlock()
	}()

	// 获取设备
	device := e.deviceManager.GetDevice(deviceID)
	if device == nil {
		return "", fmt.Errorf("device not found: %s", deviceID)
	}

	e.logger.Info("Starting task execution",
		"task_id", taskID,
		"device_id", deviceID,
		"workbench", workbenchID,
	)

	// 根据工作台类型选择执行策略
	switch models.WorkbenchType(workbenchID) {
	case models.WorkbenchTypeDev:
		return e.executeDevTask(taskCtx, taskID, device)
	case models.WorkbenchTypeVideo:
		return e.executeVideoTask(taskCtx, taskID, device)
	case models.WorkbenchTypeQuant:
		return e.executeQuantTask(taskCtx, taskID, device)
	case models.WorkbenchTypeEcommerce:
		return e.executeEcommerceTask(taskCtx, taskID, device)
	default:
		return e.executeAutoGLMTask(taskCtx, taskID, device, "")
	}
}

// CancelTask 取消任务
func (e *TaskExecutor) CancelTask(taskID string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if cancel, exists := e.runningTasks[taskID]; exists {
		cancel()
		delete(e.runningTasks, taskID)
		e.logger.Info("Task cancelled", "task_id", taskID)
	}
}

// Stop 停止所有任务
func (e *TaskExecutor) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()

	for taskID, cancel := range e.runningTasks {
		cancel()
		delete(e.runningTasks, taskID)
		e.logger.Info("Task stopped", "task_id", taskID)
	}
}

// executeAutoGLMTask 执行 AutoGLM 任务
func (e *TaskExecutor) executeAutoGLMTask(ctx context.Context, taskID string, device *models.Device, instruction string) (string, error) {
	// 截图
	screenshot, err := e.deviceManager.Screenshot(device.ID)
	if err != nil {
		return "", fmt.Errorf("failed to take screenshot: %w", err)
	}

	// 调用 AutoGLM
	resp, err := e.autoglmClient.Execute(ctx, instruction, screenshot)
	if err != nil {
		return "", fmt.Errorf("autoglm execution failed: %w", err)
	}

	if !resp.Success {
		return "", fmt.Errorf("autoglm execution failed: %s", resp.Error)
	}

	// 解析执行结果
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(resp.Result), &result); err != nil {
		// 如果不是 JSON，直接返回结果字符串
		return resp.Result, nil
	}

	// 执行 AutoGLM 返回的动作
	if actions, ok := result["actions"].([]interface{}); ok {
		for _, action := range actions {
			if actionMap, ok := action.(map[string]interface{}); ok {
				if err := e.executeAction(ctx, device, actionMap); err != nil {
					e.logger.Error("Failed to execute action", "error", err)
				}
			}
		}
	}

	return resp.Result, nil
}

// executeDevTask 执行开发工作台任务
func (e *TaskExecutor) executeDevTask(ctx context.Context, taskID string, device *models.Device) (string, error) {
	// 开发工作台任务：代码编辑、Git 操作、文档查看等
	e.logger.Info("Executing dev task", "task_id", taskID)

	// 示例：打开开发者选项
	if err := e.deviceManager.StartApp(device.ID, "com.android.settings"); err != nil {
		return "", fmt.Errorf("failed to open settings: %w", err)
	}

	// 等待设置打开
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(2 * time.Second):
	}

	// 向下滚动查找开发者选项
	for i := 0; i < 5; i++ {
		e.deviceManager.Swipe(device.ID, 500, 1500, 500, 500, 300)
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}

	return "Developer options opened", nil
}

// executeVideoTask 执行视频工作台任务
func (e *TaskExecutor) executeVideoTask(ctx context.Context, taskID string, device *models.Device) (string, error) {
	// 视频工作台任务：视频录制、编辑、上传等
	e.logger.Info("Executing video task", "task_id", taskID)

	// 示例：打开相机应用
	if err := e.deviceManager.KeyEvent(device.ID, 27); err != nil { // KEYCODE_CAMERA
		return "", fmt.Errorf("failed to open camera: %w", err)
	}

	return "Camera opened", nil
}

// executeQuantTask 执行量化工作台任务
func (e *TaskExecutor) executeQuantTask(ctx context.Context, taskID string, device *models.Device) (string, error) {
	// 量化工作台任务：交易 App 操作、数据查看等
	e.logger.Info("Executing quant task", "task_id", taskID)

	// 示例：打开交易应用（假设包名为 com.example.trading）
	if err := e.deviceManager.StartApp(device.ID, "com.example.trading"); err != nil {
		return "", fmt.Errorf("failed to open trading app: %w", err)
	}

	return "Trading app opened", nil
}

// executeEcommerceTask 执行电商工作台任务
func (e *TaskExecutor) executeEcommerceTask(ctx context.Context, taskID string, device *models.Device) (string, error) {
	// 电商工作台任务：商品浏览、下单、订单管理等
	e.logger.Info("Executing ecommerce task", "task_id", taskID)

	// 示例：打开电商应用
	if err := e.deviceManager.StartApp(device.ID, "com.taobao.taobao"); err != nil {
		return "", fmt.Errorf("failed to open ecommerce app: %w", err)
	}

	return "Ecommerce app opened", nil
}

// executeAction 执行单个动作
func (e *TaskExecutor) executeAction(ctx context.Context, device *models.Device, action map[string]interface{}) error {
	actionType, ok := action["type"].(string)
	if !ok {
		return fmt.Errorf("action type not found")
	}

	switch actionType {
	case "tap":
		x := int(action["x"].(float64))
		y := int(action["y"].(float64))
		return e.deviceManager.Tap(device.ID, x, y)

	case "swipe":
		x1 := int(action["x1"].(float64))
		y1 := int(action["y1"].(float64))
		x2 := int(action["x2"].(float64))
		y2 := int(action["y2"].(float64))
		duration := 300
		if d, ok := action["duration"].(float64); ok {
			duration = int(d)
		}
		return e.deviceManager.Swipe(device.ID, x1, y1, x2, y2, duration)

	case "input":
		text := action["text"].(string)
		return e.deviceManager.InputText(device.ID, text)

	case "key":
		keyCode := int(action["keycode"].(float64))
		return e.deviceManager.KeyEvent(device.ID, keyCode)

	case "start_app":
		packageName := action["package"].(string)
		return e.deviceManager.StartApp(device.ID, packageName)

	case "stop_app":
		packageName := action["package"].(string)
		return e.deviceManager.StopApp(device.ID, packageName)

	case "wait":
		duration := 1 * time.Second
		if d, ok := action["duration"].(float64); ok {
			duration = time.Duration(d) * time.Millisecond
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(duration):
		}
		return nil

	default:
		return fmt.Errorf("unknown action type: %s", actionType)
	}
}
