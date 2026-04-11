package vector

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// pgSearchRequest represents a pgvector search request
type pgSearchRequest struct {
	Embedding []float32
	TopK      int
	ExcludeID string
}

// SearchFilters holds search filter parameters
type SearchFilters struct {
	Category   string
	Brands     []string
	MinPrice   int64
	MaxPrice   int64
	Attributes map[string][]string
}

// Product represents a product for vector operations
type Product struct {
	ProductID    string
	Name         string
	Description  string
	CategoryL1   string
	CategoryL2   string
	Brand        string
	Price        int64
	Tags         []string
	Status       string
	Embedding    []float32
	CreatedAt    int64
	IsPromoted   bool
	Rating       float64
	ReviewCount  int
	SalesCount   int
	ClickRate    float64
	ConvertRate  float64
	Stock        int
}

// Searcher performs vector search using pgvector
type Searcher struct {
	db *pgxpool.Pool
}

// NewSearcher creates a new pgvector searcher
func NewSearcher(db *pgxpool.Pool) *Searcher {
	return &Searcher{db: db}
}

// Search performs similarity search using pgvector
func (s *Searcher) Search(ctx context.Context, req *pgSearchRequest) ([]*SearchResult, error) {
	if req.TopK <= 0 {
		req.TopK = 20
	}

	// pgvector similarity search using cosine distance (<=>)
	query := `
		SELECT 
			p.id,
			p.name,
			p.description,
			p.category_l1,
			p.category_l2,
			p.brand,
			p.price,
			p.tags,
			p.status,
			p.created_at,
			pv.embedding,
			1 - (pv.embedding <=> $1) as similarity,
			pv.weight
		FROM product_vectors pv
		JOIN unified_products p ON p.id = pv.product_id
		WHERE p.status = 'active'
		AND ($2::uuid IS NULL OR p.id != $2)
		ORDER BY (pv.embedding <=> $1) * CASE WHEN pv.weight IS NULL THEN 1 ELSE pv.weight END
		LIMIT $3
	`

	rows, err := s.db.Query(ctx, query, req.Embedding, req.ExcludeID, req.TopK)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	var results []*SearchResult
	for rows.Next() {
		var r SearchResult
		var p Product
		var similarity, weight float64

		err := rows.Scan(
			&p.ProductID,
			&p.Name,
			&p.Description,
			&p.CategoryL1,
			&p.CategoryL2,
			&p.Brand,
			&p.Price,
			&p.Tags,
			&p.Status,
			&p.CreatedAt,
			&p.Embedding,
			&similarity,
			&weight,
		)
		if err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}

		r.Product = &p
		r.Score = similarity * weight
		r.Similarity = similarity
		results = append(results, &r)
	}

	return results, rows.Err()
}

// HybridSearch performs hybrid search with filters
func (s *Searcher) HybridSearch(ctx context.Context, req *pgSearchRequest, filters *SearchFilters) ([]*SearchResult, error) {
	if req.TopK <= 0 {
		req.TopK = 20
	}

	// Build dynamic query with filters
	query := `
		SELECT 
			p.id,
			p.name,
			p.description,
			p.category_l1,
			p.category_l2,
			p.brand,
			p.price,
			p.tags,
			p.status,
			p.created_at,
			pv.embedding,
			1 - (pv.embedding <=> $1) as similarity,
			pv.weight
		FROM product_vectors pv
		JOIN unified_products p ON p.id = pv.product_id
		WHERE p.status = 'active'
		AND ($2::uuid IS NULL OR p.id != $2)
	`

	args := []interface{}{req.Embedding, req.ExcludeID}
	argIdx := 3

	// Add filters
	if filters != nil {
		if filters.Category != "" {
			query += fmt.Sprintf(" AND p.category_l1 = $%d", argIdx)
			args = append(args, filters.Category)
			argIdx++
		}
		if len(filters.Brands) > 0 {
			query += fmt.Sprintf(" AND p.brand = ANY($%d)", argIdx)
			args = append(args, filters.Brands)
			argIdx++
		}
		if filters.MinPrice > 0 {
			query += fmt.Sprintf(" AND p.price >= $%d", argIdx)
			args = append(args, filters.MinPrice)
			argIdx++
		}
		if filters.MaxPrice > 0 {
			query += fmt.Sprintf(" AND p.price <= $%d", argIdx)
			args = append(args, filters.MaxPrice)
			argIdx++
		}
	}

	query += fmt.Sprintf(`
		ORDER BY (pv.embedding <=> $1) * CASE WHEN pv.weight IS NULL THEN 1 ELSE pv.weight END
		LIMIT $%d`, argIdx)
	args = append(args, req.TopK)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("hybrid query: %w", err)
	}
	defer rows.Close()

	var results []*SearchResult
	for rows.Next() {
		var r SearchResult
		var p Product
		var similarity, weight float64

		err := rows.Scan(
			&p.ProductID,
			&p.Name,
			&p.Description,
			&p.CategoryL1,
			&p.CategoryL2,
			&p.Brand,
			&p.Price,
			&p.Tags,
			&p.Status,
			&p.CreatedAt,
			&p.Embedding,
			&similarity,
			&weight,
		)
		if err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}

		r.Product = &p
		r.Score = similarity * weight
		r.Similarity = similarity
		results = append(results, &r)
	}

	return results, rows.Err()
}
