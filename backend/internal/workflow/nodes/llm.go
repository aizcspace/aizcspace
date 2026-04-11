package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// LLMNodeExecutor executes LLM chat completion nodes
type LLMNodeExecutor struct {
	baseURL    string
	httpClient *http.Client
}

// LLMConfig represents the configuration for LLM node
type LLMConfig struct {
	Model          string                 `json:"model"`
	Temperature    float64                `json:"temperature"`
	MaxTokens      int64                  `json:"max_tokens"`
	SystemPrompt   string                 `json:"system_prompt"`
	UserPrompt     string                 `json:"user_prompt"`
	Stream         bool                   `json:"stream"`
	TopP           float64                `json:"top_p,omitempty"`
	FrequencyPenalty float64              `json:"frequency_penalty,omitempty"`
	PresencePenalty  float64              `json:"presence_penalty,omitempty"`
	StopSequences    []string             `json:"stop,omitempty"`
	ExtraParams      map[string]interface{} `json:"extra_params,omitempty"`
}

// NewLLMNodeExecutor creates a new LLM node executor
func NewLLMNodeExecutor() *LLMNodeExecutor {
	return &LLMNodeExecutor{
		baseURL: "http://localhost:8080", // Bifrost default URL
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

// GetType returns the node type
func (e *LLMNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeLLM
}

// Execute executes the LLM node
func (e *LLMNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	startTime := time.Now()

	// Parse configuration
	cfg, err := e.parseConfig(config)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Resolve variable references in prompts
	if execCtx != nil {
		cfg.SystemPrompt = execCtx.ResolveTemplate(cfg.SystemPrompt)
		cfg.UserPrompt = execCtx.ResolveTemplate(cfg.UserPrompt)
	}

	// Build request
	req, err := e.buildRequest(ctx, cfg)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "REQUEST_BUILD_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Execute request
	resp, err := e.httpClient.Do(req)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "HTTP_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}
	defer resp.Body.Close()

	// Parse response
	result, err := e.parseResponse(resp)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "RESPONSE_PARSE_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	duration := time.Since(startTime)

	return models.NewExecutionResult(result).
		WithDuration(duration).
		WithMetadata("model", cfg.Model).
		WithMetadata("tokens_used", result["total_tokens"])
}

// ValidateConfig validates the node configuration
func (e *LLMNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	cfg, err := e.parseConfig(config)
	if err != nil {
		return err
	}

	if cfg.Model == "" {
		return fmt.Errorf("model is required")
	}

	if cfg.UserPrompt == "" {
		return fmt.Errorf("user_prompt is required")
	}

	if cfg.Temperature < 0 || cfg.Temperature > 2 {
		return fmt.Errorf("temperature must be between 0 and 2")
	}

	if cfg.MaxTokens < 1 || cfg.MaxTokens > 32768 {
		return fmt.Errorf("max_tokens must be between 1 and 32768")
	}

	return nil
}

// GetInputSchema returns the input schema
func (e *LLMNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"LLM Input",
		"Input parameters for LLM node",
		[]string{},
		map[string]*models.JSONSchema{
			"user_prompt": models.NewStringSchema("User Prompt", "The user message to send to the LLM", false),
			"system_prompt": models.NewStringSchema("System Prompt", "The system message to set context", false),
			"context": models.NewObjectSchema("Context", "Additional context variables", []string{}, nil),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *LLMNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"LLM Output",
		"Output from LLM node",
		[]string{"content"},
		map[string]*models.JSONSchema{
			"content":   models.NewStringSchema("Content", "The generated text", true),
			"role":      models.NewStringSchema("Role", "The role of the message", false),
			"model":     models.NewStringSchema("Model", "The model used", false),
			"tokens":    models.NewNumberSchema("Tokens", "Token usage information", nil, nil),
			"finish_reason": models.NewStringSchema("Finish Reason", "Why the generation stopped", false),
		},
	)
}

// IsAsync returns whether this executor runs asynchronously
func (e *LLMNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether this executor supports streaming
func (e *LLMNodeExecutor) SupportsStreaming() bool {
	return true
}

// parseConfig parses the configuration map
func (e *LLMNodeExecutor) parseConfig(config map[string]interface{}) (*LLMConfig, error) {
	cfg := &LLMConfig{
		Temperature: 0.7,
		MaxTokens:   2048,
		Stream:      false,
		TopP:        1.0,
	}

	// Model
	if v, err := models.GetConfigString(config, "model", true); err != nil {
		return nil, err
	} else {
		cfg.Model = v
	}

	// Temperature
	if v, err := models.GetConfigValue(config, "temperature", false); err != nil {
		return nil, err
	} else if v != nil {
		switch val := v.(type) {
		case float64:
			cfg.Temperature = val
		case int:
			cfg.Temperature = float64(val)
		}
	}

	// MaxTokens
	if v, err := models.GetConfigInt(config, "max_tokens", false, 2048); err != nil {
		return nil, err
	} else {
		cfg.MaxTokens = v
	}

	// SystemPrompt
	if v, err := models.GetConfigString(config, "system_prompt", false); err != nil {
		return nil, err
	} else {
		cfg.SystemPrompt = v
	}

	// UserPrompt
	if v, err := models.GetConfigString(config, "user_prompt", true); err != nil {
		return nil, err
	} else {
		cfg.UserPrompt = v
	}

	// Stream
	if v, err := models.GetConfigBool(config, "stream", false, false); err != nil {
		return nil, err
	} else {
		cfg.Stream = v
	}

	// TopP
	if v, err := models.GetConfigValue(config, "top_p", false); err != nil {
		return nil, err
	} else if v != nil {
		switch val := v.(type) {
		case float64:
			cfg.TopP = val
		case int:
			cfg.TopP = float64(val)
		}
	}

	// Extra params
	if v, err := models.GetConfigObject(config, "extra_params", false); err != nil {
		return nil, err
	} else {
		cfg.ExtraParams = v
	}

	return cfg, nil
}

// buildRequest builds the HTTP request
func (e *LLMNodeExecutor) buildRequest(ctx context.Context, cfg *LLMConfig) (*http.Request, error) {
	messages := []map[string]interface{}{}

	if cfg.SystemPrompt != "" {
		messages = append(messages, map[string]interface{}{
			"role":    "system",
			"content": cfg.SystemPrompt,
		})
	}

	messages = append(messages, map[string]interface{}{
		"role":    "user",
		"content": cfg.UserPrompt,
	})

	body := map[string]interface{}{
		"model":       cfg.Model,
		"messages":    messages,
		"temperature": cfg.Temperature,
		"max_tokens":  cfg.MaxTokens,
		"stream":      cfg.Stream,
		"top_p":       cfg.TopP,
	}

	if cfg.FrequencyPenalty != 0 {
		body["frequency_penalty"] = cfg.FrequencyPenalty
	}

	if cfg.PresencePenalty != 0 {
		body["presence_penalty"] = cfg.PresencePenalty
	}

	if len(cfg.StopSequences) > 0 {
		body["stop"] = cfg.StopSequences
	}

	// Add extra params
	for k, v := range cfg.ExtraParams {
		if _, exists := body[k]; !exists {
			body[k] = v
		}
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", e.baseURL+"/v1/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	return req, nil
}

// parseResponse parses the HTTP response
func (e *LLMNodeExecutor) parseResponse(resp *http.Response) (map[string]interface{}, error) {
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	// Extract content from choices
	choices, ok := result["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	firstChoice, ok := choices[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid choice format")
	}

	message, ok := firstChoice["message"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid message format")
	}

	content, _ := message["content"].(string)
	role, _ := message["role"].(string)
	finishReason, _ := firstChoice["finish_reason"].(string)

	// Extract usage
	usage, _ := result["usage"].(map[string]interface{})
	var totalTokens float64
	if usage != nil {
		totalTokens, _ = usage["total_tokens"].(float64)
	}

	model, _ := result["model"].(string)

	return map[string]interface{}{
		"content":       content,
		"role":          role,
		"model":         model,
		"finish_reason": finishReason,
		"total_tokens":  int64(totalTokens),
		"usage":         usage,
		"raw_response":  result,
	}, nil
}

// ExecuteStream executes the LLM node with streaming
func (e *LLMNodeExecutor) ExecuteStream(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) (<-chan string, error) {
	// Parse configuration
	cfg, err := e.parseConfig(config)
	if err != nil {
		return nil, err
	}

	cfg.Stream = true

	// Resolve variable references in prompts
	if execCtx != nil {
		cfg.SystemPrompt = execCtx.ResolveTemplate(cfg.SystemPrompt)
		cfg.UserPrompt = execCtx.ResolveTemplate(cfg.UserPrompt)
	}

	// Build request
	req, err := e.buildRequest(ctx, cfg)
	if err != nil {
		return nil, err
	}

	// Execute request
	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Create streaming channel
	streamChan := make(chan string, 100)

	go func() {
		defer resp.Body.Close()
		defer close(streamChan)

		decoder := json.NewDecoder(resp.Body)
		for {
			select {
			case <-ctx.Done():
				return
			default:
				var chunk map[string]interface{}
				if err := decoder.Decode(&chunk); err != nil {
					if err != io.EOF {
						// Log error
					}
					return
				}

				choices, ok := chunk["choices"].([]interface{})
				if !ok || len(choices) == 0 {
					continue
				}

				firstChoice, ok := choices[0].(map[string]interface{})
				if !ok {
					continue
				}

				delta, ok := firstChoice["delta"].(map[string]interface{})
				if !ok {
					continue
				}

				content, _ := delta["content"].(string)
				if content != "" {
					select {
					case streamChan <- content:
					case <-ctx.Done():
						return
					}
				}

				finishReason, _ := firstChoice["finish_reason"].(string)
				if finishReason == "stop" || finishReason == "length" {
					return
				}
			}
		}
	}()

	return streamChan, nil
}
