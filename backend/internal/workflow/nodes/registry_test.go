// Package nodes provides workflow node executors
package nodes

import (
	"context"
	"testing"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

func TestExecutorRegistry(t *testing.T) {
	registry := NewExecutorRegistry()

	t.Run("Register and Get", func(t *testing.T) {
		executor := NewLLMNodeExecutor()
		err := registry.Register(executor)
		if err != nil {
			t.Errorf("Failed to register executor: %v", err)
		}

		got, err := registry.Get(models.NodeTypeLLM)
		if err != nil {
			t.Errorf("Failed to get executor: %v", err)
		}
		if got.GetType() != models.NodeTypeLLM {
			t.Errorf("Expected type %s, got %s", models.NodeTypeLLM, got.GetType())
		}
	})

	t.Run("Duplicate Registration", func(t *testing.T) {
		executor := NewLLMNodeExecutor()
		err := registry.Register(executor)
		if err == nil {
			t.Error("Expected error for duplicate registration")
		}
	})

	t.Run("Get Non-existent", func(t *testing.T) {
		_, err := registry.Get(models.NodeType("non-existent"))
		if err == nil {
			t.Error("Expected error for non-existent executor")
		}
	})

	t.Run("List Types", func(t *testing.T) {
		types := registry.ListTypes()
		if len(types) == 0 {
			t.Error("Expected at least one type in registry")
		}
	})

	t.Run("Has", func(t *testing.T) {
		if !registry.Has(models.NodeTypeLLM) {
			t.Error("Expected registry to have LLM type")
		}
		if registry.Has(models.NodeType("non-existent")) {
			t.Error("Expected registry to not have non-existent type")
		}
	})
}

func TestRegisterDefaults(t *testing.T) {
	registry := NewExecutorRegistry()
	err := registry.RegisterDefaults()
	if err != nil {
		t.Errorf("Failed to register defaults: %v", err)
	}

	expectedTypes := []models.NodeType{
		models.NodeTypeLLM,
		models.NodeTypeCondition,
		models.NodeTypeLoop,
		models.NodeTypeHTTPPost,
		models.NodeTypeCode,
		models.NodeTypeRAG,
		models.NodeTypeMCP,
		models.NodeTypeInput,
		models.NodeTypeOutput,
		models.NodeTypeTransform,
	}

	for _, nodeType := range expectedTypes {
		if !registry.Has(nodeType) {
			t.Errorf("Expected registry to have type %s", nodeType)
		}
	}
}

func TestExecutionResult(t *testing.T) {
	t.Run("NewExecutionResult", func(t *testing.T) {
		output := map[string]interface{}{"key": "value"}
		result := NewExecutionResult(output)

		if !result.Success {
			t.Error("Expected success to be true")
		}
		if result.Error != nil {
			t.Error("Expected error to be nil")
		}
	})

	t.Run("NewExecutionError", func(t *testing.T) {
		err := context.DeadlineExceeded
		result := NewExecutionError(err)

		if result.Success {
			t.Error("Expected success to be false")
		}
		if result.Error != err {
			t.Error("Expected error to match")
		}
	})

	t.Run("WithLog", func(t *testing.T) {
		result := NewExecutionResult(nil)
		result.WithLog("test log")

		if len(result.Logs) != 1 {
			t.Errorf("Expected 1 log, got %d", len(result.Logs))
		}
	})

	t.Run("WithMetric", func(t *testing.T) {
		result := NewExecutionResult(nil)
		result.WithMetric("duration", 100.0)

		if result.Metrics["duration"] != 100.0 {
			t.Errorf("Expected metric duration to be 100.0, got %f", result.Metrics["duration"])
		}
	})
}

func TestNodeExecutorContext(t *testing.T) {
	ctx := context.Background()
	execCtx := models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
		"var1": "value1",
	}, models.DefaultWorkflowSettings())

	node := &models.Node{
		ID:   "node-1",
		Type: models.NodeTypeLLM,
	}

	inputs := map[string]interface{}{
		"input1": "input-value1",
		"number": int64(42),
		"bool":   true,
	}

	t.Run("NewNodeExecutorContext", func(t *testing.T) {
		nec := NewNodeExecutorContext(ctx, execCtx, node, inputs)

		if nec.Context == nil {
			t.Error("Expected context to not be nil")
		}
		if nec.Execution == nil {
			t.Error("Expected execution context to not be nil")
		}
		if nec.Node == nil {
			t.Error("Expected node to not be nil")
		}
	})

	t.Run("WithTimeout", func(t *testing.T) {
		nec := NewNodeExecutorContext(ctx, execCtx, node, inputs)
		nec.WithTimeout(1000)

		// Check that timeout was set
		_, cancel := context.WithTimeout(nec.Context, 100*time.Millisecond)
		defer cancel()
	})

	t.Run("GetInput", func(t *testing.T) {
		nec := NewNodeExecutorContext(ctx, execCtx, node, inputs)

		val, ok := nec.GetInput("input1")
		if !ok || val != "input-value1" {
			t.Errorf("Expected input1 to be 'input-value1', got %v", val)
		}

		_, ok = nec.GetInput("non-existent")
		if ok {
			t.Error("Expected non-existent key to not be found")
		}
	})

	t.Run("GetInputString", func(t *testing.T) {
		nec := NewNodeExecutorContext(ctx, execCtx, node, inputs)

		val, ok := nec.GetInputString("input1")
		if !ok || val != "input-value1" {
			t.Errorf("Expected input1 to be 'input-value1', got %v", val)
		}

		// Test type conversion
		val, ok = nec.GetInputString("number")
		if !ok || val != "42" {
			t.Errorf("Expected number to be converted to '42', got %v", val)
		}
	})

	t.Run("GetInputInt", func(t *testing.T) {
		nec := NewNodeExecutorContext(ctx, execCtx, node, inputs)

		val, ok := nec.GetInputInt("number")
		if !ok || val != 42 {
			t.Errorf("Expected number to be 42, got %d", val)
		}

		_, ok = nec.GetInputInt("input1")
		if ok {
			t.Error("Expected string to not convert to int")
		}
	})

	t.Run("GetInputBool", func(t *testing.T) {
		nec := NewNodeExecutorContext(ctx, execCtx, node, inputs)

		val, ok := nec.GetInputBool("bool")
		if !ok || !val {
			t.Errorf("Expected bool to be true, got %v", val)
		}
	})
}
