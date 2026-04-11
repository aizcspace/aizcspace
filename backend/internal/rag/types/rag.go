// Package types provides RAG domain types
package types

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// JSONB is a custom type for PostgreSQL JSONB
type JSONB map[string]interface{}

// Value implements the driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, j)
	case string:
		return json.Unmarshal([]byte(v), j)
	default:
		return json.Unmarshal([]byte(v.(string)), j)
	}
}

// Document represents a document in RAG system
type Document struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	KnowledgeBaseID string `json:"knowledge_base_id" gorm:"not null;index"`
	Title       string    `json:"title"`
	Content     string    `json:"content" gorm:"type:text"`
	Source      string    `json:"source"` // File path or URL
	DocType     string    `json:"doc_type"` // pdf, txt, md, etc.
	Metadata    JSONB     `json:"metadata" gorm:"type:jsonb"`
	ChunkCount  int       `json:"chunk_count" gorm:"default:0"`
	Status      string    `json:"status" gorm:"default:'pending'"` // pending, processing, completed, error
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// Chunk represents a text chunk with embedding
type Chunk struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	DocumentID  string    `json:"document_id" gorm:"not null;index"`
	KnowledgeBaseID string `json:"knowledge_base_id" gorm:"not null;index"`
	Content     string    `json:"content" gorm:"type:text"`
	Embedding   []float32 `json:"embedding" gorm:"-"` // Stored in vector DB
	EmbeddingID string    `json:"embedding_id"`       // ID in vector DB
	Position    int       `json:"position"`           // Position in document
	TokenCount  int       `json:"token_count"`
	Metadata    JSONB     `json:"metadata" gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName for Chunk
func (Chunk) TableName() string {
	return "rag_chunks"
}

// SearchRequest represents RAG search request
type SearchRequest struct {
	KnowledgeBaseID string  `json:"knowledge_base_id" binding:"required"`
	Query           string  `json:"query" binding:"required"`
	TopK            int     `json:"top_k"`
	SimilarityThreshold float64 `json:"similarity_threshold"`
	Rerank          bool    `json:"rerank"`
	Filters         map[string]interface{} `json:"filters,omitempty"`
}

// SearchResult represents RAG search result
type SearchResult struct {
	Chunks      []*ChunkResult `json:"chunks"`
	Total       int            `json:"total"`
	Query       string         `json:"query"`
	Latency     int64          `json:"latency_ms"`
}

// ChunkResult represents a chunk in search result
type ChunkResult struct {
	ChunkID      string  `json:"chunk_id"`
	DocumentID   string  `json:"document_id"`
	Content      string  `json:"content"`
	Score        float64 `json:"score"`
	Rank         int     `json:"rank"`
	DocumentTitle string `json:"document_title,omitempty"`
	Source       string  `json:"source,omitempty"`
}

// GenerateRequest represents generation request with RAG
type GenerateRequest struct {
	KnowledgeBaseID string  `json:"knowledge_base_id" binding:"required"`
	Query           string  `json:"query" binding:"required"`
	Model           string  `json:"model"`
	SystemPrompt    string  `json:"system_prompt,omitempty"`
	Temperature     float64 `json:"temperature"`
	MaxTokens       int     `json:"max_tokens"`
	TopK            int     `json:"top_k"` // Number of chunks to retrieve
}

// GenerateResponse represents generation response
type GenerateResponse struct {
	Answer      string         `json:"answer"`
	Sources     []*ChunkResult `json:"sources"`
	Usage       TokenUsage     `json:"usage"`
	Latency     int64          `json:"latency_ms"`
}

// TokenUsage represents token usage
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// IngestRequest represents document ingestion request
type IngestRequest struct {
	KnowledgeBaseID string `json:"knowledge_base_id" binding:"required"`
	Title       string `json:"title" binding:"required"`
	Content     string `json:"content,omitempty"`
	Source      string `json:"source,omitempty"`
	DocType     string `json:"doc_type"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// IngestStatus represents ingestion status
type IngestStatus struct {
	DocumentID  string    `json:"document_id"`
	Status      string    `json:"status"`
	Progress    float64   `json:"progress"`
	ChunkCount  int       `json:"chunk_count"`
	Error       string    `json:"error,omitempty"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RAGStats represents RAG system statistics
type RAGStats struct {
	KnowledgeBaseID string `json:"knowledge_base_id"`
	TotalDocuments  int64  `json:"total_documents"`
	TotalChunks     int64  `json:"total_chunks"`
	EmbeddingModel  string `json:"embedding_model"`
	EmbeddingDims   int    `json:"embedding_dims"`
}
