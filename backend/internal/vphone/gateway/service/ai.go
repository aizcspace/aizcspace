// Package service provides AI automation service
package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/vphone/gateway/types"
)

// VisionModel defines vision model interface
type VisionModel interface {
	Analyze(ctx context.Context, imageBase64, prompt string) (string, error)
}

// ControlClient defines control client interface
type ControlClient interface {
	Screenshot(ctx context.Context, instanceID string) ([]byte, error)
	Click(ctx context.Context, instanceID string, x, y int) error
	Swipe(ctx context.Context, instanceID string, x1, y1, x2, y2 int, duration int) error
	Input(ctx context.Context, instanceID string, text string) error
	LaunchApp(ctx context.Context, instanceID string, packageName string) error
	PressKey(ctx context.Context, instanceID string, keyCode int) error
}

// AIService provides AI automation service
type AIService struct {
	controlClient ControlClient
	visionModel   VisionModel
	logger        *slog.Logger
}

// NewAIService creates a new AI service
func NewAIService(controlClient ControlClient, visionModel VisionModel, logger *slog.Logger) *AIService {
	if logger == nil {
		logger = slog.Default()
	}
	return &AIService{
		controlClient: controlClient,
		visionModel:   visionModel,
		logger:        logger,
	}
}

// ExecuteTask executes an AI task
func (s *AIService) ExecuteTask(ctx context.Context, instanceID, goal string, maxAttempts int) error {
	s.logger.Info("executing AI task",
		"instance_id", instanceID,
		"goal", goal,
		"max_attempts", maxAttempts,
	)

	for attempt := 0; attempt < maxAttempts; attempt++ {
		// 1. Get current screen screenshot
		screenshot, err := s.controlClient.Screenshot(ctx, instanceID)
		if err != nil {
			return fmt.Errorf("failed to get screenshot: %w", err)
		}

		// 2. Analyze screen with AI
		analysis, err := s.analyzeScreen(ctx, screenshot, goal)
		if err != nil {
			s.logger.Error("failed to analyze screen", "error", err)
			time.Sleep(2 * time.Second)
			continue
		}

		s.logger.Debug("screen analysis",
			"goal_achieved", analysis.GoalAchieved,
			"confidence", analysis.Confidence,
			"description", analysis.Description,
		)

		// 3. Check if goal is achieved
		if analysis.GoalAchieved {
			s.logger.Info("goal achieved", "instance_id", instanceID, "attempts", attempt+1)
			return nil
		}

		// 4. Execute next action
		if analysis.NextAction != nil {
			if err := s.executeAction(ctx, instanceID, analysis.NextAction); err != nil {
				s.logger.Error("failed to execute action", "error", err)
			}
		}

		// 5. Wait for UI to update
		time.Sleep(2 * time.Second)
	}

	return fmt.Errorf("failed to achieve goal after %d attempts", maxAttempts)
}

// ExecuteVisionTask executes a vision task
func (s *AIService) ExecuteVisionTask(ctx context.Context, instanceID, task, target string) error {
	s.logger.Info("executing vision task",
		"instance_id", instanceID,
		"task", task,
		"target", target,
	)

	// Get screenshot
	screenshot, err := s.controlClient.Screenshot(ctx, instanceID)
	if err != nil {
		return err
	}

	// Build prompt based on task type
	prompt := s.buildVisionPrompt(task, target)

	// Analyze with AI
	imageBase64 := base64.StdEncoding.EncodeToString(screenshot)
	response, err := s.visionModel.Analyze(ctx, imageBase64, prompt)
	if err != nil {
		return err
	}

	// Parse response
	var analysis types.ScreenAnalysis
	if err := json.Unmarshal([]byte(response), &analysis); err != nil {
		return err
	}

	// Execute action if found
	if analysis.NextAction != nil {
		return s.executeAction(ctx, instanceID, analysis.NextAction)
	}

	return fmt.Errorf("target not found: %s", target)
}

// OpenApp opens an app
func (s *AIService) OpenApp(ctx context.Context, instanceID, appName string) error {
	instruction := fmt.Sprintf("打开%s应用", appName)
	return s.ExecuteTask(ctx, instanceID, instruction, 5)
}

// NavigateTo navigates to a page
func (s *AIService) NavigateTo(ctx context.Context, instanceID, destination string) error {
	instruction := fmt.Sprintf("导航到%s页面", destination)
	return s.ExecuteTask(ctx, instanceID, instruction, 10)
}

// FillForm fills a form
func (s *AIService) FillForm(ctx context.Context, instanceID string, fields map[string]string) error {
	for fieldName, value := range fields {
		instruction := fmt.Sprintf("在%s字段输入%s", fieldName, value)
		if err := s.ExecuteTask(ctx, instanceID, instruction, 5); err != nil {
			return err
		}
	}
	return nil
}

// UploadMedia uploads media
func (s *AIService) UploadMedia(ctx context.Context, instanceID string, mediaURLs []string) error {
	for _, url := range mediaURLs {
		instruction := fmt.Sprintf("上传媒体文件 %s", url)
		if err := s.ExecuteTask(ctx, instanceID, instruction, 10); err != nil {
			return err
		}
	}
	return nil
}

// Click clicks on screen
func (s *AIService) Click(ctx context.Context, instanceID, target string) error {
	return s.ExecuteVisionTask(ctx, instanceID, "find_and_click", target)
}

// analyzeScreen analyzes screen with AI
func (s *AIService) analyzeScreen(ctx context.Context, screenshot []byte, goal string) (*types.ScreenAnalysis, error) {
	imageBase64 := base64.StdEncoding.EncodeToString(screenshot)

	prompt := fmt.Sprintf(`
你是一个手机自动化助手。当前目标是：%s

请分析这个屏幕截图，并告诉我：
1. 目标是否已经达成？
2. 如果没有达成，下一步应该执行什么操作？
3. 操作的置信度是多少？
4. 简要描述当前屏幕状态

请以 JSON 格式返回：
{
  "goal_achieved": true/false,
  "next_action": {
    "type": "click/swipe/input/wait/launch_app",
    "params": {...}
  },
  "confidence": 0.0-1.0,
  "description": "操作说明"
}

操作类型说明：
- click: 点击屏幕，params包含x, y坐标
- swipe: 滑动屏幕，params包含x1, y1, x2, y2, duration
- input: 输入文本，params包含text
- wait: 等待，params包含duration(秒)
- launch_app: 启动应用，params包含package_name
`, goal)

	response, err := s.visionModel.Analyze(ctx, imageBase64, prompt)
	if err != nil {
		return nil, err
	}

	var analysis types.ScreenAnalysis
	if err := json.Unmarshal([]byte(response), &analysis); err != nil {
		return nil, fmt.Errorf("failed to parse analysis: %w", err)
	}

	return &analysis, nil
}

// executeAction executes an action
func (s *AIService) executeAction(ctx context.Context, instanceID string, action *types.AIAction) error {
	s.logger.Debug("executing action",
		"type", action.Type,
		"params", action.Params,
	)

	switch action.Type {
	case "click":
		x := int(action.Params["x"].(float64))
		y := int(action.Params["y"].(float64))
		return s.controlClient.Click(ctx, instanceID, x, y)

	case "swipe":
		x1 := int(action.Params["x1"].(float64))
		y1 := int(action.Params["y1"].(float64))
		x2 := int(action.Params["x2"].(float64))
		y2 := int(action.Params["y2"].(float64))
		duration := 500
		if d, ok := action.Params["duration"].(float64); ok {
			duration = int(d)
		}
		return s.controlClient.Swipe(ctx, instanceID, x1, y1, x2, y2, duration)

	case "input":
		text := action.Params["text"].(string)
		return s.controlClient.Input(ctx, instanceID, text)

	case "wait":
		duration := 2.0
		if d, ok := action.Params["duration"].(float64); ok {
			duration = d
		}
		time.Sleep(time.Duration(duration) * time.Second)
		return nil

	case "launch_app":
		packageName := action.Params["package_name"].(string)
		return s.controlClient.LaunchApp(ctx, instanceID, packageName)

	default:
		return fmt.Errorf("unknown action type: %s", action.Type)
	}
}

// buildVisionPrompt builds vision prompt
func (s *AIService) buildVisionPrompt(task, target string) string {
	switch task {
	case "find_and_click":
		return fmt.Sprintf(`
在屏幕截图中找到"%s"，并返回点击它的坐标。
请以 JSON 格式返回：
{
  "goal_achieved": false,
  "next_action": {
    "type": "click",
    "params": {"x": 100, "y": 200}
  },
  "confidence": 0.95,
  "description": "找到%s并点击"
}
`, target, target)

	case "read_text":
		return fmt.Sprintf(`
在屏幕截图中找到"%s"并读取其文本内容。
请以 JSON 格式返回：
{
  "goal_achieved": true,
  "next_action": null,
  "confidence": 0.95,
  "description": "读取到的文本内容"
}
`, target)

	default:
		return fmt.Sprintf(`
在屏幕截图中执行"%s"操作，目标是"%s"。
请以 JSON 格式返回操作指令。
`, task, target)
	}
}

// MockVisionModel is a mock vision model for testing
type MockVisionModel struct {
	logger *slog.Logger
}

// NewMockVisionModel creates a new mock vision model
func NewMockVisionModel(logger *slog.Logger) *MockVisionModel {
	if logger == nil {
		logger = slog.Default()
	}
	return &MockVisionModel{logger: logger}
}

// Analyze analyzes image
func (m *MockVisionModel) Analyze(ctx context.Context, imageBase64, prompt string) (string, error) {
	m.logger.Debug("mock vision analyze", "prompt_length", len(prompt))

	// Return mock response
	response := types.ScreenAnalysis{
		GoalAchieved: false,
		NextAction: &types.AIAction{
			Type: "click",
			Params: map[string]interface{}{
				"x": 500.0,
				"y": 1000.0,
			},
		},
		Confidence:  0.9,
		Description: "Mock analysis result",
	}

	data, _ := json.Marshal(response)
	return string(data), nil
}
