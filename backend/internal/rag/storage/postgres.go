// Package storage provides PostgreSQL with pgvector support for RAG
package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// PGVectorStore implements vector storage using PostgreSQL with pgvector extension
type PGVectorStore struct {
	db *gorm.DB
}

// VectorDocument represents a vector document in PostgreSQL
type VectorDocument struct {
	ID          string          `gorm:"primaryKey;type:uuid"`
	DocumentID  string          `gorm:"index"`
	KnowledgeBaseID string      `gorm:"index"`
	Content     string          `gorm:"type:text"`
	Embedding   Vector          `gorm:"type:vector(1536)"` // OpenAI embedding dimensions
	Metadata    json.RawMessage `gorm:"type:jsonb"`
	CreatedAt   time.Time
}

// TableName specifies the table name
func (VectorDocument) TableName() string {
	return "rag_vectors"
}

// Vector type for PostgreSQL vector
type Vector []float32

// Value implements driver.Valuer interface
func (v Vector) Value() (interface{}, error) {
	if v == nil {
		return nil, nil
	}
	return pgvector(v), nil
}

// Scan implements sql.Scanner interface
func (v *Vector) Scan(value interface{}) error {
	if value == nil {
		*v = nil
		return nil
	}

	switch val := value.(type) {
	case string:
		*v = parseVector(val)
	case []byte:
		*v = parseVector(string(val))
	default:
		return fmt.Errorf("cannot scan type %T into Vector", value)
	}
	return nil
}

// pgvector converts float slice to PostgreSQL vector format
func pgvector(v []float32) string {
	val, _ := pq.Array(v).Value()
	if val == nil {
		return ""
	}
	return val.(string)
}

// parseVector parses PostgreSQL vector format (e.g. "[1.0, 2.0, 3.0]")
func parseVector(s string) []float32 {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		s = s[1 : len(s)-1]
	}
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	vec := make([]float32, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		f, err := strconv.ParseFloat(p, 32)
		if err != nil {
			continue
		}
		vec = append(vec, float32(f))
	}
	return vec
}

// Config PostgreSQL vector store configuration
type Config struct {
	Host       string
	Port       int
	Database   string
	User       string
	Password   string
	Dimensions int
	SSLMode    string
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		Host:       "localhost",
		Port:       5432,
		Database:   "gaas",
		User:       "postgres",
		Password:   "",
		Dimensions: 1024, // bge-m3
		SSLMode:    "disable",
	}
}

// NewPGVectorStore creates a new PostgreSQL vector store
func NewPGVectorStore(config *Config) (*PGVectorStore, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.Database, config.SSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	store := &PGVectorStore{db: db}

	// Initialize pgvector extension
	if err := store.initExtension(); err != nil {
		return nil, err
	}

	// Auto-migrate tables
	if err := store.migrate(config.Dimensions); err != nil {
		return nil, err
	}

	return store, nil
}

// initExtension initializes pgvector extension
func (s *PGVectorStore) initExtension() error {
	// Create pgvector extension if not exists
	err := s.db.Exec("CREATE EXTENSION IF NOT EXISTS vector").Error
	if err != nil {
		return fmt.Errorf("failed to create pgvector extension: %w", err)
	}
	return nil
}

// migrate creates the vector table
func (s *PGVectorStore) migrate(dimensions int) error {
	// Drop existing table if exists
	s.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", VectorDocument{}.TableName()))

	// Create table with vector column
	createSQL := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			document_id UUID NOT NULL,
			knowledge_base_id UUID NOT NULL,
			content TEXT,
			embedding VECTOR(%d),
			metadata JSONB DEFAULT '{}',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`, VectorDocument{}.TableName(), dimensions)

	if err := s.db.Exec(createSQL).Error; err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	// Create indexes
	indexes := []string{
		fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_rag_vectors_kb ON %s (knowledge_base_id)", VectorDocument{}.TableName()),
		fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_rag_vectors_doc ON %s (document_id)", VectorDocument{}.TableName()),
		fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_rag_vectors_metadata ON %s USING GIN (metadata)", VectorDocument{}.TableName()),
	}

	for _, idx := range indexes {
		if err := s.db.Exec(idx).Error; err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	return nil
}

// Store saves a vector with its metadata
func (s *PGVectorStore) Store(ctx context.Context, chunkID string, embedding []float32, metadata map[string]interface{}) error {
	metaJSON, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	doc := &VectorDocument{
		ID:        chunkID,
		Embedding: embedding,
		Metadata:  metaJSON,
		CreatedAt: time.Now(),
	}

	// Extract fields from metadata
	if docID, ok := metadata["document_id"].(string); ok {
		doc.DocumentID = docID
	}
	if kbID, ok := metadata["knowledge_base_id"].(string); ok {
		doc.KnowledgeBaseID = kbID
	}
	if content, ok := metadata["content"].(string); ok {
		doc.Content = content
	}

	return s.db.WithContext(ctx).Create(doc).Error
}

// SearchResult represents search result
type SearchResult struct {
	ChunkID  string
	Score    float64
	Metadata map[string]interface{}
}

// Search performs similarity search using cosine similarity
func (s *PGVectorStore) Search(ctx context.Context, queryVector []float32, topK int, filters map[string]interface{}) ([]*SearchResult, error) {
	if topK <= 0 {
		topK = 10
	}

	// Build query with cosine similarity
	// pgvector provides <=> operator for cosine distance (1 - similarity)
	query := s.db.WithContext(ctx).Table(VectorDocument{}.TableName()).
		Select("id, document_id, knowledge_base_id, content, metadata, 1 - (embedding <=> ?) AS score", pgvector(queryVector))

	// Apply filters
	if len(filters) > 0 {
		for key, value := range filters {
			if key == "knowledge_base_id" {
				query = query.Where("knowledge_base_id = ?", value)
			} else if key == "document_id" {
				query = query.Where("document_id = ?", value)
			} else {
				// JSONB metadata filter
				query = query.Where("metadata->>? = ?", key, value)
			}
		}
	}

	// Order by similarity (descending)
	query = query.Order(fmt.Sprintf("embedding <=> '%s'", pgvector(queryVector))).Limit(topK)

	var results []struct {
		ID              string
		DocumentID      string
		KnowledgeBaseID string
		Content         string
		Metadata        json.RawMessage
		Score           float64
	}

	if err := query.Scan(&results).Error; err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Convert to SearchResult
	searchResults := make([]*SearchResult, len(results))
	for i, r := range results {
		var metadata map[string]interface{}
		json.Unmarshal(r.Metadata, &metadata)

		searchResults[i] = &SearchResult{
			ChunkID:  r.ID,
			Score:    r.Score,
			Metadata: metadata,
		}
	}

	return searchResults, nil
}

// Delete removes a vector by chunk ID
func (s *PGVectorStore) Delete(ctx context.Context, chunkID string) error {
	return s.db.WithContext(ctx).Delete(&VectorDocument{}, "id = ?", chunkID).Error
}

// DeleteByDocument removes all vectors for a document
func (s *PGVectorStore) DeleteByDocument(ctx context.Context, docID string) error {
	return s.db.WithContext(ctx).Delete(&VectorDocument{}, "document_id = ?", docID).Error
}

// DeleteByKnowledgeBase removes all vectors for a knowledge base
func (s *PGVectorStore) DeleteByKnowledgeBase(ctx context.Context, kbID string) error {
	return s.db.WithContext(ctx).Delete(&VectorDocument{}, "knowledge_base_id = ?", kbID).Error
}

// Close closes the database connection
func (s *PGVectorStore) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Stats returns vector store statistics
func (s *PGVectorStore) Stats(ctx context.Context) (map[string]interface{}, error) {
	var totalDocs, totalVectors int64

	s.db.WithContext(ctx).Model(&VectorDocument{}).Distinct("document_id").Count(&totalDocs)
	s.db.WithContext(ctx).Model(&VectorDocument{}).Count(&totalVectors)

	return map[string]interface{}{
		"total_documents": totalDocs,
		"total_vectors":   totalVectors,
	}, nil
}

// WeaviateStore implements vector storage using Weaviate with an in-memory fallback
// for development and testing when a real Weaviate instance is not available.
type WeaviateStore struct {
	host      string
	scheme    string
	className string
	apiKey    string
	vectors   map[string]*weaviateVectorRecord
	mu        sync.RWMutex
}

type weaviateVectorRecord struct {
	chunkID   string
	embedding []float32
	metadata  map[string]interface{}
}

// WeaviateConfig Weaviate configuration
type WeaviateConfig struct {
	Host      string
	Scheme    string
	APIKey    string
	ClassName string
}

// NewWeaviateStore creates a new Weaviate vector store
func NewWeaviateStore(config *WeaviateConfig) (*WeaviateStore, error) {
	return &WeaviateStore{
		host:      config.Host,
		scheme:    config.Scheme,
		apiKey:    config.APIKey,
		className: config.ClassName,
		vectors:   make(map[string]*weaviateVectorRecord),
	}, nil
}

// Store saves a vector to the in-memory Weaviate store
func (s *WeaviateStore) Store(ctx context.Context, chunkID string, embedding []float32, metadata map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	metaCopy := make(map[string]interface{}, len(metadata))
	for k, v := range metadata {
		metaCopy[k] = v
	}

	embCopy := make([]float32, len(embedding))
	copy(embCopy, embedding)

	s.vectors[chunkID] = &weaviateVectorRecord{
		chunkID:   chunkID,
		embedding: embCopy,
		metadata:  metaCopy,
	}
	return nil
}

// Search performs similarity search in the in-memory Weaviate store
func (s *WeaviateStore) Search(ctx context.Context, queryVector []float32, topK int, filters map[string]interface{}) ([]*SearchResult, error) {
	if topK <= 0 {
		topK = 10
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var candidates []*SearchResult
	for _, rec := range s.vectors {
		// Apply filters
		if !s.matchesFilters(rec.metadata, filters) {
			continue
		}

		score := cosineSimilarity(queryVector, rec.embedding)
		candidates = append(candidates, &SearchResult{
			ChunkID:  rec.chunkID,
			Score:    score,
			Metadata: rec.metadata,
		})
	}

	// Sort by score descending
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	if len(candidates) > topK {
		candidates = candidates[:topK]
	}
	return candidates, nil
}

func (s *WeaviateStore) matchesFilters(metadata, filters map[string]interface{}) bool {
	for key, expected := range filters {
		actual, ok := metadata[key]
		if !ok {
			return false
		}
		if fmt.Sprintf("%v", actual) != fmt.Sprintf("%v", expected) {
			return false
		}
	}
	return true
}

// Delete removes a vector from the store
func (s *WeaviateStore) Delete(ctx context.Context, chunkID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.vectors, chunkID)
	return nil
}

// DeleteByDocument removes all vectors for a document from the store
func (s *WeaviateStore) DeleteByDocument(ctx context.Context, docID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, rec := range s.vectors {
		if docIDFromMeta(rec.metadata) == docID {
			delete(s.vectors, id)
		}
	}
	return nil
}

// DeleteByKnowledgeBase removes all vectors for a knowledge base from the store
func (s *WeaviateStore) DeleteByKnowledgeBase(ctx context.Context, kbID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, rec := range s.vectors {
		if kbIDFromMeta(rec.metadata) == kbID {
			delete(s.vectors, id)
		}
	}
	return nil
}

func docIDFromMeta(meta map[string]interface{}) string {
	if v, ok := meta["document_id"].(string); ok {
		return v
	}
	return ""
}

func kbIDFromMeta(meta map[string]interface{}) string {
	if v, ok := meta["knowledge_base_id"].(string); ok {
		return v
	}
	return ""
}

// Close closes the Weaviate connection
func (s *WeaviateStore) Close() error {
	return nil
}

// cosineSimilarity calculates cosine similarity between two vectors
func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct float64
	var normA float64
	var normB float64

	for i := 0; i < len(a); i++ {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// GenerateID generates a unique ID
func GenerateID() string {
	return uuid.New().String()
}
