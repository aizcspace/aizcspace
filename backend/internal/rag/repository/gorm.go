// Package repository provides GORM implementation for RAG data access
package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"gaas-platform/backend/internal/rag/embed"
	"gaas-platform/backend/internal/rag/types"
	"gorm.io/gorm"
)

// GormRAGRepository implements RAGRepository with GORM
type GormRAGRepository struct {
	db *gorm.DB
}

// NewGormRAGRepository creates a new RAG repository
func NewGormRAGRepository(db *gorm.DB) *GormRAGRepository {
	return &GormRAGRepository{db: db}
}

// CreateDocument creates a new document
func (r *GormRAGRepository) CreateDocument(ctx context.Context, doc *types.Document) error {
	return r.db.WithContext(ctx).Create(doc).Error
}

// GetDocument gets a document by ID
func (r *GormRAGRepository) GetDocument(ctx context.Context, id string) (*types.Document, error) {
	var doc types.Document
	if err := r.db.WithContext(ctx).First(&doc, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

// UpdateDocument updates a document
func (r *GormRAGRepository) UpdateDocument(ctx context.Context, doc *types.Document) error {
	return r.db.WithContext(ctx).Save(doc).Error
}

// DeleteDocument deletes a document by ID
func (r *GormRAGRepository) DeleteDocument(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Document{}, "id = ?", id).Error
}

// ListDocuments lists documents for a knowledge base with pagination
func (r *GormRAGRepository) ListDocuments(ctx context.Context, kbID string, page, pageSize int) ([]*types.Document, int64, error) {
	var docs []*types.Document
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Document{}).Where("knowledge_base_id = ?", kbID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&docs).Error; err != nil {
		return nil, 0, err
	}

	return docs, total, nil
}

// CreateChunk creates a new chunk
func (r *GormRAGRepository) CreateChunk(ctx context.Context, chunk *types.Chunk) error {
	return r.db.WithContext(ctx).Create(chunk).Error
}

// GetChunk gets a chunk by ID
func (r *GormRAGRepository) GetChunk(ctx context.Context, id string) (*types.Chunk, error) {
	var chunk types.Chunk
	if err := r.db.WithContext(ctx).First(&chunk, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &chunk, nil
}

// DeleteChunksByDocument deletes all chunks for a document
func (r *GormRAGRepository) DeleteChunksByDocument(ctx context.Context, docID string) error {
	return r.db.WithContext(ctx).Where("document_id = ?", docID).Delete(&types.Chunk{}).Error
}

// ListChunksByDocument lists all chunks for a document
func (r *GormRAGRepository) ListChunksByDocument(ctx context.Context, docID string) ([]*types.Chunk, error) {
	var chunks []*types.Chunk
	if err := r.db.WithContext(ctx).
		Where("document_id = ?", docID).
		Order("position ASC").
		Find(&chunks).Error; err != nil {
		return nil, err
	}
	return chunks, nil
}

// SearchSimilar searches for similar chunks by embedding using cosine similarity.
// This provides a functional fallback when no external vector database is available.
func (r *GormRAGRepository) SearchSimilar(ctx context.Context, kbID string, embedding []float32, topK int) ([]*types.Chunk, error) {
	if topK <= 0 {
		topK = 10
	}

	var chunks []*types.Chunk
	if err := r.db.WithContext(ctx).
		Where("knowledge_base_id = ?", kbID).
		Find(&chunks).Error; err != nil {
		return nil, err
	}

	// Score chunks by cosine similarity
	type scoredChunk struct {
		chunk *types.Chunk
		score float64
	}

	scored := make([]scoredChunk, 0, len(chunks))
	for _, chunk := range chunks {
		score := embed.CosineSimilarity(embedding, chunk.Embedding)
		scored = append(scored, scoredChunk{chunk: chunk, score: score})
	}

	// Sort by score descending
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	// Return topK
	if len(scored) > topK {
		scored = scored[:topK]
	}

	result := make([]*types.Chunk, 0, len(scored))
	for _, s := range scored {
		if s.score > 0 {
			result = append(result, s.chunk)
		}
	}

	return result, nil
}

// CreateChunksBatch creates multiple chunks in batch
func (r *GormRAGRepository) CreateChunksBatch(ctx context.Context, chunks []*types.Chunk) error {
	if len(chunks) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(chunks, 100).Error
}

// UpdateDocumentStatus updates document status
func (r *GormRAGRepository) UpdateDocumentStatus(ctx context.Context, docID string, status string) error {
	return r.db.WithContext(ctx).
		Model(&types.Document{}).
		Where("id = ?", docID).
		Update("status", status).Error
}

// UpdateDocumentChunkCount updates document chunk count
func (r *GormRAGRepository) UpdateDocumentChunkCount(ctx context.Context, docID string, count int) error {
	return r.db.WithContext(ctx).
		Model(&types.Document{}).
		Where("id = ?", docID).
		Update("chunk_count", count).Error
}

// SearchDocumentsByTitle searches documents by title (for file system layer fallback)
func (r *GormRAGRepository) SearchDocumentsByTitle(ctx context.Context, kbID string, keyword string, limit int) ([]*types.Document, error) {
	var docs []*types.Document
	if err := r.db.WithContext(ctx).
		Where("knowledge_base_id = ? AND title ILIKE ?", kbID, "%"+keyword+"%").
		Limit(limit).
		Find(&docs).Error; err != nil {
		return nil, err
	}
	return docs, nil
}

// GetDocumentsByStatus gets documents by status
func (r *GormRAGRepository) GetDocumentsByStatus(ctx context.Context, status string, limit int) ([]*types.Document, error) {
	var docs []*types.Document
	if err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Limit(limit).
		Find(&docs).Error; err != nil {
		return nil, err
	}
	return docs, nil
}

// CountChunksByDocument counts chunks for a document
func (r *GormRAGRepository) CountChunksByDocument(ctx context.Context, docID string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&types.Chunk{}).
		Where("document_id = ?", docID).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// CountDocumentsByKnowledgeBase counts documents for a knowledge base
func (r *GormRAGRepository) CountDocumentsByKnowledgeBase(ctx context.Context, kbID string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&types.Document{}).
		Where("knowledge_base_id = ?", kbID).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// GetChunkByEmbeddingID gets a chunk by its embedding ID in vector DB
func (r *GormRAGRepository) GetChunkByEmbeddingID(ctx context.Context, embeddingID string) (*types.Chunk, error) {
	var chunk types.Chunk
	if err := r.db.WithContext(ctx).
		Where("embedding_id = ?", embeddingID).
		First(&chunk).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &chunk, nil
}

// Transaction executes a function within a database transaction
func (r *GormRAGRepository) Transaction(ctx context.Context, fn func(*GormRAGRepository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := &GormRAGRepository{db: tx}
		return fn(txRepo)
	})
}

// EnsureTables creates the necessary tables if they don't exist
func (r *GormRAGRepository) EnsureTables() error {
	return r.db.AutoMigrate(&types.Document{}, &types.Chunk{})
}

// SearchChunksByContent searches chunks by content (for file system layer)
func (r *GormRAGRepository) SearchChunksByContent(ctx context.Context, kbID string, keyword string, limit int) ([]*types.Chunk, error) {
	var chunks []*types.Chunk
	if err := r.db.WithContext(ctx).
		Where("knowledge_base_id = ? AND content ILIKE ?", kbID, "%"+keyword+"%").
		Limit(limit).
		Find(&chunks).Error; err != nil {
		return nil, err
	}
	return chunks, nil
}

// GetDocumentStats gets statistics for a knowledge base
func (r *GormRAGRepository) GetDocumentStats(ctx context.Context, kbID string) (*DocumentStats, error) {
	var stats DocumentStats

	// Count documents
	if err := r.db.WithContext(ctx).
		Model(&types.Document{}).
		Where("knowledge_base_id = ?", kbID).
		Count(&stats.TotalDocuments).Error; err != nil {
		return nil, fmt.Errorf("count documents failed: %w", err)
	}

	// Count chunks
	if err := r.db.WithContext(ctx).
		Model(&types.Chunk{}).
		Where("knowledge_base_id = ?", kbID).
		Count(&stats.TotalChunks).Error; err != nil {
		return nil, fmt.Errorf("count chunks failed: %w", err)
	}

	// Count by status
	type statusCount struct {
		Status string
		Count  int64
	}
	var statusCounts []statusCount
	if err := r.db.WithContext(ctx).
		Model(&types.Document{}).
		Select("status, COUNT(*) as count").
		Where("knowledge_base_id = ?", kbID).
		Group("status").
		Scan(&statusCounts).Error; err != nil {
		return nil, fmt.Errorf("count by status failed: %w", err)
	}

	stats.StatusCounts = make(map[string]int64)
	for _, sc := range statusCounts {
		stats.StatusCounts[sc.Status] = sc.Count
	}

	return &stats, nil
}

// DocumentStats represents document statistics
type DocumentStats struct {
	TotalDocuments int64
	TotalChunks    int64
	StatusCounts   map[string]int64
}
