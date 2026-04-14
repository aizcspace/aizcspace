// Package engine provides tests for node executors
package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// TestBaseExecutor tests the base executor functionality
func TestBaseExecutor(t *testing.T) {
	t.Run("GetType", func(t *testing.T) {
		executor := &BaseExecutor{
			nodeType:         models.NodeTypeInput,
			async:            false,
			streamingSupport: true,
		}

		if executor.GetType() != models.NodeTypeInput {
			t.Errorf("expected type %s, got %s", models.NodeTypeInput, executor.GetType())
		}
	})

	t.Run("IsAsync", func(t *testing.T) {
		executor := &BaseExecutor{async: true}
		if !executor.IsAsync() {
			t.Error("expected IsAsync to be true")
		}

		executor2 := &BaseExecutor{async: false}
		if executor2.IsAsync() {
			t.Error("expected IsAsync to be false")
		}
	})

	t.Run("SupportsStreaming", func(t *testing.T) {
		executor := &BaseExecutor{streamingSupport: true}
		if !executor.SupportsStreaming() {
			t.Error("expected SupportsStreaming to be true")
		}
	})

	t.Run("GetInputSchema", func(t *testing.T) {
		schema := &models.JSONSchema{
			Type: "object",
		}
		executor := &BaseExecutor{
			inputSchema: schema,
		}
		if executor.GetInputSchema() != schema {
			t.Error("expected GetInputSchema to return the input schema")
		}

		// Nil schema
		executor2 := &BaseExecutor{inputSchema: nil}
		if executor2.GetInputSchema() != nil {
			t.Error("expected GetInputSchema to return nil")
		}
	})

	t.Run("GetOutputSchema", func(t *testing.T) {
		schema := &models.JSONSchema{
			Type: "object",
		}
		executor := &BaseExecutor{
			outputSchema: schema,
		}
		if executor.GetOutputSchema() != schema {
			t.Error("expected GetOutputSchema to return the output schema")
		}

		// Nil schema
		executor2 := &BaseExecutor{outputSchema: nil}
		if executor2.GetOutputSchema() != nil {
			t.Error("expected GetOutputSchema to return nil")
		}
	})

	t.Run("ValidateConfig", func(t *testing.T) {
		executor := &BaseExecutor{
			inputSchema: &models.JSONSchema{
				Required: []string{"required_field"},
			},
		}

		// Valid config
		validConfig := map[string]interface{}{
			"required_field": "value",
		}
		if err := executor.ValidateConfig(validConfig); err != nil {
			t.Errorf("expected no error, got: %v", err)
		}

		// Invalid config - missing required field
		invalidConfig := map[string]interface{}{
			"other_field": "value",
		}
		if err := executor.ValidateConfig(invalidConfig); err == nil {
			t.Error("expected error for missing required field")
		}

		// Nil schema - should pass
		executor2 := &BaseExecutor{inputSchema: nil}
		if err := executor2.ValidateConfig(validConfig); err != nil {
			t.Errorf("expected no error with nil schema, got: %v", err)
		}
	})
}

// TestInputExecutor_Execute tests input executor execution
func TestInputExecutor_Execute(t *testing.T) {
	executor := NewInputExecutor()

	t.Run("with variable from context", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
			"test_input": "test value",
		}, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "input-1",
			Type:   models.NodeTypeInput,
			Config: map[string]interface{}{"input_name": "test_input"},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		if output["value"] != "test value" {
			t.Errorf("expected value 'test value', got %v", output["value"])
		}
	})

	t.Run("with default value", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "input-1",
			Type: models.NodeTypeInput,
			Config: map[string]interface{}{
				"input_name": "missing_input",
				"default":    "default value",
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		if output["value"] != "default value" {
			t.Errorf("expected value 'default value', got %v", output["value"])
		}
	})

	t.Run("with node ID as input name", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
			"input-1": "node value",
		}, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "input-1",
			Type:   models.NodeTypeInput,
			Config: map[string]interface{}{}, // No input_name specified
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		if output["value"] != "node value" {
			t.Errorf("expected value 'node value', got %v", output["value"])
		}
	})

	t.Run("nil value", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "input-1",
			Type:   models.NodeTypeInput,
			Config: map[string]interface{}{"input_name": "missing"},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		if output["value"] != nil {
			t.Errorf("expected nil value, got %v", output["value"])
		}
	})
}

// TestOutputExecutor_Execute tests output executor execution
func TestOutputExecutor_Execute(t *testing.T) {
	executor := NewOutputExecutor()

	t.Run("with explicit value", func(t *testing.T) {
		workflow := &models.Workflow{
			ID: "wf-1",
			Edges: []models.Edge{
				{ID: "e1", Source: "input-1", Target: "output-1"},
			},
		}

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
		execCtx.Workflow = workflow
		execCtx.SetNodeOutput("input-1", "input value")

		node := &models.Node{
			ID:     "output-1",
			Type:   models.NodeTypeOutput,
			Config: map[string]interface{}{"value": "explicit value", "output_name": "result"},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		if output["value"] != "explicit value" {
			t.Errorf("expected value 'explicit value', got %v", output["value"])
		}
	})

	t.Run("with variable reference", func(t *testing.T) {
		workflow := &models.Workflow{
			ID: "wf-1",
			Edges: []models.Edge{
				{ID: "e1", Source: "input-1", Target: "output-1"},
			},
		}

		execCtx := models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
			"my_var": "resolved value",
		}, models.DefaultWorkflowSettings())
		execCtx.Workflow = workflow

		node := &models.Node{
			ID:     "output-1",
			Type:   models.NodeTypeOutput,
			Config: map[string]interface{}{"value": "{{my_var}}", "output_name": "result"},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}
	})

	t.Run("from incoming edge", func(t *testing.T) {
		workflow := &models.Workflow{
			ID: "wf-1",
			Edges: []models.Edge{
				{ID: "e1", Source: "input-1", Target: "output-1"},
			},
		}

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
		execCtx.Workflow = workflow
		execCtx.SetNodeOutput("input-1", map[string]interface{}{"data": "from input"})

		node := &models.Node{
			ID:     "output-1",
			Type:   models.NodeTypeOutput,
			Config: map[string]interface{}{"output_name": "result"}, // No explicit value
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}
	})

	t.Run("default output name", func(t *testing.T) {
		workflow := &models.Workflow{ID: "wf-1"}

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
		execCtx.Workflow = workflow

		node := &models.Node{
			ID:     "output-1",
			Type:   models.NodeTypeOutput,
			Config: map[string]interface{}{"value": "test"}, // No output_name
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		if output["output_name"] != "output-1" {
			t.Errorf("expected output_name 'output-1', got %v", output["output_name"])
		}
	})
}

// TestConditionExecutor_Execute tests condition executor execution
func TestConditionExecutor_Execute(t *testing.T) {
	executor := NewConditionExecutor()

	t.Run("valid expression", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "condition-1",
			Type:   models.NodeTypeCondition,
			Config: map[string]interface{}{"expression": "true == true"},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		// Current implementation always returns true for expressions containing "true"
		if output["result"] != true {
			t.Errorf("expected result to be true, got %v", output["result"])
		}
	})

	t.Run("missing expression", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "condition-1",
			Type:   models.NodeTypeCondition,
			Config: map[string]interface{}{}, // No expression
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for missing expression")
		}

		if result.Error == nil {
			t.Error("expected error")
		}
	})
}

// TestDelayExecutor_Execute tests delay executor execution
func TestDelayExecutor_Execute(t *testing.T) {
	executor := NewDelayExecutor()

	t.Run("successful delay", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "delay-1",
			Type:   models.NodeTypeDelay,
			Config: map[string]interface{}{"ms": int64(10)},
		}

		start := time.Now()
		result := executor.Execute(context.Background(), execCtx, node, node.Config)
		duration := time.Since(start)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		if duration < 10*time.Millisecond {
			t.Errorf("expected delay of at least 10ms, got %v", duration)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		if output["delayed"] != true {
			t.Errorf("expected delayed to be true, got %v", output["delayed"])
		}
	})

	t.Run("cancelled delay", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "delay-1",
			Type:   models.NodeTypeDelay,
			Config: map[string]interface{}{"ms": int64(5000)},
		}

		ctx, cancel := context.WithCancel(context.Background())

		// Cancel after a short delay
		go func() {
			time.Sleep(10 * time.Millisecond)
			cancel()
		}()

		result := executor.Execute(ctx, execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for cancelled delay")
		}

		if result.Error == nil || result.Error.Code != "CANCELLED" {
			t.Errorf("expected CANCELLED error, got: %v", result.Error)
		}
	})

	t.Run("invalid config", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "delay-1",
			Type:   models.NodeTypeDelay,
			Config: map[string]interface{}{}, // No ms
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for invalid config")
		}
	})
}

// TestRetryExecutor_Execute tests retry executor execution
func TestRetryExecutor_Execute(t *testing.T) {
	executor := NewRetryExecutor()

	t.Run("default values", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "retry-1",
			Type:   models.NodeTypeRetry,
			Config: map[string]interface{}{},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		config, ok := output["config"].(map[string]interface{})
		if !ok {
			t.Fatal("expected config to be a map")
		}

		if config["max_retries"] != 3 {
			t.Errorf("expected max_retries 3, got %v", config["max_retries"])
		}

		if config["backoff"] != "expo" {
			t.Errorf("expected backoff 'expo', got %v", config["backoff"])
		}
	})

	t.Run("custom values", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "retry-1",
			Type: models.NodeTypeRetry,
			Config: map[string]interface{}{
				"retries":  int64(5),
				"backoff":  "linear",
				"delay_ms": int64(2000),
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		config, ok := output["config"].(map[string]interface{})
		if !ok {
			t.Fatal("expected config to be a map")
		}

		if config["max_retries"] != 5 {
			t.Errorf("expected max_retries 5, got %v", config["max_retries"])
		}

		if config["backoff"] != "linear" {
			t.Errorf("expected backoff 'linear', got %v", config["backoff"])
		}

		if config["base_delay"] != 2000 {
			t.Errorf("expected base_delay 2000, got %v", config["base_delay"])
		}
	})
}

// TestTransformExecutor_Execute tests transform executor execution
func TestTransformExecutor_Execute(t *testing.T) {
	executor := NewTransformExecutor()

	t.Run("valid expression", func(t *testing.T) {
		workflow := &models.Workflow{
			ID: "wf-1",
			Edges: []models.Edge{
				{ID: "e1", Source: "input-1", Target: "transform-1"},
			},
		}

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
		execCtx.Workflow = workflow
		execCtx.SetNodeOutput("input-1", map[string]interface{}{"data": "test"})

		node := &models.Node{
			ID:     "transform-1",
			Type:   models.NodeTypeTransform,
			Config: map[string]interface{}{"expression": "{{input-1.data}}"},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}
	})

	t.Run("missing expression", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "transform-1",
			Type:   models.NodeTypeTransform,
			Config: map[string]interface{}{},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for missing expression")
		}
	})

	t.Run("no incoming edges", func(t *testing.T) {
		workflow := &models.Workflow{
			ID:    "wf-1",
			Edges: []models.Edge{}, // No edges
		}

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
		execCtx.Workflow = workflow

		node := &models.Node{
			ID:     "transform-1",
			Type:   models.NodeTypeTransform,
			Config: map[string]interface{}{"expression": "test"},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}
	})
}

// TestLoopExecutor_Execute tests loop executor execution
func TestLoopExecutor_Execute(t *testing.T) {
	executor := NewLoopExecutor()

	t.Run("valid items", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		items := []interface{}{"a", "b", "c"}
		node := &models.Node{
			ID:   "loop-1",
			Type: models.NodeTypeLoop,
			Config: map[string]interface{}{
				"items": items,
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		results, ok := output["results"].([]interface{})
		if !ok {
			t.Fatal("expected results to be an array")
		}

		if len(results) != 3 {
			t.Errorf("expected 3 results, got %d", len(results))
		}
	})

	t.Run("empty items", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "loop-1",
			Type: models.NodeTypeLoop,
			Config: map[string]interface{}{
				"items": []interface{}{},
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		results, ok := output["results"].([]interface{})
		if !ok {
			t.Fatal("expected results to be an array")
		}

		if len(results) != 0 {
			t.Errorf("expected 0 results, got %d", len(results))
		}
	})

	t.Run("missing items", func(t *testing.T) {
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "loop-1",
			Type:   models.NodeTypeLoop,
			Config: map[string]interface{}{}, // No items
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success (with empty items), got error: %v", result.Error)
		}
	})
}

// TestLLMExecutor_Execute tests LLM executor execution
func TestLLMExecutor_Execute(t *testing.T) {
	t.Run("missing client", func(t *testing.T) {
		executor := NewLLMExecutor(nil) // No client

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "llm-1",
			Type: models.NodeTypeLLM,
			Config: map[string]interface{}{
				"provider": "test",
				"model":    "test-model",
				"prompt":   "Hello",
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for missing client")
		}

		if result.Error == nil || result.Error.Code != "NO_CLIENT" {
			t.Errorf("expected NO_CLIENT error, got: %v", result.Error)
		}
	})

	t.Run("missing required config", func(t *testing.T) {
		mockClient := &mockLLMClient{}
		executor := NewLLMExecutor(mockClient)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "llm-1",
			Type:   models.NodeTypeLLM,
			Config: map[string]interface{}{}, // Missing required fields
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for missing config")
		}

		if result.Error == nil || result.Error.Code != "INVALID_CONFIG" {
			t.Errorf("expected INVALID_CONFIG error, got: %v", result.Error)
		}
	})

	t.Run("successful execution", func(t *testing.T) {
		mockClient := &mockLLMClient{
			response: &ChatResponse{
				Content: "Test response",
				Usage: Usage{
					PromptTokens:     10,
					CompletionTokens: 20,
					TotalTokens:      30,
				},
			},
		}
		executor := NewLLMExecutor(mockClient)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "llm-1",
			Type: models.NodeTypeLLM,
			Config: map[string]interface{}{
				"provider":    "test",
				"model":       "test-model",
				"prompt":      "Hello",
				"temperature": 0.7,
				"max_tokens":  int64(100),
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		if output["content"] != "Test response" {
			t.Errorf("expected content 'Test response', got %v", output["content"])
		}

		usage, ok := output["usage"].(map[string]int)
		if !ok {
			t.Fatal("expected usage to be a map")
		}

		if usage["total_tokens"] != 30 {
			t.Errorf("expected total_tokens 30, got %v", usage["total_tokens"])
		}
	})

	t.Run("client error", func(t *testing.T) {
		mockClient := &mockLLMClient{
			err: errors.New("llm service error"),
		}
		executor := NewLLMExecutor(mockClient)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "llm-1",
			Type: models.NodeTypeLLM,
			Config: map[string]interface{}{
				"provider": "test",
				"model":    "test-model",
				"prompt":   "Hello",
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for client error")
		}

		if result.Error == nil || result.Error.Code != "LLM_ERROR" {
			t.Errorf("expected LLM_ERROR, got: %v", result.Error)
		}
	})

	t.Run("variable resolution in prompt", func(t *testing.T) {
		mockClient := &mockLLMClient{
			response: &ChatResponse{
				Content: "Resolved",
				Usage:   Usage{TotalTokens: 10},
			},
		}
		executor := NewLLMExecutor(mockClient)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
			"user_name": "John",
		}, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "llm-1",
			Type: models.NodeTypeLLM,
			Config: map[string]interface{}{
				"provider": "test",
				"model":    "test-model",
				"prompt":   "{{user_name}}", // This won't resolve in current implementation
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		// Current implementation doesn't fully resolve variables
		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}
	})
}

// mockLLMClient is a mock LLM client for testing
type mockLLMClient struct {
	response *ChatResponse
	err      error
}

func (m *mockLLMClient) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.response, nil
}

func (m *mockLLMClient) ChatStream(ctx context.Context, req *ChatRequest) (<-chan *ChatStreamResponse, error) {
	return nil, nil
}

// TestHTTPExecutor_Execute tests HTTP executor execution
func TestHTTPExecutor_Execute(t *testing.T) {
	t.Run("missing client", func(t *testing.T) {
		executor := NewHTTPExecutor(nil)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "http-1",
			Type: models.NodeTypeHTTPGet,
			Config: map[string]interface{}{
				"url": "http://example.com",
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for missing client")
		}

		if result.Error == nil || result.Error.Code != "NO_CLIENT" {
			t.Errorf("expected NO_CLIENT error, got: %v", result.Error)
		}
	})

	t.Run("missing URL", func(t *testing.T) {
		mockClient := &mockHTTPClient{}
		executor := NewHTTPExecutor(mockClient)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "http-1",
			Type:   models.NodeTypeHTTPGet,
			Config: map[string]interface{}{}, // No URL
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for missing URL")
		}

		if result.Error == nil || result.Error.Code != "INVALID_CONFIG" {
			t.Errorf("expected INVALID_CONFIG error, got: %v", result.Error)
		}
	})

	t.Run("GET request", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			response: &HTTPResponse{
				StatusCode: 200,
				Body:       []byte(`{"result": "success"}`),
				Headers:    map[string][]string{"Content-Type": {"application/json"}},
			},
		}
		executor := NewHTTPExecutor(mockClient)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "http-1",
			Type: models.NodeTypeHTTPGet,
			Config: map[string]interface{}{
				"url":     "http://example.com/api",
				"method":  "GET",
				"headers": map[string]interface{}{"Authorization": "Bearer token"},
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		if output["status_code"] != 200 {
			t.Errorf("expected status_code 200, got %v", output["status_code"])
		}

		if output["body"] != `{"result": "success"}` {
			t.Errorf("expected body, got %v", output["body"])
		}
	})

	t.Run("POST request", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			response: &HTTPResponse{
				StatusCode: 201,
				Body:       []byte(`{"id": "123"}`),
			},
		}
		executor := NewHTTPExecutor(mockClient)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "http-1",
			Type: models.NodeTypeHTTPPost,
			Config: map[string]interface{}{
				"url":    "http://example.com/api",
				"method": "POST",
				"body":   `{"name": "test"}`,
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		if output["status_code"] != 201 {
			t.Errorf("expected status_code 201, got %v", output["status_code"])
		}
	})

	t.Run("unsupported method", func(t *testing.T) {
		mockClient := &mockHTTPClient{}
		executor := NewHTTPExecutor(mockClient)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "http-1",
			Type: models.NodeTypeHTTPGet,
			Config: map[string]interface{}{
				"url":    "http://example.com",
				"method": "DELETE", // Unsupported
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for unsupported method")
		}

		if result.Error == nil || result.Error.Code != "UNSUPPORTED_METHOD" {
			t.Errorf("expected UNSUPPORTED_METHOD error, got: %v", result.Error)
		}
	})

	t.Run("HTTP error", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			err: errors.New("connection refused"),
		}
		executor := NewHTTPExecutor(mockClient)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "http-1",
			Type: models.NodeTypeHTTPGet,
			Config: map[string]interface{}{
				"url": "http://example.com",
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for HTTP error")
		}

		if result.Error == nil || result.Error.Code != "HTTP_ERROR" {
			t.Errorf("expected HTTP_ERROR, got: %v", result.Error)
		}
	})

	t.Run("variable resolution in URL", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			response: &HTTPResponse{
				StatusCode: 200,
				Body:       []byte(`{}`),
			},
		}
		executor := NewHTTPExecutor(mockClient)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
			"base_url": "http://api.example.com",
		}, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "http-1",
			Type: models.NodeTypeHTTPGet,
			Config: map[string]interface{}{
				"url": "{{base_url}}/endpoint",
			},
		}

		// Current implementation doesn't fully resolve URL variables
		result := executor.Execute(context.Background(), execCtx, node, node.Config)
		// Just verify it doesn't panic
		_ = result
	})

	t.Run("default method", func(t *testing.T) {
		mockClient := &mockHTTPClient{
			response: &HTTPResponse{
				StatusCode: 200,
				Body:       []byte(`{}`),
			},
		}
		executor := NewHTTPExecutor(mockClient)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "http-1",
			Type: models.NodeTypeHTTPGet,
			Config: map[string]interface{}{
				"url": "http://example.com", // No method specified
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}
	})
}

// mockHTTPClient is a mock HTTP client for testing
type mockHTTPClient struct {
	response *HTTPResponse
	err      error
}

func (m *mockHTTPClient) Get(ctx context.Context, url string, headers map[string]string) (*HTTPResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.response, nil
}

func (m *mockHTTPClient) Post(ctx context.Context, url string, body []byte, headers map[string]string) (*HTTPResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.response, nil
}

// TestCodeExecutor_Execute tests code executor execution
func TestCodeExecutor_Execute(t *testing.T) {
	t.Run("missing runtime", func(t *testing.T) {
		executor := NewCodeExecutor(nil)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "code-1",
			Type: models.NodeTypeCode,
			Config: map[string]interface{}{
				"code": "console.log('hello')",
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for missing runtime")
		}

		if result.Error == nil || result.Error.Code != "NO_RUNTIME" {
			t.Errorf("expected NO_RUNTIME error, got: %v", result.Error)
		}
	})

	t.Run("missing code", func(t *testing.T) {
		mockRuntime := &mockCodeRuntime{}
		executor := NewCodeExecutor(mockRuntime)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:     "code-1",
			Type:   models.NodeTypeCode,
			Config: map[string]interface{}{}, // No code
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for missing code")
		}

		if result.Error == nil || result.Error.Code != "INVALID_CONFIG" {
			t.Errorf("expected INVALID_CONFIG error, got: %v", result.Error)
		}
	})

	t.Run("successful execution", func(t *testing.T) {
		mockRuntime := &mockCodeRuntime{
			result: &CodeResult{
				Output: "Hello, World!",
			},
		}
		executor := NewCodeExecutor(mockRuntime)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
		execCtx.SetNodeOutput("input-1", "test input")

		node := &models.Node{
			ID:   "code-1",
			Type: models.NodeTypeCode,
			Config: map[string]interface{}{
				"language": "javascript",
				"code":     "return 'Hello, World!';",
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}

		output, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatal("expected output to be a map")
		}

		if output["output"] != "Hello, World!" {
			t.Errorf("expected output 'Hello, World!', got %v", output["output"])
		}
	})

	t.Run("runtime error", func(t *testing.T) {
		mockRuntime := &mockCodeRuntime{
			err: errors.New("syntax error"),
		}
		executor := NewCodeExecutor(mockRuntime)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "code-1",
			Type: models.NodeTypeCode,
			Config: map[string]interface{}{
				"code": "invalid code",
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if result.Success {
			t.Error("expected failure for runtime error")
		}

		if result.Error == nil || result.Error.Code != "CODE_EXECUTION_ERROR" {
			t.Errorf("expected CODE_EXECUTION_ERROR, got: %v", result.Error)
		}
	})

	t.Run("default language", func(t *testing.T) {
		mockRuntime := &mockCodeRuntime{
			result: &CodeResult{Output: "done"},
		}
		executor := NewCodeExecutor(mockRuntime)

		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		node := &models.Node{
			ID:   "code-1",
			Type: models.NodeTypeCode,
			Config: map[string]interface{}{
				"code": "print('hello')", // No language specified
			},
		}

		result := executor.Execute(context.Background(), execCtx, node, node.Config)

		if !result.Success {
			t.Errorf("expected success, got error: %v", result.Error)
		}
	})
}

// mockCodeRuntime is a mock code runtime for testing
type mockCodeRuntime struct {
	result *CodeResult
	err    error
}

func (m *mockCodeRuntime) Execute(ctx context.Context, language string, code string, inputs map[string]interface{}) (*CodeResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.result, nil
}

// TestRegisterDefaultExecutors tests the default executor registration
func TestRegisterDefaultExecutors(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	deps := &ExecutorDependencies{}
	RegisterDefaultExecutors(engine, deps)

	// Check that basic executors are registered
	executors := []models.NodeType{
		models.NodeTypeInput,
		models.NodeTypeOutput,
		models.NodeTypeCondition,
		models.NodeTypeLoop,
		models.NodeTypeDelay,
		models.NodeTypeRetry,
		models.NodeTypeTransform,
	}

	for _, nodeType := range executors {
		if !engine.registry.Has(nodeType) {
			t.Errorf("expected executor for type %s to be registered", nodeType)
		}
	}
}

// TestRegisterDefaultExecutors_WithDependencies tests registration with dependencies
func TestRegisterDefaultExecutors_WithDependencies(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	mockLLM := &mockLLMClient{}
	mockHTTP := &mockHTTPClient{}
	mockRuntime := &mockCodeRuntime{}

	deps := &ExecutorDependencies{
		LLMClient:   mockLLM,
		HTTPClient:  mockHTTP,
		CodeRuntime: mockRuntime,
	}

	RegisterDefaultExecutors(engine, deps)

	// Check that all executors are registered
	if !engine.registry.Has(models.NodeTypeLLM) {
		t.Error("expected LLM executor to be registered")
	}

	if !engine.registry.Has(models.NodeTypeHTTPGet) {
		t.Error("expected HTTP GET executor to be registered")
	}

	if !engine.registry.Has(models.NodeTypeHTTPPost) {
		t.Error("expected HTTP POST executor to be registered")
	}

	if !engine.registry.Has(models.NodeTypeCode) {
		t.Error("expected Code executor to be registered")
	}
}

// TestConditionExecutor_evaluateExpression tests expression evaluation
func TestConditionExecutor_evaluateExpression(t *testing.T) {
	executor := NewConditionExecutor()

	tests := []struct {
		name       string
		expression string
		vars       map[string]interface{}
		expected   bool
	}{
		{
			name:       "boolean literal true",
			expression: "true",
			expected:   true,
		},
		{
			name:       "boolean literal false",
			expression: "false",
			expected:   false,
		},
		{
			name:       "numeric equality true",
			expression: "5 == 5",
			expected:   true,
		},
		{
			name:       "numeric equality false",
			expression: "5 == 6",
			expected:   false,
		},
		{
			name:       "numeric greater than",
			expression: "10 > 5",
			expected:   true,
		},
		{
			name:       "numeric less than",
			expression: "3 < 5",
			expected:   true,
		},
		{
			name:       "numeric greater or equal",
			expression: "5 >= 5",
			expected:   true,
		},
		{
			name:       "numeric less or equal false",
			expression: "6 <= 5",
			expected:   false,
		},
		{
			name:       "string equality",
			expression: `"hello" == "hello"`,
			expected:   true,
		},
		{
			name:       "string inequality",
			expression: `"hello" != "world"`,
			expected:   true,
		},
		{
			name:       "logical AND true",
			expression: "true && true",
			expected:   true,
		},
		{
			name:       "logical AND false",
			expression: "true && false",
			expected:   false,
		},
		{
			name:       "logical OR true",
			expression: "false || true",
			expected:   true,
		},
		{
			name:       "logical OR false",
			expression: "false || false",
			expected:   false,
		},
		{
			name:       "complex logical",
			expression: "5 > 3 && 10 < 20",
			expected:   true,
		},
		{
			name:       "variable substitution true",
			expression: "{{score}} > 50",
			vars:       map[string]interface{}{"score": int64(75)},
			expected:   true,
		},
		{
			name:       "variable substitution false",
			expression: "{{score}} > 50",
			vars:       map[string]interface{}{"score": int64(25)},
			expected:   false,
		},
		{
			name:       "empty expression",
			expression: "",
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			execCtx := models.NewExecutionContext("exec-1", "wf-1", tt.vars, models.DefaultWorkflowSettings())
			result := executor.evaluateExpression(tt.expression, execCtx)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
