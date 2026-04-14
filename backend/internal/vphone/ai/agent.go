// Package ai provides AI Agent for virtual phone automation
package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
)

// Agent defines AI Agent interface
type Agent interface {
	// Task execution
	ExecuteTask(ctx context.Context, instanceID string, task Task) (*TaskResult, error)
	ExecuteNaturalLanguage(ctx context.Context, instanceID string, instruction string) (*TaskResult, error)

	// Vision
	AnalyzeScreen(ctx context.Context, screenshot []byte, query string) (*ScreenAnalysis, error)
	FindElement(ctx context.Context, screenshot []byte, description string) (*Element, error)

	// Learning
	RecordAction(ctx context.Context, instanceID string, action Action) error
	LearnFromExecution(ctx context.Context, executionID string) error
}

// Task represents an AI task
type Task struct {
	ID          string                 `json:"id"`
	Type        TaskType               `json:"type"`
	Goal        string                 `json:"goal"`
	Steps       []string               `json:"steps,omitempty"`
	Context     map[string]interface{} `json:"context,omitempty"`
	MaxAttempts int                    `json:"max_attempts"`
	Timeout     time.Duration          `json:"timeout"`
}

// TaskType represents AI task type
type TaskType string

const (
	TaskTypeNavigation   TaskType = "navigation"
	TaskTypeFormFill     TaskType = "form_fill"
	TaskTypeDataExtract  TaskType = "data_extract"
	TaskTypeVerification TaskType = "verification"
	TaskTypeCustom       TaskType = "custom"
)

// TaskResult represents AI task result
type TaskResult struct {
	TaskID      string        `json:"task_id"`
	Success     bool          `json:"success"`
	Actions     []Action      `json:"actions"`
	Data        interface{}   `json:"data,omitempty"`
	Message     string        `json:"message,omitempty"`
	Duration    time.Duration `json:"duration"`
	Screenshots []string      `json:"screenshots,omitempty"` // base64 encoded
}

// Action represents an AI action
type Action struct {
	Type        string                 `json:"type"` // click, swipe, type, wait, assert
	Description string                 `json:"description"`
	Params      map[string]interface{} `json:"params"`
	Confidence  float64                `json:"confidence"`
}

// ScreenAnalysis represents screen analysis result
type ScreenAnalysis struct {
	Description string    `json:"description"`
	Elements    []Element `json:"elements"`
	Intent      string    `json:"intent,omitempty"`
}

// Element represents a UI element
type Element struct {
	Type        string  `json:"type"`
	Text        string  `json:"text,omitempty"`
	Description string  `json:"description,omitempty"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	Width       float64 `json:"width"`
	Height      float64 `json:"height"`
	Confidence  float64 `json:"confidence"`
}

// VisionModel defines vision model interface
type VisionModel interface {
	Analyze(ctx context.Context, imageBase64 string, prompt string) (string, error)
}

// agent implements Agent interface
type agent struct {
	visionModel VisionModel
	logger      *slog.Logger

	// Action executor
	executeAction func(instanceID string, action Action) error

	// Screenshot provider
	getScreenshot func(instanceID string) ([]byte, error)

	// In-memory learning storage
	actionHistory      map[string][]Action
	executionLearnings map[string]string
	mu                 sync.RWMutex
}

// NewAgent creates a new AI Agent
func NewAgent(
	visionModel VisionModel,
	logger *slog.Logger,
	executeAction func(instanceID string, action Action) error,
	getScreenshot func(instanceID string) ([]byte, error),
) Agent {
	if logger == nil {
		logger = slog.Default()
	}

	return &agent{
		visionModel:        visionModel,
		logger:             logger,
		executeAction:      executeAction,
		getScreenshot:      getScreenshot,
		actionHistory:      make(map[string][]Action),
		executionLearnings: make(map[string]string),
	}
}

// ExecuteTask executes an AI task
func (a *agent) ExecuteTask(ctx context.Context, instanceID string, task Task) (*TaskResult, error) {
	start := time.Now()
	result := &TaskResult{
		TaskID:  task.ID,
		Actions: make([]Action, 0),
	}

	if task.MaxAttempts == 0 {
		task.MaxAttempts = 10
	}
	if task.Timeout == 0 {
		task.Timeout = 5 * time.Minute
	}

	ctx, cancel := context.WithTimeout(ctx, task.Timeout)
	defer cancel()

	a.logger.Info("AI task started",
		"task_id", task.ID,
		"instance_id", instanceID,
		"goal", task.Goal,
	)

	for attempt := 0; attempt < task.MaxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			result.Success = false
			result.Message = "task timeout"
			result.Duration = time.Since(start)
			return result, nil
		default:
		}

		// Get screenshot
		screenshot, err := a.getScreenshot(instanceID)
		if err != nil {
			a.logger.Error("failed to get screenshot", "error", err)
			continue
		}

		// Analyze screen
		analysis, err := a.AnalyzeScreen(ctx, screenshot, task.Goal)
		if err != nil {
			a.logger.Error("failed to analyze screen", "error", err)
			continue
		}

		// Check if goal is achieved
		if a.isGoalAchieved(analysis, task) {
			result.Success = true
			result.Message = "goal achieved"
			result.Duration = time.Since(start)
			a.logger.Info("AI task completed", "task_id", task.ID, "attempts", attempt+1)
			return result, nil
		}

		// Determine next action
		nextAction, err := a.determineNextAction(ctx, screenshot, task, analysis)
		if err != nil {
			a.logger.Error("failed to determine next action", "error", err)
			continue
		}

		// Execute action
		if err := a.executeAction(instanceID, *nextAction); err != nil {
			a.logger.Error("failed to execute action", "error", err)
			continue
		}

		result.Actions = append(result.Actions, *nextAction)

		// Wait for UI to update
		time.Sleep(1 * time.Second)
	}

	result.Success = false
	result.Message = fmt.Sprintf("failed to achieve goal after %d attempts", task.MaxAttempts)
	result.Duration = time.Since(start)

	a.logger.Warn("AI task failed", "task_id", task.ID, "attempts", task.MaxAttempts)

	return result, nil
}

// ExecuteNaturalLanguage executes a natural language instruction
func (a *agent) ExecuteNaturalLanguage(ctx context.Context, instanceID string, instruction string) (*TaskResult, error) {
	task := Task{
		ID:          generateTaskID(),
		Type:        TaskTypeCustom,
		Goal:        instruction,
		MaxAttempts: 10,
		Timeout:     5 * time.Minute,
	}

	return a.ExecuteTask(ctx, instanceID, task)
}

// AnalyzeScreen analyzes a screen screenshot
func (a *agent) AnalyzeScreen(ctx context.Context, screenshot []byte, query string) (*ScreenAnalysis, error) {
	// Encode screenshot to base64
	imageBase64 := base64.StdEncoding.EncodeToString(screenshot)

	// Build prompt
	prompt := fmt.Sprintf(`
Analyze this Android screen screenshot and provide a detailed description.

User Query: %s

Please provide your analysis in the following JSON format:
{
  "description": "Brief description of the current screen",
  "elements": [
    {
      "type": "button|text|input|image|icon|other",
      "text": "Visible text on the element",
      "description": "Description of what this element appears to be",
      "x": 0.5,
      "y": 0.5,
      "width": 0.1,
      "height": 0.05,
      "confidence": 0.95
    }
  ],
  "intent": "What the user likely wants to do on this screen"
}

Coordinates should be normalized (0-1 range) relative to screen size.
`, query)

	// Call vision model
	response, err := a.visionModel.Analyze(ctx, imageBase64, prompt)
	if err != nil {
		return nil, fmt.Errorf("vision model error: %w", err)
	}

	// Parse response
	var analysis ScreenAnalysis
	if err := json.Unmarshal([]byte(response), &analysis); err != nil {
		// If JSON parsing fails, return a basic analysis
		return &ScreenAnalysis{
			Description: response,
			Elements:    []Element{},
		}, nil
	}

	return &analysis, nil
}

// FindElement finds an element on the screen
func (a *agent) FindElement(ctx context.Context, screenshot []byte, description string) (*Element, error) {
	analysis, err := a.AnalyzeScreen(ctx, screenshot, "Find element: "+description)
	if err != nil {
		return nil, err
	}

	// Find best matching element
	var bestMatch *Element
	bestScore := 0.0

	for i := range analysis.Elements {
		elem := &analysis.Elements[i]
		score := a.calculateMatchScore(elem, description)
		if score > bestScore {
			bestScore = score
			bestMatch = elem
		}
	}

	if bestMatch == nil || bestScore < 0.5 {
		return nil, errors.New("element not found")
	}

	return bestMatch, nil
}

// calculateMatchScore calculates how well an element matches a description
func (a *agent) calculateMatchScore(elem *Element, description string) float64 {
	// Simple matching - can be improved with NLP
	score := 0.0

	// Check text match
	if elem.Text != "" && containsIgnoreCase(elem.Text, description) {
		score += 0.5
	}

	// Check description match
	if elem.Description != "" && containsIgnoreCase(elem.Description, description) {
		score += 0.3
	}

	// Confidence boost
	score += elem.Confidence * 0.2

	return score
}

// isGoalAchieved checks if the goal is achieved based on screen analysis
func (a *agent) isGoalAchieved(analysis *ScreenAnalysis, task Task) bool {
	// This is a simplified check - in production, use more sophisticated logic
	// or ask the AI model to determine if the goal is achieved

	// Check if screen shows success/error states
	if containsIgnoreCase(analysis.Description, "success") ||
		containsIgnoreCase(analysis.Description, "completed") {
		return true
	}

	return false
}

// determineNextAction determines the next action to take
func (a *agent) determineNextAction(ctx context.Context, screenshot []byte, task Task, analysis *ScreenAnalysis) (*Action, error) {
	// Encode screenshot
	imageBase64 := base64.StdEncoding.EncodeToString(screenshot)

	// Build prompt
	prompt := fmt.Sprintf(`
Based on the current screen and the goal, determine the next action to take.

Goal: %s
Current Screen: %s
Available Elements: %s

Please respond with the next action in JSON format:
{
  "type": "click|swipe|type|wait|assert",
  "description": "What this action does",
  "params": {
    // For click: { "x": 0.5, "y": 0.5 }
    // For swipe: { "x1": 0.5, "y1": 0.5, "x2": 0.5, "y2": 0.5, "duration": 300 }
    // For type: { "text": "text to input" }
    // For wait: { "duration": 1000 }
  },
  "confidence": 0.9
}
`, task.Goal, analysis.Description, mustJSON(analysis.Elements))

	// Call vision model
	response, err := a.visionModel.Analyze(ctx, imageBase64, prompt)
	if err != nil {
		return nil, err
	}

	// Parse action
	var action Action
	if err := json.Unmarshal([]byte(response), &action); err != nil {
		return nil, fmt.Errorf("failed to parse action: %w", err)
	}

	return &action, nil
}

// RecordAction records an action for learning
func (a *agent) RecordAction(ctx context.Context, instanceID string, action Action) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.actionHistory[instanceID] = append(a.actionHistory[instanceID], action)
	a.logger.Debug("action recorded", "instance_id", instanceID, "action_type", action.Type, "history_len", len(a.actionHistory[instanceID]))
	return nil
}

// LearnFromExecution learns from a completed execution
func (a *agent) LearnFromExecution(ctx context.Context, executionID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Aggregate actions across all instances for this execution
	var totalActions int
	var successfulActions int
	actionTypes := make(map[string]int)

	for _, actions := range a.actionHistory {
		totalActions += len(actions)
		for _, action := range actions {
			actionTypes[action.Type]++
			if action.Confidence >= 0.8 {
				successfulActions++
			}
		}
	}

	var dominantAction string
	maxCount := 0
	for t, count := range actionTypes {
		if count > maxCount {
			maxCount = count
			dominantAction = t
		}
	}

	var learning string
	if totalActions > 0 {
		successRate := float64(successfulActions) / float64(totalActions) * 100
		learning = fmt.Sprintf("Execution %s: %d actions, %.1f%% high-confidence, dominant action: %s",
			executionID, totalActions, successRate, dominantAction)
	} else {
		learning = fmt.Sprintf("Execution %s: no actions recorded", executionID)
	}

	a.executionLearnings[executionID] = learning
	a.logger.Info("learning from execution", "execution_id", executionID, "learning", learning)

	// Clear action history after learning to prevent unbounded growth
	a.actionHistory = make(map[string][]Action)

	return nil
}

// Helper functions

func generateTaskID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}

func containsIgnoreCase(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 &&
		(len(s) > len(substr) || s == substr) &&
		containsFold(s, substr)
}

func containsFold(s, substr string) bool {
	// Simple case-insensitive contains
	return len(s) >= len(substr) && (s == substr ||
		containsLower(s, substr))
}

func containsLower(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

func mustJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}
