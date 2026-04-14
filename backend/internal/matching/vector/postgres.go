package vector

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Config holds vector service configuration
type Config struct {
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	Dimension       int
	IndexType       string // "hnsw" or "ivfflat"
	EmbeddingModel  string
	LLMAPIKey       string
	LLMBaseURL      string
}

// VectorService provides vector search functionality using pgvector
type VectorService struct {
	config     *Config
	db         *pgxpool.Pool
	embedder   *Embedder
	searcher   *Searcher
	indexer    *Indexer
}

// New creates a new vector service
func New(ctx context.Context, cfg *Config) (*VectorService, error) {
	if cfg.Dimension == 0 {
		cfg.Dimension = 1024 // BGE-M3 default
	}

	// Connect to PostgreSQL with pgvector
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect to db: %w", err)
	}

	// Initialize embedder for LiteLLM BGE-M3
	embedder, err := NewEmbedder(ctx, &EmbedderConfig{
		Model:     cfg.EmbeddingModel,
		APIKey:    cfg.LLMAPIKey,
		BaseURL:   cfg.LLMBaseURL,
		Dimension: cfg.Dimension,
	})
	if err != nil {
		return nil, fmt.Errorf("init embedder: %w", err)
	}

	svc := &VectorService{
		config:   cfg,
		db:       pool,
		embedder: embedder,
		searcher: NewSearcher(pool),
		indexer:  NewIndexer(pool, cfg.IndexType),
	}

	// Initialize database schema
	if err := svc.initSchema(ctx); err != nil {
		return nil, fmt.Errorf("init schema: %w", err)
	}

	return svc, nil
}

// initSchema initializes pgvector tables and indexes
func (s *VectorService) initSchema(ctx context.Context) error {
	queries := []string{
		// Enable pgvector extension
		`CREATE EXTENSION IF NOT EXISTS vector`,

		// Product vectors table
		`CREATE TABLE IF NOT EXISTS product_vectors (
			product_id UUID PRIMARY KEY,
			embedding vector(%d),
			weight float DEFAULT 1.0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,

		// User vectors table
		`CREATE TABLE IF NOT EXISTS user_vectors (
			user_id UUID PRIMARY KEY,
			interest_embedding vector(%d),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,

		// Search logs
		`CREATE TABLE IF NOT EXISTS search_logs (
			id BIGSERIAL PRIMARY KEY,
			user_id UUID,
			query TEXT NOT NULL,
			intent VARCHAR(50),
			result_count INT,
			latency_ms INT,
			created_at TIMESTAMP DEFAULT NOW()
		)`,

		// Match records
		`CREATE TABLE IF NOT EXISTS match_records (
			id BIGSERIAL PRIMARY KEY,
			user_id UUID NOT NULL,
			product_id UUID NOT NULL,
			score float,
			rank INT,
			clicked BOOLEAN DEFAULT FALSE,
			purchased BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT NOW()
		)`,
	}

	// Execute table creation
	for _, q := range queries[:4] {
		if strings.Contains(q, "%d") {
			q = fmt.Sprintf(q, s.config.Dimension, s.config.Dimension)
		}
		if _, err := s.db.Exec(ctx, q); err != nil {
			return fmt.Errorf("exec schema: %w", err)
		}
	}

	// Create indexes based on index type
	if err := s.indexer.CreateIndexes(ctx); err != nil {
		return fmt.Errorf("create indexes: %w", err)
	}

	return nil
}

// SearchFilters holds search filter parameters

// Product represents a product for vector operations

// SearchRequest represents a vector search request
type SearchRequest struct {
	Query     string
	TopK      int
	Filters   interface{} // SearchFilters
	Embedding []float32   // Optional pre-computed embedding
}

// SearchResult represents a search result
type SearchResult struct {
	Product   *Product
	Score     float64
	Similarity float64
}

// Search performs vector similarity search
func (s *VectorService) Search(ctx context.Context, req *SearchRequest) ([]*Product, error) {
	// Generate embedding for query if not provided
	var embedding []float32
	if len(req.Embedding) > 0 {
		embedding = req.Embedding
	} else {
		emb, err := s.embedder.EmbedQuery(ctx, req.Query)
		if err != nil {
			return nil, fmt.Errorf("embed query: %w", err)
		}
		embedding = emb
	}

	// Search using pgvector
	results, err := s.searcher.Search(ctx, &pgSearchRequest{
		Embedding: embedding,
		TopK:      req.TopK,
	})
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	products := make([]*Product, len(results))
	for i, r := range results {
		products[i] = r.Product
	}

	return products, nil
}

// FindSimilar finds similar products using product embedding
func (s *VectorService) FindSimilar(ctx context.Context, productID string, limit int) ([]*SearchResult, error) {
	// Get product embedding
	var embedding []float32
	err := s.db.QueryRow(ctx,
		"SELECT embedding FROM product_vectors WHERE product_id = $1",
		productID,
	).Scan(&embedding)
	if err != nil {
		return nil, fmt.Errorf("get embedding: %w", err)
	}

	// Search for similar products
	return s.searcher.Search(ctx, &pgSearchRequest{
		Embedding: embedding,
		TopK:      limit + 1, // +1 to skip the query product itself
		ExcludeID: productID,
	})
}

// IndexProduct indexes a product
func (s *VectorService) IndexProduct(ctx context.Context, product *Product) error {
	// Generate embedding
	emb, err := s.embedder.EmbedProduct(ctx, product)
	if err != nil {
		return fmt.Errorf("embed product: %w", err)
	}
	product.Embedding = emb

	// Upsert to database
	return s.indexer.UpsertProduct(ctx, product)
}

// AdjustWeight adjusts product search weight
func (s *VectorService) AdjustWeight(ctx context.Context, productID string, weight float64) error {
	_, err := s.db.Exec(ctx,
		"UPDATE product_vectors SET weight = $1, updated_at = NOW() WHERE product_id = $2",
		weight, productID,
	)
	return err
}

// DeleteProduct deletes a product from the vector index
func (s *VectorService) DeleteProduct(ctx context.Context, productID string) error {
	return s.indexer.DeleteProduct(ctx, productID)
}

// RebuildIndex rebuilds the vector indexes
func (s *VectorService) RebuildIndex(ctx context.Context) error {
	return s.indexer.RebuildIndex(ctx)
}

// GetProduct gets a product by ID
func (s *VectorService) GetProduct(ctx context.Context, productID string) (*Product, error) {
	var p Product
	err := s.db.QueryRow(ctx,
		`SELECT p.id, p.name, p.description, p.category_l1, p.category_l2, 
		        p.brand, p.price, p.tags, p.status, p.created_at,
		        pv.embedding
		 FROM unified_products p
		 LEFT JOIN product_vectors pv ON p.id = pv.product_id
		 WHERE p.id = $1`,
		productID,
	).Scan(&p.ProductID, &p.Name, &p.Description, &p.CategoryL1, &p.CategoryL2,
		&p.Brand, &p.Price, &p.Tags, &p.Status, &p.CreatedAt, &p.Embedding)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// LogSearch logs a search query
func (s *VectorService) LogSearch(ctx context.Context, userID, query, intent string, resultCount int, latencyMs int) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO search_logs (user_id, query, intent, result_count, latency_ms)
		 VALUES ($1, $2, $3, $4, $5)`,
		userID, query, intent, resultCount, latencyMs,
	)
	return err
}

// LogMatch logs a match record for training
func (s *VectorService) LogMatch(ctx context.Context, userID, productID string, score float64, rank int) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO match_records (user_id, product_id, score, rank)
		 VALUES ($1, $2, $3, $4)`,
		userID, productID, score, rank,
	)
	return err
}

// WarmUp preloads frequently accessed vectors
func (s *VectorService) WarmUp(ctx context.Context) error {
	// This would load hot products into memory cache
	// For now, just verify connection
	return s.db.Ping(ctx)
}

// Close closes the service
func (s *VectorService) Close(ctx context.Context) {
	s.db.Close()
}
