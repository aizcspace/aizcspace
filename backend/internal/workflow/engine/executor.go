// Package engine provides node executor implementations
package engine

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// BaseExecutor provides common functionality for all executors
type BaseExecutor struct {
	nodeType         models.NodeType
	inputSchema      *models.JSONSchema
	outputSchema     *models.JSONSchema
	async            bool
	streamingSupport bool
}

// GetType returns the node type
func (e *BaseExecutor) GetType() models.NodeType {
	return e.nodeType
}

// GetInputSchema returns the input schema
func (e *BaseExecutor) GetInputSchema() *models.JSONSchema {
	return e.inputSchema
}

// GetOutputSchema returns the output schema
func (e *BaseExecutor) GetOutputSchema() *models.JSONSchema {
	return e.outputSchema
}

// IsAsync returns whether this executor is async
func (e *BaseExecutor) IsAsync() bool {
	return e.async
}

// SupportsStreaming returns whether streaming is supported
func (e *BaseExecutor) SupportsStreaming() bool {
	return e.streamingSupport
}

// ValidateConfig performs basic schema validation
func (e *BaseExecutor) ValidateConfig(config map[string]interface{}) error {
	if e.inputSchema == nil {
		return nil
	}

	// Check required fields
	for _, required := range e.inputSchema.Required {
		if _, ok := config[required]; !ok {
			return fmt.Errorf("required field missing: %s", required)
		}
	}

	return nil
}

// LLMExecutor executes LLM chat nodes
type LLMExecutor struct {
	BaseExecutor
	client LLMClient
}

// LLMClient interface for LLM interactions
type LLMClient interface {
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	ChatStream(ctx context.Context, req *ChatRequest) (<-chan *ChatStreamResponse, error)
}

// ChatRequest represents an LLM chat request
type ChatRequest struct {
	Provider    string  `json:"provider"`
	Model       string  `json:"model"`
	Prompt      string  `json:"prompt"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens"`
	Tools       []Tool  `json:"tools,omitempty"`
	ToolChoice  string  `json:"tool_choice,omitempty"`
}

// ChatResponse represents an LLM chat response
type ChatResponse struct {
	Content string `json:"content"`
	Usage   Usage  `json:"usage"`
}

// ChatStreamResponse represents a streaming response chunk
type ChatStreamResponse struct {
	Content string `json:"content"`
	Done    bool   `json:"done"`
}

// Usage represents token usage
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Tool represents an LLM tool
type Tool struct {
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

// Function represents a function definition
type Function struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// NewLLMExecutor creates a new LLM executor
func NewLLMExecutor(client LLMClient) *LLMExecutor {
	return &LLMExecutor{
		BaseExecutor: BaseExecutor{
			nodeType: models.NodeTypeLLM,
			inputSchema: models.NewObjectSchema(
				"LLM Input",
				"Input for LLM chat node",
				[]string{"prompt"},
				map[string]*models.JSONSchema{
					"provider":    models.NewStringSchema("Provider", "LLM provider", true),
					"model":       models.NewStringSchema("Model", "Model name", true),
					"prompt":      models.NewStringSchema("Prompt", "Input prompt", true),
					"temperature": models.NewNumberSchema("Temperature", "Sampling temperature", floatPtr(0), floatPtr(2)),
					"max_tokens":  models.NewNumberSchema("Max Tokens", "Maximum tokens to generate", floatPtr(1), nil),
				},
			),
			outputSchema: models.NewObjectSchema(
				"LLM Output",
				"Output from LLM chat",
				[]string{"content"},
				map[string]*models.JSONSchema{
					"content": models.NewStringSchema("Content", "Generated content", true),
					"usage":   models.NewObjectSchema("Usage", "Token usage", nil, nil),
				},
			),
			async:            false,
			streamingSupport: true,
		},
		client: client,
	}
}

// Execute executes the LLM node
func (e *LLMExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	// Build request
	req := &ChatRequest{}

	// Get provider
	if provider, err := models.GetConfigString(config, "provider", true); err != nil {
		return models.NewExecutionFailure(node.ID, "INVALID_CONFIG", err.Error())
	} else {
		req.Provider = provider
	}

	// Get model
	if model, err := models.GetConfigString(config, "model", true); err != nil {
		return models.NewExecutionFailure(node.ID, "INVALID_CONFIG", err.Error())
	} else {
		req.Model = model
	}

	// Get prompt
	if prompt, err := models.GetConfigString(config, "prompt", true); err != nil {
		return models.NewExecutionFailure(node.ID, "INVALID_CONFIG", err.Error())
	} else {
		// Resolve variables in prompt
		resolved, resolveErr := execCtx.ResolveValue(prompt)
		if resolveErr == nil && resolved != nil {
			if s, ok := resolved.(string); ok {
				req.Prompt = s
			} else {
				req.Prompt = prompt
			}
		} else {
			req.Prompt = prompt
		}
	}

	// Get temperature (optional)
	if temp, err := models.GetConfigValue(config, "temperature", false); err == nil && temp != nil {
		switch v := temp.(type) {
		case float64:
			req.Temperature = v
		case float32:
			req.Temperature = float64(v)
		case int:
			req.Temperature = float64(v)
		}
	}

	// Get max_tokens (optional)
	if maxTokens, err := models.GetConfigInt(config, "max_tokens", false, 512); err == nil {
		req.MaxTokens = int(maxTokens)
	}

	// Call LLM
	if e.client == nil {
		return models.NewExecutionFailure(node.ID, "NO_CLIENT", "LLM client not configured")
	}

	resp, err := e.client.Chat(ctx, req)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "LLM_ERROR", err.Error())
	}

	output := map[string]interface{}{
		"content": resp.Content,
		"usage": map[string]int{
			"prompt_tokens":     resp.Usage.PromptTokens,
			"completion_tokens": resp.Usage.CompletionTokens,
			"total_tokens":      resp.Usage.TotalTokens,
		},
	}

	return models.NewExecutionResult(output)
}

// ConditionExecutor executes condition nodes
type ConditionExecutor struct {
	BaseExecutor
}

// NewConditionExecutor creates a new condition executor
func NewConditionExecutor() *ConditionExecutor {
	return &ConditionExecutor{
		BaseExecutor: BaseExecutor{
			nodeType: models.NodeTypeCondition,
			inputSchema: models.NewObjectSchema(
				"Condition Input",
				"Input for condition node",
				[]string{"expression"},
				map[string]*models.JSONSchema{
					"expression": models.NewStringSchema("Expression", "Condition expression", true),
					"mode":       models.NewStringSchema("Mode", "Evaluation mode (js or jq)", false),
				},
			),
			outputSchema: models.NewObjectSchema(
				"Condition Output",
				"Result of condition evaluation",
				[]string{"result"},
				map[string]*models.JSONSchema{
					"result": models.NewBooleanSchema("Result", "Evaluation result", false),
				},
			),
		},
	}
}

// Execute executes the condition node
func (e *ConditionExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	expression, err := models.GetConfigString(config, "expression", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "INVALID_CONFIG", err.Error())
	}

	// Simple JavaScript-like evaluation for now
	// TODO: Use proper scripting engine
	result := e.evaluateExpression(expression, execCtx)

	output := map[string]interface{}{
		"result": result,
	}

	return models.NewExecutionResult(output)
}

// evaluateExpression evaluates a condition expression with support for
// literals, comparisons (==, !=, >, <, >=, <=), and logical operators (&&, ||).
func (e *ConditionExecutor) evaluateExpression(expr string, execCtx *models.ExecutionContext) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return false
	}

	// Resolve template variables
	if execCtx != nil {
		expr = execCtx.ResolveTemplate(expr)
	}

	expr = strings.TrimSpace(strings.ToLower(expr))

	// Boolean/numeric literals
	switch expr {
	case "true", "1", "yes":
		return true
	case "false", "0", "no":
		return false
	}

	// Logical OR
	if strings.Contains(expr, "||") {
		parts := strings.Split(expr, "||")
		for _, p := range parts {
			if e.evaluateExpression(strings.TrimSpace(p), nil) {
				return true
			}
		}
		return false
	}

	// Logical AND
	if strings.Contains(expr, "&&") {
		parts := strings.Split(expr, "&&")
		for _, p := range parts {
			if !e.evaluateExpression(strings.TrimSpace(p), nil) {
				return false
			}
		}
		return true
	}

	// Comparison operators (check longer operators first)
	for _, op := range []string{"!=", "==", ">=", "<=", ">", "<"} {
		if strings.Contains(expr, op) {
			parts := strings.SplitN(expr, op, 2)
			if len(parts) == 2 {
				left := strings.TrimSpace(parts[0])
				right := strings.TrimSpace(parts[1])
				return e.compareValues(left, right, op)
			}
		}
	}

	// Fallback: truthy check
	return expr != "" && expr != "false" && expr != "0" && expr != "null" && expr != "undefined"
}

// compareValues compares two values using the given operator.
// It attempts numeric comparison first, then falls back to string comparison.
func (e *ConditionExecutor) compareValues(left, right, op string) bool {
	if lNum, lErr := strconv.ParseFloat(left, 64); lErr == nil {
		if rNum, rErr := strconv.ParseFloat(right, 64); rErr == nil {
			switch op {
			case "==":
				return lNum == rNum
			case "!=":
				return lNum != rNum
			case ">":
				return lNum > rNum
			case "<":
				return lNum < rNum
			case ">=":
				return lNum >= rNum
			case "<=":
				return lNum <= rNum
			}
		}
	}

	switch op {
	case "==":
		return left == right
	case "!=":
		return left != right
	case ">":
		return left > right
	case "<":
		return left < right
	case ">=":
		return left >= right
	case "<=":
		return left <= right
	}
	return false
}

// LoopExecutor executes loop nodes
type LoopExecutor struct {
	BaseExecutor
}

// NewLoopExecutor creates a new loop executor
func NewLoopExecutor() *LoopExecutor {
	return &LoopExecutor{
		BaseExecutor: BaseExecutor{
			nodeType: models.NodeTypeLoop,
			inputSchema: models.NewObjectSchema(
				"Loop Input",
				"Input for loop node",
				[]string{},
				map[string]*models.JSONSchema{
					"items": models.NewArraySchema("Items", "Items to iterate over", nil),
				},
			),
			outputSchema: models.NewObjectSchema(
				"Loop Output",
				"Results from loop execution",
				[]string{"results"},
				map[string]*models.JSONSchema{
					"results": models.NewArraySchema("Results", "Results from each iteration", nil),
				},
			),
		},
	}
}

// Execute executes the loop node
func (e *LoopExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	items, err := models.GetConfigArray(config, "items", false)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "INVALID_CONFIG", err.Error())
	}

	results := make([]interface{}, 0, len(items))
	for _, item := range items {
		// Store current item in context
		execCtx.SetVariable("item", item)
		results = append(results, item) // In real implementation, execute sub-flow
	}

	output := map[string]interface{}{
		"results": results,
	}

	return models.NewExecutionResult(output)
}

// HTTPExecutor executes HTTP request nodes
type HTTPExecutor struct {
	BaseExecutor
	client HTTPClient
}

// HTTPClient interface for HTTP requests
type HTTPClient interface {
	Get(ctx context.Context, url string, headers map[string]string) (*HTTPResponse, error)
	Post(ctx context.Context, url string, body []byte, headers map[string]string) (*HTTPResponse, error)
}

// HTTPResponse represents an HTTP response
type HTTPResponse struct {
	StatusCode int
	Headers    map[string][]string
	Body       []byte
}

// NewHTTPExecutor creates a new HTTP executor
func NewHTTPExecutor(client HTTPClient) *HTTPExecutor {
	return &HTTPExecutor{
		BaseExecutor: BaseExecutor{
			nodeType: models.NodeTypeHTTPGet,
			inputSchema: models.NewObjectSchema(
				"HTTP Input",
				"Input for HTTP request node",
				[]string{"url"},
				map[string]*models.JSONSchema{
					"url":     models.NewStringSchema("URL", "Request URL", true),
					"method":  models.NewStringSchema("Method", "HTTP method", false),
					"headers": models.NewObjectSchema("Headers", "Request headers", nil, nil),
					"body":    models.NewStringSchema("Body", "Request body", false),
				},
			),
			outputSchema: models.NewObjectSchema(
				"HTTP Output",
				"HTTP response",
				[]string{"status_code"},
				map[string]*models.JSONSchema{
					"status_code": models.NewNumberSchema("Status Code", "HTTP status code", floatPtr(100), floatPtr(599)),
					"body":        models.NewStringSchema("Body", "Response body", false),
					"headers":     models.NewObjectSchema("Headers", "Response headers", nil, nil),
				},
			),
		},
		client: client,
	}
}

// Execute executes the HTTP node
func (e *HTTPExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	url, err := models.GetConfigString(config, "url", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "INVALID_CONFIG", err.Error())
	}

	// Resolve URL if it's a variable reference
	resolved, resolveErr := execCtx.ResolveValue(url)
	if resolveErr == nil && resolved != nil {
		if s, ok := resolved.(string); ok {
			url = s
		}
	}

	method, _ := models.GetConfigString(config, "method", false)
	if method == "" {
		method = "GET"
	}

	headers, _ := models.GetConfigObject(config, "headers", false)
	headerMap := make(map[string]string)
	for k, v := range headers {
		if s, ok := v.(string); ok {
			headerMap[k] = s
		}
	}

	if e.client == nil {
		return models.NewExecutionFailure(node.ID, "NO_CLIENT", "HTTP client not configured")
	}

	var resp *HTTPResponse
	var reqErr error

	switch strings.ToUpper(method) {
	case "GET":
		resp, reqErr = e.client.Get(ctx, url, headerMap)
	case "POST":
		body, _ := models.GetConfigString(config, "body", false)
		resp, reqErr = e.client.Post(ctx, url, []byte(body), headerMap)
	default:
		return models.NewExecutionFailure(node.ID, "UNSUPPORTED_METHOD", fmt.Sprintf("HTTP method not supported: %s", method))
	}

	if reqErr != nil {
		return models.NewExecutionFailure(node.ID, "HTTP_ERROR", reqErr.Error())
	}

	output := map[string]interface{}{
		"status_code": resp.StatusCode,
		"body":        string(resp.Body),
		"headers":     resp.Headers,
	}

	return models.NewExecutionResult(output)
}

// CodeExecutor executes code nodes
type CodeExecutor struct {
	BaseExecutor
	runtime CodeRuntime
}

// CodeRuntime interface for code execution
type CodeRuntime interface {
	Execute(ctx context.Context, language string, code string, inputs map[string]interface{}) (*CodeResult, error)
}

// CodeResult represents code execution result
type CodeResult struct {
	Output string
	Error  string
}

// NewCodeExecutor creates a new code executor
func NewCodeExecutor(runtime CodeRuntime) *CodeExecutor {
	return &CodeExecutor{
		BaseExecutor: BaseExecutor{
			nodeType: models.NodeTypeCode,
			inputSchema: models.NewObjectSchema(
				"Code Input",
				"Input for code execution node",
				[]string{},
				map[string]*models.JSONSchema{
					"language": models.NewStringSchema("Language", "Programming language", false),
					"code":     models.NewStringSchema("Code", "Code to execute", true),
				},
			),
			outputSchema: models.NewObjectSchema(
				"Code Output",
				"Code execution result",
				[]string{},
				map[string]*models.JSONSchema{
					"output": models.NewStringSchema("Output", "Execution output", false),
				},
			),
		},
		runtime: runtime,
	}
}

// Execute executes the code node
func (e *CodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	language, _ := models.GetConfigString(config, "language", false)
	if language == "" {
		language = "javascript"
	}

	code, err := models.GetConfigString(config, "code", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "INVALID_CONFIG", err.Error())
	}

	if e.runtime == nil {
		return models.NewExecutionFailure(node.ID, "NO_RUNTIME", "Code runtime not configured")
	}

	// Build inputs from context
	inputs := execCtx.GetAllNodeOutputs()

	result, execErr := e.runtime.Execute(ctx, language, code, inputs)
	if execErr != nil {
		return models.NewExecutionFailure(node.ID, "CODE_EXECUTION_ERROR", execErr.Error())
	}

	output := map[string]interface{}{
		"output": result.Output,
	}

	return models.NewExecutionResult(output)
}

// InputExecutor executes input nodes
type InputExecutor struct {
	BaseExecutor
}

// NewInputExecutor creates a new input executor
func NewInputExecutor() *InputExecutor {
	return &InputExecutor{
		BaseExecutor: BaseExecutor{
			nodeType: models.NodeTypeInput,
			inputSchema: models.NewObjectSchema(
				"Input Node",
				"Workflow input node",
				nil,
				map[string]*models.JSONSchema{
					"input_name": models.NewStringSchema("Input Name", "Name of the input", false),
				},
			),
			outputSchema: models.NewObjectSchema(
				"Input Output",
				"Input value",
				nil,
				map[string]*models.JSONSchema{
					"value": models.NewStringSchema("Value", "Input value", false),
				},
			),
		},
	}
}

// Execute executes the input node
func (e *InputExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	inputName, _ := models.GetConfigString(config, "input_name", false)
	if inputName == "" {
		inputName = node.ID
	}

	// Get value from context variables
	value, exists := execCtx.GetVariable(inputName)
	if !exists {
		// Check for default value
		if defaultVal, ok := config["default"]; ok {
			value = defaultVal
		} else {
			value = nil
		}
	}

	output := map[string]interface{}{
		"value": value,
	}

	return models.NewExecutionResult(output)
}

// OutputExecutor executes output nodes
type OutputExecutor struct {
	BaseExecutor
}

// NewOutputExecutor creates a new output executor
func NewOutputExecutor() *OutputExecutor {
	return &OutputExecutor{
		BaseExecutor: BaseExecutor{
			nodeType: models.NodeTypeOutput,
			inputSchema: models.NewObjectSchema(
				"Output Node",
				"Workflow output node",
				nil,
				map[string]*models.JSONSchema{
					"output_name": models.NewStringSchema("Output Name", "Name of the output", false),
					"value":       models.NewStringSchema("Value", "Output value or expression", false),
				},
			),
			outputSchema: models.NewObjectSchema(
				"Output Result",
				"Output result",
				nil,
				map[string]*models.JSONSchema{
					"value": models.NewStringSchema("Value", "Output value", false),
				},
			),
		},
	}
}

// Execute executes the output node
func (e *OutputExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	outputName, _ := models.GetConfigString(config, "output_name", false)
	if outputName == "" {
		outputName = node.ID
	}

	value, exists := config["value"]
	if !exists {
		// Try to get from node input
		incomingEdges := execCtx.Workflow.GetIncomingEdges(node.ID)
		if len(incomingEdges) > 0 {
			sourceID := incomingEdges[0].Source
			if output, ok := execCtx.GetNodeOutput(sourceID); ok {
				value = output
			}
		}
	}

	// Resolve if it's a variable reference
	if str, ok := value.(string); ok {
		resolved, err := execCtx.ResolveValue(str)
		if err == nil {
			value = resolved
		}
	}

	output := map[string]interface{}{
		"value":       value,
		"output_name": outputName,
	}

	return models.NewExecutionResult(output)
}

// DelayExecutor executes delay nodes
type DelayExecutor struct {
	BaseExecutor
}

// NewDelayExecutor creates a new delay executor
func NewDelayExecutor() *DelayExecutor {
	return &DelayExecutor{
		BaseExecutor: BaseExecutor{
			nodeType: models.NodeTypeDelay,
			inputSchema: models.NewObjectSchema(
				"Delay Input",
				"Input for delay node",
				[]string{"ms"},
				map[string]*models.JSONSchema{
					"ms": models.NewNumberSchema("Milliseconds", "Delay in milliseconds", floatPtr(0), nil),
				},
			),
			outputSchema: models.NewObjectSchema(
				"Delay Output",
				"Delay result",
				nil,
				map[string]*models.JSONSchema{
					"delayed": models.NewBooleanSchema("Delayed", "Whether delay was performed", false),
				},
			),
		},
	}
}

// Execute executes the delay node
func (e *DelayExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	ms, err := models.GetConfigInt(config, "ms", true, 0)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "INVALID_CONFIG", err.Error())
	}

	select {
	case <-time.After(time.Duration(ms) * time.Millisecond):
		output := map[string]interface{}{
			"delayed": true,
			"ms":      ms,
		}
		return models.NewExecutionResult(output)
	case <-ctx.Done():
		return models.NewExecutionFailure(node.ID, "CANCELLED", "delay cancelled")
	}
}

// RetryExecutor executes retry policy nodes
type RetryExecutor struct {
	BaseExecutor
}

// NewRetryExecutor creates a new retry executor
func NewRetryExecutor() *RetryExecutor {
	return &RetryExecutor{
		BaseExecutor: BaseExecutor{
			nodeType: models.NodeTypeRetry,
			inputSchema: models.NewObjectSchema(
				"Retry Input",
				"Input for retry node",
				[]string{},
				map[string]*models.JSONSchema{
					"retries":  models.NewNumberSchema("Retries", "Number of retry attempts", floatPtr(0), nil),
					"backoff":  models.NewStringSchema("Backoff", "Backoff type (fixed, linear, expo)", false),
					"delay_ms": models.NewNumberSchema("Delay", "Base delay in milliseconds", floatPtr(0), nil),
				},
			),
			outputSchema: models.NewObjectSchema(
				"Retry Output",
				"Retry configuration result",
				nil,
				map[string]*models.JSONSchema{
					"config": models.NewObjectSchema("Config", "Retry configuration", nil, nil),
				},
			),
		},
	}
}

// Execute executes the retry node
func (e *RetryExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	retries, _ := models.GetConfigInt(config, "retries", false, 3)
	backoff, _ := models.GetConfigString(config, "backoff", false)
	if backoff == "" {
		backoff = "expo"
	}
	delayMs, _ := models.GetConfigInt(config, "delay_ms", false, 1000)

	output := map[string]interface{}{
		"config": map[string]interface{}{
			"max_retries": int(retries),
			"backoff":     backoff,
			"base_delay":  int(delayMs),
		},
	}

	return models.NewExecutionResult(output)
}

// TransformExecutor executes transform nodes
type TransformExecutor struct {
	BaseExecutor
}

// NewTransformExecutor creates a new transform executor
func NewTransformExecutor() *TransformExecutor {
	return &TransformExecutor{
		BaseExecutor: BaseExecutor{
			nodeType: models.NodeTypeTransform,
			inputSchema: models.NewObjectSchema(
				"Transform Input",
				"Input for transform node",
				[]string{},
				map[string]*models.JSONSchema{
					"expression": models.NewStringSchema("Expression", "Transformation expression", true),
				},
			),
			outputSchema: models.NewObjectSchema(
				"Transform Output",
				"Transformed data",
				nil,
				map[string]*models.JSONSchema{
					"result": models.NewStringSchema("Result", "Transformation result", false),
				},
			),
		},
	}
}

// Execute executes the transform node
func (e *TransformExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	expression, err := models.GetConfigString(config, "expression", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "INVALID_CONFIG", err.Error())
	}

	// Get input data from previous node
	var inputData interface{}
	incomingEdges := execCtx.Workflow.GetIncomingEdges(node.ID)
	if len(incomingEdges) > 0 {
		sourceID := incomingEdges[0].Source
		if output, ok := execCtx.GetNodeOutput(sourceID); ok {
			inputData = output
		}
	}

	var result interface{}
	expression = strings.TrimSpace(expression)

	if expression == "" || expression == "{{input}}" {
		result = inputData
	} else if strings.HasPrefix(expression, "{{") && strings.HasSuffix(expression, "}}") {
		key := strings.TrimSpace(expression[2 : len(expression)-2])
		if val, ok := execCtx.GetVariable(key); ok {
			result = val
		} else if val, ok := execCtx.GetNodeOutput(key); ok {
			result = val
		} else {
			result = execCtx.ResolveTemplate(expression)
		}
	} else if strings.HasPrefix(expression, "$.") {
		result = extractValueByPath(inputData, expression[2:])
	} else {
		result = execCtx.ResolveTemplate(expression)
	}

	output := map[string]interface{}{
		"result":     result,
		"expression": expression,
	}

	return models.NewExecutionResult(output)
}

// extractValueByPath extracts a value from a nested map using a dot-separated path.
func extractValueByPath(data interface{}, path string) interface{} {
	if path == "" {
		return data
	}
	parts := strings.Split(path, ".")
	val := data
	for _, part := range parts {
		if val == nil {
			return nil
		}
		switch v := val.(type) {
		case map[string]interface{}:
			val = v[part]
		default:
			return nil
		}
	}
	return val
}

// Helper functions
func floatPtr(f float64) *float64 {
	return &f
}

// RegisterDefaultExecutors registers all default executors with the engine
func RegisterDefaultExecutors(engine *WorkflowEngine, deps *ExecutorDependencies) {
	// Input/Output
	engine.RegisterNodeExecutor(models.NodeTypeInput, NewInputExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeOutput, NewOutputExecutor())

	// Control flow
	engine.RegisterNodeExecutor(models.NodeTypeCondition, NewConditionExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeLoop, NewLoopExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeDelay, NewDelayExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeRetry, NewRetryExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeTransform, NewTransformExecutor())

	// LLM (requires client)
	if deps.LLMClient != nil {
		engine.RegisterNodeExecutor(models.NodeTypeLLM, NewLLMExecutor(deps.LLMClient))
	}

	// HTTP (requires client)
	if deps.HTTPClient != nil {
		engine.RegisterNodeExecutor(models.NodeTypeHTTPGet, NewHTTPExecutor(deps.HTTPClient))
		engine.RegisterNodeExecutor(models.NodeTypeHTTPPost, NewHTTPExecutor(deps.HTTPClient))
	}

	// Code (requires runtime)
	if deps.CodeRuntime != nil {
		engine.RegisterNodeExecutor(models.NodeTypeCode, NewCodeExecutor(deps.CodeRuntime))
	}
}

// ExecutorDependencies holds external dependencies for executors
type ExecutorDependencies struct {
	LLMClient   LLMClient
	HTTPClient  HTTPClient
	CodeRuntime CodeRuntime
}
