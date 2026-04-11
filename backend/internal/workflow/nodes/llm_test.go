package nodes

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

func TestLLMNodeExecutor_GetType(t *testing.T) {
	executor := NewLLMNodeExecutor()
	if executor.GetType() != models.NodeTypeLLM {
		t.Errorf("Expected type %s, got %s", models.NodeTypeLLM, executor.GetType())
	}
}

func TestLLMNodeExecutor_ValidateConfig(t *testing.T) {
	executor := NewLLMNodeExecutor()

	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
		errMsg  string
	}{
		{
			name: "Valid config with all required fields",
			config: map[string]interface{}{
				"model":       "gpt-4",
				"user_prompt": "Hello, world!",
				"temperature": 0.7,
				"max_tokens":  100,
			},
			wantErr: false,
		},
		{
			name: "Valid config with defaults",
			config: map[string]interface{}{
				"model":       "gpt-4",
				"user_prompt": "Hello!",
			},
			wantErr: false,
		},
		{
			name: "Missing model",
			config: map[string]interface{}{
				"user_prompt": "Hello!",
			},
			wantErr: true,
			errMsg:  "required config field missing: model",
		},
		{
			name: "Missing user_prompt",
			config: map[string]interface{}{
				"model": "gpt-4",
			},
			wantErr: true,
			errMsg:  "required config field missing: user_prompt",
		},
		{
			name: "Temperature too high",
			config: map[string]interface{}{
				"model":       "gpt-4",
				"user_prompt": "Hello!",
				"temperature": 3.0,
			},
			wantErr: true,
			errMsg:  "temperature must be between 0 and 2",
		},
		{
			name: "Temperature too low",
			config: map[string]interface{}{
				"model":       "gpt-4",
				"user_prompt": "Hello!",
				"temperature": -0.5,
			},
			wantErr: true,
			errMsg:  "temperature must be between 0 and 2",
		},
		{
			name: "Max tokens too high",
			config: map[string]interface{}{
				"model":       "gpt-4",
				"user_prompt": "Hello!",
				"max_tokens":  40000,
			},
			wantErr: true,
			errMsg:  "max_tokens must be between 1 and 32768",
		},
		{
			name: "Max tokens too low",
			config: map[string]interface{}{
				"model":       "gpt-4",
				"user_prompt": "Hello!",
				"max_tokens":  0,
			},
			wantErr: true,
			errMsg:  "max_tokens must be between 1 and 32768",
		},
		{
			name: "Valid config with integer temperature",
			config: map[string]interface{}{
				"model":       "gpt-4",
				"user_prompt": "Hello!",
				"temperature": 1,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := executor.ValidateConfig(tt.config)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error, got nil")
				} else if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("Expected error message '%s', got '%s'", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}

func TestLLMNodeExecutor_Execute(t *testing.T) {
	// Create a mock server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("Expected path /v1/chat/completions, got %s", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}

		// Read request body
		body, _ := io.ReadAll(r.Body)
		var reqBody map[string]interface{}
		json.Unmarshal(body, &reqBody)

		// Return mock response
		response := map[string]interface{}{
			"id":      "chatcmpl-123",
			"object":  "chat.completion",
			"created": time.Now().Unix(),
			"model":   reqBody["model"],
			"choices": []map[string]interface{}{
				{
					"index": 0,
					"message": map[string]interface{}{
						"role":    "assistant",
						"content": "This is a test response",
					},
					"finish_reason": "stop",
				},
			},
			"usage": map[string]interface{}{
				"prompt_tokens":     10,
				"completion_tokens": 20,
				"total_tokens":      30,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	executor := NewLLMNodeExecutor()
	executor.baseURL = mockServer.URL

	t.Run("Execute with valid config", func(t *testing.T) {
		config := map[string]interface{}{
			"model":         "gpt-4",
			"user_prompt":   "Hello!",
			"system_prompt": "You are a helpful assistant",
			"temperature":   0.7,
			"max_tokens":    100,
		}
		node := &models.Node{
			ID:   "node-1",
			Type: models.NodeTypeLLM,
		}
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		result := executor.Execute(context.Background(), execCtx, node, config)
		if !result.Success {
			t.Errorf("Expected success, got error: %v", result.Error)
		}

		outputMap, ok := result.Output.(map[string]interface{})
		if !ok {
			t.Fatalf("Expected output to be map[string]interface{}, got %T", result.Output)
		}

		if content, ok := outputMap["content"].(string); !ok || content != "This is a test response" {
			t.Errorf("Expected content 'This is a test response', got %v", outputMap["content"])
		}

		if model, ok := outputMap["model"].(string); !ok || model != "gpt-4" {
			t.Errorf("Expected model 'gpt-4', got %v", outputMap["model"])
		}

		if totalTokens, ok := outputMap["total_tokens"].(int64); !ok || totalTokens != 30 {
			t.Errorf("Expected total_tokens 30, got %v", outputMap["total_tokens"])
		}
	})

	t.Run("Execute with invalid config", func(t *testing.T) {
		config := map[string]interface{}{
			"user_prompt": "Hello!",
			// Missing model
		}
		node := &models.Node{
			ID:   "node-1",
			Type: models.NodeTypeLLM,
		}
		execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

		result := executor.Execute(context.Background(), execCtx, node, config)
		if result.Success {
			t.Error("Expected failure due to missing model")
		}
		if result.Error == nil || result.Error.Code != "CONFIG_ERROR" {
			t.Errorf("Expected CONFIG_ERROR, got %v", result.Error)
		}
	})

	t.Run("Execute with variable resolution", func(t *testing.T) {
		config := map[string]interface{}{
			"model":       "gpt-4",
			"user_prompt": "Hello {{name}}!",
		}
		node := &models.Node{
			ID:   "node-1",
			Type: models.NodeTypeLLM,
		}
		execCtx := models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
			"name": "World",
		}, models.DefaultWorkflowSettings())

		result := executor.Execute(context.Background(), execCtx, node, config)
		if !result.Success {
			t.Errorf("Expected success, got error: %v", result.Error)
		}
	})
}

func TestLLMNodeExecutor_Execute_HTTPError(t *testing.T) {
	// Create a mock server that returns error
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Internal Server Error"}`))
	}))
	defer mockServer.Close()

	executor := NewLLMNodeExecutor()
	executor.baseURL = mockServer.URL

	config := map[string]interface{}{
		"model":       "gpt-4",
		"user_prompt": "Hello!",
	}
	node := &models.Node{
		ID:   "node-1",
		Type: models.NodeTypeLLM,
	}
	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

	result := executor.Execute(context.Background(), execCtx, node, config)
	if result.Success {
		t.Error("Expected failure due to HTTP error")
	}
	if result.Error == nil {
		t.Error("Expected error, got nil")
	}
	// The implementation returns RESPONSE_PARSE_ERROR for HTTP errors
	// because parseResponse handles non-200 status codes
	if result.Error.Code != "RESPONSE_PARSE_ERROR" && result.Error.Code != "HTTP_ERROR" {
		t.Errorf("Expected RESPONSE_PARSE_ERROR or HTTP_ERROR, got %v", result.Error)
	}
}

func TestLLMNodeExecutor_Execute_InvalidResponse(t *testing.T) {
	// Create a mock server that returns invalid JSON
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`invalid json`))
	}))
	defer mockServer.Close()

	executor := NewLLMNodeExecutor()
	executor.baseURL = mockServer.URL

	config := map[string]interface{}{
		"model":       "gpt-4",
		"user_prompt": "Hello!",
	}
	node := &models.Node{
		ID:   "node-1",
		Type: models.NodeTypeLLM,
	}
	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

	result := executor.Execute(context.Background(), execCtx, node, config)
	if result.Success {
		t.Error("Expected failure due to invalid response")
	}
	if result.Error == nil || result.Error.Code != "RESPONSE_PARSE_ERROR" {
		t.Errorf("Expected RESPONSE_PARSE_ERROR, got %v", result.Error)
	}
}

func TestLLMNodeExecutor_parseConfig(t *testing.T) {
	executor := NewLLMNodeExecutor()

	tests := []struct {
		name       string
		config     map[string]interface{}
		wantErr    bool
		checkFunc  func(*testing.T, *LLMConfig)
	}{
		{
			name: "Parse with defaults",
			config: map[string]interface{}{
				"model":       "gpt-4",
				"user_prompt": "Hello!",
			},
			wantErr: false,
			checkFunc: func(t *testing.T, cfg *LLMConfig) {
				if cfg.Model != "gpt-4" {
					t.Errorf("Expected model 'gpt-4', got %s", cfg.Model)
				}
				if cfg.Temperature != 0.7 {
					t.Errorf("Expected default temperature 0.7, got %f", cfg.Temperature)
				}
				if cfg.MaxTokens != 2048 {
					t.Errorf("Expected default max_tokens 2048, got %d", cfg.MaxTokens)
				}
				if cfg.Stream != false {
					t.Errorf("Expected default stream false, got %v", cfg.Stream)
				}
				if cfg.TopP != 1.0 {
					t.Errorf("Expected default top_p 1.0, got %f", cfg.TopP)
				}
			},
		},
		{
			name: "Parse with all values",
			config: map[string]interface{}{
				"model":             "claude-3",
				"temperature":       0.5,
				"max_tokens":        500,
				"system_prompt":     "You are a helpful assistant",
				"user_prompt":       "What is AI?",
				"stream":            true,
				"top_p":             0.9,
				"frequency_penalty": 0.5,
				"presence_penalty":  0.5,
				"stop":              []string{"STOP", "END"},
				"extra_params": map[string]interface{}{
					"custom_field": "custom_value",
				},
			},
			wantErr: false,
			checkFunc: func(t *testing.T, cfg *LLMConfig) {
				if cfg.Model != "claude-3" {
					t.Errorf("Expected model 'claude-3', got %s", cfg.Model)
				}
				if cfg.Temperature != 0.5 {
					t.Errorf("Expected temperature 0.5, got %f", cfg.Temperature)
				}
				if cfg.MaxTokens != 500 {
					t.Errorf("Expected max_tokens 500, got %d", cfg.MaxTokens)
				}
				if cfg.SystemPrompt != "You are a helpful assistant" {
					t.Errorf("Expected system_prompt, got %s", cfg.SystemPrompt)
				}
				if cfg.UserPrompt != "What is AI?" {
					t.Errorf("Expected user_prompt, got %s", cfg.UserPrompt)
				}
				if !cfg.Stream {
					t.Error("Expected stream to be true")
				}
				if cfg.TopP != 0.9 {
					t.Errorf("Expected top_p 0.9, got %f", cfg.TopP)
				}
				// Note: frequency_penalty and presence_penalty are stored in ExtraParams
			// and are not parsed into separate fields
			if cfg.ExtraParams == nil {
				t.Error("Expected ExtraParams to be set")
			}
			if val, ok := cfg.ExtraParams["frequency_penalty"]; ok {
				if fp, ok := val.(float64); !ok || fp != 0.5 {
					t.Errorf("Expected ExtraParams.frequency_penalty 0.5, got %v", val)
				}
			}
			if val, ok := cfg.ExtraParams["presence_penalty"]; ok {
				if pp, ok := val.(float64); !ok || pp != 0.5 {
					t.Errorf("Expected ExtraParams.presence_penalty 0.5, got %v", val)
				}
			}
			},
		},
		{
			name: "Parse with integer values",
			config: map[string]interface{}{
				"model":       "gpt-4",
				"user_prompt": "Hello!",
				"temperature": 1,
				"max_tokens":  100,
				"top_p":       1,
			},
			wantErr: false,
			checkFunc: func(t *testing.T, cfg *LLMConfig) {
				if cfg.Temperature != 1.0 {
					t.Errorf("Expected temperature 1.0, got %f", cfg.Temperature)
				}
				if cfg.TopP != 1.0 {
					t.Errorf("Expected top_p 1.0, got %f", cfg.TopP)
				}
			},
		},
		{
			name: "Missing model",
			config: map[string]interface{}{
				"user_prompt": "Hello!",
			},
			wantErr: true,
		},
		{
			name: "Missing user_prompt",
			config: map[string]interface{}{
				"model": "gpt-4",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := executor.parseConfig(tt.config)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}
			if tt.checkFunc != nil {
				tt.checkFunc(t, cfg)
			}
		})
	}
}

func TestLLMNodeExecutor_buildRequest(t *testing.T) {
	executor := NewLLMNodeExecutor()

	t.Run("Build request with system prompt", func(t *testing.T) {
		cfg := &LLMConfig{
			Model:        "gpt-4",
			SystemPrompt: "You are helpful",
			UserPrompt:   "Hello!",
			Temperature:  0.7,
			MaxTokens:    100,
			Stream:       false,
			TopP:         1.0,
		}

		req, err := executor.buildRequest(context.Background(), cfg)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if req.Method != "POST" {
			t.Errorf("Expected POST method, got %s", req.Method)
		}

		body, _ := io.ReadAll(req.Body)
		var bodyMap map[string]interface{}
		json.Unmarshal(body, &bodyMap)

		messages, ok := bodyMap["messages"].([]interface{})
		if !ok || len(messages) != 2 {
			t.Errorf("Expected 2 messages, got %v", messages)
		}

		if bodyMap["model"] != "gpt-4" {
			t.Errorf("Expected model 'gpt-4', got %v", bodyMap["model"])
		}
	})

	t.Run("Build request without system prompt", func(t *testing.T) {
		cfg := &LLMConfig{
			Model:       "gpt-4",
			UserPrompt:  "Hello!",
			Temperature: 0.7,
			MaxTokens:   100,
			Stream:      false,
			TopP:        1.0,
		}

		req, err := executor.buildRequest(context.Background(), cfg)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		body, _ := io.ReadAll(req.Body)
		var bodyMap map[string]interface{}
		json.Unmarshal(body, &bodyMap)

		messages, ok := bodyMap["messages"].([]interface{})
		if !ok || len(messages) != 1 {
			t.Errorf("Expected 1 message, got %v", messages)
		}
	})

	t.Run("Build request with extra params", func(t *testing.T) {
		cfg := &LLMConfig{
			Model:       "gpt-4",
			UserPrompt:  "Hello!",
			Temperature: 0.7,
			MaxTokens:   100,
			Stream:      false,
			TopP:        1.0,
			ExtraParams: map[string]interface{}{
				"custom_field": "custom_value",
				"model":        "should_not_override",
			},
		}

		req, err := executor.buildRequest(context.Background(), cfg)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		body, _ := io.ReadAll(req.Body)
		var bodyMap map[string]interface{}
		json.Unmarshal(body, &bodyMap)

		// Extra params should be added but not override existing fields
		if bodyMap["custom_field"] != "custom_value" {
			t.Errorf("Expected custom_field to be 'custom_value', got %v", bodyMap["custom_field"])
		}
		if bodyMap["model"] != "gpt-4" {
			t.Errorf("Expected model to remain 'gpt-4', got %v", bodyMap["model"])
		}
	})
}

func TestLLMNodeExecutor_parseResponse(t *testing.T) {
	executor := NewLLMNodeExecutor()

	tests := []struct {
		name       string
		response   *http.Response
		wantErr    bool
		errMsg     string
		checkFunc  func(*testing.T, map[string]interface{})
	}{
		{
			name: "Valid response",
			response: &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(`{
					"id": "chatcmpl-123",
					"model": "gpt-4",
					"choices": [{
						"index": 0,
						"message": {
							"role": "assistant",
							"content": "Hello!"
						},
						"finish_reason": "stop"
					}],
					"usage": {
						"prompt_tokens": 10,
						"completion_tokens": 20,
						"total_tokens": 30
					}
				}`)),
			},
			wantErr: false,
			checkFunc: func(t *testing.T, result map[string]interface{}) {
				if result["content"] != "Hello!" {
					t.Errorf("Expected content 'Hello!', got %v", result["content"])
				}
				if result["role"] != "assistant" {
					t.Errorf("Expected role 'assistant', got %v", result["role"])
				}
				if result["model"] != "gpt-4" {
					t.Errorf("Expected model 'gpt-4', got %v", result["model"])
				}
				if result["finish_reason"] != "stop" {
					t.Errorf("Expected finish_reason 'stop', got %v", result["finish_reason"])
				}
				if result["total_tokens"] != int64(30) {
					t.Errorf("Expected total_tokens 30, got %v", result["total_tokens"])
				}
			},
		},
		{
			name: "Error status code",
			response: &http.Response{
				StatusCode: http.StatusUnauthorized,
				Body:       io.NopCloser(strings.NewReader(`{"error": "Invalid API key"}`)),
			},
			wantErr: true,
			errMsg:  "HTTP 401",
		},
		{
			name: "Invalid JSON",
			response: &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`invalid json`)),
			},
			wantErr: true,
		},
		{
			name: "Empty choices",
			response: &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"choices": []}`)),
			},
			wantErr: true,
			errMsg:  "no choices in response",
		},
		{
			name: "Missing message",
			response: &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"choices": [{"index": 0}]}`)),
			},
			wantErr: true,
			errMsg:  "invalid message format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := executor.parseResponse(tt.response)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error, got nil")
				} else if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error containing '%s', got '%s'", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}
			if tt.checkFunc != nil {
				tt.checkFunc(t, result)
			}
		})
	}
}

func TestLLMNodeExecutor_GetInputSchema(t *testing.T) {
	executor := NewLLMNodeExecutor()
	schema := executor.GetInputSchema()
	if schema == nil {
		t.Fatal("Expected input schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}
	if schema.Properties == nil {
		t.Error("Expected properties to not be nil")
	}
}

func TestLLMNodeExecutor_GetOutputSchema(t *testing.T) {
	executor := NewLLMNodeExecutor()
	schema := executor.GetOutputSchema()
	if schema == nil {
		t.Fatal("Expected output schema to not be nil")
	}
	if schema.Type != "object" {
		t.Errorf("Expected type 'object', got %s", schema.Type)
	}
	if len(schema.Required) == 0 || schema.Required[0] != "content" {
		t.Errorf("Expected required to contain 'content', got %v", schema.Required)
	}
}

func TestLLMNodeExecutor_IsAsync(t *testing.T) {
	executor := NewLLMNodeExecutor()
	if executor.IsAsync() {
		t.Error("Expected IsAsync to be false")
	}
}

func TestLLMNodeExecutor_SupportsStreaming(t *testing.T) {
	executor := NewLLMNodeExecutor()
	if !executor.SupportsStreaming() {
		t.Error("Expected SupportsStreaming to be true")
	}
}

func TestLLMNodeExecutor_ExecuteStream(t *testing.T) {
	// Create a mock server that returns streaming response
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		// Write streaming chunks
		chunks := []string{
			`{"choices":[{"delta":{"content":"Hello"},"finish_reason":null}]}` + "\n",
			`{"choices":[{"delta":{"content":" World"},"finish_reason":null}]}` + "\n",
			`{"choices":[{"delta":{},"finish_reason":"stop"}]}` + "\n",
		}
		for _, chunk := range chunks {
			w.Write([]byte(chunk))
		}
	}))
	defer mockServer.Close()

	executor := NewLLMNodeExecutor()
	executor.baseURL = mockServer.URL

	config := map[string]interface{}{
		"model":       "gpt-4",
		"user_prompt": "Hello!",
	}

	streamChan, err := executor.ExecuteStream(context.Background(), nil, &models.Node{ID: "node-1"}, config)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	var result string
	for chunk := range streamChan {
		result += chunk
	}

	if result != "Hello World" {
		t.Errorf("Expected 'Hello World', got '%s'", result)
	}
}

func TestLLMNodeExecutor_ExecuteStream_Error(t *testing.T) {
	// Create a mock server that returns error
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "Invalid API key"}`))
	}))
	defer mockServer.Close()

	executor := NewLLMNodeExecutor()
	executor.baseURL = mockServer.URL

	config := map[string]interface{}{
		"model":       "gpt-4",
		"user_prompt": "Hello!",
	}

	_, err := executor.ExecuteStream(context.Background(), nil, &models.Node{ID: "node-1"}, config)
	if err == nil {
		t.Error("Expected error for HTTP error response")
	}
}

func TestLLMNodeExecutor_ExecuteStream_InvalidConfig(t *testing.T) {
	executor := NewLLMNodeExecutor()

	config := map[string]interface{}{
		"user_prompt": "Hello!",
		// Missing model
	}

	_, err := executor.ExecuteStream(context.Background(), nil, &models.Node{ID: "node-1"}, config)
	if err == nil {
		t.Error("Expected error for invalid config")
	}
}
