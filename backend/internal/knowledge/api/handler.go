// Package api provides HTTP handlers for knowledge base API
package api

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"gaas-platform/backend/internal/knowledge/domain"
	knowledgeworkflow "gaas-platform/backend/internal/knowledge/workflow"
	"gaas-platform/backend/internal/knowledge/service"

	"github.com/gin-gonic/gin"
)

// Handler handles knowledge base API requests
type Handler struct {
	service        service.KnowledgeService
	workflowClient *knowledgeworkflow.Client
}

// NewHandler creates a new knowledge base handler
func NewHandler(service service.KnowledgeService) *Handler {
	return &Handler{
		service:        service,
		workflowClient: knowledgeworkflow.NewClient(),
	}
}

// RegisterRoutes registers knowledge base routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	kb := router.Group("/knowledge-bases")
	{
		kb.POST("", h.CreateKnowledgeBase)
		kb.GET("", h.ListKnowledgeBases)
		kb.GET("/:id", h.GetKnowledgeBase)
		kb.PUT("/:id", h.UpdateKnowledgeBase)
		kb.DELETE("/:id", h.DeleteKnowledgeBase)

		// Documents
		kb.POST("/:id/documents", h.UploadDocument)
		kb.GET("/:id/documents", h.ListDocuments)
	}

	// Document operations (without KB ID)
	docs := router.Group("/documents")
	{
		docs.GET("/:id", h.GetDocument)
		docs.DELETE("/:id", h.DeleteDocument)
	}

	// Search
	router.POST("/search", h.Search)
}

// CreateKnowledgeBaseRequest represents create knowledge base request
type CreateKnowledgeBaseRequest struct {
	Name        string            `json:"name" binding:"required,max=100"`
	Description string            `json:"description" binding:"max=500"`
	ProjectID   *string           `json:"project_id,omitempty"`
	Config      *domain.KBConfig  `json:"config,omitempty"`
}

// CreateKnowledgeBase creates a new knowledge base
func (h *Handler) CreateKnowledgeBase(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "unauthorized",
		})
		return
	}

	var req CreateKnowledgeBaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "invalid request: " + err.Error(),
		})
		return
	}

	svcReq := &service.CreateKBRequest{
		Name:        req.Name,
		Description: req.Description,
		ProjectID:   req.ProjectID,
		Config:      req.Config,
	}

	kb, err := h.service.CreateKnowledgeBase(c.Request.Context(), userID, svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": kb,
	})
}

// GetKnowledgeBase gets a knowledge base by ID
func (h *Handler) GetKnowledgeBase(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "knowledge base ID is required",
		})
		return
	}

	kb, err := h.service.GetKnowledgeBase(c.Request.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": kb,
	})
}

// ListKnowledgeBases lists knowledge bases for current user
func (h *Handler) ListKnowledgeBases(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "unauthorized",
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	kbs, total, err := h.service.ListKnowledgeBases(c.Request.Context(), userID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": kbs,
		"meta": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

// UpdateKnowledgeBaseRequest represents update knowledge base request
type UpdateKnowledgeBaseRequest struct {
	Name        *string           `json:"name,omitempty"`
	Description *string           `json:"description,omitempty"`
	Status      *domain.KBStatus  `json:"status,omitempty"`
	Config      *domain.KBConfig  `json:"config,omitempty"`
}

// UpdateKnowledgeBase updates a knowledge base
func (h *Handler) UpdateKnowledgeBase(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "knowledge base ID is required",
		})
		return
	}

	var req UpdateKnowledgeBaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "invalid request: " + err.Error(),
		})
		return
	}

	svcReq := &service.UpdateKBRequest{
		Name:        req.Name,
		Description: req.Description,
		Status:      req.Status,
		Config:      req.Config,
	}

	kb, err := h.service.UpdateKnowledgeBase(c.Request.Context(), id, svcReq)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": kb,
	})
}

// DeleteKnowledgeBase deletes a knowledge base
func (h *Handler) DeleteKnowledgeBase(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "knowledge base ID is required",
		})
		return
	}

	if err := h.service.DeleteKnowledgeBase(c.Request.Context(), id); err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "knowledge base deleted successfully",
	})
}

// UploadDocument uploads a document to a knowledge base
func (h *Handler) UploadDocument(c *gin.Context) {
	kbID := c.Param("id")
	if kbID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "knowledge base ID is required",
		})
		return
	}

	// Get file from request
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "file is required: " + err.Error(),
		})
		return
	}
	defer file.Close()

	// Read file data
	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "failed to read file: " + err.Error(),
		})
		return
	}

	// Determine document type from filename
	docType := detectDocType(header.Filename)

	// Parse metadata if provided
	var metadata domain.DocMetadata
	if metaStr := c.PostForm("metadata"); metaStr != "" {
		// Simple parsing - in production use proper JSON parsing
		metadata.Tags = []string{}
	}

	req := &service.UploadDocRequest{
		Name:        header.Filename,
		Type:        docType,
		ContentType: header.Header.Get("Content-Type"),
		Size:        header.Size,
		Metadata:    metadata,
	}

	doc, err := h.service.UploadDocument(c.Request.Context(), kbID, req, data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	// Trigger async document processing via workflow service
	go func() {
		userID := getUserID(c)
		task := &knowledgeworkflow.IngestionTask{
			DocumentID:      doc.ID,
			KnowledgeBaseID: kbID,
			StorageKey:      doc.StorageKey,
			Filename:        header.Filename,
			ContentType:     header.Header.Get("Content-Type"),
			UserID:          userID,
		}
		if err := h.workflowClient.SubmitIngestionTask(context.Background(), task); err != nil {
			slog.Error("Failed to submit ingestion task", "error", err, "document_id", doc.ID)
		}
	}()

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data":    doc,
		"message": "Document uploaded successfully, processing queued",
	})
}

// GetDocument gets a document by ID
func (h *Handler) GetDocument(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "document ID is required",
		})
		return
	}

	doc, err := h.service.GetDocument(c.Request.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": doc,
	})
}

// ListDocuments lists documents in a knowledge base
func (h *Handler) ListDocuments(c *gin.Context) {
	kbID := c.Param("id")
	if kbID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "knowledge base ID is required",
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	docs, total, err := h.service.ListDocuments(c.Request.Context(), kbID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": docs,
		"meta": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

// DeleteDocument deletes a document
func (h *Handler) DeleteDocument(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "document ID is required",
		})
		return
	}

	if err := h.service.DeleteDocument(c.Request.Context(), id); err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "document deleted successfully",
	})
}

// SearchRequest represents search request
type SearchRequest struct {
	KnowledgeBaseID string                 `json:"knowledge_base_id" binding:"required"`
	Query           string                 `json:"query" binding:"required,max=1000"`
	TopK            int                    `json:"top_k,omitempty"`
	SimilarityThreshold float64            `json:"similarity_threshold,omitempty"`
	Rerank          bool                   `json:"rerank,omitempty"`
	Filters         map[string]interface{} `json:"filters,omitempty"`
}

// Search performs semantic search
func (h *Handler) Search(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "invalid request: " + err.Error(),
		})
		return
	}

	svcReq := &service.SearchRequest{
		KnowledgeBaseID:     req.KnowledgeBaseID,
		Query:               req.Query,
		TopK:                req.TopK,
		SimilarityThreshold: req.SimilarityThreshold,
		Rerank:              req.Rerank,
		Filters:             req.Filters,
	}

	result, err := h.service.Search(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": result,
	})
}

// Helper functions

func getUserID(c *gin.Context) string {
	// Try to get from header first
	if userID := c.GetHeader("X-User-ID"); userID != "" {
		return userID
	}
	// Try to get from context
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}

func detectDocType(filename string) domain.DocType {
	ext := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(ext, ".pdf"):
		return domain.DocTypePDF
	case strings.HasSuffix(ext, ".doc"), strings.HasSuffix(ext, ".docx"):
		return domain.DocTypeWord
	case strings.HasSuffix(ext, ".md"), strings.HasSuffix(ext, ".markdown"):
		return domain.DocTypeMarkdown
	case strings.HasSuffix(ext, ".txt"):
		return domain.DocTypeText
	case strings.HasSuffix(ext, ".html"), strings.HasSuffix(ext, ".htm"):
		return domain.DocTypeHTML
	case strings.HasSuffix(ext, ".go"), strings.HasSuffix(ext, ".py"), strings.HasSuffix(ext, ".js"), strings.HasSuffix(ext, ".ts"):
		return domain.DocTypeCode
	default:
		return domain.DocTypeText
	}
}

// GetUserID exports getUserID for testing
func (h *Handler) GetUserID(c *gin.Context) string {
	return getUserID(c)
}

// RegisterV2Routes registers v2 API routes for console compatibility
func (h *Handler) RegisterV2Routes(router *gin.RouterGroup) {
	knowledge := router.Group("/knowledge")
	{
		// Namespaces (knowledge bases in v2)
		knowledge.GET("/namespaces", h.ListNamespaces)

		// Documents
		knowledge.GET("/documents/:id", h.GetDocumentV2)
		knowledge.DELETE("/documents/:id", h.DeleteDocumentV2)

		// Search
		knowledge.POST("/search", h.SearchV2)
	}
}

// ListNamespaces returns knowledge bases as namespaces for v2 API
func (h *Handler) ListNamespaces(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "unauthorized",
		})
		return
	}

	// Cast to *knowledgeService to access ListNamespaces method
	type namespaceLister interface {
		ListNamespaces(ctx interface{}, userID string) ([]*struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}, error)
	}

	// Get all knowledge bases and convert to namespaces
	kbs, _, err := h.service.ListKnowledgeBases(c.Request.Context(), userID, 1, 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	namespaces := make([]gin.H, len(kbs))
	for i, kb := range kbs {
		namespaces[i] = gin.H{
			"id":   kb.ID,
			"name": kb.Name,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": namespaces,
	})
}

// GetDocumentV2 gets a document (v2 format)
func (h *Handler) GetDocumentV2(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "document ID is required",
		})
		return
	}

	doc, err := h.service.GetDocument(c.Request.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": doc,
	})
}

// DeleteDocumentV2 deletes a document (v2 format)
func (h *Handler) DeleteDocumentV2(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "document ID is required",
		})
		return
	}

	if err := h.service.DeleteDocument(c.Request.Context(), id); err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "document deleted successfully",
	})
}

// SearchRequestV2 represents v2 search request
type SearchRequestV2 struct {
	KnowledgeBaseID string                 `json:"knowledge_base_id" binding:"required"`
	Query           string                 `json:"query" binding:"required,max=1000"`
	TopK            int                    `json:"top_k,omitempty"`
	SimilarityThreshold float64            `json:"similarity_threshold,omitempty"`
	Rerank          bool                   `json:"rerank,omitempty"`
	Filters         map[string]interface{} `json:"filters,omitempty"`
}

// SearchV2 performs semantic search (v2 format)
func (h *Handler) SearchV2(c *gin.Context) {
	var req SearchRequestV2
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "invalid request: " + err.Error(),
		})
		return
	}

	svcReq := &service.SearchRequest{
		KnowledgeBaseID:     req.KnowledgeBaseID,
		Query:               req.Query,
		TopK:                req.TopK,
		SimilarityThreshold: req.SimilarityThreshold,
		Rerank:              req.Rerank,
		Filters:             req.Filters,
	}

	result, err := h.service.Search(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": result,
	})
}
