package engine

import (
	"context"
	"fmt"
	"log"

	"gaas-platform/backend/internal/matching/intent"
	"gaas-platform/backend/internal/matching/profile"
	"gaas-platform/backend/internal/matching/ranking"
	"gaas-platform/backend/internal/matching/trigger"
	"gaas-platform/backend/internal/matching/vector"
)

// Config holds matching engine configuration
type Config struct {
	VectorSvc   *vector.VectorService
	IntentSvc   *intent.IntentService
	ProfileSvc  *profile.ProfileService
	RankingSvc  *ranking.RankingService
	TriggerSvc  *trigger.TriggerService
	MaxRetrieve int
	MinScore    float64
	RankTopK    int
}

// MatchingEngine is the core matching engine
type MatchingEngine struct {
	config     *Config
	vectorSvc  *vector.VectorService
	intentSvc  *intent.IntentService
	profileSvc *profile.ProfileService
	rankingSvc *ranking.RankingService
	triggerSvc *trigger.TriggerService
}

// New creates a new matching engine
func New(ctx context.Context, cfg *Config) (*MatchingEngine, error) {
	if cfg.MaxRetrieve <= 0 {
		cfg.MaxRetrieve = 100
	}
	if cfg.MinScore <= 0 {
		cfg.MinScore = 0.5
	}
	if cfg.RankTopK <= 0 {
		cfg.RankTopK = 20
	}

	return &MatchingEngine{
		config:     cfg,
		vectorSvc:  cfg.VectorSvc,
		intentSvc:  cfg.IntentSvc,
		profileSvc: cfg.ProfileSvc,
		rankingSvc: cfg.RankingSvc,
		triggerSvc: cfg.TriggerSvc,
	}, nil
}

// MatchRequest represents a matching request
type MatchRequest struct {
	UserID   string
	Query    string
	Limit    int
	Category string
	Filters  *SearchFilters
}

// SearchFilters holds search filters
type SearchFilters struct {
	Category   string
	Brands     []string
	MinPrice   int64
	MaxPrice   int64
	Attributes map[string][]string
}

// MatchResponse represents a matching response
type MatchResponse struct {
	Products []MatchResult
	Intent  intent.Intent
	Query   string
}

// MatchResult represents a single match result
type MatchResult struct {
	ProductID   string
	Name        string
	Description string
	Category    string
	Price       int64
	Score       float64
	Reason      string
	Embedding   []float32
}

// Match performs matching for a request
func (e *MatchingEngine) Match(ctx context.Context, req *MatchRequest) (*MatchResponse, error) {
	// Step 1: Intent understanding
	parsed, err := e.intentSvc.Parse(ctx, req.Query)
	if err != nil {
		return nil, fmt.Errorf("intent parsing: %w", err)
	}

	// Step 2: Vector search (Tier 1 - fast recall)
	candidates, err := e.vectorSvc.Search(ctx, &vector.SearchRequest{
		Query:     parsed.QueryText,
		TopK:      e.config.MaxRetrieve,
		Filters:   req.Filters,
		Embedding: nil, // Will be generated from query
	})
	if err != nil {
		return nil, fmt.Errorf("vector search: %w", err)
	}

	// Step 3: Get user profile for personalization
	var userProfile *profile.UserProfile
	if req.UserID != "" {
		userProfile, _ = e.profileSvc.GetUserProfile(ctx, req.UserID)
	}

	// Step 4: Hybrid ranking (Tier 2 + 3)
	limit := req.Limit
	if limit <= 0 {
		limit = e.config.RankTopK
	}

	ranked, err := e.rankingSvc.Rank(ctx, &ranking.RankRequest{
		Query:       req.Query,
		Candidates:  candidates,
		UserProfile: userProfile,
		TopK:        limit,
		Intent:      parsed.Intent,
		Filters:     req.Filters,
	})
	if err != nil {
		return nil, fmt.Errorf("ranking: %w", err)
	}

	// Build response
	results := make([]MatchResult, len(ranked.Items))
	for i, item := range ranked.Items {
		results[i] = MatchResult{
			ProductID:   item.Product.ProductID,
			Name:        item.Product.Name,
			Description: item.Product.Description,
			Category:    item.Product.CategoryL1,
			Price:       item.Product.Price,
			Score:       item.Score,
			Reason:      item.Reason,
			Embedding:   item.Product.Embedding,
		}
	}

	return &MatchResponse{
		Products: results,
		Intent:   parsed.Intent,
		Query:    req.Query,
	}, nil
}

// Recommend performs personalized recommendation
func (e *MatchingEngine) Recommend(ctx context.Context, userID string, limit int) (*MatchResponse, error) {
	// Get user profile
	// Get user profile (used for personalization)
	_, err := e.profileSvc.GetUserProfile(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user profile: %w", err)
	}

	// Build recommendation request
	recommendReq := &MatchRequest{
		UserID: userID,
		Query:  "personalized recommendation",
		Limit:  limit,
	}

	return e.Match(ctx, recommendReq)
}

// FindSimilar finds similar products
func (e *MatchingEngine) FindSimilar(ctx context.Context, productID string, limit int) ([]MatchResult, error) {
	candidates, err := e.vectorSvc.FindSimilar(ctx, productID, limit)
	if err != nil {
		return nil, fmt.Errorf("find similar: %w", err)
	}

	results := make([]MatchResult, len(candidates))
	for i, c := range candidates {
		results[i] = MatchResult{
			ProductID:   c.Product.ProductID,
			Name:        c.Product.Name,
			Description: c.Product.Description,
			Category:    c.Product.CategoryL1,
			Price:       c.Product.Price,
			Score:       c.Score,
		}
	}

	return results, nil
}

// FindSimilarUsersByInterest finds users with similar interests
func (e *MatchingEngine) FindSimilarUsersByInterest(ctx context.Context, embedding []float32, limit int) ([]*profile.UserProfile, error) {
	return e.profileSvc.FindSimilarUsers(ctx, embedding, limit)
}

// AdjustProductWeight adjusts product weight for hot products
func (e *MatchingEngine) AdjustProductWeight(ctx context.Context, productID string, weight float64) error {
	return e.vectorSvc.AdjustWeight(ctx, productID, weight)
}

// TriggerMarketing triggers marketing workflow
func (e *MatchingEngine) TriggerMarketing(ctx context.Context, product *vector.Product, triggerType string) error {
	triggerProduct := &trigger.Product{
		ProductID: product.ProductID,
		Name:      product.Name,
		Brand:     product.Brand,
		Price:     product.Price,
		Stock:     product.Stock,
		Rating:    product.Rating,
		SalesCount: product.SalesCount,
		CategoryL1: product.CategoryL1,
		Tags:      product.Tags,
		Embedding: product.Embedding,
	}
	return e.triggerSvc.Trigger(ctx, &trigger.TriggerRequest{
		Type:     triggerType,
		Products: []*trigger.Product{triggerProduct},
	})
}

// NotifyUser sends notification to user
func (e *MatchingEngine) NotifyUser(ctx context.Context, notification *trigger.Notification) error {
	log.Printf("[Trigger] Notify user %s: %s - %s", notification.UserID, notification.Title, notification.Content)
	return nil
}

// OnNewProduct handles new product event
func (e *MatchingEngine) OnNewProduct(ctx context.Context, product *vector.Product) error {
	// Index new product
	if err := e.vectorSvc.IndexProduct(ctx, product); err != nil {
		return fmt.Errorf("index product: %w", err)
	}

	// Trigger new product marketing
	triggerProduct := &trigger.Product{
		ProductID: product.ProductID,
		Name:      product.Name,
		Brand:     product.Brand,
		Price:     product.Price,
		Stock:     product.Stock,
		Rating:    product.Rating,
		SalesCount: product.SalesCount,
		CategoryL1: product.CategoryL1,
		Tags:      product.Tags,
		Embedding: product.Embedding,
	}
	return e.triggerSvc.OnNewProduct(ctx, triggerProduct)
}

// OnProductHot handles hot product event
func (e *MatchingEngine) OnProductHot(ctx context.Context, productID string) error {
	product, err := e.vectorSvc.GetProduct(ctx, productID)
	if err != nil {
		return fmt.Errorf("get product: %w", err)
	}

	triggerProduct := &trigger.Product{
		ProductID: product.ProductID,
		Name:      product.Name,
		Brand:     product.Brand,
		Price:     product.Price,
		Stock:     product.Stock,
		Rating:    product.Rating,
		SalesCount: product.SalesCount,
		CategoryL1: product.CategoryL1,
		Tags:      product.Tags,
		Embedding: product.Embedding,
	}
	return e.triggerSvc.OnProductHot(ctx, triggerProduct)
}

// GetProduct gets product by ID
func (e *MatchingEngine) GetProduct(ctx context.Context, productID string) (*vector.Product, error) {
	return e.vectorSvc.GetProduct(ctx, productID)
}

// ParseIntent parses user intent from a query
func (e *MatchingEngine) ParseIntent(ctx context.Context, query string) (*intent.ParsedQuery, error) {
	return e.intentSvc.Parse(ctx, query)
}

// GetUserProfile retrieves a user profile
func (e *MatchingEngine) GetUserProfile(ctx context.Context, userID string) (*profile.UserProfile, error) {
	return e.profileSvc.GetUserProfile(ctx, userID)
}

// DeleteProduct deletes a product from the index
func (e *MatchingEngine) DeleteProduct(ctx context.Context, productID string) error {
	return e.vectorSvc.DeleteProduct(ctx, productID)
}

// RebuildIndex rebuilds the search indexes
func (e *MatchingEngine) RebuildIndex(ctx context.Context) error {
	return e.vectorSvc.RebuildIndex(ctx)
}

// FindBundle finds product bundles using similar products as fallback
func (e *MatchingEngine) FindBundle(ctx context.Context, productID string, limit int) ([]MatchResult, error) {
	// Use similar products as bundle candidates (fallback strategy)
	return e.FindSimilar(ctx, productID, limit)
}

// WarmUp preloads necessary data
func (e *MatchingEngine) WarmUp(ctx context.Context) error {
	if err := e.vectorSvc.WarmUp(ctx); err != nil {
		return fmt.Errorf("warmup vector: %w", err)
	}
	return nil
}
