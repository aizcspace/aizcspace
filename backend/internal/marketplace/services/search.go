// Package services provides business logic for the marketplace search system.
package services

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"gaas-platform/backend/internal/marketplace/models"
)

// SearchFilters represents filters for searching resources
type SearchFilters struct {
	Type           models.ResourceType
	Category       string
	PriceMin       int64
	PriceMax       int64
	PriceModel     models.PriceModel
	RatingMin      float64
	Status         models.ResourceStatus
	OwnerID        string
	Tags           []string
	SortBy         string
	SortOrder      string
	UseAIRanking   bool
	ExcludeOwned   bool
	UserID         string // For personalized results
}

// SearchResult represents a search result
type SearchResult struct {
	Resources []*models.Resource
	Total     int64
	Page      int
	PageSize  int
}

// ResourceSearchRepository defines the interface for resource search
type ResourceSearchRepository interface {
	Search(ctx context.Context, query string, filters SearchFilters, offset, limit int) ([]*models.Resource, int64, error)
	FullTextSearch(ctx context.Context, query string, filters SearchFilters, offset, limit int) ([]*models.Resource, int64, error)
	GetByID(ctx context.Context, id string) (*models.Resource, error)
}

// AIService defines the interface for AI-powered features
type AIService interface {
	RankResults(ctx context.Context, query string, resources []*models.Resource) ([]*models.Resource, error)
	RecommendResources(ctx context.Context, userID string, history []string, limit int) ([]string, error)
	GenerateSearchSuggestions(ctx context.Context, query string) ([]string, error)
	AnalyzeQuery(ctx context.Context, query string) (*QueryAnalysis, error)
}

// QueryAnalysis represents the analysis of a search query
type QueryAnalysis struct {
	Intent       string            `json:"intent"`
	Entities     []string          `json:"entities"`
	Categories   []string          `json:"categories"`
	PriceRange   *PriceRange       `json:"price_range,omitempty"`
	Tags         []string          `json:"tags"`
	ResourceType models.ResourceType `json:"resource_type,omitempty"`
}

// PriceRange represents a price range
type PriceRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

// SearchService handles search operations in the marketplace
type SearchService struct {
	resourceRepo ResourceSearchRepository
	aiService    AIService
}

// NewSearchService creates a new search service
func NewSearchService(
	resourceRepo ResourceSearchRepository,
	aiService AIService,
) *SearchService {
	return &SearchService{
		resourceRepo: resourceRepo,
		aiService:    aiService,
	}
}

// Search searches for resources
func (s *SearchService) Search(
	ctx context.Context,
	query string,
	filters SearchFilters,
	page int,
	pageSize int,
) (*SearchResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize

	var resources []*models.Resource
	var total int64
	var err error

	// Use full-text search if query is provided
	if query != "" {
		// Analyze query with AI if available
		if s.aiService != nil {
			analysis, err := s.aiService.AnalyzeQuery(ctx, query)
			if err == nil && analysis != nil {
				// Enhance filters with AI analysis
				s.enhanceFiltersWithAI(filters, analysis)
			}
		}

		resources, total, err = s.resourceRepo.FullTextSearch(ctx, query, filters, offset, pageSize)
	} else {
		resources, total, err = s.resourceRepo.Search(ctx, "", filters, offset, pageSize)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to search resources: %w", err)
	}

	// AI ranking if enabled
	if filters.UseAIRanking && s.aiService != nil && len(resources) > 0 {
		ranked, err := s.aiService.RankResults(ctx, query, resources)
		if err == nil {
			resources = ranked
		}
	}

	return &SearchResult{
		Resources: resources,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}, nil
}

// GetRecommendations gets AI-powered recommendations for a user
func (s *SearchService) GetRecommendations(
	ctx context.Context,
	userID string,
	limit int,
) ([]*models.Resource, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	// Get user's purchase/download history
	// For now, we'll use a simple approach based on popular resources
	// In production, this would use collaborative filtering or content-based filtering

	var recommendations []*models.Resource

	if s.aiService != nil {
		// Get recommended resource IDs from AI service
		resourceIDs, err := s.aiService.RecommendResources(ctx, userID, nil, limit)
		if err == nil && len(resourceIDs) > 0 {
			// Fetch resources by IDs
			for _, id := range resourceIDs {
				resource, err := s.resourceRepo.GetByID(ctx, id)
				if err == nil && resource != nil {
					recommendations = append(recommendations, &models.Resource{
						ID:   resource.ID,
						Name: resource.Name,
						// Type field is not available in services.Resource
					})
				}
			}
		}
	}

	// Fallback to popular resources if AI recommendations are not available
	if len(recommendations) == 0 {
		filters := SearchFilters{
			Status:    models.ResourceStatusApproved,
			SortBy:    "downloads",
			SortOrder: "desc",
		}
		resources, _, err := s.resourceRepo.Search(ctx, "", filters, 0, limit)
		if err != nil {
			return nil, fmt.Errorf("failed to get popular resources: %w", err)
		}
		recommendations = resources
	}

	return recommendations, nil
}

// GetTrending gets trending resources
func (s *SearchService) GetTrending(
	ctx context.Context,
	resourceType models.ResourceType,
	limit int,
) ([]*models.Resource, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	filters := SearchFilters{
		Type:      resourceType,
		Status:    models.ResourceStatusApproved,
		SortBy:    "trending",
		SortOrder: "desc",
	}

	resources, _, err := s.resourceRepo.Search(ctx, "", filters, 0, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get trending resources: %w", err)
	}

	return resources, nil
}

// GetNewArrivals gets new arrival resources
func (s *SearchService) GetNewArrivals(
	ctx context.Context,
	resourceType models.ResourceType,
	limit int,
) ([]*models.Resource, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	filters := SearchFilters{
		Type:      resourceType,
		Status:    models.ResourceStatusApproved,
		SortBy:    "created_at",
		SortOrder: "desc",
	}

	resources, _, err := s.resourceRepo.Search(ctx, "", filters, 0, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get new arrivals: %w", err)
	}

	return resources, nil
}

// GetFeatured gets featured resources
func (s *SearchService) GetFeatured(
	ctx context.Context,
	resourceType models.ResourceType,
	limit int,
) ([]*models.Resource, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	// This would typically query a featured collection
	// For now, use highly rated resources
	filters := SearchFilters{
		Type:      resourceType,
		Status:    models.ResourceStatusApproved,
		RatingMin: 4.0,
		SortBy:    "rating",
		SortOrder: "desc",
	}

	resources, _, err := s.resourceRepo.Search(ctx, "", filters, 0, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get featured resources: %w", err)
	}

	return resources, nil
}

// GetSearchSuggestions gets search suggestions for autocomplete
func (s *SearchService) GetSearchSuggestions(
	ctx context.Context,
	query string,
	limit int,
) ([]string, error) {
	if limit <= 0 {
		limit = 10
	}

	if s.aiService != nil {
		suggestions, err := s.aiService.GenerateSearchSuggestions(ctx, query)
		if err == nil {
			return suggestions, nil
		}
	}

	// Fallback to simple suggestions based on popular searches
	return s.getPopularSearchSuggestions(query, limit), nil
}

// GetCategories gets all available categories
func (s *SearchService) GetCategories(ctx context.Context) ([]string, error) {
	// This would typically query a categories table
	// For now, return default categories
	return []string{
		"AI/ML",
		"Data Processing",
		"Automation",
		"Integration",
		"Developer Tools",
		"Productivity",
		"Analytics",
		"Communication",
		"Finance",
		"Other",
	}, nil
}

// GetTags gets popular tags
func (s *SearchService) GetTags(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 20
	}

	// This would typically query tags from the database
	// For now, return default tags
	return []string{
		"llm",
		"api",
		"automation",
		"workflow",
		"chatbot",
		"data",
		"integration",
		"python",
		"javascript",
		"go",
		"rust",
		"mcp",
		"rag",
		"agent",
	}, nil
}

// enhanceFiltersWithAI enhances search filters based on AI query analysis
func (s *SearchService) enhanceFiltersWithAI(filters SearchFilters, analysis *QueryAnalysis) SearchFilters {
	if analysis.ResourceType != "" && filters.Type == "" {
		filters.Type = analysis.ResourceType
	}

	if len(analysis.Categories) > 0 && filters.Category == "" {
		filters.Category = analysis.Categories[0]
	}

	if analysis.PriceRange != nil {
		if filters.PriceMin == 0 {
			filters.PriceMin = analysis.PriceRange.Min
		}
		if filters.PriceMax == 0 {
			filters.PriceMax = analysis.PriceRange.Max
		}
	}

	if len(analysis.Tags) > 0 && len(filters.Tags) == 0 {
		filters.Tags = analysis.Tags
	}

	return filters
}

// getPopularSearchSuggestions returns popular search suggestions
func (s *SearchService) getPopularSearchSuggestions(query string, limit int) []string {
	popularSearches := []string{
		"OpenAI",
		"Claude",
		"GPT",
		"workflow",
		"automation",
		"API",
		"MCP",
		"RAG",
		"agent",
		"chatbot",
	}

	if query == "" {
		if limit > len(popularSearches) {
			limit = len(popularSearches)
		}
		return popularSearches[:limit]
	}

	// Filter suggestions based on query
	var suggestions []string
	queryLower := strings.ToLower(query)
	for _, search := range popularSearches {
		if strings.Contains(strings.ToLower(search), queryLower) {
			suggestions = append(suggestions, search)
			if len(suggestions) >= limit {
				break
			}
		}
	}

	return suggestions
}

// SortResources sorts resources based on the specified criteria
func SortResources(resources []*models.Resource, sortBy, sortOrder string) {
	less := func(i, j int) bool {
		a, b := resources[i], resources[j]

		switch sortBy {
		case "price":
			if sortOrder == "asc" {
				return a.Price < b.Price
			}
			return a.Price > b.Price
		case "rating":
			if sortOrder == "asc" {
				return a.Rating < b.Rating
			}
			return a.Rating > b.Rating
		case "downloads":
			if sortOrder == "asc" {
				return a.Downloads < b.Downloads
			}
			return a.Downloads > b.Downloads
		case "created_at":
			if sortOrder == "asc" {
				return a.CreatedAt.Before(b.CreatedAt)
			}
			return a.CreatedAt.After(b.CreatedAt)
		default:
			// Default to relevance (downloads + rating)
			scoreA := a.Downloads + int64(a.Rating*100)
			scoreB := b.Downloads + int64(b.Rating*100)
			if sortOrder == "asc" {
				return scoreA < scoreB
			}
			return scoreA > scoreB
		}
	}

	sort.Slice(resources, less)
}
