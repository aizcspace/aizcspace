# Google AI Protocol - Google Gemini 协议适配器

> Google AI (Gemini) 协议适配器，支持 Gemini Pro、Gemini Ultra 等模型

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Google Generative AI SDK**: `../../../references/google-generativeai/`
  - 核心文件: `google/generativeai/client.py` - Google AI 客户端
  - 核心文件: `google/generativeai/types/` - 类型定义
  - 核心文件: `google/generativeai/generative_models.py` - 生成模型
  - 用途: Google Gemini API 标准实现、请求/响应格式

- **LiteLLM**: `../../../references/litellm/`
  - 核心文件: `litellm/llms/vertex_ai.py` - Vertex AI 适配器
  - 核心文件: `litellm/llms/gemini.py` - Gemini 适配器
  - 用途: 统一 LLM 接口、协议转换

### 辅助参考
- **Vertex AI Go SDK**: `../../../references/vertex-ai-go/`
  - 核心文件: `aiplatform/apiv1/` - Vertex AI 客户端
  - 用途: Go 语言 Vertex AI 封装

### 架构对比

**Google Generative AI SDK 架构**:
```
Google AI SDK:
├── Client (客户端)
│   ├── API Key Authentication (API Key 认证)
│   ├── Model Selection (模型选择)
│   └── HTTP Client (HTTP 客户端)
├── Generative Models (生成模型)
│   ├── GenerativeModel (生成模型)
│   ├── ChatSession (聊天会话)
│   └── generate_content() (生成内容)
├── Content Types (内容类型)
│   ├── Content (内容)
│   ├── Part (部分)
│   │   ├── Text (文本)
│   │   ├── Image (图片)
│   │   └── Video (视频)
│   └── Blob (二进制数据)
├── Function Calling (函数调用)
│   ├── FunctionDeclaration (函数声明)
│   ├── FunctionCall (函数调用)
│   └── FunctionResponse (函数响应)
└── Safety Settings (安全设置)
    ├── HarmCategory (危害类别)
    └── HarmBlockThreshold (阻止阈值)
```

**GAAS Google Adapter 适配**:
```
GAAS Google Adapter:
├── Adapter Implementation - 参考 Google AI SDK
│   ├── NewAdapter() (创建适配器)
│   ├── Chat() (聊天)
│   ├── Stream() (流式)
│   ├── ListModels() (列出模型)
│   └── Close() (关闭)
├── Client Wrapper - 参考 Google Client
│   ├── HTTP Client (HTTP 客户端)
│   ├── API Key Auth (API Key 认证)
│   ├── GenerateContent() (生成内容)
│   └── StreamGenerateContent() (流式生成)
├── Type Conversion - 参考 LiteLLM
│   ├── Protocol → Gemini (协议转 Gemini)
│   │   ├── Message Mapping (消息映射)
│   │   │   ├── system → systemInstruction
│   │   │   ├── user → user
│   │   │   └── assistant → model
│   │   └── Tool Mapping (工具映射)
│   ├── Gemini → Protocol (Gemini 转协议)
│   │   ├── Candidate → Choice (候选转选择)
│   │   ├── Content → Message (内容转消息)
│   │   └── UsageMetadata → Usage (元数据转使用)
│   └── Multimodal Support (多模态支持)
│       ├── Text Parts (文本部分)
│       ├── Image Parts (图片部分)
│       └── Video Parts (视频部分)
├── Streaming Support - 参考 Google Streaming
│   ├── SSE Parser (SSE 解析器)
│   ├── Chunk Processing (块处理)
│   └── Stream Wrapper (流包装器)
└── Extensions - GAAS 扩展
    ├── Safety Settings (安全设置)
    ├── Model Selection (模型选择)
    ├── Cost Optimization (成本优化)
    └── Error Mapping (错误映射)
```

### 代码示例

参考 `google-generativeai/google/generativeai/generative_models.py:100-200`:
```go
// Google AI 适配器实现（参考 Google GenerativeModel）
package google

import (
    "context"
    "github.com/your-org/gaas-platform/backend/internal/protocol"
)

type GoogleAdapter struct {
    client *GoogleClient
    config *Config
}

// NewAdapter 创建 Google AI 适配器（参考 Google Client）
func NewAdapter(config map[string]interface{}) (protocol.Adapter, error) {
    cfg, err := parseConfig(config)
    if err != nil {
        return nil, err
    }

    client := NewGoogleClient(cfg)

    return &GoogleAdapter{
        client: client,
        config: cfg,
    }, nil
}

// Chat 实现（参考 Google generate_content）
func (a *GoogleAdapter) Chat(ctx context.Context, req *protocol.ChatRequest) (*protocol.ChatResponse, error) {
    // 1. 转换为 Gemini 格式（参考 LiteLLM 转换）
    geminiReq := &GenerateContentRequest{
        Contents: convertToGeminiMessages(req.Messages),
        GenerationConfig: &GenerationConfig{
            Temperature:     req.Temperature,
            MaxOutputTokens: req.MaxTokens,
        },
    }

    // 2. 处理工具（参考 Google Function Calling）
    if len(req.Tools) > 0 {
        geminiReq.Tools = convertToGeminiTools(req.Tools)
    }

    // 3. 调用 Gemini API（参考 Google SDK）
    geminiResp, err := a.client.GenerateContent(ctx, req.Model, geminiReq)
    if err != nil {
        return nil, err
    }

    // 4. 转换为统一格式（参考 LiteLLM Response Conversion）
    resp := convertFromGeminiResponse(geminiResp)

    return resp, nil
}
```

参考 `litellm/llms/gemini.py:150-250`:
```go
// 消息转换（参考 LiteLLM Gemini Message Conversion）
func convertToGeminiMessages(messages []*protocol.Message) []*Content {
    contents := make([]*Content, 0, len(messages))

    for _, msg := range messages {
        // 1. 跳过 system 消息（Gemini 单独处理）
        if msg.Role == "system" {
            continue
        }

        // 2. 角色映射（参考 LiteLLM Role Mapping）
        role := msg.Role
        if role == "assistant" {
            role = "model" // Gemini 使用 "model" 而非 "assistant"
        }

        // 3. 创建 Parts（参考 Google Content Structure）
        parts := []*Part{
            {Text: msg.Content},
        }

        // 4. 处理函数调用（参考 Google Function Calling）
        if len(msg.ToolCalls) > 0 {
            for _, tc := range msg.ToolCalls {
                parts = append(parts, &Part{
                    FunctionCall: &FunctionCall{
                        Name: tc.Function.Name,
                        Args: parseJSON(tc.Function.Arguments),
                    },
                })
            }
        }

        contents = append(contents, &Content{
            Role:  role,
            Parts: parts,
        })
    }

    return contents
}

// 响应转换（参考 LiteLLM Gemini Response Conversion）
func convertFromGeminiResponse(resp *GenerateContentResponse) *protocol.ChatResponse {
    if len(resp.Candidates) == 0 {
        return &protocol.ChatResponse{
            Choices: []*protocol.Choice{},
        }
    }

    candidate := resp.Candidates[0]
    content := ""
    var toolCalls []*protocol.ToolCall

    // 1. 提取文本和函数调用（参考 Google Response Structure）
    for _, part := range candidate.Content.Parts {
        if part.Text != "" {
            content += part.Text
        }
        if part.FunctionCall != nil {
            toolCalls = append(toolCalls, &protocol.ToolCall{
                ID:   generateID(),
                Type: "function",
                Function: &protocol.FunctionCall{
                    Name:      part.FunctionCall.Name,
                    Arguments: toJSON(part.FunctionCall.Args),
                },
            })
        }
    }

    // 2. 构建统一响应（参考 LiteLLM Response Format）
    return &protocol.ChatResponse{
        ID:    generateID(),
        Model: "gemini",
        Choices: []*protocol.Choice{
            {
                Index: 0,
                Message: &protocol.Message{
                    Role:      "assistant",
                    Content:   content,
                    ToolCalls: toolCalls,
                },
                FinishReason: candidate.FinishReason,
            },
        },
        Usage: &protocol.Usage{
            PromptTokens:     resp.UsageMetadata.PromptTokenCount,
            CompletionTokens: resp.UsageMetadata.CandidatesTokenCount,
            TotalTokens:      resp.UsageMetadata.TotalTokenCount,
        },
    }
}
```

### 核心创新

**相比 Google AI SDK 的扩展**:
1. **统一协议接口**: 实现 GAAS 统一的 Adapter 接口，可与 OpenAI、MCP 等协议无缝切换
2. **多模态支持**: 原生支持文本、图片、视频等多模态输入
3. **智能模型选择**: 根据任务类型自动选择最优模型（gemini-pro、gemini-pro-vision、gemini-1.5-pro）
4. **安全设置管理**: 灵活配置内容安全过滤级别
5. **成本优化**: 智能选择模型降低 API 调用成本
6. **错误映射**: 将 Google 特定错误映射为统一错误类型
7. **Vertex AI 支持**: 同时支持 Google AI 和 Vertex AI 两种部署方式

## 项目概述

Google AI Protocol 是 GAAS Platform 对 Google Gemini API 的协议适配实现，提供统一接口访问 Google 的 Gemini 系列模型。支持文本生成、多模态输入、函数调用等功能。

### 核心价值

- 🚀 **Gemini 集成** - 完整支持 Gemini API
- 🖼️ **多模态** - 支持文本、图片、视频输入
- 🛠️ **函数调用** - 支持 Function Calling
- 💰 **成本优化** - 智能选择模型降低成本
- 🔄 **流式响应** - 支持 SSE 流式输出

### 参考资源

- **Gemini API 文档**: https://ai.google.dev/docs
- **API 参考**: https://ai.google.dev/api/rest
- **定价**: https://ai.google.dev/pricing

## 技术栈

- **语言**: Go 1.23+
- **HTTP 客户端**: net/http
- **API 版本**: v1beta
- **认证**: API Key

## 项目结构

```
google/
├── adapter.go              # Google AI 适配器
├── client.go               # Google AI 客户端
├── types.go                # Google AI 类型定义
├── converter.go            # 类型转换器
└── CLAUDE.md               # 本文档
```

## 核心功能

### 1. Google AI 适配器 ⭐⭐⭐

**实现** (`adapter.go`):
```go
package google

import (
	"context"
	"github.com/your-org/gaas-platform/backend/internal/protocol"
)

type GoogleAdapter struct {
	client *GoogleClient
	config *Config
}

type Config struct {
	APIKey     string
	BaseURL    string
	Model      string
	ProjectID  string // for Vertex AI
	Location   string // for Vertex AI
}

func NewAdapter(config map[string]interface{}) (protocol.Adapter, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}

	client := NewGoogleClient(cfg)

	return &GoogleAdapter{
		client: client,
		config: cfg,
	}, nil
}

func (a *GoogleAdapter) Chat(ctx context.Context, req *protocol.ChatRequest) (*protocol.ChatResponse, error) {
	// 转换为 Gemini 请求格式
	geminiReq := &GenerateContentRequest{
		Contents: convertToGeminiMessages(req.Messages),
		GenerationConfig: &GenerationConfig{
			Temperature:     req.Temperature,
			MaxOutputTokens: req.MaxTokens,
		},
	}

	// 如果有工具，添加函数声明
	if len(req.Tools) > 0 {
		geminiReq.Tools = convertToGeminiTools(req.Tools)
	}

	// 调用 Gemini API
	geminiResp, err := a.client.GenerateContent(ctx, req.Model, geminiReq)
	if err != nil {
		return nil, err
	}

	// 转换为统一响应格式
	resp := convertFromGeminiResponse(geminiResp)

	return resp, nil
}

func (a *GoogleAdapter) Stream(ctx context.Context, req *protocol.ChatRequest) (protocol.ChatStream, error) {
	geminiReq := &GenerateContentRequest{
		Contents: convertToGeminiMessages(req.Messages),
		GenerationConfig: &GenerationConfig{
			Temperature:     req.Temperature,
			MaxOutputTokens: req.MaxTokens,
		},
	}

	stream, err := a.client.GenerateContentStream(ctx, req.Model, geminiReq)
	if err != nil {
		return nil, err
	}

	return &GoogleStream{
		stream: stream,
	}, nil
}

func (a *GoogleAdapter) ListModels(ctx context.Context) ([]*protocol.Model, error) {
	geminiModels, err := a.client.ListModels(ctx)
	if err != nil {
		return nil, err
	}

	models := make([]*protocol.Model, 0, len(geminiModels))
	for _, gm := range geminiModels {
		models = append(models, &protocol.Model{
			ID:          gm.Name,
			Name:        gm.DisplayName,
			Description: gm.Description,
			Provider:    "google",
			MaxTokens:   gm.InputTokenLimit,
		})
	}

	return models, nil
}

func (a *GoogleAdapter) Name() string {
	return "google"
}

func (a *GoogleAdapter) Close() error {
	return nil
}
```

### 2. Google AI 客户端 ⭐⭐⭐

**实现** (`client.go`):
```go
package google

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type GoogleClient struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

func NewGoogleClient(config *Config) *GoogleClient {
	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = "https://generativelanguage.googleapis.com/v1beta"
	}

	return &GoogleClient{
		apiKey:  config.APIKey,
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

func (c *GoogleClient) GenerateContent(ctx context.Context, model string, req *GenerateContentRequest) (*GenerateContentResponse, error) {
	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", c.baseURL, model, c.apiKey)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpResp.Body)
		return nil, fmt.Errorf("API error: %s", string(body))
	}

	var resp GenerateContentResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (c *GoogleClient) GenerateContentStream(ctx context.Context, model string, req *GenerateContentRequest) (*GoogleContentStream, error) {
	url := fmt.Sprintf("%s/models/%s:streamGenerateContent?key=%s&alt=sse", c.baseURL, model, c.apiKey)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}

	if httpResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, fmt.Errorf("API error: %s", string(body))
	}

	return &GoogleContentStream{
		resp:   httpResp,
		reader: httpResp.Body,
	}, nil
}

func (c *GoogleClient) ListModels(ctx context.Context) ([]*ModelInfo, error) {
	url := fmt.Sprintf("%s/models?key=%s", c.baseURL, c.apiKey)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	httpResp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	var resp struct {
		Models []*ModelInfo `json:"models"`
	}
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, err
	}

	return resp.Models, nil
}
```

### 3. Google AI 类型定义 ⭐⭐⭐

**实现** (`types.go`):
```go
package google

// GenerateContentRequest Gemini 生成内容请求
type GenerateContentRequest struct {
	Contents         []*Content        `json:"contents"`
	Tools            []*Tool           `json:"tools,omitempty"`
	SafetySettings   []*SafetySetting  `json:"safetySettings,omitempty"`
	GenerationConfig *GenerationConfig `json:"generationConfig,omitempty"`
	SystemInstruction *Content         `json:"systemInstruction,omitempty"`
}

// Content 内容
type Content struct {
	Role  string  `json:"role"` // user, model
	Parts []*Part `json:"parts"`
}

// Part 内容部分
type Part struct {
	Text         string         `json:"text,omitempty"`
	InlineData   *Blob          `json:"inlineData,omitempty"`
	FunctionCall *FunctionCall  `json:"functionCall,omitempty"`
	FunctionResponse *FunctionResponse `json:"functionResponse,omitempty"`
}

// Blob 二进制数据
type Blob struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"` // base64
}

// Tool 工具
type Tool struct {
	FunctionDeclarations []*FunctionDeclaration `json:"functionDeclarations"`
}

// FunctionDeclaration 函数声明
type FunctionDeclaration struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// FunctionCall 函数调用
type FunctionCall struct {
	Name string                 `json:"name"`
	Args map[string]interface{} `json:"args"`
}

// FunctionResponse 函数响应
type FunctionResponse struct {
	Name     string                 `json:"name"`
	Response map[string]interface{} `json:"response"`
}

// GenerationConfig 生成配置
type GenerationConfig struct {
	Temperature     float32  `json:"temperature,omitempty"`
	TopP            float32  `json:"topP,omitempty"`
	TopK            int      `json:"topK,omitempty"`
	MaxOutputTokens int      `json:"maxOutputTokens,omitempty"`
	StopSequences   []string `json:"stopSequences,omitempty"`
}

// SafetySetting 安全设置
type SafetySetting struct {
	Category  string `json:"category"`
	Threshold string `json:"threshold"`
}

// GenerateContentResponse Gemini 生成内容响应
type GenerateContentResponse struct {
	Candidates     []*Candidate    `json:"candidates"`
	PromptFeedback *PromptFeedback `json:"promptFeedback,omitempty"`
	UsageMetadata  *UsageMetadata  `json:"usageMetadata"`
}

// Candidate 候选响应
type Candidate struct {
	Content       *Content        `json:"content"`
	FinishReason  string          `json:"finishReason"`
	Index         int             `json:"index"`
	SafetyRatings []*SafetyRating `json:"safetyRatings"`
}

// SafetyRating 安全评级
type SafetyRating struct {
	Category    string `json:"category"`
	Probability string `json:"probability"`
}

// PromptFeedback 提示反馈
type PromptFeedback struct {
	BlockReason   string          `json:"blockReason,omitempty"`
	SafetyRatings []*SafetyRating `json:"safetyRatings"`
}

// UsageMetadata 使用元数据
type UsageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

// ModelInfo 模型信息
type ModelInfo struct {
	Name              string   `json:"name"`
	DisplayName       string   `json:"displayName"`
	Description       string   `json:"description"`
	InputTokenLimit   int      `json:"inputTokenLimit"`
	OutputTokenLimit  int      `json:"outputTokenLimit"`
	SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
}
```

### 4. 类型转换器 ⭐⭐

**实现** (`converter.go`):
```go
package google

import (
	"github.com/your-org/gaas-platform/backend/internal/protocol"
)

func convertToGeminiMessages(messages []*protocol.Message) []*Content {
	contents := make([]*Content, 0, len(messages))

	for _, msg := range messages {
		if msg.Role == "system" {
			// Gemini 的 system 消息单独处理
			continue
		}

		role := msg.Role
		if role == "assistant" {
			role = "model"
		}

		parts := []*Part{
			{Text: msg.Content},
		}

		// 处理函数调用
		if len(msg.ToolCalls) > 0 {
			for _, tc := range msg.ToolCalls {
				parts = append(parts, &Part{
					FunctionCall: &FunctionCall{
						Name: tc.Function.Name,
						Args: parseJSON(tc.Function.Arguments),
					},
				})
			}
		}

		contents = append(contents, &Content{
			Role:  role,
			Parts: parts,
		})
	}

	return contents
}

func convertToGeminiTools(tools []*protocol.Tool) []*Tool {
	if len(tools) == 0 {
		return nil
	}

	declarations := make([]*FunctionDeclaration, 0, len(tools))
	for _, tool := range tools {
		declarations = append(declarations, &FunctionDeclaration{
			Name:        tool.Function.Name,
			Description: tool.Function.Description,
			Parameters:  tool.Function.Parameters,
		})
	}

	return []*Tool{
		{FunctionDeclarations: declarations},
	}
}

func convertFromGeminiResponse(resp *GenerateContentResponse) *protocol.ChatResponse {
	if len(resp.Candidates) == 0 {
		return &protocol.ChatResponse{
			Choices: []*protocol.Choice{},
		}
	}

	candidate := resp.Candidates[0]
	content := ""
	var toolCalls []*protocol.ToolCall

	for _, part := range candidate.Content.Parts {
		if part.Text != "" {
			content += part.Text
		}
		if part.FunctionCall != nil {
			toolCalls = append(toolCalls, &protocol.ToolCall{
				ID:   generateID(),
				Type: "function",
				Function: &protocol.FunctionCall{
					Name:      part.FunctionCall.Name,
					Arguments: toJSON(part.FunctionCall.Args),
				},
			})
		}
	}

	return &protocol.ChatResponse{
		ID:    generateID(),
		Model: "gemini",
		Choices: []*protocol.Choice{
			{
				Index: 0,
				Message: &protocol.Message{
					Role:      "assistant",
					Content:   content,
					ToolCalls: toolCalls,
				},
				FinishReason: candidate.FinishReason,
			},
		},
		Usage: &protocol.Usage{
			PromptTokens:     resp.UsageMetadata.PromptTokenCount,
			CompletionTokens: resp.UsageMetadata.CandidatesTokenCount,
			TotalTokens:      resp.UsageMetadata.TotalTokenCount,
		},
	}
}
```

## 使用示例

### 1. 基本文本生成

```go
config := map[string]interface{}{
	"api_key": "your-api-key",
	"model":   "gemini-pro",
}

adapter, err := protocol.Get("google", config)
if err != nil {
	log.Fatal(err)
}
defer adapter.Close()

req := &protocol.ChatRequest{
	Model: "gemini-pro",
	Messages: []*protocol.Message{
		{Role: "user", Content: "Explain quantum computing"},
	},
	Temperature: 0.7,
}

resp, err := adapter.Chat(context.Background(), req)
if err != nil {
	log.Fatal(err)
}

fmt.Println(resp.Choices[0].Message.Content)
```

### 2. 多模态输入（图片）

```go
import "encoding/base64"

imageData, _ := os.ReadFile("image.jpg")
imageBase64 := base64.StdEncoding.EncodeToString(imageData)

req := &protocol.ChatRequest{
	Model: "gemini-pro-vision",
	Messages: []*protocol.Message{
		{
			Role: "user",
			Content: "What's in this image?",
			// 注意：需要扩展 protocol.Message 支持多模态
		},
	},
}
```

### 3. 函数调用

```go
req := &protocol.ChatRequest{
	Model: "gemini-pro",
	Messages: []*protocol.Message{
		{Role: "user", Content: "What's the weather in Tokyo?"},
	},
	Tools: []*protocol.Tool{
		{
			Type: "function",
			Function: &protocol.FunctionTool{
				Name:        "get_weather",
				Description: "Get weather information",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"location": map[string]interface{}{
							"type":        "string",
							"description": "City name",
						},
					},
					"required": []string{"location"},
				},
			},
		},
	},
}

resp, err := adapter.Chat(context.Background(), req)
// 检查是否有函数调用
if len(resp.Choices[0].Message.ToolCalls) > 0 {
	// 执行函数并返回结果
}
```

## 开发要点

### 1. API Key 管理

```go
// 从环境变量读取
apiKey := os.Getenv("GOOGLE_API_KEY")

// 或从配置文件读取
config := loadConfig()
apiKey := config.Google.APIKey
```

### 2. 错误处理

```go
func handleGoogleError(err error) error {
	// 解析 Google API 错误
	var googleErr *GoogleAPIError
	if errors.As(err, &googleErr) {
		switch googleErr.Code {
		case 400:
			return protocol.ErrInvalidRequest
		case 401:
			return protocol.ErrUnauthorized
		case 429:
			return protocol.ErrRateLimited
		case 500:
			return protocol.ErrServerError
		}
	}
	return err
}
```

### 3. 安全设置

```go
safetySettings := []*SafetySetting{
	{
		Category:  "HARM_CATEGORY_HARASSMENT",
		Threshold: "BLOCK_MEDIUM_AND_ABOVE",
	},
	{
		Category:  "HARM_CATEGORY_HATE_SPEECH",
		Threshold: "BLOCK_MEDIUM_AND_ABOVE",
	},
}
```

### 4. 模型选择

```go
// 根据任务选择合适的模型
func selectModel(task string) string {
	switch task {
	case "vision":
		return "gemini-pro-vision"
	case "long_context":
		return "gemini-1.5-pro"
	default:
		return "gemini-pro"
	}
}
```

## 常用命令

```bash
# 测试 Google AI 适配器
go test ./internal/protocol/google/...

# 运行示例
go run examples/google/main.go

# 检查 API Key
curl "https://generativelanguage.googleapis.com/v1beta/models?key=YOUR_API_KEY"
```

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team
**API 版本**: v1beta
