package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// AutoGLMClient AutoGLM 服务客户端
type AutoGLMClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *slog.Logger
}

// NewAutoGLMClient 创建 AutoGLM 客户端
func NewAutoGLMClient(baseURL string, logger *slog.Logger) *AutoGLMClient {
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	return &AutoGLMClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
		logger: logger,
	}
}

// ExecuteRequest 执行 AutoGLM 请求
type ExecuteRequest struct {
	Instruction string                 `json:"instruction"`
	Screenshot  string                 `json:"screenshot,omitempty"` // base64 编码
	Context     map[string]interface{} `json:"context,omitempty"`
}

// ExecuteResponse 执行响应
type ExecuteResponse struct {
	Success    bool   `json:"success"`
	Result     string `json:"result"`
	Screenshot string `json:"screenshot,omitempty"`
	Error      string `json:"error,omitempty"`
}

// Execute 执行指令
func (c *AutoGLMClient) Execute(ctx context.Context, instruction string, screenshot []byte) (*ExecuteResponse, error) {
	reqBody := ExecuteRequest{
		Instruction: instruction,
		Context:     make(map[string]interface{}),
	}

	if len(screenshot) > 0 {
		reqBody.Screenshot = base64Encode(screenshot)
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/execute", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("autoglm returned status %d: %s", resp.StatusCode, string(body))
	}

	var result ExecuteResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// StreamExecute 流式执行指令
func (c *AutoGLMClient) StreamExecute(ctx context.Context, instruction string, screenshot []byte, onStep func(step *StepResponse)) error {
	reqBody := ExecuteRequest{
		Instruction: instruction,
		Context: map[string]interface{}{
			"stream": true,
		},
	}

	if len(screenshot) > 0 {
		reqBody.Screenshot = base64Encode(screenshot)
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/execute/stream", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("autoglm returned status %d: %s", resp.StatusCode, string(body))
	}

	// 读取 SSE 流
	decoder := json.NewDecoder(resp.Body)
	for {
		var step StepResponse
		if err := decoder.Decode(&step); err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("failed to decode step: %w", err)
		}

		if onStep != nil {
			onStep(&step)
		}

		if step.Done {
			return nil
		}
	}
}

// StepResponse 步骤响应
type StepResponse struct {
	Step       int                    `json:"step"`
	Action     string                 `json:"action"`
	Params     map[string]interface{} `json:"params"`
	Result     string                 `json:"result"`
	Screenshot string                 `json:"screenshot,omitempty"`
	Done       bool                   `json:"done"`
	Error      string                 `json:"error,omitempty"`
}

// HealthCheck 健康检查
func (c *AutoGLMClient) HealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/health", nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("autoglm health check failed: status %d", resp.StatusCode)
	}

	return nil
}

// GetStatus 获取服务状态
func (c *AutoGLMClient) GetStatus() (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/status", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var status map[string]interface{}
	if err := json.Unmarshal(body, &status); err != nil {
		return nil, err
	}

	return status, nil
}

// base64Encode base64 编码 (简化实现)
func base64Encode(data []byte) string {
	const base64Chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

	result := make([]byte, 0, len(data)*4/3+4)

	for i := 0; i < len(data); i += 3 {
		b1 := data[i]
		b2 := byte(0)
		b3 := byte(0)

		if i+1 < len(data) {
			b2 = data[i+1]
		}
		if i+2 < len(data) {
			b3 = data[i+2]
		}

		result = append(result, base64Chars[b1>>2])
		result = append(result, base64Chars[((b1&0x03)<<4)|(b2>>4)])
		result = append(result, base64Chars[((b2&0x0f)<<2)|(b3>>6)])
		result = append(result, base64Chars[b3&0x3f])
	}

	// 添加填充
	padding := len(data) % 3
	if padding > 0 {
		for i := 0; i < 3-padding; i++ {
			result[len(result)-1-i] = '='
		}
	}

	return string(result)
}
