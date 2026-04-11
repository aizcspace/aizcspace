// Package services provides mock implementations for marketplace services
package services

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"gaas-platform/backend/internal/marketplace/models"
)

// MockResourceService is a mock implementation of ResourceService for development
type MockResourceService struct {
	resources map[string]*models.Resource
}

// NewMockResourceService creates a new mock resource service
func NewMockResourceService() *MockResourceService {
	return &MockResourceService{
		resources: make(map[string]*models.Resource),
	}
}

// CreateResource creates a new resource
func (s *MockResourceService) CreateResource(ctx context.Context, req *CreateResourceRequest, ownerID string) (*models.Resource, error) {
	contentJSON, _ := json.Marshal(req.Content)
	metadataJSON, _ := json.Marshal(req.Metadata)

	resource, err := models.NewResource(req.Name, req.Type, ownerID)
	if err != nil {
		return nil, err
	}

	resource.Description = req.Description
	resource.ShortDesc = req.ShortDesc
	resource.PriceModel = req.PriceModel
	resource.Price = req.Price
	resource.MonthlyPrice = req.MonthlyPrice
	resource.YearlyPrice = req.YearlyPrice
	resource.Tags = req.Tags
	resource.Categories = req.Categories
	resource.Content = contentJSON
	resource.Metadata = metadataJSON
	resource.Status = models.ResourceStatusApproved // Auto-approve for dev

	s.resources[resource.ID] = resource
	return resource, nil
}

// GetResource gets a resource by ID
func (s *MockResourceService) GetResource(ctx context.Context, id string) (*models.Resource, error) {
	resource, exists := s.resources[id]
	if !exists {
		return nil, nil
	}
	return resource, nil
}

// UpdateResource updates a resource
func (s *MockResourceService) UpdateResource(ctx context.Context, id string, req *UpdateResourceRequest, userID string) (*models.Resource, error) {
	resource, exists := s.resources[id]
	if !exists {
		return nil, errors.New("resource not found")
	}

	if resource.OwnerID != userID {
		return nil, errors.New("unauthorized")
	}

	if req.Name != "" {
		resource.Name = req.Name
	}
	if req.Description != "" {
		resource.Description = req.Description
	}
	resource.UpdatedAt = time.Now()

	return resource, nil
}

// DeleteResource deletes a resource
func (s *MockResourceService) DeleteResource(ctx context.Context, id string, userID string) error {
	resource, exists := s.resources[id]
	if !exists {
		return errors.New("resource not found")
	}

	if resource.OwnerID != userID {
		return errors.New("unauthorized")
	}

	delete(s.resources, id)
	return nil
}

// ListResources lists resources
func (s *MockResourceService) ListResources(ctx context.Context, filters SearchFilters, page, pageSize int) (*SearchResult, error) {
	var resources []*models.Resource
	for _, r := range s.resources {
		if filters.Type != "" && r.Type != filters.Type {
			continue
		}
		if filters.Status != "" && r.Status != filters.Status {
			continue
		}
		resources = append(resources, r)
	}

	return &SearchResult{
		Resources: resources,
		Total:     int64(len(resources)),
		Page:      page,
		PageSize:  pageSize,
	}, nil
}

// MockPaymentService is a mock implementation of PaymentService
type MockPaymentService struct{}

// NewMockPaymentService creates a new mock payment service
func NewMockPaymentService() *MockPaymentService {
	return &MockPaymentService{}
}

// Purchase mocks a purchase
func (s *MockPaymentService) Purchase(ctx context.Context, userID string, resourceID string, paymentType models.PaymentType) (*PurchaseResult, error) {
	return &PurchaseResult{
		TransactionID: uuid.New().String(),
		Status:        "completed",
	}, nil
}

// CheckAccess mocks access check
func (s *MockPaymentService) CheckAccess(ctx context.Context, userID string, resourceID string) (bool, error) {
	return true, nil
}

// GetTransaction mocks getting a transaction
func (s *MockPaymentService) GetTransaction(ctx context.Context, transactionID string) (*models.Transaction, error) {
	return nil, nil
}

// MockReviewService is a mock implementation of ReviewService
type MockReviewService struct{}

// NewMockReviewService creates a new mock review service
func NewMockReviewService() *MockReviewService {
	return &MockReviewService{}
}

// SubmitReview mocks submitting a review
func (s *MockReviewService) SubmitReview(ctx context.Context, userID string, resourceID string, txID string, rating int, title string, comment string, pros []string, cons []string) (*models.Review, error) {
	return &models.Review{
		ID:         uuid.New().String(),
		UserID:     userID,
		ResourceID: resourceID,
		Rating:     rating,
		Comment:    comment,
		CreatedAt:  time.Now(),
	}, nil
}

// ListReviews mocks listing reviews
func (s *MockReviewService) ListReviews(ctx context.Context, resourceID string, offset int, limit int) ([]*models.Review, int64, error) {
	return []*models.Review{}, 0, nil
}

// VoteReview mocks voting on a review
func (s *MockReviewService) VoteReview(ctx context.Context, userID string, reviewID string, isHelpful bool) error {
	return nil
}

// GetReviewSummary mocks getting review summary
func (s *MockReviewService) GetReviewSummary(ctx context.Context, resourceID string) (*models.ReviewSummary, error) {
	return &models.ReviewSummary{}, nil
}

// ResourceServiceForMock defines the interface for resource service used by mock search
type ResourceServiceForMock interface {
	ListResources(ctx context.Context, filters SearchFilters, page, pageSize int) (*SearchResult, error)
}

// MockSearchService is a mock implementation of SearchService
type MockSearchService struct {
	resourceService ResourceServiceForMock
}

// NewMockSearchService creates a new mock search service
func NewMockSearchService(resourceService ResourceServiceForMock) *MockSearchService {
	return &MockSearchService{resourceService: resourceService}
}

// Search mocks searching
func (s *MockSearchService) Search(ctx context.Context, query string, filters SearchFilters, page int, pageSize int) (*SearchResult, error) {
	return s.resourceService.ListResources(ctx, filters, page, pageSize)
}

// GetRecommendations mocks getting recommendations
func (s *MockSearchService) GetRecommendations(ctx context.Context, userID string, limit int) ([]*models.Resource, error) {
	result, _ := s.resourceService.ListResources(ctx, SearchFilters{}, 1, limit)
	return result.Resources, nil
}

// GetTrending mocks getting trending resources
func (s *MockSearchService) GetTrending(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	result, _ := s.resourceService.ListResources(ctx, SearchFilters{Type: resourceType}, 1, limit)
	return result.Resources, nil
}

// GetNewArrivals mocks getting new arrivals
func (s *MockSearchService) GetNewArrivals(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	result, _ := s.resourceService.ListResources(ctx, SearchFilters{Type: resourceType}, 1, limit)
	return result.Resources, nil
}

// GetFeatured mocks getting featured resources
func (s *MockSearchService) GetFeatured(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	result, _ := s.resourceService.ListResources(ctx, SearchFilters{Type: resourceType}, 1, limit)
	return result.Resources, nil
}

// GetCategories mocks getting categories
func (s *MockSearchService) GetCategories(ctx context.Context) ([]string, error) {
	return []string{"AI", "Development", "Data", "Design"}, nil
}

// GetTags mocks getting tags
func (s *MockSearchService) GetTags(ctx context.Context, limit int) ([]string, error) {
	return []string{"machine-learning", "api", "automation", "workflow"}, nil
}

// MockVersionService is a mock implementation of VersionService
type MockVersionService struct{}

// NewMockVersionService creates a new mock version service
func NewMockVersionService() *MockVersionService {
	return &MockVersionService{}
}

// CreateVersion mocks creating a version
func (s *MockVersionService) CreateVersion(ctx context.Context, resourceID string, version string, changelog string, content []byte, metadata []byte, userID string) (*models.ResourceVersion, error) {
	return &models.ResourceVersion{
		ID:         uuid.New().String(),
		ResourceID: resourceID,
		Version:    version,
		Changelog:  changelog,
		CreatedAt:  time.Now(),
	}, nil
}

// ListVersions mocks listing versions
func (s *MockVersionService) ListVersions(ctx context.Context, resourceID string, offset int, limit int) ([]*models.ResourceVersion, int64, error) {
	return []*models.ResourceVersion{}, 0, nil
}

// GetVersion mocks getting a version
func (s *MockVersionService) GetVersion(ctx context.Context, versionID string) (*models.ResourceVersion, error) {
	return nil, nil
}

// PublishVersion mocks publishing a version
func (s *MockVersionService) PublishVersion(ctx context.Context, versionID string, userID string) error {
	return nil
}

// DeprecateVersion mocks deprecating a version
func (s *MockVersionService) DeprecateVersion(ctx context.Context, versionID string, userID string, reason string) error {
	return nil
}

// MockSecurityService is a mock implementation of SecurityService
type MockSecurityService struct{}

// NewMockSecurityService creates a new mock security service
func NewMockSecurityService() *MockSecurityService {
	return &MockSecurityService{}
}

// ScanResource mocks scanning a resource
func (s *MockSecurityService) ScanResource(ctx context.Context, resourceID string, resourceType models.ResourceType, content []byte) (*models.SecurityReport, error) {
	return &models.SecurityReport{
		ID:         uuid.New().String(),
		ResourceID: resourceID,
		Score:        80,
	}, nil
}

// GetReport mocks getting a report
func (s *MockSecurityService) GetReport(ctx context.Context, reportID string) (*models.SecurityReport, error) {
	return nil, nil
}

// ApproveReport mocks approving a report
func (s *MockSecurityService) ApproveReport(ctx context.Context, reportID string, reviewerID string, notes string) error {
	return nil
}

// RejectReport mocks rejecting a report
func (s *MockSecurityService) RejectReport(ctx context.Context, reportID string, reviewerID string, reason string) error {
	return nil
}

