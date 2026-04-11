// Package repository provides GORM implementations for knowledge base repositories
package repository

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/knowledge/domain"

	"gorm.io/gorm"
)

// GormKnowledgeBaseRepository implements KnowledgeBaseRepository using GORM
type GormKnowledgeBaseRepository struct {
	db *gorm.DB
}

// NewGormKnowledgeBaseRepository creates a new GORM knowledge base repository
func NewGormKnowledgeBaseRepository(db *gorm.DB) *GormKnowledgeBaseRepository {
	return &GormKnowledgeBaseRepository{db: db}
}

// Create creates a new knowledge base
func (r *GormKnowledgeBaseRepository) Create(ctx context.Context, kb *domain.KnowledgeBase) error {
	return r.db.WithContext(ctx).Create(kb).Error
}

// GetByID gets knowledge base by ID
func (r *GormKnowledgeBaseRepository) GetByID(ctx context.Context, id string) (*domain.KnowledgeBase, error) {
	var kb domain.KnowledgeBase
	if err := r.db.WithContext(ctx).First(&kb, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("knowledge base not found: %s", id)
		}
		return nil, err
	}
	return &kb, nil
}

// GetByUserID gets knowledge bases by user ID with pagination
func (r *GormKnowledgeBaseRepository) GetByUserID(ctx context.Context, userID string, page, limit int) ([]*domain.KnowledgeBase, int64, error) {
	var kbs []*domain.KnowledgeBase
	var total int64

	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	query := r.db.WithContext(ctx).Model(&domain.KnowledgeBase{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&kbs).Error; err != nil {
		return nil, 0, err
	}

	return kbs, total, nil
}

// GetByProjectID gets knowledge bases by project ID
func (r *GormKnowledgeBaseRepository) GetByProjectID(ctx context.Context, projectID string) ([]*domain.KnowledgeBase, error) {
	var kbs []*domain.KnowledgeBase
	if err := r.db.WithContext(ctx).Where("project_id = ?", projectID).Find(&kbs).Error; err != nil {
		return nil, err
	}
	return kbs, nil
}

// Update updates knowledge base
func (r *GormKnowledgeBaseRepository) Update(ctx context.Context, kb *domain.KnowledgeBase) error {
	return r.db.WithContext(ctx).Save(kb).Error
}

// UpdateStats updates knowledge base statistics
func (r *GormKnowledgeBaseRepository) UpdateStats(ctx context.Context, id string, stats domain.KBStats) error {
	return r.db.WithContext(ctx).Model(&domain.KnowledgeBase{}).Where("id = ?", id).Update("stats", stats).Error
}

// Delete deletes knowledge base (soft delete)
func (r *GormKnowledgeBaseRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.KnowledgeBase{}, "id = ?", id).Error
}

// List lists all knowledge bases with filters
func (r *GormKnowledgeBaseRepository) List(ctx context.Context, filter domain.KBFilter) ([]*domain.KnowledgeBase, int64, error) {
	var kbs []*domain.KnowledgeBase
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.KnowledgeBase{})

	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.ProjectID != nil && *filter.ProjectID != "" {
		query = query.Where("project_id = ?", *filter.ProjectID)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.Keyword != "" {
		query = query.Where("name ILIKE ? OR description ILIKE ?", "%"+filter.Keyword+"%", "%"+filter.Keyword+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.Limit
	if offset < 0 {
		offset = 0
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(filter.Limit).Find(&kbs).Error; err != nil {
		return nil, 0, err
	}

	return kbs, total, nil
}

// GormDocumentRepository implements DocumentRepository using GORM
type GormDocumentRepository struct {
	db *gorm.DB
}

// NewGormDocumentRepository creates a new GORM document repository
func NewGormDocumentRepository(db *gorm.DB) *GormDocumentRepository {
	return &GormDocumentRepository{db: db}
}

// Create creates a new document
func (r *GormDocumentRepository) Create(ctx context.Context, doc *domain.Document) error {
	return r.db.WithContext(ctx).Create(doc).Error
}

// GetByID gets document by ID
func (r *GormDocumentRepository) GetByID(ctx context.Context, id string) (*domain.Document, error) {
	var doc domain.Document
	if err := r.db.WithContext(ctx).First(&doc, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("document not found: %s", id)
		}
		return nil, err
	}
	return &doc, nil
}

// GetByKnowledgeBaseID gets documents by knowledge base ID
func (r *GormDocumentRepository) GetByKnowledgeBaseID(ctx context.Context, kbID string, page, limit int) ([]*domain.Document, int64, error) {
	var docs []*domain.Document
	var total int64

	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	query := r.db.WithContext(ctx).Model(&domain.Document{}).Where("knowledge_base_id = ?", kbID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&docs).Error; err != nil {
		return nil, 0, err
	}

	return docs, total, nil
}

// Update updates document
func (r *GormDocumentRepository) Update(ctx context.Context, doc *domain.Document) error {
	return r.db.WithContext(ctx).Save(doc).Error
}

// UpdateStatus updates document status
func (r *GormDocumentRepository) UpdateStatus(ctx context.Context, id string, status domain.DocStatus, errorMsg string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if errorMsg != "" {
		updates["error_message"] = errorMsg
	}
	return r.db.WithContext(ctx).Model(&domain.Document{}).Where("id = ?", id).Updates(updates).Error
}

// Delete deletes document (soft delete)
func (r *GormDocumentRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Document{}, "id = ?", id).Error
}

// DeleteByKnowledgeBaseID deletes all documents in a knowledge base
func (r *GormDocumentRepository) DeleteByKnowledgeBaseID(ctx context.Context, kbID string) error {
	return r.db.WithContext(ctx).Where("knowledge_base_id = ?", kbID).Delete(&domain.Document{}).Error
}

// GormChunkRepository implements ChunkRepository using GORM
type GormChunkRepository struct {
	db *gorm.DB
}

// NewGormChunkRepository creates a new GORM chunk repository
func NewGormChunkRepository(db *gorm.DB) *GormChunkRepository {
	return &GormChunkRepository{db: db}
}

// Create creates a new chunk
func (r *GormChunkRepository) Create(ctx context.Context, chunk *domain.Chunk) error {
	return r.db.WithContext(ctx).Create(chunk).Error
}

// CreateBatch creates multiple chunks
func (r *GormChunkRepository) CreateBatch(ctx context.Context, chunks []*domain.Chunk) error {
	return r.db.WithContext(ctx).CreateInBatches(chunks, 100).Error
}

// GetByDocumentID gets chunks by document ID
func (r *GormChunkRepository) GetByDocumentID(ctx context.Context, docID string) ([]*domain.Chunk, error) {
	var chunks []*domain.Chunk
	if err := r.db.WithContext(ctx).Where("document_id = ?", docID).Order("position").Find(&chunks).Error; err != nil {
		return nil, err
	}
	return chunks, nil
}

// DeleteByDocumentID deletes all chunks of a document
func (r *GormChunkRepository) DeleteByDocumentID(ctx context.Context, docID string) error {
	return r.db.WithContext(ctx).Where("document_id = ?", docID).Delete(&domain.Chunk{}).Error
}

// DeleteByKnowledgeBaseID deletes all chunks in a knowledge base
func (r *GormChunkRepository) DeleteByKnowledgeBaseID(ctx context.Context, kbID string) error {
	// Join with documents table to delete by knowledge base ID
	return r.db.WithContext(ctx).
		Exec("DELETE FROM knowledge_chunks WHERE document_id IN (SELECT id FROM knowledge_documents WHERE knowledge_base_id = ?)", kbID).
		Error
}
