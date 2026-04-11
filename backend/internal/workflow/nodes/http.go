// Package nodes provides workflow node executors
package nodes

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// HTTPNodeExecutor executes HTTP request nodes
type HTTPNodeExecutor struct {
	client *http.Client
}

// NewHTTPNodeExecutor creates a new HTTP node executor
func NewHTTPNodeExecutor() *HTTPNodeExecutor {
	return &HTTPNodeExecutor{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetType returns the node type
func (e *HTTPNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeHTTPPost
}

// Execute executes the HTTP node
func (e *HTTPNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	// Get URL
	url, err := models.GetConfigString(config, "url", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error())
	}

	// Resolve variables in URL
	if execCtx != nil {
		url = execCtx.ResolveTemplate(url)
	}

	// Get method
	method, _ := models.GetConfigString(config, "method", false)
	if method == "" {
		method = "GET"
	}

	// Get headers
	headers, _ := models.GetConfigObject(config, "headers", false)
	if headers == nil {
		headers = make(map[string]interface{})
	}

	// Get body
	body, _ := models.GetConfigString(config, "body", false)
	if execCtx != nil {
		body = execCtx.ResolveTemplate(body)
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "REQUEST_ERROR", err.Error())
	}

	// Add headers
	for key, value := range headers {
		if strValue, ok := value.(string); ok {
			req.Header.Set(key, strValue)
		}
	}

	// Set content type if body is present and method supports it
	if body != "" && (method == "POST" || method == "PUT" || method == "PATCH") {
		if req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Body = io.NopCloser(bytes.NewBufferString(body))
	}

	// Execute request
	startTime := time.Now()
	resp, err := e.client.Do(req)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "HTTP_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "READ_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	duration := time.Since(startTime)

	// Build response headers map
	respHeaders := make(map[string]interface{})
	for key, values := range resp.Header {
		if len(values) > 0 {
			respHeaders[key] = values[0]
		}
	}

	return models.NewExecutionResult(map[string]interface{}{
		"status_code": int64(resp.StatusCode),
		"body": string(respBody),
		"headers": respHeaders,
		"url": url,
		"method": method,
	}).WithDuration(duration)
}

// ValidateConfig validates the node configuration
func (e *HTTPNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	if _, err := models.GetConfigString(config, "url", true); err != nil {
		return err
	}

	method, _ := models.GetConfigString(config, "method", false)
	if method != "" {
		validMethods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
		found := false
		for _, m := range validMethods {
			if m == method {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("invalid HTTP method: %s", method)
		}
	}

	return nil
}

// GetInputSchema returns the input schema
func (e *HTTPNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"HTTP Input",
		"Input for HTTP request node",
		[]string{"url"},
		map[string]*models.JSONSchema{
			"url":     models.NewStringSchema("URL", "Request URL", true),
			"method":  models.NewStringSchema("Method", "HTTP method (GET, POST, PUT, PATCH, DELETE)", false),
			"headers": models.NewObjectSchema("Headers", "Request headers", []string{}, nil),
			"body":    models.NewStringSchema("Body", "Request body", false),
			"timeout": models.NewNumberSchema("Timeout", "Request timeout in seconds", nil, nil),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *HTTPNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"HTTP Output",
		"HTTP response",
		[]string{"status_code"},
		map[string]*models.JSONSchema{
			"status_code": models.NewNumberSchema("Status Code", "HTTP status code", nil, nil),
			"body":        models.NewStringSchema("Body", "Response body", false),
			"headers":     models.NewObjectSchema("Headers", "Response headers", []string{}, nil),
			"url":         models.NewStringSchema("URL", "Request URL", false),
			"method":      models.NewStringSchema("Method", "HTTP method used", false),
		},
	)
}

// IsAsync returns whether this executor runs asynchronously
func (e *HTTPNodeExecutor) IsAsync() bool {
	return true
}

// SupportsStreaming returns whether this executor supports streaming
func (e *HTTPNodeExecutor) SupportsStreaming() bool {
	return false
}
