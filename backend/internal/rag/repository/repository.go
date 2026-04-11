// Package repository provides RAG data access
package repository

import (
	"context"
	"gaas-platform/backend/internal/rag/types"
)

// RAGRepository defines RAG data access interface
type RAGRepository interface {
	// Document operations
	CreateDocument(ctx context.Context, doc *types.Document) error
	GetDocument(ctx context.Context, id string) (*types.Document, error)
	UpdateDocument(ctx context.Context, doc *types.Document) error
	DeleteDocument(ctx context.Context, id string) error
	ListDocuments(ctx context.Context, kbID string, page, pageSize int) ([]*types.Document, int64, error)

	// Chunk operations
	CreateChunk(ctx context.Context, chunk *types.Chunk) error
	GetChunk(ctx context.Context, id string) (*types.Chunk, error)
	DeleteChunksByDocument(ctx context.Context, docID string) error
	ListChunksByDocument(ctx context.Context, docID string) ([]*types.Chunk, error)

	// Vector search (to be implemented with vector DB)
	SearchSimilar(ctx context.Context, kbID string, embedding []float32, topK int) ([]*types.Chunk, error)
}
