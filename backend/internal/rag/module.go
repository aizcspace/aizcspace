// Package rag provides module initialization
package rag

import (
	"gaas-platform/backend/internal/rag/api"
	"gaas-platform/backend/internal/rag/generation"
	"gaas-platform/backend/internal/rag/pipeline"
	"gaas-platform/backend/internal/rag/repository"
	"gaas-platform/backend/internal/rag/service"
	"gaas-platform/backend/internal/rag/types"
	"log/slog"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents RAG module
type Module struct {
	Handler *api.Handler
	Service service.RAGService
}

// NewModule creates a new RAG module
func NewModule(db *gorm.DB) (*Module, error) {
	// Auto-migrate types
	if err := db.AutoMigrate(
		&types.Document{},
		&types.Chunk{},
	); err != nil {
		return nil, err
	}

	// Create repository
	repo := repository.NewGormRAGRepository(db)

	// Create LLM provider (simple provider for now, can be replaced with real implementation)
	llmProvider := generation.NewSimpleLLMProvider()

	// Create service
	svc, err := service.NewRAGService(repo, llmProvider, slog.Default())
	if err != nil {
		return nil, err
	}

	// Create handler
	handler := api.NewHandler(svc)

	return &Module{
		Handler: handler,
		Service: svc,
	}, nil
}

// NewModuleWithConfig creates a new RAG module with custom configuration
func NewModuleWithConfig(db *gorm.DB, llmProvider generation.LLMProvider, config *pipeline.PipelineConfig) (*Module, error) {
	// Auto-migrate types
	if err := db.AutoMigrate(
		&types.Document{},
		&types.Chunk{},
	); err != nil {
		return nil, err
	}

	// Create repository
	repo := repository.NewGormRAGRepository(db)

	// Create service with config
	svc, err := service.NewRAGServiceWithConfig(repo, llmProvider, config, slog.Default())
	if err != nil {
		return nil, err
	}

	// Create handler
	handler := api.NewHandler(svc)

	return &Module{
		Handler: handler,
		Service: svc,
	}, nil
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	if m.Handler != nil {
		m.Handler.RegisterRoutes(router)
	}
}

// Close closes the module and releases resources
func (m *Module) Close() error {
	if svc, ok := m.Service.(interface{ Close() error }); ok {
		return svc.Close()
	}
	return nil
}
