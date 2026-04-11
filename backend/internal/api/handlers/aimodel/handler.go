// Package aimodel provides HTTP handlers for AI model marketplace
package aimodel

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/gateway/bifrost"
)

// Handler handles AI model marketplace HTTP requests
type Handler struct {
	bifrostClient *bifrost.Client
}

// NewHandler creates a new AI model handler
func NewHandler(bifrostClient *bifrost.Client) *Handler {
	return &Handler{
		bifrostClient: bifrostClient,
	}
}

// AIModelResponse represents an AI model in the response
type AIModelResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Provider    string  `json:"provider"`
	Description string  `json:"description"`
	ContextLen  int     `json:"context_length"`
	Pricing     Pricing `json:"pricing"`
	Capabilities []string `json:"capabilities"`
}

// Pricing represents model pricing
type Pricing struct {
	InputPrice  float64 `json:"input_price_per_1k"`
	OutputPrice float64 `json:"output_price_per_1k"`
}

// ListModelsResponse represents the list models response
type ListModelsResponse struct {
	Models []AIModelResponse `json:"models"`
	Total  int               `json:"total"`
}

// ListModels godoc
// @Summary List available AI models
// @Description Get a list of all available AI models from Bifrost gateway
// @Tags ai-models
// @Produce json
// @Security Bearer
// @Success 200 {object} ListModelsResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ai-models [get]
func (h *Handler) ListModels(c *gin.Context) {
	// Get models from Bifrost
	modelsResp, err := h.bifrostClient.ListModels(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to fetch models",
			"details": err.Error(),
		})
		return
	}

	// Transform to response format
	models := make([]AIModelResponse, 0, len(modelsResp.Data))
	for _, model := range modelsResp.Data {
		models = append(models, transformModel(model))
	}

	c.JSON(http.StatusOK, ListModelsResponse{
		Models: models,
		Total:  len(models),
	})
}

// GetModel godoc
// @Summary Get AI model details
// @Description Get details of a specific AI model
// @Tags ai-models
// @Produce json
// @Security Bearer
// @Param id path string true "Model ID"
// @Success 200 {object} AIModelResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/ai-models/{id} [get]
func (h *Handler) GetModel(c *gin.Context) {
	modelID := c.Param("id")

	// Get all models and find the specific one
	modelsResp, err := h.bifrostClient.ListModels(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to fetch models",
			"details": err.Error(),
		})
		return
	}

	// Find the model
	for _, model := range modelsResp.Data {
		if model.ID == modelID {
			c.JSON(http.StatusOK, transformModel(model))
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "model not found"})
}

// ChatCompletionRequest represents a chat completion request
type ChatCompletionRequest struct {
	Model    string `json:"model" binding:"required"`
	Message  string `json:"message" binding:"required"`
	Stream   bool   `json:"stream,omitempty"`
}

// ChatCompletionResponse represents a chat completion response
type ChatCompletionResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Content string `json:"content"`
	Usage   Usage  `json:"usage"`
}

// Usage represents token usage
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatCompletion godoc
// @Summary Create chat completion
// @Description Send a message to an AI model and get a response
// @Tags ai-models
// @Accept json
// @Produce json
// @Security Bearer
// @Param body body ChatCompletionRequest true "Chat completion request"
// @Success 200 {object} ChatCompletionResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/ai-models/chat [post]
func (h *Handler) ChatCompletion(c *gin.Context) {
	var req ChatCompletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("user_id")

	// Create Bifrost request
	bifrostReq := &bifrost.ChatCompletionRequest{
		Model: req.Model,
		Messages: []bifrost.ChatMessage{
			{Role: "user", Content: req.Message},
		},
		Stream: req.Stream,
	}

	// Add GAAS context for billing
	if userID != nil {
		bifrostReq.GAASContext = &bifrost.GAASContext{
			UserID: userID.(string),
		}
	}

	// Call Bifrost
	resp, err := h.bifrostClient.CreateChatCompletion(c.Request.Context(), bifrostReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to create chat completion",
			"details": err.Error(),
		})
		return
	}

	// Build response
	content := ""
	if len(resp.Choices) > 0 {
		content = resp.Choices[0].Message.Content
	}

	c.JSON(http.StatusOK, ChatCompletionResponse{
		ID:      resp.ID,
		Model:   resp.Model,
		Content: content,
		Usage: Usage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
	})
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

// transformModel transforms a Bifrost model to AIModelResponse
func transformModel(model bifrost.Model) AIModelResponse {
	return AIModelResponse{
		ID:          model.ID,
		Name:        getModelName(model.ID),
		Provider:    model.OwnedBy,
		Description: getModelDescription(model.ID),
		ContextLen:  0, // Would come from Bifrost model parameters
		Pricing:     getModelPricing(model.ID),
		Capabilities: getModelCapabilities(model.ID),
	}
}

// getModelName returns a human-readable name for a model
func getModelName(modelID string) string {
	names := map[string]string{
		"gpt-4":               "GPT-4",
		"gpt-4-turbo":         "GPT-4 Turbo",
		"gpt-4o":              "GPT-4o",
		"gpt-4o-mini":         "GPT-4o Mini",
		"gpt-3.5-turbo":       "GPT-3.5 Turbo",
		"claude-3-opus":       "Claude 3 Opus",
		"claude-3-sonnet":     "Claude 3 Sonnet",
		"claude-3-haiku":      "Claude 3 Haiku",
		"claude-3-5-sonnet":   "Claude 3.5 Sonnet",
		"gemini-1.5-pro":      "Gemini 1.5 Pro",
		"gemini-1.5-flash":    "Gemini 1.5 Flash",
		"gemini-2.0-flash":    "Gemini 2.0 Flash",
	}

	if name, ok := names[modelID]; ok {
		return name
	}
	return modelID
}

// getModelDescription returns a description for a model
func getModelDescription(modelID string) string {
	descriptions := map[string]string{
		"gpt-4":             "Most capable GPT-4 model for complex tasks",
		"gpt-4-turbo":       "Improved GPT-4 with better cost-performance",
		"gpt-4o":            "Latest GPT-4o with vision capabilities",
		"gpt-4o-mini":       "Fast and affordable for simple tasks",
		"gpt-3.5-turbo":     "Fast and efficient for most tasks",
		"claude-3-opus":     "Most powerful Claude model for complex tasks",
		"claude-3-sonnet":   "Balanced performance and speed",
		"claude-3-haiku":    "Fastest Claude model for simple tasks",
		"claude-3-5-sonnet": "Latest Claude with improved reasoning",
		"gemini-1.5-pro":    "Google's most capable model",
		"gemini-1.5-flash":  "Fast and efficient Gemini model",
		"gemini-2.0-flash":  "Latest Gemini with enhanced capabilities",
	}

	if desc, ok := descriptions[modelID]; ok {
		return desc
	}
	return "AI model powered by " + modelID
}

// getModelPricing returns pricing for a model
func getModelPricing(modelID string) Pricing {
	pricing := map[string]Pricing{
		"gpt-4":             {InputPrice: 0.03, OutputPrice: 0.06},
		"gpt-4-turbo":       {InputPrice: 0.01, OutputPrice: 0.03},
		"gpt-4o":            {InputPrice: 0.0025, OutputPrice: 0.01},
		"gpt-4o-mini":       {InputPrice: 0.00015, OutputPrice: 0.0006},
		"gpt-3.5-turbo":     {InputPrice: 0.0005, OutputPrice: 0.0015},
		"claude-3-opus":     {InputPrice: 0.015, OutputPrice: 0.075},
		"claude-3-sonnet":   {InputPrice: 0.003, OutputPrice: 0.015},
		"claude-3-haiku":    {InputPrice: 0.00025, OutputPrice: 0.00125},
		"claude-3-5-sonnet": {InputPrice: 0.003, OutputPrice: 0.015},
		"gemini-1.5-pro":    {InputPrice: 0.00125, OutputPrice: 0.005},
		"gemini-1.5-flash":  {InputPrice: 0.0001, OutputPrice: 0.0004},
		"gemini-2.0-flash":  {InputPrice: 0.0001, OutputPrice: 0.0004},
	}

	if p, ok := pricing[modelID]; ok {
		return p
	}
	return Pricing{InputPrice: 0.001, OutputPrice: 0.002}
}

// getModelCapabilities returns capabilities for a model
func getModelCapabilities(modelID string) []string {
	// Check if model supports vision
	visionModels := map[string]bool{
		"gpt-4o":          true,
		"gpt-4o-mini":     true,
		"gpt-4-turbo":     true,
		"claude-3-opus":   true,
		"claude-3-sonnet": true,
		"claude-3-haiku":  true,
	}

	capabilities := []string{"text-generation"}
	if visionModels[modelID] {
		capabilities = append(capabilities, "vision")
	}

	return capabilities
}
