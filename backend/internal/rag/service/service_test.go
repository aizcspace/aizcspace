// Package service_test provides tests for RAG service
package service_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"gaas-platform/backend/internal/rag/generation"
	"gaas-platform/backend/internal/rag/pipeline"
	"gaas-platform/backend/internal/rag/repository"
	"gaas-platform/backend/internal/rag/service"
	"gaas-platform/backend/internal/rag/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// MockLLMProvider is a mock LLM provider for testing
type MockLLMProvider struct {
	mock.Mock
}

func (m *MockLLMProvider) Complete(ctx context.Context, messages []generation.Message, config *generation.GenerationConfig) (*generation.CompletionResponse, error) {
	args := m.Called(ctx, messages, config)
	if resp, ok := args.Get(0).(*generation.CompletionResponse); ok {
		return resp, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockLLMProvider) CompleteStream(ctx context.Context, messages []generation.Message, config *generation.GenerationConfig) (<-chan generation.StreamChunk, error) {
	args := m.Called(ctx, messages, config)
	if ch, ok := args.Get(0).(<-chan generation.StreamChunk); ok {
		return ch, args.Error(1)
	}
	return nil, args.Error(1)
}

// mockEmbedder is a mock embedding provider for testing
type mockEmbedder struct {
	dimensions int
}

func (m *mockEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	dim := m.dimensions
	if dim == 0 {
		dim = 3
	}
	vec := make([]float32, dim)
	for i := range vec {
		vec[i] = 0.1
	}
	return vec, nil
}

func (m *mockEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	dim := m.dimensions
	if dim == 0 {
		dim = 3
	}
	results := make([][]float32, len(texts))
	for i := range texts {
		vec := make([]float32, dim)
		for j := range vec {
			vec[j] = 0.1
		}
		results[i] = vec
	}
	return results, nil
}

func (m *mockEmbedder) Dimensions() int {
	if m.dimensions == 0 {
		return 3
	}
	return m.dimensions
}

func (m *mockEmbedder) Model() string {
	return "mock-embedding"
}

func newTestPipelineConfig() *pipeline.PipelineConfig {
	cfg := pipeline.DefaultPipelineConfig()
	cfg.Embedder = &mockEmbedder{dimensions: cfg.EmbedderConfig.Dimensions}
	return cfg
}

// setupTestDB creates a test database
func setupTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared&_busy_timeout=5000&_journal_mode=WAL", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	// Auto-migrate
	err = db.AutoMigrate(&types.Document{}, &types.Chunk{})
	if err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Limit to single connection to avoid SQLite locking with concurrent writes
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get sql db: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)

	return db
}

func TestRAGService_IngestDocument(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormRAGRepository(db)
	llmProvider := generation.NewSimpleLLMProvider()

	svc, err := service.NewRAGServiceWithConfig(repo, llmProvider, newTestPipelineConfig(), nil)
	assert.NoError(t, err)

	ctx := context.Background()

	t.Run("ingest simple document", func(t *testing.T) {
		req := &types.IngestRequest{
			KnowledgeBaseID: "kb-001",
			Title:           "Test Document",
			Content:         "This is a test document for RAG ingestion.",
			Source:          "test.txt",
			DocType:         "txt",
		}

		doc, err := svc.IngestDocument(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, doc)
		assert.Equal(t, req.Title, doc.Title)
		assert.Equal(t, req.Content, doc.Content)
		assert.Equal(t, "kb-001", doc.KnowledgeBaseID)
		assert.Equal(t, "processing", doc.Status)
	})

	t.Run("ingest document with metadata", func(t *testing.T) {
		req := &types.IngestRequest{
			KnowledgeBaseID: "kb-001",
			Title:           "API Documentation",
			Content:         "API documentation for authentication endpoints.",
			Source:          "api.md",
			DocType:         "md",
			Metadata: map[string]interface{}{
				"category": "api",
				"version":  "v2.0",
			},
		}

		doc, err := svc.IngestDocument(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, doc)
		assert.Equal(t, "api", doc.Metadata["category"])
	})
}

func TestRAGService_GetDocument(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormRAGRepository(db)
	llmProvider := generation.NewSimpleLLMProvider()

	svc, err := service.NewRAGServiceWithConfig(repo, llmProvider, newTestPipelineConfig(), nil)
	assert.NoError(t, err)

	ctx := context.Background()

	// Create test document
	testDoc := &types.Document{
		ID:              "doc-001",
		KnowledgeBaseID: "kb-001",
		Title:           "Test Document",
		Content:         "Test content",
		Status:          "completed",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	err = repo.CreateDocument(ctx, testDoc)
	assert.NoError(t, err)

	t.Run("get existing document", func(t *testing.T) {
		doc, err := svc.GetDocument(ctx, "doc-001")
		assert.NoError(t, err)
		assert.NotNil(t, doc)
		assert.Equal(t, "Test Document", doc.Title)
	})

	t.Run("get non-existent document", func(t *testing.T) {
		doc, err := svc.GetDocument(ctx, "non-existent")
		assert.NoError(t, err)
		assert.Nil(t, doc)
	})
}

func TestRAGService_ListDocuments(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormRAGRepository(db)
	llmProvider := generation.NewSimpleLLMProvider()

	svc, err := service.NewRAGServiceWithConfig(repo, llmProvider, newTestPipelineConfig(), nil)
	assert.NoError(t, err)

	ctx := context.Background()

	// Create test documents
	for i := 0; i < 5; i++ {
		doc := &types.Document{
			ID:              fmt.Sprintf("doc-%d", i),
			KnowledgeBaseID: "kb-001",
			Title:           fmt.Sprintf("Document %d", i),
			Content:         "Content",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		err := repo.CreateDocument(ctx, doc)
		assert.NoError(t, err)
	}

	t.Run("list documents with pagination", func(t *testing.T) {
		docs, total, err := svc.ListDocuments(ctx, "kb-001", 1, 2)
		assert.NoError(t, err)
		assert.Equal(t, 5, int(total))
		assert.Equal(t, 2, len(docs))
	})

	t.Run("list documents with different page", func(t *testing.T) {
		docs, total, err := svc.ListDocuments(ctx, "kb-001", 2, 2)
		assert.NoError(t, err)
		assert.Equal(t, 5, int(total))
		assert.Equal(t, 2, len(docs))
	})
}

func TestRAGService_DeleteDocument(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormRAGRepository(db)
	llmProvider := generation.NewSimpleLLMProvider()

	svc, err := service.NewRAGServiceWithConfig(repo, llmProvider, newTestPipelineConfig(), nil)
	assert.NoError(t, err)

	ctx := context.Background()

	// Create test document
	testDoc := &types.Document{
		ID:              "doc-delete",
		KnowledgeBaseID: "kb-001",
		Title:           "To Delete",
		Content:         "Content",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	err = repo.CreateDocument(ctx, testDoc)
	assert.NoError(t, err)

	t.Run("delete existing document", func(t *testing.T) {
		err := svc.DeleteDocument(ctx, "doc-delete")
		assert.NoError(t, err)

		// Verify deletion
		doc, err := svc.GetDocument(ctx, "doc-delete")
		assert.NoError(t, err)
		assert.Nil(t, doc)
	})

	t.Run("delete non-existent document", func(t *testing.T) {
		err := svc.DeleteDocument(ctx, "non-existent")
		assert.NoError(t, err)
	})
}

func TestRAGService_Search(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormRAGRepository(db)
	llmProvider := generation.NewSimpleLLMProvider()

	svc, err := service.NewRAGServiceWithConfig(repo, llmProvider, newTestPipelineConfig(), nil)
	assert.NoError(t, err)

	ctx := context.Background()

	// Create test document and chunks
	testDoc := &types.Document{
		ID:              "doc-search",
		KnowledgeBaseID: "kb-001",
		Title:           "Search Test",
		Content:         "This is content about artificial intelligence and machine learning.",
		Status:          "completed",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	err = repo.CreateDocument(ctx, testDoc)
	assert.NoError(t, err)

	chunk := &types.Chunk{
		ID:              "chunk-001",
		DocumentID:      "doc-search",
		KnowledgeBaseID: "kb-001",
		Content:         "artificial intelligence and machine learning",
		Position:        0,
		CreatedAt:       time.Now(),
	}
	err = repo.CreateChunk(ctx, chunk)
	assert.NoError(t, err)

	t.Run("search with query", func(t *testing.T) {
		req := &types.SearchRequest{
			KnowledgeBaseID: "kb-001",
			Query:           "artificial intelligence",
			TopK:            5,
		}

		result, err := svc.Search(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "artificial intelligence", result.Query)
	})

	t.Run("search with filters", func(t *testing.T) {
		req := &types.SearchRequest{
			KnowledgeBaseID: "kb-001",
			Query:           "machine learning",
			TopK:            5,
			Filters: map[string]interface{}{
				"category": "ai",
			},
		}

		result, err := svc.Search(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})
}

func TestRAGService_Generate(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormRAGRepository(db)

	// Create mock LLM provider
	mockLLM := new(MockLLMProvider)
	mockLLM.On("Complete", mock.Anything, mock.Anything, mock.Anything).Return(&generation.CompletionResponse{
		Content:          "This is the generated answer.",
		PromptTokens:     100,
		CompletionTokens: 50,
		TotalTokens:      150,
	}, nil)

	svc, err := service.NewRAGServiceWithConfig(repo, mockLLM, newTestPipelineConfig(), nil)
	assert.NoError(t, err)

	ctx := context.Background()

	// Create test document
	testDoc := &types.Document{
		ID:              "doc-generate",
		KnowledgeBaseID: "kb-001",
		Title:           "AI Overview",
		Content:         "Artificial Intelligence is transforming the world.",
		Status:          "completed",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	err = repo.CreateDocument(ctx, testDoc)
	assert.NoError(t, err)

	chunk := &types.Chunk{
		ID:              "chunk-generate",
		DocumentID:      "doc-generate",
		KnowledgeBaseID: "kb-001",
		Content:         "Artificial Intelligence is transforming the world.",
		Position:        0,
		CreatedAt:       time.Now(),
	}
	err = repo.CreateChunk(ctx, chunk)
	assert.NoError(t, err)

	t.Run("generate with RAG", func(t *testing.T) {
		req := &types.GenerateRequest{
			KnowledgeBaseID: "kb-001",
			Query:           "What is AI?",
			Model:           "gpt-4",
			Temperature:     0.7,
			MaxTokens:       500,
			TopK:            3,
		}

		resp, err := svc.Generate(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "This is the generated answer.", resp.Answer)
		assert.Equal(t, 150, resp.Usage.TotalTokens)
		mockLLM.AssertExpectations(t)
	})
}

func TestRAGService_GetStats(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormRAGRepository(db)
	llmProvider := generation.NewSimpleLLMProvider()

	svc, err := service.NewRAGServiceWithConfig(repo, llmProvider, newTestPipelineConfig(), nil)
	assert.NoError(t, err)

	ctx := context.Background()

	// Create test documents
	for i := 0; i < 3; i++ {
		doc := &types.Document{
			ID:              fmt.Sprintf("doc-stats-%d", i),
			KnowledgeBaseID: "kb-stats",
			Title:           fmt.Sprintf("Doc %d", i),
			Content:         "Content",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		err := repo.CreateDocument(ctx, doc)
		assert.NoError(t, err)
	}

	t.Run("get stats for knowledge base", func(t *testing.T) {
		stats, err := svc.GetStats(ctx, "kb-stats")
		assert.NoError(t, err)
		assert.NotNil(t, stats)
		assert.Equal(t, 3, int(stats.TotalDocuments))
		assert.Equal(t, "kb-stats", stats.KnowledgeBaseID)
	})
}

func TestRAGService_ConcurrentOperations(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewGormRAGRepository(db)
	llmProvider := generation.NewSimpleLLMProvider()

	svc, err := service.NewRAGServiceWithConfig(repo, llmProvider, newTestPipelineConfig(), nil)
	assert.NoError(t, err)

	ctx := context.Background()

	t.Run("concurrent document ingestion", func(t *testing.T) {
		var wg sync.WaitGroup
		errors := make(chan error, 10)

		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()

				req := &types.IngestRequest{
					KnowledgeBaseID: "kb-concurrent",
					Title:           fmt.Sprintf("Doc %d", idx),
					Content:         fmt.Sprintf("Content %d", idx),
				}

				_, err := svc.IngestDocument(ctx, req)
				if err != nil {
					errors <- err
				}
			}(i)
		}

		wg.Wait()
		close(errors)

		errCount := 0
		for err := range errors {
			if err != nil {
				errCount++
			}
		}

		assert.Equal(t, 0, errCount)

		// Verify all documents were created
		docs, total, err := svc.ListDocuments(ctx, "kb-concurrent", 1, 100)
		assert.NoError(t, err)
		assert.Equal(t, 10, int(total))
		assert.Equal(t, 10, len(docs))
	})
}

// Benchmark tests

func BenchmarkIngestDocument(b *testing.B) {
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", b.Name())
	db, _ := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	db.AutoMigrate(&types.Document{}, &types.Chunk{})

	repo := repository.NewGormRAGRepository(db)
	llmProvider := generation.NewSimpleLLMProvider()
	svc, _ := service.NewRAGServiceWithConfig(repo, llmProvider, newTestPipelineConfig(), nil)

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := &types.IngestRequest{
			KnowledgeBaseID: "kb-bench",
			Title:           fmt.Sprintf("Doc %d", i),
			Content:         "This is benchmark content for RAG ingestion testing.",
		}
		svc.IngestDocument(ctx, req)
	}
}

func BenchmarkSearch(b *testing.B) {
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", b.Name())
	db, _ := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	db.AutoMigrate(&types.Document{}, &types.Chunk{})

	repo := repository.NewGormRAGRepository(db)
	llmProvider := generation.NewSimpleLLMProvider()
	svc, _ := service.NewRAGServiceWithConfig(repo, llmProvider, newTestPipelineConfig(), nil)

	ctx := context.Background()

	// Setup test data
	for i := 0; i < 100; i++ {
		doc := &types.Document{
			ID:              fmt.Sprintf("doc-%d", i),
			KnowledgeBaseID: "kb-search",
			Title:           fmt.Sprintf("Doc %d", i),
			Content:         "Searchable content about artificial intelligence.",
			CreatedAt:       time.Now(),
		}
		repo.CreateDocument(ctx, doc)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := &types.SearchRequest{
			KnowledgeBaseID: "kb-search",
			Query:           "artificial intelligence",
			TopK:            10,
		}
		svc.Search(ctx, req)
	}
}
