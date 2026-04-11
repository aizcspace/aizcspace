// Package api provides HTTP handlers for RAG API
package api

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/rag/service"
	"gaas-platform/backend/internal/rag/types"

	"github.com/gin-gonic/gin"
)

// Handler handles RAG API requests
type Handler struct {
	service service.RAGService
}

// NewHandler creates a new RAG handler
func NewHandler(service service.RAGService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers RAG routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// Document routes
	docs := router.Group("/rag/documents")
	{
		docs.POST("", h.IngestDocument)
		docs.GET("", h.ListDocuments)
		docs.GET("/:id", h.GetDocument)
		docs.DELETE("/:id", h.DeleteDocument)
	}

	// Search routes
	search := router.Group("/rag")
	{
		search.POST("/search", h.Search)
		search.POST("/generate", h.Generate)
		search.GET("/stats", h.GetStats)
	}
}

// IngestDocumentRequest represents document ingestion request
type IngestDocumentRequest struct {
	KnowledgeBaseID string                 `json:"knowledge_base_id" binding:"required"`
	Title           string                 `json:"title" binding:"required"`
	Content         string                 `json:"content,omitempty"`
	Source          string                 `json:"source,omitempty"`
	DocType         string                 `json:"doc_type"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
}

// IngestDocument ingests a document
func (h *Handler) IngestDocument(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req IngestDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &types.IngestRequest{
		KnowledgeBaseID: req.KnowledgeBaseID,
		Title:           req.Title,
		Content:         req.Content,
		Source:          req.Source,
		DocType:         req.DocType,
		Metadata:        req.Metadata,
	}

	doc, err := h.service.IngestDocument(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": doc})
}

// GetDocument gets a document by ID
func (h *Handler) GetDocument(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "document ID is required"})
		return
	}

	doc, err := h.service.GetDocument(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	if doc == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "document not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": doc})
}

// ListDocuments lists documents
func (h *Handler) ListDocuments(c *gin.Context) {
	kbID := c.Query("knowledge_base_id")
	if kbID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "knowledge_base_id is required"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	docs, total, err := h.service.ListDocuments(c.Request.Context(), kbID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": docs,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// DeleteDocument deletes a document
func (h *Handler) DeleteDocument(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "document ID is required"})
		return
	}

	if err := h.service.DeleteDocument(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "document deleted"})
}

// SearchRequest represents search request
type SearchRequest struct {
	KnowledgeBaseID     string                 `json:"knowledge_base_id" binding:"required"`
	Query               string                 `json:"query" binding:"required"`
	TopK                int                    `json:"top_k"`
	SimilarityThreshold float64                `json:"similarity_threshold"`
	Rerank              bool                   `json:"rerank"`
	Filters             map[string]interface{} `json:"filters,omitempty"`
}

// Search performs semantic search
func (h *Handler) Search(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if req.TopK == 0 {
		req.TopK = 10
	}

	svcReq := &types.SearchRequest{
		KnowledgeBaseID:     req.KnowledgeBaseID,
		Query:               req.Query,
		TopK:                req.TopK,
		SimilarityThreshold: req.SimilarityThreshold,
		Rerank:              req.Rerank,
		Filters:             req.Filters,
	}

	result, err := h.service.Search(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

// GenerateRequest represents generation request
type GenerateRequest struct {
	KnowledgeBaseID string  `json:"knowledge_base_id" binding:"required"`
	Query           string  `json:"query" binding:"required"`
	Model           string  `json:"model"`
	SystemPrompt    string  `json:"system_prompt,omitempty"`
	Temperature     float64 `json:"temperature"`
	MaxTokens       int     `json:"max_tokens"`
	TopK            int     `json:"top_k"`
}

// Generate generates answer with RAG
func (h *Handler) Generate(c *gin.Context) {
	var req GenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if req.TopK == 0 {
		req.TopK = 5
	}
	if req.Temperature == 0 {
		req.Temperature = 0.7
	}
	if req.MaxTokens == 0 {
		req.MaxTokens = 1000
	}

	svcReq := &types.GenerateRequest{
		KnowledgeBaseID: req.KnowledgeBaseID,
		Query:           req.Query,
		Model:           req.Model,
		SystemPrompt:    req.SystemPrompt,
		Temperature:     req.Temperature,
		MaxTokens:       req.MaxTokens,
		TopK:            req.TopK,
	}

	result, err := h.service.Generate(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

// GetStatsRequest represents stats request
type GetStatsRequest struct {
	KnowledgeBaseID string `form:"knowledge_base_id" binding:"required"`
}

// GetStats returns RAG statistics
func (h *Handler) GetStats(c *gin.Context) {
	var req GetStatsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	stats, err := h.service.GetStats(c.Request.Context(), req.KnowledgeBaseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": stats})
}

// Helper functions
func getUserID(c *gin.Context) string {
	if userID := c.GetHeader("X-User-ID"); userID != "" {
		return userID
	}
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}

