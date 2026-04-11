// Package ranking provides hybrid ranking services
package ranking

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"gaas-platform/backend/internal/matching/intent"
	"gaas-platform/backend/internal/matching/profile"
	"gaas-platform/backend/internal/matching/vector"
)

// Config holds ranking service configuration
type Config struct {
	LLMAPIKey     string
	LLMBaseURL    string
	RerankerModel string
}

// RankingService provides hybrid ranking services
type RankingService struct {
	config           *Config
	relevanceScorer  *RelevanceScorer
	qualityScorer    *QualityScorer
	popularityScorer *PopularityScorer
	reranker         *Reranker
}

// New creates a new ranking service
func New(ctx context.Context, cfg *Config) (*RankingService, error) {
	svc := &RankingService{
		config:           cfg,
		relevanceScorer:  NewRelevanceScorer(),
		qualityScorer:    NewQualityScorer(),
		popularityScorer: NewPopularityScorer(),
	}

	if cfg != nil && cfg.RerankerModel != "" {
		svc.reranker = NewReranker(cfg.RerankerModel, cfg.LLMAPIKey, cfg.LLMBaseURL)
	}

	return svc, nil
}

// RankRequest represents a ranking request
type RankRequest struct {
	Query       string
	Candidates  []*vector.Product
	UserProfile *profile.UserProfile
	TopK        int
	Intent      intent.Intent
	Filters     interface{}
}

// RankResponse represents a ranking response
type RankResponse struct {
	Items []*RankedItem
}

// RankedItem represents a ranked product
type RankedItem struct {
	Product *vector.Product
	Score   float64
	Reason  string
}

// UserPreferences represents user preferences
type UserPreferences struct {
	UserID               string
	PreferredCategories  []string
	PreferredPriceRange  *profile.PriceRange
	BrandPreferences     []string
}

// Rank performs hybrid ranking on candidates
func (s *RankingService) Rank(ctx context.Context, req *RankRequest) (*RankResponse, error) {
	if req.TopK <= 0 {
		req.TopK = 20
	}

	// Get user preferences
	var userPrefs *UserPreferences
	if req.UserProfile != nil {
		userPrefs = &UserPreferences{
			PreferredCategories: req.UserProfile.PreferredCategories,
			PreferredPriceRange: req.UserProfile.PreferredPriceRange,
			BrandPreferences:    req.UserProfile.BrandPreferences,
			UserID:              req.UserProfile.UserID,
		}
	}

	scored := make([]*scoredItem, 0, len(req.Candidates))
	for _, p := range req.Candidates {
		// 1. Relevance score (vector similarity)
		relevance := s.relevanceScorer.Score(req.Query, p)

		// 2. Quality score (rating, reviews, sales)
		quality := s.qualityScorer.Score(p)

		// 3. Popularity score (real-time + historical)
		popularity := s.popularityScorer.Score(p)

		// 4. User preference bonus
		preference := getUserPreferenceBonus(p, userPrefs)

		// 5. Business bonus (new product, promoted)
		business := getBusinessBonus(p)

		// Combined score: relevance * 0.4 + quality * 0.2 + popularity * 0.2 + preference * 0.1 + business * 0.1
		total := relevance*0.4 + quality*0.2 + popularity*0.2 + preference*0.1 + business*0.1

		scored = append(scored, &scoredItem{
			Product:    p,
			Score:      total,
			Relevance:  relevance,
			Quality:    quality,
			Popularity: popularity,
			Preference: preference,
			Business:   business,
		})
	}

	// Sort by score descending
	sortByScore(scored)

	// Build ranked items
	items := make([]*RankedItem, len(scored))
	for i, sc := range scored {
		items[i] = &RankedItem{
			Product: sc.Product,
			Score:   sc.Score,
			Reason:  formatReason(sc),
		}
	}

	// Apply reranker if available
	if s.reranker != nil && len(items) > 0 && req.Intent != "" {
		reranked, err := s.reranker.Rerank(ctx, req.Query, items, req.TopK)
		if err == nil {
			items = reranked
		}
	} else if len(items) > req.TopK {
		items = items[:req.TopK]
	}

	return &RankResponse{Items: items}, nil
}

// sortByScore sorts by score descending
func sortByScore(items []*scoredItem) {
	for i := 0; i < len(items)-1; i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].Score > items[i].Score {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

// WarmUp preloads ranking models
func (s *RankingService) WarmUp(ctx context.Context) error {
	return nil
}

type scoredItem struct {
	Product    *vector.Product
	Score      float64
	Relevance  float64
	Quality    float64
	Popularity float64
	Preference float64
	Business   float64
}

func formatReason(sc *scoredItem) string {
	return fmt.Sprintf("相关性:%.2f + 质量:%.2f + 热度:%.2f + 偏好:%.2f + 商业:%.2f",
		sc.Relevance, sc.Quality, sc.Popularity, sc.Preference, sc.Business)
}

// Product scoring helpers (used by scorers)

func getUserPreferenceBonus(product *vector.Product, prefs *UserPreferences) float64 {
	if product == nil || prefs == nil {
		return 0
	}

	var bonus float64

	// Category preference
	for _, cat := range prefs.PreferredCategories {
		if product.CategoryL1 == cat || product.CategoryL2 == cat {
			bonus += 0.1
			break
		}
	}

	// Price range preference
	if prefs.PreferredPriceRange != nil {
		if product.Price >= prefs.PreferredPriceRange.Min &&
			product.Price <= prefs.PreferredPriceRange.Max {
			bonus += 0.05
		}
	}

	// Brand preference
	for _, brand := range prefs.BrandPreferences {
		if strings.EqualFold(product.Brand, brand) {
			bonus += 0.05
			break
		}
	}

	return math.Min(bonus, 0.2) // Cap at 0.2
}

func getBusinessBonus(product *vector.Product) float64 {
	if product == nil {
		return 0
	}

	var bonus float64

	// New product bonus (within 7 days)
	createdTime := time.Unix(product.CreatedAt/1000, 0)
	if !createdTime.IsZero() && time.Since(createdTime).Hours() < 24*7 {
		bonus += 0.1
	}

	// Promoted product
	if product.IsPromoted {
		bonus += 0.15
	}

	// High quality bonus
	if product.Rating >= 4.5 && product.ReviewCount > 100 {
		bonus += 0.05
	}

	return bonus
}
