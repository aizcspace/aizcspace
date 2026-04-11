// Package domain provides knowledge base domain models
package domain

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// KnowledgeBase represents a knowledge base (知识库)
type KnowledgeBase struct {
	ID          string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name        string         `json:"name" gorm:"not null;index"`
	Description string         `json:"description"`
	UserID      string         `json:"user_id" gorm:"not null;index"`
	ProjectID   *string        `json:"project_id,omitempty" gorm:"index"`
	Status      KBStatus       `json:"status" gorm:"default:active"`
	Config      KBConfig       `json:"config" gorm:"type:jsonb"`
	Stats       KBStats        `json:"stats" gorm:"type:jsonb"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// KBStatus represents knowledge base status
type KBStatus string

const (
	KBStatusActive    KBStatus = "active"
	KBStatusInactive  KBStatus = "inactive"
	KBStatusIndexing  KBStatus = "indexing"
	KBStatusError     KBStatus = "error"
)

// KBConfig represents knowledge base configuration
type KBConfig struct {
	EmbeddingModel    string   `json:"embedding_model"`              // 嵌入模型
	ChunkSize         int      `json:"chunk_size"`                   // 分块大小
	ChunkOverlap      int      `json:"chunk_overlap"`                // 分块重叠
	RetrievalTopK     int      `json:"retrieval_top_k"`              // 检索TopK
	SimilarityThreshold float64 `json:"similarity_threshold"`         // 相似度阈值
	RerankEnabled     bool     `json:"rerank_enabled"`               // 是否重排序
	RerankModel       string   `json:"rerank_model,omitempty"`       // 重排序模型
	VectorDB          string   `json:"vector_db"`                    // 向量数据库
}

// DefaultKBConfig returns default knowledge base configuration
func DefaultKBConfig() KBConfig {
	return KBConfig{
		EmbeddingModel:      "text-embedding-3-large",
		ChunkSize:           1000,
		ChunkOverlap:        200,
		RetrievalTopK:       10,
		SimilarityThreshold: 0.7,
		RerankEnabled:       true,
		RerankModel:         "bge-reranker-large",
		VectorDB:            "weaviate",
	}
}

// KBStats represents knowledge base statistics
type KBStats struct {
	DocumentCount   int64  `json:"document_count"`   // 文档数量
	ChunkCount      int64  `json:"chunk_count"`      // 分块数量
	TotalTokens     int64  `json:"total_tokens"`     // 总Token数
	StorageSize     int64  `json:"storage_size"`     // 存储大小(字节)
	LastIndexedAt   *time.Time `json:"last_indexed_at,omitempty"`
}

// Document represents a document in knowledge base (知识文档)
type Document struct {
	ID             string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	KnowledgeBaseID string        `json:"knowledge_base_id" gorm:"not null;index"`
	Name           string         `json:"name" gorm:"not null"`
	Type           DocType        `json:"type" gorm:"not null"`
	Status         DocStatus      `json:"status" gorm:"default:pending"`
	SourceURL      string         `json:"source_url,omitempty"`
	StorageKey     string         `json:"storage_key"`              // MinIO存储Key
	Size           int64          `json:"size"`                     // 文件大小
	ContentType    string         `json:"content_type"`
	Metadata       DocMetadata    `json:"metadata" gorm:"type:jsonb"`
	ChunkCount     int            `json:"chunk_count"`              // 分块数量
	IndexedAt      *time.Time     `json:"indexed_at,omitempty"`
	ErrorMessage   string         `json:"error_message,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
}

// DocType represents document type
type DocType string

const (
	DocTypePDF       DocType = "pdf"
	DocTypeWord      DocType = "word"
	DocTypeMarkdown  DocType = "markdown"
	DocTypeText      DocType = "text"
	DocTypeHTML      DocType = "html"
	DocTypeCode      DocType = "code"
)

// DocStatus represents document processing status
type DocStatus string

const (
	DocStatusPending    DocStatus = "pending"    // 待处理
	DocStatusProcessing DocStatus = "processing" // 处理中
	DocStatusIndexed    DocStatus = "indexed"    // 已索引
	DocStatusFailed     DocStatus = "failed"     // 失败
)

// DocMetadata represents document metadata
type DocMetadata struct {
	Title       string   `json:"title,omitempty"`
	Author      string   `json:"author,omitempty"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Language    string   `json:"language,omitempty"`
	PageCount   int      `json:"page_count,omitempty"`
}

// Chunk represents a document chunk (文档分块)
type Chunk struct {
	ID         string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	DocumentID string    `json:"document_id" gorm:"not null;index"`
	Content    string    `json:"content" gorm:"type:text"`
	VectorID   string    `json:"vector_id"`           // 向量数据库中的ID
	Position   int       `json:"position"`            // 在文档中的位置
	Metadata   ChunkMeta `json:"metadata" gorm:"type:jsonb"`
	CreatedAt  time.Time `json:"created_at"`
}

// ChunkMeta represents chunk metadata
type ChunkMeta struct {
	StartChar   int      `json:"start_char"`
	EndChar     int      `json:"end_char"`
	PageNumber  int      `json:"page_number,omitempty"`
	Section     string   `json:"section,omitempty"`
	Headings    []string `json:"headings,omitempty"`
}

// SearchResult represents a search result (检索结果)
type SearchResult struct {
	ChunkID      string    `json:"chunk_id"`
	DocumentID   string    `json:"document_id"`
	DocumentName string    `json:"document_name"`
	Content      string    `json:"content"`
	Score        float64   `json:"score"`
	RerankScore  float64   `json:"rerank_score,omitempty"`
	Position     int       `json:"position"`
	Metadata     ChunkMeta `json:"metadata"`
}

// SearchQuery represents a search query (检索请求)
type SearchQuery struct {
	Query           string   `json:"query" binding:"required"`
	KnowledgeBaseID string   `json:"knowledge_base_id,omitempty"`
	TopK            int      `json:"top_k,omitempty"`
	SimilarityThreshold float64 `json:"similarity_threshold,omitempty"`
	Rerank          bool     `json:"rerank,omitempty"`
	Filters         map[string]interface{} `json:"filters,omitempty"`
}

// SearchResponse represents search response (检索响应)
type SearchResponse struct {
	Results     []*SearchResult `json:"results"`
	Total       int             `json:"total"`
	Query       string          `json:"query"`
	Latency     int64           `json:"latency_ms"`      // 检索耗时(毫秒)
}

// TableName returns table name for KnowledgeBase
func (KnowledgeBase) TableName() string {
	return "knowledge_bases"
}

// TableName returns table name for Document
func (Document) TableName() string {
	return "knowledge_documents"
}

// TableName returns table name for Chunk
func (Chunk) TableName() string {
	return "knowledge_chunks"
}

// Value implements driver.Valuer for KBConfig
func (c KBConfig) Value() (driver.Value, error) {
	return json.Marshal(c)
}

// Scan implements sql.Scanner for KBConfig
func (c *KBConfig) Scan(value interface{}) error {
	if value == nil {
		*c = KBConfig{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, c)
}

// Value implements driver.Valuer for KBStats
func (s KBStats) Value() (driver.Value, error) {
	return json.Marshal(s)
}

// Scan implements sql.Scanner for KBStats
func (s *KBStats) Scan(value interface{}) error {
	if value == nil {
		*s = KBStats{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, s)
}

// Value implements driver.Valuer for DocMetadata
func (m DocMetadata) Value() (driver.Value, error) {
	return json.Marshal(m)
}

// Scan implements sql.Scanner for DocMetadata
func (m *DocMetadata) Scan(value interface{}) error {
	if value == nil {
		*m = DocMetadata{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, m)
}

// Value implements driver.Valuer for ChunkMeta
func (m ChunkMeta) Value() (driver.Value, error) {
	return json.Marshal(m)
}

// Scan implements sql.Scanner for ChunkMeta
func (m *ChunkMeta) Scan(value interface{}) error {
	if value == nil {
		*m = ChunkMeta{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, m)
}
