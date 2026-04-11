// Package domain provides repository interfaces for knowledge base
package domain

import (
	"context"
)

// KnowledgeBaseRepository defines knowledge base repository interface
type KnowledgeBaseRepository interface {
	// Create creates a new knowledge base
	Create(ctx context.Context, kb *KnowledgeBase) error

	// GetByID gets knowledge base by ID
	GetByID(ctx context.Context, id string) (*KnowledgeBase, error)

	// GetByUserID gets knowledge bases by user ID with pagination
	GetByUserID(ctx context.Context, userID string, page, limit int) ([]*KnowledgeBase, int64, error)

	// GetByProjectID gets knowledge bases by project ID
	GetByProjectID(ctx context.Context, projectID string) ([]*KnowledgeBase, error)

	// Update updates knowledge base
	Update(ctx context.Context, kb *KnowledgeBase) error

	// UpdateStats updates knowledge base statistics
	UpdateStats(ctx context.Context, id string, stats KBStats) error

	// Delete deletes knowledge base (soft delete)
	Delete(ctx context.Context, id string) error

	// List lists all knowledge bases with filters
	List(ctx context.Context, filter KBFilter) ([]*KnowledgeBase, int64, error)
}

// DocumentRepository defines document repository interface
type DocumentRepository interface {
	// Create creates a new document
	Create(ctx context.Context, doc *Document) error

	// GetByID gets document by ID
	GetByID(ctx context.Context, id string) (*Document, error)

	// GetByKnowledgeBaseID gets documents by knowledge base ID
	GetByKnowledgeBaseID(ctx context.Context, kbID string, page, limit int) ([]*Document, int64, error)

	// Update updates document
	Update(ctx context.Context, doc *Document) error

	// UpdateStatus updates document status
	UpdateStatus(ctx context.Context, id string, status DocStatus, errorMsg string) error

	// Delete deletes document (soft delete)
	Delete(ctx context.Context, id string) error

	// DeleteByKnowledgeBaseID deletes all documents in a knowledge base
	DeleteByKnowledgeBaseID(ctx context.Context, kbID string) error
}

// ChunkRepository defines chunk repository interface
type ChunkRepository interface {
	// Create creates a new chunk
	Create(ctx context.Context, chunk *Chunk) error

	// CreateBatch creates multiple chunks
	CreateBatch(ctx context.Context, chunks []*Chunk) error

	// GetByDocumentID gets chunks by document ID
	GetByDocumentID(ctx context.Context, docID string) ([]*Chunk, error)

	// DeleteByDocumentID deletes all chunks of a document
	DeleteByDocumentID(ctx context.Context, docID string) error

	// DeleteByKnowledgeBaseID deletes all chunks in a knowledge base
	DeleteByKnowledgeBaseID(ctx context.Context, kbID string) error
}

// KBFilter represents knowledge base filter
type KBFilter struct {
	UserID    string
	ProjectID *string
	Status    *KBStatus
	Keyword   string
	Page      int
	Limit     int
}

// VectorStore defines vector database operations interface
type VectorStore interface {
	// CreateCollection creates a vector collection for knowledge base
	CreateCollection(ctx context.Context, kbID string, dimension int) error

	// DeleteCollection deletes a vector collection
	DeleteCollection(ctx context.Context, kbID string) error

	// Upsert vectors into collection
	Upsert(ctx context.Context, kbID string, vectors []*Vector) error

	// Search performs vector similarity search
	Search(ctx context.Context, kbID string, queryVector []float32, topK int, threshold float64) ([]*VectorSearchResult, error)

	// DeleteDocument deletes all vectors of a document
	DeleteDocument(ctx context.Context, kbID string, docID string) error
}

// Vector represents a vector record
type Vector struct {
	ID      string    `json:"id"`
	DocID   string    `json:"doc_id"`
	ChunkID string    `json:"chunk_id"`
	Vector  []float32 `json:"vector"`
	Content string    `json:"content"`
	Metadata map[string]interface{} `json:"metadata"`
}

// VectorSearchResult represents vector search result
type VectorSearchResult struct {
	ChunkID  string  `json:"chunk_id"`
	DocID    string  `json:"doc_id"`
	Content  string  `json:"content"`
	Score    float64 `json:"score"`
	Metadata map[string]interface{} `json:"metadata"`
}

// FileStore defines file storage operations interface
type FileStore interface {
	// Upload uploads a file to storage
	Upload(ctx context.Context, key string, data []byte, contentType string) error

	// Download downloads a file from storage
	Download(ctx context.Context, key string) ([]byte, error)

	// Delete deletes a file from storage
	Delete(ctx context.Context, key string) error

	// GetURL gets a presigned URL for file access
	GetURL(ctx context.Context, key string, expiry int) (string, error)
}
