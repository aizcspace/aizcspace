package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"gaas-platform/backend/internal/marketplace/models"
)

// Mock implementations for Search Service
type mockResourceSearchRepository struct {
	mock.Mock
}

func (m *mockResourceSearchRepository) Search(ctx context.Context, query string, filters SearchFilters, offset, limit int) ([]*models.Resource, int64, error) {
	args := m.Called(ctx, query, filters, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.Resource), args.Get(1).(int64), args.Error(2)
}

func (m *mockResourceSearchRepository) FullTextSearch(ctx context.Context, query string, filters SearchFilters, offset, limit int) ([]*models.Resource, int64, error) {
	args := m.Called(ctx, query, filters, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.Resource), args.Get(1).(int64), args.Error(2)
}

func (m *mockResourceSearchRepository) GetByID(ctx context.Context, id string) (*models.Resource, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Resource), args.Error(1)
}

type mockAIService struct {
	mock.Mock
}

func (m *mockAIService) RankResults(ctx context.Context, query string, resources []*models.Resource) ([]*models.Resource, error) {
	args := m.Called(ctx, query, resources)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Resource), args.Error(1)
}

func (m *mockAIService) RecommendResources(ctx context.Context, userID string, history []string, limit int) ([]string, error) {
	args := m.Called(ctx, userID, history, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *mockAIService) GenerateSearchSuggestions(ctx context.Context, query string) ([]string, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *mockAIService) AnalyzeQuery(ctx context.Context, query string) (*QueryAnalysis, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QueryAnalysis), args.Error(1)
}

func setupSearchService() (*SearchService, *mockResourceSearchRepository, *mockAIService) {
	resourceRepo := new(mockResourceSearchRepository)
	aiService := new(mockAIService)

	service := NewSearchService(resourceRepo, aiService)

	return service, resourceRepo, aiService
}

func TestSearchService_Search_Success(t *testing.T) {
	service, resourceRepo, _ := setupSearchService()
	ctx := context.Background()

	resources := []*models.Resource{
		{
			ID:   "resource-1",
			Name: "Test Resource 1",
			Type: models.ResourceTypeSkill,
		},
		{
			ID:   "resource-2",
			Name: "Test Resource 2",
			Type: models.ResourceTypeAPI,
		},
	}

	filters := SearchFilters{
		Type:      models.ResourceTypeSkill,
		Status:    models.ResourceStatusApproved,
		SortBy:    "created_at",
		SortOrder: "desc",
	}

	resourceRepo.On("Search", ctx, "", filters, 0, 20).Return(resources, int64(2), nil)

	result, err := service.Search(ctx, "", filters, 1, 20)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(2), result.Total)
	assert.Equal(t, 2, len(result.Resources))
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 20, result.PageSize)

	resourceRepo.AssertExpectations(t)
}

func TestSearchService_Search_FullTextSearch(t *testing.T) {
	service, resourceRepo, aiService := setupSearchService()
	ctx := context.Background()

	resources := []*models.Resource{
		{
			ID:   "resource-1",
			Name: "AI Model GPT",
			Type: models.ResourceTypeAIModel,
		},
	}

	analysis := &QueryAnalysis{
		Intent:     "search",
		Categories: []string{"AI/ML"},
		Tags:       []string{"gpt", "ai"},
	}

	filters := SearchFilters{
		Status: models.ResourceStatusApproved,
	}

	aiService.On("AnalyzeQuery", ctx, "GPT model").Return(analysis, nil)
	resourceRepo.On("FullTextSearch", ctx, "GPT model", mock.Anything, 0, 20).Return(resources, int64(1), nil)

	result, err := service.Search(ctx, "GPT model", filters, 1, 20)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(1), result.Total)
	assert.Equal(t, 1, len(result.Resources))

	aiService.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestSearchService_Search_WithAIRanking(t *testing.T) {
	service, resourceRepo, aiService := setupSearchService()
	ctx := context.Background()

	resources := []*models.Resource{
		{
			ID:   "resource-1",
			Name: "Resource 1",
			Type: models.ResourceTypeSkill,
		},
		{
			ID:   "resource-2",
			Name: "Resource 2",
			Type: models.ResourceTypeSkill,
		},
	}

	rankedResources := []*models.Resource{
		resources[1], // Swapped order
		resources[0],
	}

	filters := SearchFilters{
		Status:       models.ResourceStatusApproved,
		UseAIRanking: true,
	}

	analysis := &QueryAnalysis{
		Intent: "search",
	}

	aiService.On("AnalyzeQuery", ctx, "skill").Return(analysis, nil)
	resourceRepo.On("FullTextSearch", ctx, "skill", filters, 0, 20).Return(resources, int64(2), nil)
	aiService.On("RankResults", ctx, "skill", resources).Return(rankedResources, nil)

	result, err := service.Search(ctx, "skill", filters, 1, 20)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, rankedResources[0].ID, result.Resources[0].ID)

	aiService.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestSearchService_Search_InvalidPage(t *testing.T) {
	service, resourceRepo, _ := setupSearchService()
	ctx := context.Background()

	filters := SearchFilters{}

	resourceRepo.On("Search", ctx, "", filters, 0, 20).Return([]*models.Resource{}, int64(0), nil)

	result, err := service.Search(ctx, "", filters, 0, 20)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, result.Page) // Should default to 1

	resourceRepo.AssertExpectations(t)
}

func TestSearchService_Search_MaxPageSize(t *testing.T) {
	service, resourceRepo, _ := setupSearchService()
	ctx := context.Background()

	filters := SearchFilters{}

	resourceRepo.On("Search", ctx, "", filters, 0, 100).Return([]*models.Resource{}, int64(0), nil)

	result, err := service.Search(ctx, "", filters, 1, 1000) // Request 1000, should be capped at 100

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 100, result.PageSize) // Should be capped at 100

	resourceRepo.AssertExpectations(t)
}

func TestSearchService_Search_RepositoryError(t *testing.T) {
	service, resourceRepo, _ := setupSearchService()
	ctx := context.Background()

	filters := SearchFilters{}

	resourceRepo.On("Search", ctx, "", filters, 0, 20).Return(nil, int64(0), errors.New("database error"))

	result, err := service.Search(ctx, "", filters, 1, 20)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to search resources")

	resourceRepo.AssertExpectations(t)
}

func TestSearchService_GetRecommendations_WithAI(t *testing.T) {
	service, resourceRepo, aiService := setupSearchService()
	ctx := context.Background()

	resourceIDs := []string{"resource-1", "resource-2"}

	aiService.On("RecommendResources", ctx, "user-1", []string(nil), 10).Return(resourceIDs, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(&models.Resource{ID: "resource-1", Name: "Resource 1"}, nil)
	resourceRepo.On("GetByID", ctx, "resource-2").Return(&models.Resource{ID: "resource-2", Name: "Resource 2"}, nil)

	result, err := service.GetRecommendations(ctx, "user-1", 10)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 2, len(result))

	aiService.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestSearchService_GetRecommendations_FallbackToPopular(t *testing.T) {
	service, resourceRepo, aiService := setupSearchService()
	ctx := context.Background()

	aiService.On("RecommendResources", ctx, "user-1", []string(nil), 10).Return([]string{}, nil)

	popularResources := []*models.Resource{
		{
			ID:   "resource-1",
			Name: "Popular Resource 1",
			Type: models.ResourceTypeSkill,
		},
	}

	resourceRepo.On("Search", ctx, "", mock.Anything, 0, 10).Return(popularResources, int64(1), nil)

	result, err := service.GetRecommendations(ctx, "user-1", 10)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, len(result))

	aiService.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestSearchService_GetRecommendations_InvalidLimit(t *testing.T) {
	service, resourceRepo, aiService := setupSearchService()
	ctx := context.Background()

	aiService.On("RecommendResources", ctx, "user-1", []string(nil), 10).Return([]string{}, nil)
	resourceRepo.On("Search", ctx, "", mock.Anything, 0, 10).Return([]*models.Resource{}, int64(0), nil)

	result, err := service.GetRecommendations(ctx, "user-1", 0) // 0 should default to 10

	assert.NoError(t, err)
	assert.NotNil(t, result)

	aiService.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestSearchService_GetRecommendations_MaxLimit(t *testing.T) {
	service, resourceRepo, aiService := setupSearchService()
	ctx := context.Background()

	aiService.On("RecommendResources", ctx, "user-1", []string(nil), 50).Return([]string{}, nil)
	resourceRepo.On("Search", ctx, "", mock.Anything, 0, 50).Return([]*models.Resource{}, int64(0), nil)

	result, err := service.GetRecommendations(ctx, "user-1", 100) // 100 should be capped at 50

	assert.NoError(t, err)
	assert.NotNil(t, result)

	aiService.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestSearchService_GetTrending(t *testing.T) {
	service, resourceRepo, _ := setupSearchService()
	ctx := context.Background()

	trendingResources := []*models.Resource{
		{
			ID:   "resource-1",
			Name: "Trending Resource 1",
			Type: models.ResourceTypeSkill,
		},
	}

	resourceRepo.On("Search", ctx, "", mock.Anything, 0, 10).Return(trendingResources, int64(1), nil)

	result, err := service.GetTrending(ctx, models.ResourceTypeSkill, 10)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, len(result))

	resourceRepo.AssertExpectations(t)
}

func TestSearchService_GetTrending_InvalidLimit(t *testing.T) {
	service, resourceRepo, _ := setupSearchService()
	ctx := context.Background()

	resourceRepo.On("Search", ctx, "", mock.Anything, 0, 10).Return([]*models.Resource{}, int64(0), nil)

	result, err := service.GetTrending(ctx, models.ResourceTypeSkill, 0) // Should default to 10

	assert.NoError(t, err)
	assert.NotNil(t, result)

	resourceRepo.AssertExpectations(t)
}

func TestSearchService_GetTrending_MaxLimit(t *testing.T) {
	service, resourceRepo, _ := setupSearchService()
	ctx := context.Background()

	resourceRepo.On("Search", ctx, "", mock.Anything, 0, 50).Return([]*models.Resource{}, int64(0), nil)

	result, err := service.GetTrending(ctx, models.ResourceTypeSkill, 100) // Should be capped at 50

	assert.NoError(t, err)
	assert.NotNil(t, result)

	resourceRepo.AssertExpectations(t)
}

func TestSearchService_GetNewArrivals(t *testing.T) {
	service, resourceRepo, _ := setupSearchService()
	ctx := context.Background()

	newResources := []*models.Resource{
		{
			ID:   "resource-1",
			Name: "New Resource 1",
			Type: models.ResourceTypeSkill,
		},
	}

	resourceRepo.On("Search", ctx, "", mock.Anything, 0, 10).Return(newResources, int64(1), nil)

	result, err := service.GetNewArrivals(ctx, models.ResourceTypeSkill, 10)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, len(result))

	resourceRepo.AssertExpectations(t)
}

func TestSearchService_GetNewArrivals_RepositoryError(t *testing.T) {
	service, resourceRepo, _ := setupSearchService()
	ctx := context.Background()

	resourceRepo.On("Search", ctx, "", mock.Anything, 0, 10).Return(nil, int64(0), errors.New("database error"))

	result, err := service.GetNewArrivals(ctx, models.ResourceTypeSkill, 10)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to get new arrivals")

	resourceRepo.AssertExpectations(t)
}

func TestSearchService_GetFeatured(t *testing.T) {
	service, resourceRepo, _ := setupSearchService()
	ctx := context.Background()

	featuredResources := []*models.Resource{
		{
			ID:   "resource-1",
			Name: "Featured Resource 1",
			Type: models.ResourceTypeSkill,
			Rating: 4.5,
		},
	}

	resourceRepo.On("Search", ctx, "", mock.Anything, 0, 10).Return(featuredResources, int64(1), nil)

	result, err := service.GetFeatured(ctx, models.ResourceTypeSkill, 10)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, len(result))

	resourceRepo.AssertExpectations(t)
}

func TestSearchService_GetSearchSuggestions_WithAI(t *testing.T) {
	service, _, aiService := setupSearchService()
	ctx := context.Background()

	suggestions := []string{"GPT-4", "GPT-3.5", "GPT API"}

	aiService.On("GenerateSearchSuggestions", ctx, "gpt").Return(suggestions, nil)

	result, err := service.GetSearchSuggestions(ctx, "gpt", 10)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 3, len(result))
	assert.Equal(t, "GPT-4", result[0])

	aiService.AssertExpectations(t)
}

func TestSearchService_GetSearchSuggestions_Fallback(t *testing.T) {
	service, _, aiService := setupSearchService()
	ctx := context.Background()

	aiService.On("GenerateSearchSuggestions", ctx, "gpt").Return(nil, errors.New("AI service unavailable"))

	result, err := service.GetSearchSuggestions(ctx, "gpt", 10)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, len(result) > 0)

	aiService.AssertExpectations(t)
}

func TestSearchService_GetCategories(t *testing.T) {
	service, _, _ := setupSearchService()
	ctx := context.Background()

	result, err := service.GetCategories(ctx)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, len(result) > 0)
	assert.Contains(t, result, "AI/ML")
	assert.Contains(t, result, "Developer Tools")
}

func TestSearchService_GetTags(t *testing.T) {
	service, _, _ := setupSearchService()
	ctx := context.Background()

	result, err := service.GetTags(ctx, 10)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, len(result) > 0)
	assert.Contains(t, result, "llm")
	assert.Contains(t, result, "api")
}

func TestSearchService_enhanceFiltersWithAI(t *testing.T) {
	service, _, _ := setupSearchService()

	tests := []struct {
		name     string
		filters  SearchFilters
		analysis *QueryAnalysis
		expected SearchFilters
	}{
		{
			name: "set resource type",
			filters: SearchFilters{
				Type: "",
			},
			analysis: &QueryAnalysis{
				ResourceType: models.ResourceTypeSkill,
			},
			expected: SearchFilters{
				Type: models.ResourceTypeSkill,
			},
		},
		{
			name: "set category",
			filters: SearchFilters{
				Category: "",
			},
			analysis: &QueryAnalysis{
				Categories: []string{"AI/ML", "Data Processing"},
			},
			expected: SearchFilters{
				Category: "AI/ML",
			},
		},
		{
			name: "set price range",
			filters: SearchFilters{
				PriceMin: 0,
				PriceMax: 0,
			},
			analysis: &QueryAnalysis{
				PriceRange: &PriceRange{
					Min: 100,
					Max: 1000,
				},
			},
			expected: SearchFilters{
				PriceMin: 100,
				PriceMax: 1000,
			},
		},
		{
			name: "set tags",
			filters: SearchFilters{
				Tags: []string{},
			},
			analysis: &QueryAnalysis{
				Tags: []string{"gpt", "ai"},
			},
			expected: SearchFilters{
				Tags: []string{"gpt", "ai"},
			},
		},
		{
			name: "preserve existing filters",
			filters: SearchFilters{
				Type:     models.ResourceTypeAPI,
				Category: "Existing",
				PriceMin: 500,
				PriceMax: 2000,
				Tags:     []string{"existing"},
			},
			analysis: &QueryAnalysis{
				ResourceType: models.ResourceTypeSkill,
				Categories:   []string{"New"},
				PriceRange: &PriceRange{
					Min: 100,
					Max: 1000,
				},
				Tags: []string{"new"},
			},
			expected: SearchFilters{
				Type:     models.ResourceTypeAPI, // Preserved
				Category: "Existing",            // Preserved
				PriceMin: 500,                    // Preserved
				PriceMax: 2000,                   // Preserved
				Tags:     []string{"existing"},    // Preserved
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.enhanceFiltersWithAI(tt.filters, tt.analysis)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSortResources(t *testing.T) {
	resources := []*models.Resource{
		{
			ID:        "resource-1",
			Name:      "Resource 1",
			Price:     100,
			Rating:    3.5,
			Downloads: 50,
		},
		{
			ID:        "resource-2",
			Name:      "Resource 2",
			Price:     50,
			Rating:    4.5,
			Downloads: 100,
		},
		{
			ID:        "resource-3",
			Name:      "Resource 3",
			Price:     200,
			Rating:    5.0,
			Downloads: 25,
		},
	}

	tests := []struct {
		name      string
		sortBy    string
		sortOrder string
		expected  []string
	}{
		{
			name:      "sort by price ascending",
			sortBy:    "price",
			sortOrder: "asc",
			expected:  []string{"resource-2", "resource-1", "resource-3"},
		},
		{
			name:      "sort by price descending",
			sortBy:    "price",
			sortOrder: "desc",
			expected:  []string{"resource-3", "resource-1", "resource-2"},
		},
		{
			name:      "sort by rating ascending",
			sortBy:    "rating",
			sortOrder: "asc",
			expected:  []string{"resource-1", "resource-2", "resource-3"},
		},
		{
			name:      "sort by rating descending",
			sortBy:    "rating",
			sortOrder: "desc",
			expected:  []string{"resource-3", "resource-2", "resource-1"},
		},
		{
			name:      "sort by downloads ascending",
			sortBy:    "downloads",
			sortOrder: "asc",
			expected:  []string{"resource-3", "resource-1", "resource-2"},
		},
		{
			name:      "sort by downloads descending",
			sortBy:    "downloads",
			sortOrder: "desc",
			expected:  []string{"resource-2", "resource-1", "resource-3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy of resources to avoid modifying original
			resourcesCopy := make([]*models.Resource, len(resources))
			copy(resourcesCopy, resources)

			SortResources(resourcesCopy, tt.sortBy, tt.sortOrder)

			actual := make([]string, len(resourcesCopy))
			for i, r := range resourcesCopy {
				actual[i] = r.ID
			}
			assert.Equal(t, tt.expected, actual)
		})
	}
}
