# Protocol - 统一协议适配器接口

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **LiteLLM**: `../../references/litellm/`
  - 核心文件: `litellm/main.py` - 统一 LLM 接口
  - 核心文件: `litellm/llms/` - 各 LLM 提供商适配器
  - 核心文件: `litellm/utils.py` - 协议转换工具
  - 用途: 统一 LLM API、协议适配、负载均衡

- **LangChain**: `../../references/langchain/`
  - 核心文件: `langchain/llms/base.py` - LLM 基类
  - 核心文件: `langchain/chat_models/` - 聊天模型
  - 核心文件: `langchain/schema/` - 消息模式
  - 用途: LLM 抽象、消息格式、流式响应

- **OpenAI Python SDK**: `../../references/openai-python/`
  - 核心文件: `openai/api_resources/chat_completion.py` - Chat API
  - 核心文件: `openai/api_resources/completion.py` - Completion API
  - 用途: OpenAI API 标准、请求/响应格式

### 辅助参考
- **Google Generative AI SDK**: `../../references/google-generativeai/`
  - 核心文件: `google/generativeai/client.py` - Google AI 客户端
  - 用途: Google AI API 实现

- **Anthropic SDK**: `../../references/anthropic-sdk-python/`
  - 核心文件: `anthropic/client.py` - Claude API 客户端
  - 用途: Claude API 实现

- **MCP SDK**: `../../references/mcp/`
  - 核心文件: `mcp/server/` - MCP 服务器
  - 核心文件: `mcp/client/` - MCP 客户端
  - 用途: Model Context Protocol 实现

### 架构对比

**LiteLLM 架构**:
```
LiteLLM:
├── Unified Interface (统一接口)
│   ├── completion() (补全)
│   ├── acompletion() (异步补全)
│   ├── embedding() (嵌入)
│   └── image_generation() (图像生成)
├── Provider Adapters (提供商适配器)
│   ├── OpenAI (OpenAI)
│   ├── Anthropic (Claude)
│   ├── Google (Gemini)
│   ├── Azure (Azure OpenAI)
│   ├── AWS (Bedrock)
│   └── 100+ Providers (100+ 提供商)
├── Router (路由器)
│   ├── Load Balancing (负载均衡)
│   ├── Fallback (故障转移)
│   ├── Rate Limiting (限流)
│   └── Caching (缓存)
└── Observability (可观测性)
    ├── Logging (日志)
    ├── Metrics (指标)
    ├── Tracing (追踪)
    └── Cost Tracking (成本追踪)
```

**LangChain 架构**:
```
LangChain:
├── LLM Abstraction (LLM 抽象)
│   ├── BaseLLM (基础 LLM)
│   ├── ChatModel (聊天模型)
│   ├── Embeddings (嵌入)
│   └── VectorStore (向量存储)
├── Schema (模式)
│   ├── Message Types (消息类型)
│   ├── Document (文档)
│   ├── AgentAction (代理动作)
│   └── AgentFinish (代理完成)
├── Chains (链)
│   ├── LLMChain (LLM 链)
│   ├── Sequential Chain (顺序链)
│   ├── Router Chain (路由链)
│   └── Custom Chain (自定义链)
└── Callbacks (回调)
    ├── Streaming (流式)
    ├── Logging (日志)
    ├── Tracing (追踪)
    └── Custom Callbacks (自定义回调)
```

**GAAS Protocol 适配**:
```
GAAS Protocol:
├── Adapter Interface - 参考 LiteLLM + LangChain
│   ├── Chat() (聊天)
│   ├── Stream() (流式)
│   ├── ListModels() (列出模型)
│   ├── GetModel() (获取模型)
│   └── Close() (关闭)
├── Protocol Implementations - 参考各 SDK
│   ├── OpenAI Adapter (OpenAI 适配器)
│   ├── Google AI Adapter (Google AI 适配器)
│   ├── MCP Adapter (MCP 适配器)
│   ├── Claude Adapter (Claude 适配器)
│   └── Custom Adapters (自定义适配器)
├── Type Conversion - 参考 LiteLLM
│   ├── Request Mapping (请求映射)
│   ├── Response Mapping (响应映射)
│   ├── Error Mapping (错误映射)
│   └── Stream Handling (流处理)
├── Registry - 扩展
│   ├── Adapter Registration (适配器注册)
│   ├── Dynamic Loading (动态加载)
│   ├── Version Management (版本管理)
│   └── Feature Detection (特性检测)
└── Middleware - 扩展
    ├── Retry Logic (重试逻辑)
    ├── Timeout Control (超时控制)
    ├── Request/Response Logging (请求/响应日志)
    └── Metrics Collection (指标收集)
```

### 代码示例

参考 `litellm/main.py:100-200`:
```go
// 协议适配器接口（参考 LiteLLM Unified Interface）
type Adapter interface {
    // Chat 发送聊天请求（参考 LiteLLM completion）
    Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)

    // Stream 流式聊天（参考 LiteLLM streaming）
    Stream(ctx context.Context, req *ChatRequest) (ChatStream, error)

    // ListModels 列出模型（参考 LiteLLM model_list）
    ListModels(ctx context.Context) ([]*Model, error)

    // GetModel 获取模型信息
    GetModel(ctx context.Context, modelID string) (*Model, error)

    // Name 返回协议名称
    Name() string

    // Close 关闭适配器
    Close() error
}

// 通用请求类型（参考 LangChain Message Schema）
type ChatRequest struct {
    Model       string     `json:"model"`
    Messages    []Message  `json:"messages"`
    Temperature float64    `json:"temperature,omitempty"`
    MaxTokens   int        `json:"max_tokens,omitempty"`
    Stream      bool       `json:"stream,omitempty"`
    Tools       []Tool     `json:"tools,omitempty"`
}

// 消息类型（参考 LangChain Message Types）
type Message struct {
    Role    string `json:"role"`    // system, user, assistant, tool
    Content string `json:"content"`
    Name    string `json:"name,omitempty"`
    ToolCallID string `json:"tool_call_id,omitempty"`
}

// 通用响应类型（参考 OpenAI Response Format）
type ChatResponse struct {
    ID      string   `json:"id"`
    Model   string   `json:"model"`
    Choices []Choice `json:"choices"`
    Usage   Usage    `json:"usage"`
}

type Choice struct {
    Index        int     `json:"index"`
    Message      Message `json:"message"`
    FinishReason string  `json:"finish_reason"`
}

type Usage struct {
    PromptTokens     int `json:"prompt_tokens"`
    CompletionTokens int `json:"completion_tokens"`
    TotalTokens      int `json:"total_tokens"`
}
```

参考 `litellm/llms/openai.py:50-150`:
```go
// OpenAI 适配器实现（参考 LiteLLM OpenAI Adapter）
type OpenAIAdapter struct {
    client  *openai.Client
    baseURL string
    apiKey  string
}

// 创建 OpenAI 适配器（参考 OpenAI SDK Client）
func NewOpenAIAdapter(apiKey, baseURL string) *OpenAIAdapter {
    config := openai.DefaultConfig(apiKey)
    if baseURL != "" {
        config.BaseURL = baseURL
    }

    return &OpenAIAdapter{
        client:  openai.NewClientWithConfig(config),
        apiKey:  apiKey,
        baseURL: baseURL,
    }
}

// Chat 实现（参考 OpenAI Chat Completion API）
func (a *OpenAIAdapter) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
    // 1. 转换请求格式（参考 LiteLLM Request Mapping）
    openaiReq := openai.ChatCompletionRequest{
        Model:       req.Model,
        Messages:    a.convertMessages(req.Messages),
        Temperature: float32(req.Temperature),
        MaxTokens:   req.MaxTokens,
    }

    // 2. 调用 OpenAI API（参考 OpenAI SDK）
    resp, err := a.client.CreateChatCompletion(ctx, openaiReq)
    if err != nil {
        return nil, a.mapError(err)
    }

    // 3. 转换响应格式（参考 LiteLLM Response Mapping）
    return a.convertResponse(&resp), nil
}

// Stream 实现（参考 OpenAI Streaming API）
func (a *OpenAIAdapter) Stream(ctx context.Context, req *ChatRequest) (ChatStream, error) {
    // 1. 转换请求格式
    openaiReq := openai.ChatCompletionRequest{
        Model:       req.Model,
        Messages:    a.convertMessages(req.Messages),
        Temperature: float32(req.Temperature),
        MaxTokens:   req.MaxTokens,
        Stream:      true,
    }

    // 2. 创建流式请求（参考 OpenAI Streaming）
    stream, err := a.client.CreateChatCompletionStream(ctx, openaiReq)
    if err != nil {
        return nil, a.mapError(err)
    }

    // 3. 返回流式响应包装器
    return &OpenAIStream{stream: stream}, nil
}

// 消息转换（参考 LiteLLM Message Conversion）
func (a *OpenAIAdapter) convertMessages(messages []Message) []openai.ChatCompletionMessage {
    result := make([]openai.ChatCompletionMessage, len(messages))

    for i, msg := range messages {
        result[i] = openai.ChatCompletionMessage{
            Role:    msg.Role,
            Content: msg.Content,
            Name:    msg.Name,
        }
    }

    return result
}

// 响应转换（参考 LiteLLM Response Conversion）
func (a *OpenAIAdapter) convertResponse(resp *openai.ChatCompletionResponse) *ChatResponse {
    choices := make([]Choice, len(resp.Choices))

    for i, choice := range resp.Choices {
        choices[i] = Choice{
            Index: choice.Index,
            Message: Message{
                Role:    choice.Message.Role,
                Content: choice.Message.Content,
            },
            FinishReason: string(choice.FinishReason),
        }
    }

    return &ChatResponse{
        ID:    resp.ID,
        Model: resp.Model,
        Choices: choices,
        Usage: Usage{
            PromptTokens:     resp.Usage.PromptTokens,
            CompletionTokens: resp.Usage.CompletionTokens,
            TotalTokens:      resp.Usage.TotalTokens,
        },
    }
}

// 错误映射（参考 LiteLLM Error Handling）
func (a *OpenAIAdapter) mapError(err error) error {
    // 将 OpenAI 特定错误映射为通用错误
    if apiErr, ok := err.(*openai.APIError); ok {
        switch apiErr.HTTPStatusCode {
        case 401:
            return ErrUnauthorized
        case 429:
            return ErrRateLimitExceeded
        case 500, 502, 503:
            return ErrServiceUnavailable
        default:
            return fmt.Errorf("openai api error: %w", err)
        }
    }

    return err
}
```

参考 `langchain/schema/messages.py:20-100`:
```go
// 流式响应处理（参考 LangChain Streaming）
type OpenAIStream struct {
    stream *openai.ChatCompletionStream
}

// Recv 接收流式响应块（参考 OpenAI Stream Recv）
func (s *OpenAIStream) Recv() (*ChatStreamChunk, error) {
    // 1. 接收下一个块（参考 OpenAI Stream）
    resp, err := s.stream.Recv()
    if err != nil {
        if err == io.EOF {
            return nil, io.EOF
        }
        return nil, err
    }

    // 2. 转换为通用格式（参考 LiteLLM Chunk Conversion）
    if len(resp.Choices) == 0 {
        return nil, errors.New("empty choices in stream response")
    }

    choice := resp.Choices[0]

    return &ChatStreamChunk{
        ID:    resp.ID,
        Model: resp.Model,
        Delta: Message{
            Role:    choice.Delta.Role,
            Content: choice.Delta.Content,
        },
        FinishReason: string(choice.FinishReason),
    }, nil
}

// Close 关闭流
func (s *OpenAIStream) Close() error {
    s.stream.Close()
    return nil
}
```

参考 `litellm/router.py:100-200`:
```go
// 协议注册表（参考 LiteLLM Router）
type Registry struct {
    adapters map[string]AdapterFactory
    mu       sync.RWMutex
}

type AdapterFactory func(config map[string]interface{}) (Adapter, error)

// 创建注册表
func NewRegistry() *Registry {
    return &Registry{
        adapters: make(map[string]AdapterFactory),
    }
}

// 注册适配器（参考 LiteLLM Provider Registration）
func (r *Registry) Register(name string, factory AdapterFactory) {
    r.mu.Lock()
    defer r.mu.Unlock()

    r.adapters[name] = factory
}

// 创建适配器（参考 LiteLLM Adapter Creation）
func (r *Registry) Create(name string, config map[string]interface{}) (Adapter, error) {
    r.mu.RLock()
    factory, ok := r.adapters[name]
    r.mu.RUnlock()

    if !ok {
        return nil, fmt.Errorf("adapter not found: %s", name)
    }

    return factory(config)
}

// 列出所有适配器
func (r *Registry) List() []string {
    r.mu.RLock()
    defer r.mu.RUnlock()

    names := make([]string, 0, len(r.adapters))
    for name := range r.adapters {
        names = append(names, name)
    }

    return names
}
```

### 核心创新

**相比 LiteLLM 和 LangChain 的扩展**:
1. **Go 原生实现**: 使用 Go 语言实现，性能更高，部署更简单
2. **MCP 协议支持**: 原生支持 Model Context Protocol，扩展 AI 能力
3. **统一错误处理**: 标准化的错误码和错误消息，便于调试
4. **动态适配器加载**: 支持运行时动态加载新的协议适配器
5. **请求/响应中间件**: 支持自定义中间件，实现日志、监控、重试等功能
6. **协议版本管理**: 支持同一协议的多个版本并存
7. **特性检测**: 自动检测协议支持的特性（流式、工具调用等）

> 提供统一的协议适配器接口，支持 MCP、Google AI、OpenAI 等多种 AI 协议

## 项目概述

Protocol 模块是 GAAS Platform 的协议适配层，提供统一的接口来适配不同的 AI 服务协议。通过这个抽象层，上层应用可以使用统一的 API 调用不同的 AI 服务，而无需关心底层协议的差异。

### 核心价值

- 🔌 **统一接口** - 提供统一的 Chat、Stream、ListModels 接口
- 🔄 **协议适配** - 支持 MCP、Google AI、OpenAI 等多种协议
- 🚀 **易于扩展** - 新增协议只需实现 Adapter 接口
- 🎯 **透明切换** - 上层应用无需修改代码即可切换协议
- 📊 **统一监控** - 统一的日志、指标和错误处理

## 技术栈

- **语言**: Go 1.23+
- **HTTP 客户端**: net/http, go-resty
- **序列化**: encoding/json
- **日志**: zap
- **错误处理**: pkg/errors

## 项目结构

```
protocol/
├── adapter.go              # 协议适配器接口定义
├── types.go                # 通用数据类型
├── errors.go               # 错误定义
├── registry.go             # 协议注册表
├── mcp/                    # MCP 协议实现
│   ├── adapter.go         # MCP 适配器
│   ├── client.go          # MCP 客户端
│   ├── types.go           # MCP 类型定义
│   └── CLAUDE.md          # MCP 详细文档
├── google/                 # Google AI 协议实现
│   ├── adapter.go         # Google AI 适配器
│   ├── client.go          # Google AI 客户端
│   ├── types.go           # Google AI 类型定义
│   └── CLAUDE.md          # Google AI 详细文档
└── openai/                 # OpenAI 协议实现
    ├── adapter.go         # OpenAI 适配器
    ├── client.go          # OpenAI 客户端
    ├── types.go           # OpenAI 类型定义
    └── CLAUDE.md          # OpenAI 详细文档
```

## 核心功能

### 1. 协议适配器接口 ⭐⭐⭐

**功能描述**: 定义统一的协议适配器接口

**接口定义** (`adapter.go`):
```go
package protocol

import (
	"context"
	"io"
)

// Adapter 定义了协议适配器的统一接口
type Adapter interface {
	// Chat 发送聊天请求并返回完整响应
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)

	// Stream 发送流式聊天请求并返回流式响应
	Stream(ctx context.Context, req *ChatRequest) (ChatStream, error)

	// ListModels 列出可用的模型
	ListModels(ctx context.Context) ([]*Model, error)

	// GetModel 获取指定模型的详细信息
	GetModel(ctx context.Context, modelID string) (*Model, error)

	// Name 返回协议名称
	Name() string

	// Close 关闭适配器并释放资源
	Close() error
}

// ChatStream 定义了流式响应接口
type ChatStream interface {
	// Recv 接收下一个流式响应块
	Recv() (*ChatStreamChunk, error)

	// Close 关闭流
	Close() error
}
```

### 2. 通用数据类型 ⭐⭐⭐

**功能描述**: 定义协议无关的通用数据类型

**类型定义** (`types.go`):
```go
package protocol

import "time"

// ChatRequest 聊天请求
type ChatRequest struct {
	Model       string     `json:"model"`
	Messages    []*Message `json:"messages"`
	Temperature float32    `json:"temperature,omitempty"`
	MaxTokens   int        `json:"max_tokens,omitempty"`
	Stream      bool       `json:"stream,omitempty"`
	Tools       []*Tool    `json:"tools,omitempty"`
	ToolChoice  string     `json:"tool_choice,omitempty"`
}

// Message 消息
type Message struct {
	Role       string       `json:"role"` // system, user, assistant, tool
	Content    string       `json:"content,omitempty"`
	Name       string       `json:"name,omitempty"`
	ToolCalls  []*ToolCall  `json:"tool_calls,omitempty"`
	ToolCallID string       `json:"tool_call_id,omitempty"`
}

// Tool 工具定义
type Tool struct {
	Type     string         `json:"type"` // function
	Function *FunctionTool  `json:"function"`
}

// FunctionTool 函数工具
type FunctionTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// ToolCall 工具调用
type ToolCall struct {
	ID       string        `json:"id"`
	Type     string        `json:"type"` // function
	Function *FunctionCall `json:"function"`
}

// FunctionCall 函数调用
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON string
}

// ChatResponse 聊天响应
type ChatResponse struct {
	ID      string    `json:"id"`
	Model   string    `json:"model"`
	Choices []*Choice `json:"choices"`
	Usage   *Usage    `json:"usage"`
	Created time.Time `json:"created"`
}

// Choice 选择
type Choice struct {
	Index        int      `json:"index"`
	Message      *Message `json:"message"`
	FinishReason string   `json:"finish_reason"` // stop, length, tool_calls
}

// ChatStreamChunk 流式响应块
type ChatStreamChunk struct {
	ID      string         `json:"id"`
	Model   string         `json:"model"`
	Choices []*StreamChoice `json:"choices"`
	Created time.Time      `json:"created"`
}

// StreamChoice 流式选择
type StreamChoice struct {
	Index        int           `json:"index"`
	Delta        *MessageDelta `json:"delta"`
	FinishReason string        `json:"finish_reason,omitempty"`
}

// MessageDelta 消息增量
type MessageDelta struct {
	Role      string      `json:"role,omitempty"`
	Content   string      `json:"content,omitempty"`
	ToolCalls []*ToolCall `json:"tool_calls,omitempty"`
}

// Usage 使用统计
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Model 模型信息
type Model struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Provider    string    `json:"provider"`
	MaxTokens   int       `json:"max_tokens"`
	Created     time.Time `json:"created"`
}
```

### 3. 协议注册表 ⭐⭐

**功能描述**: 管理和注册协议适配器

**实现** (`registry.go`):
```go
package protocol

import (
	"fmt"
	"sync"
)

var (
	registry = &Registry{
		adapters: make(map[string]AdapterFactory),
	}
)

// AdapterFactory 适配器工厂函数
type AdapterFactory func(config map[string]interface{}) (Adapter, error)

// Registry 协议注册表
type Registry struct {
	mu       sync.RWMutex
	adapters map[string]AdapterFactory
}

// Register 注册协议适配器
func Register(name string, factory AdapterFactory) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.adapters[name] = factory
}

// Get 获取协议适配器
func Get(name string, config map[string]interface{}) (Adapter, error) {
	registry.mu.RLock()
	factory, ok := registry.adapters[name]
	registry.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("protocol %s not registered", name)
	}

	return factory(config)
}

// List 列出所有已注册的协议
func List() []string {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	names := make([]string, 0, len(registry.adapters))
	for name := range registry.adapters {
		names = append(names, name)
	}
	return names
}
```

### 4. 错误处理 ⭐⭐

**功能描述**: 统一的错误定义和处理

**实现** (`errors.go`):
```go
package protocol

import (
	"errors"
	"fmt"
)

var (
	// ErrNotSupported 不支持的操作
	ErrNotSupported = errors.New("operation not supported")

	// ErrInvalidRequest 无效的请求
	ErrInvalidRequest = errors.New("invalid request")

	// ErrInvalidResponse 无效的响应
	ErrInvalidResponse = errors.New("invalid response")

	// ErrModelNotFound 模型不存在
	ErrModelNotFound = errors.New("model not found")

	// ErrRateLimited 请求被限流
	ErrRateLimited = errors.New("rate limited")

	// ErrUnauthorized 未授权
	ErrUnauthorized = errors.New("unauthorized")

	// ErrServerError 服务器错误
	ErrServerError = errors.New("server error")
)

// Error 协议错误
type Error struct {
	Code    string
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error {
	return e.Err
}

// NewError 创建新错误
func NewError(code, message string, err error) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Err:     err,
	}
}
```

## 使用示例

### 1. 注册协议适配器

```go
package main

import (
	"github.com/your-org/gaas-platform/backend/internal/protocol"
	"github.com/your-org/gaas-platform/backend/internal/protocol/mcp"
	"github.com/your-org/gaas-platform/backend/internal/protocol/google"
	"github.com/your-org/gaas-platform/backend/internal/protocol/openai"
)

func init() {
	// 注册 MCP 协议
	protocol.Register("mcp", mcp.NewAdapter)

	// 注册 Google AI 协议
	protocol.Register("google", google.NewAdapter)

	// 注册 OpenAI 协议
	protocol.Register("openai", openai.NewAdapter)
}
```

### 2. 使用协议适配器

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/your-org/gaas-platform/backend/internal/protocol"
)

func main() {
	// 创建 OpenAI 适配器
	adapter, err := protocol.Get("openai", map[string]interface{}{
		"api_key": "sk-...",
		"base_url": "https://api.openai.com/v1",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer adapter.Close()

	// 发送聊天请求
	req := &protocol.ChatRequest{
		Model: "gpt-4",
		Messages: []*protocol.Message{
			{
				Role:    "user",
				Content: "Hello, how are you?",
			},
		},
		Temperature: 0.7,
	}

	resp, err := adapter.Chat(context.Background(), req)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Response: %s\n", resp.Choices[0].Message.Content)
}
```

### 3. 流式响应

```go
func streamExample() {
	adapter, _ := protocol.Get("openai", config)
	defer adapter.Close()

	req := &protocol.ChatRequest{
		Model: "gpt-4",
		Messages: []*protocol.Message{
			{Role: "user", Content: "Tell me a story"},
		},
		Stream: true,
	}

	stream, err := adapter.Stream(context.Background(), req)
	if err != nil {
		log.Fatal(err)
	}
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
}
```

### 4. 列出模型

```go
func listModelsExample() {
	adapter, _ := protocol.Get("google", config)
	defer adapter.Close()

	models, err := adapter.ListModels(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, model := range models {
		fmt.Printf("Model: %s (%s)\n", model.Name, model.ID)
	}
}
```

## 开发要点

### 1. 实现新协议适配器

要实现新的协议适配器，需要：

1. **实现 Adapter 接口**
2. **实现 ChatStream 接口**（如果支持流式）
3. **定义协议特定的类型**
4. **实现协议转换逻辑**
5. **注册到协议注册表**

**示例** (`custom/adapter.go`):
```go
package custom

import (
	"context"
	"github.com/your-org/gaas-platform/backend/internal/protocol"
)

type CustomAdapter struct {
	client *CustomClient
	config *Config
}

func NewAdapter(config map[string]interface{}) (protocol.Adapter, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}

	client := NewCustomClient(cfg)

	return &CustomAdapter{
		client: client,
		config: cfg,
	}, nil
}

func (a *CustomAdapter) Chat(ctx context.Context, req *protocol.ChatRequest) (*protocol.ChatResponse, error) {
	// 1. 转换请求格式
	customReq := convertToCust omRequest(req)

	// 2. 调用自定义协议 API
	customResp, err := a.client.Chat(ctx, customReq)
	if err != nil {
		return nil, err
	}

	// 3. 转换响应格式
	resp := convertFromCustomResponse(customResp)

	return resp, nil
}

func (a *CustomAdapter) Stream(ctx context.Context, req *protocol.ChatRequest) (protocol.ChatStream, error) {
	// 实现流式响应
	return &CustomStream{
		// ...
	}, nil
}

func (a *CustomAdapter) ListModels(ctx context.Context) ([]*protocol.Model, error) {
	// 实现列出模型
	return nil, nil
}

func (a *CustomAdapter) GetModel(ctx context.Context, modelID string) (*protocol.Model, error) {
	// 实现获取模型
	return nil, nil
}

func (a *CustomAdapter) Name() string {
	return "custom"
}

func (a *CustomAdapter) Close() error {
	return a.client.Close()
}
```

### 2. 协议转换最佳实践

1. **保持语义一致性**
   - 确保转换后的数据保持原始语义
   - 处理协议特有的字段

2. **错误映射**
   - 将协议特定错误映射到统一错误
   - 保留原始错误信息

3. **类型安全**
   - 使用强类型而非 interface{}
   - 验证所有输入数据

4. **性能优化**
   - 避免不必要的内存分配
   - 使用对象池复用对象
   - 批量处理数据

### 3. 测试策略

1. **单元测试**
   - 测试每个适配器的所有方法
   - 使用 Mock 客户端

2. **集成测试**
   - 测试与真实 API 的集成
   - 使用测试账户和 API Key

3. **性能测试**
   - 测试并发请求
   - 测试流式响应性能

4. **兼容性测试**
   - 测试不同版本的 API
   - 测试边界情况

### 4. 监控和日志

```go
func (a *Adapter) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	start := time.Now()

	// 记录请求
	log.Info("protocol.chat.request",
		zap.String("protocol", a.Name()),
		zap.String("model", req.Model),
		zap.Int("messages", len(req.Messages)),
	)

	resp, err := a.doChat(ctx, req)

	// 记录响应
	duration := time.Since(start)
	if err != nil {
		log.Error("protocol.chat.error",
			zap.String("protocol", a.Name()),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return nil, err
	}

	log.Info("protocol.chat.response",
		zap.String("protocol", a.Name()),
		zap.Duration("duration", duration),
		zap.Int("tokens", resp.Usage.TotalTokens),
	)

	return resp, nil
}
```

## API 接口定义

### 协议适配器接口

```go
// Adapter 协议适配器接口
type Adapter interface {
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	Stream(ctx context.Context, req *ChatRequest) (ChatStream, error)
	ListModels(ctx context.Context) ([]*Model, error)
	GetModel(ctx context.Context, modelID string) (*Model, error)
	Name() string
	Close() error
}

// ChatStream 流式响应接口
type ChatStream interface {
	Recv() (*ChatStreamChunk, error)
	Close() error
}
```

### 注册表接口

```go
// Register 注册协议适配器
func Register(name string, factory AdapterFactory)

// Get 获取协议适配器
func Get(name string, config map[string]interface{}) (Adapter, error)

// List 列出所有已注册的协议
func List() []string
```

## 常用命令

```bash
# 运行测试
go test ./internal/protocol/...

# 运行基准测试
go test -bench=. ./internal/protocol/...

# 生成 Mock
mockgen -source=internal/protocol/adapter.go -destination=internal/protocol/mock/adapter_mock.go

# 代码检查
golangci-lint run ./internal/protocol/...
```

## 故障排查

### 常见问题

1. **协议未注册**
   - 检查 init() 函数是否被调用
   - 检查导入路径

2. **类型转换失败**
   - 检查数据格式是否正确
   - 添加详细的错误日志

3. **流式响应中断**
   - 检查网络连接
   - 检查超时设置

4. **性能问题**
   - 使用性能分析工具
   - 检查是否有内存泄漏

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team
**相关模块**: mcp, google, openai
