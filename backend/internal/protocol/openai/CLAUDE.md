# OpenAI Protocol - OpenAI API 协议适配器

> OpenAI API 协议适配器，支持 GPT-4、GPT-3.5 等模型

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **OpenAI Python SDK**: `../../../references/openai-python/`
  - 核心文件: `openai/api_resources/chat_completion.py` - Chat Completion API
  - 核心文件: `openai/api_resources/completion.py` - Completion API
  - 核心文件: `openai/api_resources/embedding.py` - Embedding API
  - 用途: OpenAI API 标准实现、请求/响应格式

- **LiteLLM**: `../../../references/litellm/`
  - 核心文件: `litellm/llms/openai.py` - OpenAI 适配器
  - 核心文件: `litellm/utils.py` - 协议转换工具
  - 用途: 统一 LLM 接口、错误处理

### 辅助参考
- **OpenAI Go SDK**: `../../../references/openai-go/`
  - 核心文件: `client.go` - Go 客户端实现
  - 用途: Go 语言 OpenAI API 封装

### 架构对比

**OpenAI Python SDK 架构**:
```
OpenAI SDK:
├── Client (客户端)
│   ├── API Key Authentication (API Key 认证)
│   ├── Base URL Configuration (基础 URL 配置)
│   └── HTTP Client (HTTP 客户端)
├── API Resources (API 资源)
│   ├── ChatCompletion (聊天补全)
│   │   ├── create() (创建)
│   │   └── create_stream() (流式创建)
│   ├── Completion (补全)
│   ├── Embedding (嵌入)
│   └── Models (模型)
├── Request/Response (请求/响应)
│   ├── ChatCompletionRequest (聊天请求)
│   ├── ChatCompletionResponse (聊天响应)
│   ├── ChatCompletionChunk (流式块)
│   └── Usage (使用统计)
└── Error Handling (错误处理)
    ├── APIError (API 错误)
    ├── RateLimitError (限流错误)
    └── AuthenticationError (认证错误)
```

**GAAS OpenAI Adapter 适配**:
```
GAAS OpenAI Adapter:
├── Adapter Implementation - 参考 OpenAI SDK
│   ├── NewAdapter() (创建适配器)
│   ├── Chat() (聊天)
│   ├── Stream() (流式)
│   ├── ListModels() (列出模型)
│   └── Close() (关闭)
├── Client Wrapper - 参考 OpenAI Client
│   ├── HTTP Client (HTTP 客户端)
│   ├── Authentication (认证)
│   ├── Request Building (请求构建)
│   └── Response Parsing (响应解析)
├── Type Conversion - 参考 LiteLLM
│   ├── Protocol → OpenAI (协议转 OpenAI)
│   ├── OpenAI → Protocol (OpenAI 转协议)
│   ├── Message Mapping (消息映射)
│   └── Error Mapping (错误映射)
├── Streaming Support - 参考 OpenAI Streaming
│   ├── SSE Parser (SSE 解析器)
│   ├── Chunk Processing (块处理)
│   └── Stream Wrapper (流包装器)
└── Extensions - GAAS 扩展
    ├── Retry Logic (重试逻辑)
    ├── Timeout Control (超时控制)
    ├── Token Counting (Token 计数)
    └── Cost Tracking (成本追踪)
```

### 代码示例

参考 `openai-python/openai/api_resources/chat_completion.py:50-150`:
```go
// OpenAI 适配器实现（参考 OpenAI SDK ChatCompletion）
package openai

import (
    "context"
    "github.com/your-org/gaas-platform/backend/internal/protocol"
)

type OpenAIAdapter struct {
    client *OpenAIClient
    config *Config
}

type Config struct {
    APIKey      string
    BaseURL     string
    Organization string
}

// NewAdapter 创建 OpenAI 适配器（参考 OpenAI Client）
func NewAdapter(config map[string]interface{}) (protocol.Adapter, error) {
    cfg, err := parseConfig(config)
    if err != nil {
        return nil, err
    }

    client := NewOpenAIClient(cfg)

    return &OpenAIAdapter{
        client: client,
        config: cfg,
    }, nil
}

// Chat 实现（参考 OpenAI ChatCompletion.create）
func (a *OpenAIAdapter) Chat(ctx context.Context, req *protocol.ChatRequest) (*protocol.ChatResponse, error) {
    // 1. 转换为 OpenAI 格式（参考 LiteLLM 转换）
    openaiReq := &ChatCompletionRequest{
        Model:       req.Model,
        Messages:    req.Messages,
        Temperature: req.Temperature,
        MaxTokens:   req.MaxTokens,
        Tools:       req.Tools,
        ToolChoice:  req.ToolChoice,
    }

    // 2. 调用 OpenAI API（参考 OpenAI SDK）
    openaiResp, err := a.client.CreateChatCompletion(ctx, openaiReq)
    if err != nil {
        return nil, err
    }

    // 3. 转换为统一格式（OpenAI 格式已经兼容）
    return openaiResp, nil
}

// Stream 实现（参考 OpenAI ChatCompletion.create with stream=True）
func (a *OpenAIAdapter) Stream(ctx context.Context, req *protocol.ChatRequest) (protocol.ChatStream, error) {
    openaiReq := &ChatCompletionRequest{
        Model:       req.Model,
        Messages:    req.Messages,
        Temperature: req.Temperature,
        MaxTokens:   req.MaxTokens,
        Stream:      true,
    }

    stream, err := a.client.CreateChatCompletionStream(ctx, openaiReq)
    if err != nil {
        return nil, err
    }

    return &OpenAIStream{
        stream: stream,
    }, nil
}
```

参考 `litellm/llms/openai.py:100-200`:
```go
// 流式响应处理（参考 LiteLLM OpenAI Streaming）
type OpenAIStream struct {
    stream *OpenAICompletionStream
}

func (s *OpenAIStream) Recv() (*protocol.ChatStreamChunk, error) {
    // 1. 接收 SSE 事件（参考 OpenAI Streaming Format）
    chunk, err := s.stream.Recv()
    if err != nil {
        if err == io.EOF {
            return nil, io.EOF
        }
        return nil, err
    }

    // 2. 转换为统一格式（参考 LiteLLM Chunk Conversion）
    return convertStreamChunk(chunk), nil
}

func (s *OpenAIStream) Close() error {
    return s.stream.Close()
}
```

### 核心创新

**相比 OpenAI SDK 的扩展**:
1. **统一协议接口**: 实现 GAAS 统一的 Adapter 接口，可与其他协议无缝切换
2. **智能重试机制**: 自动重试临时性错误（429、500、502、503）
3. **Token 计数**: 使用 tiktoken-go 精确计算 Token 数量
4. **成本追踪**: 实时计算 API 调用成本
5. **超时控制**: 细粒度的超时控制和取消机制
6. **错误映射**: 将 OpenAI 特定错误映射为统一错误类型
7. **请求日志**: 详细的请求/响应日志，便于调试和监控

## 项目概述

OpenAI Protocol 是 GAAS Platform 对 OpenAI API 的协议适配实现，提供统一接口访问 OpenAI 的 GPT 系列模型。这是最成熟和广泛使用的 AI API 协议。

### 核心价值

- 🚀 **完整支持** - 完整实现 OpenAI API v1
- 🛠️ **函数调用** - 支持 Function Calling 和 Tools
- 💬 **流式响应** - 支持 SSE 流式输出
- 🎯 **兼容性** - 兼容 OpenAI 官方 SDK
- 📊 **使用统计** - 详细的 Token 使用统计

### 参考资源

- **OpenAI API 文档**: https://platform.openai.com/docs/api-reference
- **定价**: https://openai.com/pricing
- **模型列表**: https://platform.openai.com/docs/models

## 技术栈

- **语言**: Go 1.23+
- **HTTP 客户端**: net/http
- **API 版本**: v1
- **认证**: Bearer Token

## 核心功能

### 1. OpenAI 适配器实现

```go
package openai

import (
	"context"
	"github.com/your-org/gaas-platform/backend/internal/protocol"
)

type OpenAIAdapter struct {
	client *OpenAIClient
	config *Config
}

type Config struct {
	APIKey      string
	BaseURL     string
	Organization string
}

func NewAdapter(config map[string]interface{}) (protocol.Adapter, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}

	client := NewOpenAIClient(cfg)

	return &OpenAIAdapter{
		client: client,
		config: cfg,
	}, nil
}

func (a *OpenAIAdapter) Chat(ctx context.Context, req *protocol.ChatRequest) (*protocol.ChatResponse, error) {
	// OpenAI 格式与统一格式基本一致，直接调用
	openaiReq := &ChatCompletionRequest{
		Model:       req.Model,
		Messages:    req.Messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Tools:       req.Tools,
		ToolChoice:  req.ToolChoice,
	}

	openaiResp, err := a.client.CreateChatCompletion(ctx, openaiReq)
	if err != nil {
		return nil, err
	}

	// 直接返回，格式已经兼容
	return openaiResp, nil
}

func (a *OpenAIAdapter) Stream(ctx context.Context, req *protocol.ChatRequest) (protocol.ChatStream, error) {
	openaiReq := &ChatCompletionRequest{
		Model:       req.Model,
		Messages:    req.Messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      true,
	}

	stream, err := a.client.CreateChatCompletionStream(ctx, openaiReq)
	if err != nil {
		return nil, err
	}

	return &OpenAIStream{
		stream: stream,
	}, nil
}

func (a *OpenAIAdapter) ListModels(ctx context.Context) ([]*protocol.Model, error) {
	openaiModels, err := a.client.ListModels(ctx)
	if err != nil {
		return nil, err
	}

	models := make([]*protocol.Model, 0, len(openaiModels))
	for _, om := range openaiModels {
		models = append(models, &protocol.Model{
			ID:       om.ID,
			Name:     om.ID,
			Provider: "openai",
			Created:  om.Created,
		})
	}

	return models, nil
}

func (a *OpenAIAdapter) Name() string {
	return "openai"
}

func (a *OpenAIAdapter) Close() error {
	return nil
}
```

### 2. OpenAI 客户端

```go
package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type OpenAIClient struct {
	apiKey       string
	baseURL      string
	organization string
	client       *http.Client
}

func NewOpenAIClient(config *Config) *OpenAIClient {
	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	return &OpenAIClient{
		apiKey:       config.APIKey,
		baseURL:      baseURL,
		organization: config.Organization,
		client:       &http.Client{},
	}
}

func (c *OpenAIClient) CreateChatCompletion(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	url := fmt.Sprintf("%s/chat/completions", c.baseURL)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	c.setHeaders(httpReq)

	httpResp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return nil, c.handleError(httpResp)
	}

	var resp ChatCompletionResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (c *OpenAIClient) CreateChatCompletionStream(ctx context.Context, req *ChatCompletionRequest) (*OpenAICompletionStream, error) {
	url := fmt.Sprintf("%s/chat/completions", c.baseURL)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	c.setHeaders(httpReq)
	httpReq.Header.Set("Accept", "text/event-stream")

	httpResp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}

	if httpResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, fmt.Errorf("API error: %s", string(body))
	}

	return &OpenAICompletionStream{
		resp:   httpResp,
		reader: bufio.NewReader(httpResp.Body),
	}, nil
}

func (c *OpenAIClient) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	if c.organization != "" {
		req.Header.Set("OpenAI-Organization", c.organization)
	}
}

func (c *OpenAIClient) handleError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	var errResp struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
			Code    string `json:"code"`
		} `json:"error"`
	}
	json.Unmarshal(body, &errResp)
	return fmt.Errorf("OpenAI API error: %s", errResp.Error.Message)
}
```

### 3. 流式响应处理

```go
type OpenAICompletionStream struct {
	resp   *http.Response
	reader *bufio.Reader
}

func (s *OpenAICompletionStream) Recv() (*protocol.ChatStreamChunk, error) {
	for {
		line, err := s.reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				return nil, io.EOF
			}
			return nil, err
		}

		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		// SSE 格式: "data: {...}"
		if !bytes.HasPrefix(line, []byte("data: ")) {
			continue
		}

		data := bytes.TrimPrefix(line, []byte("data: "))

		// 检查是否是结束标记
		if bytes.Equal(data, []byte("[DONE]")) {
			return nil, io.EOF
		}

		var chunk ChatCompletionStreamResponse
		if err := json.Unmarshal(data, &chunk); err != nil {
			continue
		}

		// 转换为统一格式
		return convertStreamChunk(&chunk), nil
	}
}

func (s *OpenAICompletionStream) Close() error {
	return s.resp.Body.Close()
}
```

## 使用示例

### 1. 基本对话

```go
config := map[string]interface{}{
	"api_key": "sk-...",
	"base_url": "https://api.openai.com/v1",
}

adapter, _ := protocol.Get("openai", config)
defer adapter.Close()

req := &protocol.ChatRequest{
	Model: "gpt-4",
	Messages: []*protocol.Message{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "Hello!"},
	},
	Temperature: 0.7,
}

resp, _ := adapter.Chat(context.Background(), req)
fmt.Println(resp.Choices[0].Message.Content)
```

### 2. 函数调用

```go
req := &protocol.ChatRequest{
	Model: "gpt-4",
	Messages: []*protocol.Message{
		{Role: "user", Content: "What's the weather in San Francisco?"},
	},
	Tools: []*protocol.Tool{
		{
			Type: "function",
			Function: &protocol.FunctionTool{
				Name:        "get_weather",
				Description: "Get current weather",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"location": map[string]interface{}{
							"type": "string",
							"description": "City name",
						},
					},
					"required": []string{"location"},
				},
			},
		},
	},
}

resp, _ := adapter.Chat(context.Background(), req)
if len(resp.Choices[0].Message.ToolCalls) > 0 {
	// 处理函数调用
	toolCall := resp.Choices[0].Message.ToolCalls[0]
	fmt.Printf("Function: %s, Args: %s\n", 
		toolCall.Function.Name, 
		toolCall.Function.Arguments)
}
```

### 3. 流式响应

```go
req := &protocol.ChatRequest{
	Model: "gpt-4",
	Messages: []*protocol.Message{
		{Role: "user", Content: "Tell me a story"},
	},
	Stream: true,
}

stream, _ := adapter.Stream(context.Background(), req)
defer stream.Close()

for {
	chunk, err := stream.Recv()
	if err == io.EOF {
		break
	}
	if err != nil {
		log.Fatal(err)
	}

	if len(chunk.Choices) > 0 {
		fmt.Print(chunk.Choices[0].Delta.Content)
	}
}
```

## 开发要点

### 1. API Key 安全

```go
// 从环境变量读取
apiKey := os.Getenv("OPENAI_API_KEY")

// 验证 API Key 格式
if !strings.HasPrefix(apiKey, "sk-") {
	return errors.New("invalid API key format")
}
```

### 2. 错误处理

```go
func handleOpenAIError(statusCode int, body []byte) error {
	switch statusCode {
	case 400:
		return protocol.ErrInvalidRequest
	case 401:
		return protocol.ErrUnauthorized
	case 429:
		return protocol.ErrRateLimited
	case 500, 502, 503:
		return protocol.ErrServerError
	default:
		return fmt.Errorf("unexpected status code: %d", statusCode)
	}
}
```

### 3. 重试策略

```go
func (c *OpenAIClient) CreateChatCompletionWithRetry(ctx context.Context, req *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	maxRetries := 3
	backoff := time.Second

	for i := 0; i < maxRetries; i++ {
		resp, err := c.CreateChatCompletion(ctx, req)
		if err == nil {
			return resp, nil
		}

		// 只重试特定错误
		if !isRetryableError(err) {
			return nil, err
		}

		time.Sleep(backoff)
		backoff *= 2
	}

	return nil, errors.New("max retries exceeded")
}
```

### 4. Token 计数

```go
import "github.com/pkoukk/tiktoken-go"

func countTokens(text string, model string) (int, error) {
	encoding := "cl100k_base" // for gpt-4, gpt-3.5-turbo
	
	tke, err := tiktoken.GetEncoding(encoding)
	if err != nil {
		return 0, err
	}

	tokens := tke.Encode(text, nil, nil)
	return len(tokens), nil
}
```

## 常用命令

```bash
# 测试 OpenAI 适配器
go test ./internal/protocol/openai/...

# 验证 API Key
curl https://api.openai.com/v1/models \
  -H "Authorization: Bearer $OPENAI_API_KEY"

# 测试聊天完成
curl https://api.openai.com/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $OPENAI_API_KEY" \
  -d '{
    "model": "gpt-3.5-turbo",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team
**API 版本**: v1
