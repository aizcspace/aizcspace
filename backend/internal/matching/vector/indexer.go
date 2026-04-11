package vector

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Indexer manages pgvector indexes
type Indexer struct {
	db        *pgxpool.Pool
	indexType string
}

// NewIndexer creates a new pgvector indexer
func NewIndexer(db *pgxpool.Pool, indexType string) *Indexer {
	if indexType == "" {
		indexType = "hnsw"
	}
	return &Indexer{db: db, indexType: indexType}
}

// CreateIndexes creates vector indexes on tables
func (i *Indexer) CreateIndexes(ctx context.Context) error {
	var indexSQL string

	switch i.indexType {
	case "hnsw":
		// HNSW index - recommended for high recall
		indexSQL = `
			CREATE INDEX IF NOT EXISTS idx_product_vectors_hnsw 
			ON product_vectors 
			USING hnsw (embedding vector_cosine_ops)
			WITH (m = 16, ef_construction = 64)
		`
	case "ivfflat":
		// IVF-FLAT index - good for large scale
		indexSQL = `
			CREATE INDEX IF NOT EXISTS idx_product_vectors_ivf 
			ON product_vectors 
			USING ivfflat (embedding vector_cosine_ops)
			WITH (lists = 100)
		`
	default:
		return fmt.Errorf("unsupported index type: %s", i.indexType)
	}

	if _, err := i.db.Exec(ctx, indexSQL); err != nil {
		return fmt.Errorf("create product index: %w", err)
	}

	// Create user vectors index
	userIndexSQL := `
		CREATE INDEX IF NOT EXISTS idx_user_vectors_hnsw 
		ON user_vectors 
		USING hnsw (interest_embedding vector_cosine_ops)
		WITH (m = 16, ef_construction = 64)
	`
	if _, err := i.db.Exec(ctx, userIndexSQL); err != nil {
		return fmt.Errorf("create user index: %w", err)
	}

	return nil
}

// UpsertProduct upserts a product vector
func (i *Indexer) UpsertProduct(ctx context.Context, product *Product) error {
	query := `
		INSERT INTO product_vectors (product_id, embedding, weight, updated_at)
		VALUES ($1, $2, 1.0, NOW())
		ON CONFLICT (product_id) DO UPDATE SET
			embedding = $2,
			updated_at = NOW()
	`

	_, err := i.db.Exec(ctx, query, product.ProductID, product.Embedding)
	if err != nil {
		return fmt.Errorf("upsert product vector: %w", err)
	}

	return nil
}

// UpsertUserVector upserts a user interest vector
func (i *Indexer) UpsertUserVector(ctx context.Context, userID string, embedding []float32) error {
	query := `
		INSERT INTO user_vectors (user_id, interest_embedding, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			interest_embedding = $2,
			updated_at = NOW()
	`

	_, err := i.db.Exec(ctx, query, userID, embedding)
	return err
}

// DeleteProduct removes a product vector
func (i *Indexer) DeleteProduct(ctx context.Context, productID string) error {
	_, err := i.db.Exec(ctx, "DELETE FROM product_vectors WHERE product_id = $1", productID)
	return err
}

// RebuildIndex rebuilds the vector index (for maintenance)
func (i *Indexer) RebuildIndex(ctx context.Context) error {
	// HNSW indexes don't need explicit rebuild
	// For IVF, you might want to recreate the index
	return nil
}
