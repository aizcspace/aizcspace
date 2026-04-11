// Package api provides HTTP handlers for AI Model marketplace operations
package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"gaas-platform/backend/internal/marketplace/models"
	"gaas-platform/backend/internal/marketplace/services"
	"gaas-platform/backend/internal/marketplace/types"
)

// AIModelHandler handles AI model specific operations
type AIModelHandler struct {
	resourceService ResourceService
	searchService   SearchService
}

// NewAIModelHandler creates a new AI model handler
func NewAIModelHandler(resourceService ResourceService, searchService SearchService) *AIModelHandler {
	return &AIModelHandler{
		resourceService: resourceService,
		searchService:   searchService,
	}
}

// AIModelResponse represents AI model with details
type AIModelResponse struct {
	*models.Resource
	ModelDetails *types.AIModelMetadata `json:"model_details,omitempty"`
}

// ListAIModels handles listing AI models
func (h *AIModelHandler) ListAIModels(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	provider := c.Query("provider")
	capability := c.Query("capability")

	filters := services.SearchFilters{
		Type:      models.ResourceTypeAIModel,
		Status:    models.ResourceStatusApproved,
		SortBy:    c.DefaultQuery("sort_by", "created_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}

	// Add provider filter if specified
	if provider != "" {
		filters.Tags = []string{provider}
	}

	result, err := h.resourceService.ListResources(c.Request.Context(), filters, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Filter by capability if specified
	var modelList []*models.Resource
	if capability != "" {
		for _, r := range result.Resources {
			// Parse metadata to check capabilities
			metadata, err := types.AIModelMetadataFromJSON(r.Metadata)
			if err == nil {
				for _, cap := range metadata.Capabilities {
					if cap == capability {
						modelList = append(modelList, r)
						break
					}
				}
			}
		}
	} else {
		modelList = result.Resources
	}

	c.JSON(http.StatusOK, ListResourcesResponse{
		Data:  modelList,
		Total: result.Total,
		Page:  result.Page,
		Size:  result.PageSize,
	})
}

// GetAIModel handles getting a single AI model with details
func (h *AIModelHandler) GetAIModel(c *gin.Context) {
	id := c.Param("id")

	resource, err := h.resourceService.GetResource(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if resource == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "AI model not found"})
		return
	}

	// Verify it's an AI model
	if resource.Type != models.ResourceTypeAIModel {
		c.JSON(http.StatusBadRequest, gin.H{"error": "resource is not an AI model"})
		return
	}

	var modelDetails *types.AIModelMetadata
	metadata, err := types.AIModelMetadataFromJSON(resource.Metadata)
	if err == nil {
		modelDetails = metadata
	}

	c.JSON(http.StatusOK, AIModelResponse{
		Resource:     resource,
		ModelDetails: modelDetails,
	})
}

// GetAIModelStats handles getting AI model statistics
func (h *AIModelHandler) GetAIModelStats(c *gin.Context) {
	// Get total count
	filters := services.SearchFilters{
		Type:   models.ResourceTypeAIModel,
		Status: models.ResourceStatusApproved,
	}

	result, err := h.resourceService.ListResources(c.Request.Context(), filters, 1, 1)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get providers
	providers := []string{"openai", "anthropic", "google", "mistral", "local"}

	c.JSON(http.StatusOK, gin.H{
		"total_models": result.Total,
		"providers":    len(providers),
		"provider_list": providers,
	})
}

// GetAIModelStatsSummary handles getting AI model statistics summary - 修复：添加此方法
func (h *AIModelHandler) GetAIModelStatsSummary(c *gin.Context) {
	// Get total count
	filters := services.SearchFilters{
		Type:   models.ResourceTypeAIModel,
		Status: models.ResourceStatusApproved,
	}

	result, err := h.resourceService.ListResources(c.Request.Context(), filters, 1, 1000)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Calculate statistics
	totalModels := len(result.Resources)
	totalDownloads := int64(0)
	totalViews := int64(0)
	avgRating := 0.0
	providerCount := make(map[string]int)

	for _, r := range result.Resources {
		totalDownloads += r.Downloads
		totalViews += r.Views
		avgRating += r.Rating

		// Parse metadata to get provider
		metadata, err := types.AIModelMetadataFromJSON(r.Metadata)
		if err == nil && metadata.Provider != "" {
			providerCount[string(metadata.Provider)]++
		}
	}

	if totalModels > 0 {
		avgRating = avgRating / float64(totalModels)
	}

	c.JSON(http.StatusOK, gin.H{
		"total_models":    totalModels,
		"total_downloads": totalDownloads,
		"total_views":     totalViews,
		"avg_rating":      avgRating,
		"providers":       providerCount,
		"timestamp":       time.Now().Unix(),
	})
}

// GetProviders handles getting list of AI model providers
func (h *AIModelHandler) GetProviders(c *gin.Context) {
	providers := []gin.H{
		{
			"id":          "openai",
			"name":        "OpenAI",
			"description": "GPT-4, GPT-4o, GPT-3.5 series",
			"icon":        "/icons/providers/openai.svg",
		},
		{
			"id":          "anthropic",
			"name":        "Anthropic",
			"description": "Claude 3.5 Sonnet, Claude 3 Opus, Claude 3 Haiku",
			"icon":        "/icons/providers/anthropic.svg",
		},
		{
			"id":          "google",
			"name":        "Google",
			"description": "Gemini 2.0 Flash, Gemini 1.5 Pro",
			"icon":        "/icons/providers/google.svg",
		},
		{
			"id":          "mistral",
			"name":        "Mistral AI",
			"description": "Mistral Large, Mistral Medium, Mistral Small",
			"icon":        "/icons/providers/mistral.svg",
		},
		{
			"id":          "local",
			"name":        "Local Models",
			"description": "Self-hosted models via Ollama",
			"icon":        "/icons/providers/local.svg",
		},
	}

	c.JSON(http.StatusOK, gin.H{"data": providers})
}

// GetCapabilities handles getting list of AI model capabilities
func (h *AIModelHandler) GetCapabilities(c *gin.Context) {
	capabilities := []gin.H{
		{
			"id":          "chat",
			"name":        "Chat",
			"description": "Text-based conversation",
			"icon":        "message-square",
		},
		{
			"id":          "vision",
			"name":        "Vision",
			"description": "Image understanding and analysis",
			"icon":        "eye",
		},
		{
			"id":          "code",
			"name":        "Code",
			"description": "Code generation and analysis",
			"icon":        "code",
		},
		{
			"id":          "embedding",
			"name":        "Embedding",
			"description": "Text embedding generation",
			"icon":        "vector",
		},
		{
			"id":          "function_calling",
			"name":        "Function Calling",
			"description": "Tool use and function calling",
			"icon":        "function",
		},
		{
			"id":          "json_mode",
			"name":        "JSON Mode",
			"description": "Structured JSON output",
			"icon":        "braces",
		},
	}

	c.JSON(http.StatusOK, gin.H{"data": capabilities})
}

// SearchAIModels handles searching AI models
func (h *AIModelHandler) SearchAIModels(c *gin.Context) {
	query := c.Query("q")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	provider := c.Query("provider")

	filters := services.SearchFilters{
		Type:         models.ResourceTypeAIModel,
		Status:       models.ResourceStatusApproved,
		SortBy:       c.DefaultQuery("sort_by", "relevance"),
		SortOrder:    c.DefaultQuery("sort_order", "desc"),
		UseAIRanking: c.Query("ai_ranking") == "true",
	}

	if provider != "" {
		filters.Tags = []string{provider}
	}

	result, err := h.searchService.Search(c.Request.Context(), query, filters, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ListResourcesResponse{
		Data:  result.Resources,
		Total: result.Total,
		Page:  result.Page,
		Size:  result.PageSize,
	})
}
