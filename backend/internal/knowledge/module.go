// Package knowledge provides module initialization
package knowledge

import (
	"gaas-platform/backend/internal/knowledge/api"
	"gaas-platform/backend/internal/knowledge/repository"
	"gaas-platform/backend/internal/knowledge/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents knowledge base module
type Module struct {
	Handler *api.Handler
}

// NewModule creates a new knowledge base module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate domain models
	db.AutoMigrate(
		// KnowledgeBase and Document models are defined in domain package
		// They will be migrated by the repository layer
	)

	// Create repositories
	kbRepo := repository.NewGormKnowledgeBaseRepository(db)
	docRepo := repository.NewGormDocumentRepository(db)
	chunkRepo := repository.NewGormChunkRepository(db)

	// Create vector store (using memory for development, can be replaced with Weaviate/Qdrant)
	vectorStore := repository.NewMemoryVectorStore()

	// Create file store (using memory for development, can be replaced with MinIO)
	fileStore := repository.NewMemoryFileStore()

	// Create embedding service (LiteLLM BGE-M3)
	embeddingService := service.NewLiteLLMEmbeddingService()

	// Create LLM provider (Bifrost)
	llmProvider := service.NewBifrostLLMProvider()

	// Create RAG service
	_ = service.NewRAGService(kbRepo, docRepo, chunkRepo, vectorStore, embeddingService, llmProvider)

	// Create service
	knowledgeService := service.NewKnowledgeService(kbRepo, docRepo, chunkRepo, fileStore, vectorStore, embeddingService)

	// Create handler
	handler := api.NewHandler(knowledgeService)

	return &Module{
		Handler: handler,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
}
