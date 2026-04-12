// Package anthropic provides Anthropic API compatibility for GAAS Platform
package anthropic

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/gateway/bifrost"
)

// Handler handles Anthropic API requests
type Handler struct {
	bifrostClient *bifrost.Client
}

// NewHandler creates a new Anthropic handler
func NewHandler(bifrostClient *bifrost.Client) *Handler {
	return &Handler{
		bifrostClient: bifrostClient,
	}
}

// MessagesRequest represents Anthropic Messages API request
type MessagesRequest struct {
	Model       string          `json:"model" binding:"required"`
	MaxTokens   int             `json:"max_tokens" binding:"required"`
	Messages    []Message       `json:"messages" binding:"required"`
	System      string          `json:"system,omitempty"`
	Temperature *float64        `json:"temperature,omitempty"`
	TopP        *float64        `json:"top_p,omitempty"`
	TopK        *int            `json:"top_k,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
	StopSequences []string      `json:"stop_sequences,omitempty"`
}

// Message represents a message in Anthropic format
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// MessagesResponse represents Anthropic Messages API response
type MessagesResponse struct {
	ID           string   `json:"id"`
	Type         string   `json:"type"`
	Role         string   `json:"role"`
	Model        string   `json:"model"`
	Content      []ContentBlock `json:"content"`
	StopReason   string   `json:"stop_reason,omitempty"`
	StopSequence string   `json:"stop_sequence,omitempty"`
	Usage        Usage    `json:"usage"`
}

// ContentBlock represents content in Anthropic response
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// Usage represents token usage
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// CompleteRequest represents Anthropic Complete API request (legacy)
type CompleteRequest struct {
	Model       string   `json:"model" binding:"required"`
	Prompt      string   `json:"prompt" binding:"required"`
	MaxTokens   int      `json:"max_tokens_to_sample" binding:"required"`
	Temperature *float64 `json:"temperature,omitempty"`
	TopP        *float64 `json:"top_p,omitempty"`
	TopK        *int     `json:"top_k,omitempty"`
	Stream      bool     `json:"stream,omitempty"`
	StopSequences []string `json:"stop_sequences,omitempty"`
}

// CompleteResponse represents Anthropic Complete API response (legacy)
type CompleteResponse struct {
	Completion string `json:"completion"`
	StopReason string `json:"stop_reason,omitempty"`
	Model      string `json:"model"`
}

// ErrorResponse represents Anthropic error response
type ErrorResponse struct {
	Type  string `json:"type"`
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// MessagesHandler handles Anthropic Messages API requests
func (h *Handler) MessagesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req MessagesRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Type: "error",
				Error: struct {
					Type    string `json:"type"`
					Message string `json:"message"`
				}{
					Type:    "invalid_request_error",
					Message: err.Error(),
				},
			})
			return
		}

		// Convert Anthropic request to Bifrost/OpenAI format
		bifrostReq := h.convertToBifrostRequest(&req)

		// Call Bifrost
		resp, err := h.bifrostClient.CreateChatCompletion(c.Request.Context(), bifrostReq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Type: "error",
				Error: struct {
					Type    string `json:"type"`
					Message string `json:"message"`
				}{
					Type:    "api_error",
					Message: err.Error(),
				},
			})
			return
		}

		// Convert Bifrost response to Anthropic format
		anthropicResp := h.convertToAnthropicResponse(resp, req.Model)
		c.JSON(http.StatusOK, anthropicResp)
	}
}

// CompleteHandler handles Anthropic Complete API requests (legacy)
func (h *Handler) CompleteHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CompleteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Type: "error",
				Error: struct {
					Type    string `json:"type"`
					Message string `json:"message"`
				}{
					Type:    "invalid_request_error",
					Message: err.Error(),
				},
			})
			return
		}

		// Convert to Messages format (Anthropic recommends migrating)
		messagesReq := MessagesRequest{
			Model:     req.Model,
			MaxTokens: req.MaxTokens,
			Messages: []Message{
				{Role: "user", Content: req.Prompt},
			},
			Temperature:   req.Temperature,
			TopP:          req.TopP,
			TopK:          req.TopK,
			Stream:        req.Stream,
			StopSequences: req.StopSequences,
		}

		// Convert to Bifrost request
		bifrostReq := h.convertToBifrostRequest(&messagesReq)

		// Call Bifrost
		resp, err := h.bifrostClient.CreateChatCompletion(c.Request.Context(), bifrostReq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Type: "error",
				Error: struct {
					Type    string `json:"type"`
					Message string `json:"message"`
				}{
					Type:    "api_error",
					Message: err.Error(),
				},
			})
			return
		}

		// Convert to legacy Complete response
		completeResp := h.convertToCompleteResponse(resp)
		c.JSON(http.StatusOK, completeResp)
	}
}

// convertToBifrostRequest converts Anthropic request to Bifrost/OpenAI format
func (h *Handler) convertToBifrostRequest(req *MessagesRequest) *bifrost.ChatCompletionRequest {
	// Convert Anthropic messages to OpenAI format
	messages := make([]bifrost.ChatMessage, len(req.Messages))
	for i, msg := range req.Messages {
		// Anthropic uses "user" and "assistant", same as OpenAI
		role := msg.Role
		if role == "human" {
			role = "user"
		}
		messages[i] = bifrost.ChatMessage{
			Role:    role,
			Content: msg.Content,
		}
	}

	// Add system message if present
	if req.System != "" {
		systemMsg := bifrost.ChatMessage{
			Role:    "system",
			Content: req.System,
		}
		messages = append([]bifrost.ChatMessage{systemMsg}, messages...)
	}

	bifrostReq := &bifrost.ChatCompletionRequest{
		Model:    req.Model,
		Messages: messages,
		Stream:   req.Stream,
	}

	if req.MaxTokens > 0 {
		bifrostReq.MaxTokens = req.MaxTokens
	}

	if req.Temperature != nil {
		bifrostReq.Temperature = *req.Temperature
	}

	if req.TopP != nil {
		bifrostReq.TopP = *req.TopP
	}

	return bifrostReq
}

// convertToAnthropicResponse converts Bifrost response to Anthropic format
func (h *Handler) convertToAnthropicResponse(resp *bifrost.ChatCompletionResponse, model string) *MessagesResponse {
	content := []ContentBlock{}

	if len(resp.Choices) > 0 {
		content = append(content, ContentBlock{
			Type: "text",
			Text: resp.Choices[0].Message.Content,
		})
	}

	return &MessagesResponse{
		ID:    resp.ID,
		Type:  "message",
		Role:  "assistant",
		Model: model,
		Content: content,
		StopReason: resp.Choices[0].FinishReason,
		Usage: Usage{
			InputTokens:  resp.Usage.PromptTokens,
			OutputTokens: resp.Usage.CompletionTokens,
		},
	}
}

// convertToCompleteResponse converts Bifrost response to Anthropic Complete format
func (h *Handler) convertToCompleteResponse(resp *bifrost.ChatCompletionResponse) *CompleteResponse {
	completion := ""
	if len(resp.Choices) > 0 {
		completion = resp.Choices[0].Message.Content
	}

	return &CompleteResponse{
		Completion: completion,
		StopReason: resp.Choices[0].FinishReason,
		Model:      resp.Model,
	}
}

// ModelsHandler returns available models in Anthropic format
func (h *Handler) ModelsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		models, err := h.bifrostClient.ListModels(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Type: "error",
				Error: struct {
					Type    string `json:"type"`
					Message string `json:"message"`
				}{
					Type:    "api_error",
					Message: err.Error(),
				},
			})
			return
		}

		// Convert to Anthropic format
		anthropicModels := make([]AnthropicModel, 0, len(models.Data))
		for _, model := range models.Data {
			anthropicModels = append(anthropicModels, AnthropicModel{
				Type:        "model",
				ID:          model.ID,
				DisplayName: model.ID,
			})
		}

		c.JSON(http.StatusOK, ModelsResponse{
			Data: anthropicModels,
		})
	}
}

// AnthropicModel represents a model in Anthropic format
type AnthropicModel struct {
	Type        string `json:"type"`
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

// ModelsResponse represents Anthropic models list response
type ModelsResponse struct {
	Data  []AnthropicModel `json:"data"`
	Type  string           `json:"type"`
}

// AnthropicVersionMiddleware validates Anthropic version header
func AnthropicVersionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Anthropic requires version header, but we'll be lenient
		version := c.GetHeader("anthropic-version")
		if version == "" {
			// Set default version
			c.Request.Header.Set("anthropic-version", "2023-06-01")
		}
		c.Next()
	}
}

// ProxyHandler proxies requests to Bifrost with Anthropic format
func ProxyHandler(bifrostClient *bifrost.Client) gin.HandlerFunc {
	handler := NewHandler(bifrostClient)
	return handler.MessagesHandler()
}
