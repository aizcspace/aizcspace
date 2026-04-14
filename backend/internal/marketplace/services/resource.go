// Package services provides business logic for the marketplace
package services

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gaas-platform/backend/internal/marketplace/models"
)

// ResourceRepository defines the interface for resource storage
type ResourceRepository interface {
	Create(ctx context.Context, resource *models.Resource) error
	GetByID(ctx context.Context, id string) (*models.Resource, error)
	GetBySlug(ctx context.Context, slug string) (*models.Resource, error)
	Update(ctx context.Context, resource *models.Resource) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filters SearchFilters, offset, limit int) ([]*models.Resource, int64, error)
	Search(ctx context.Context, query string, filters SearchFilters, offset, limit int) ([]*models.Resource, int64, error)
	GetTrending(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error)
	GetNewArrivals(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error)
	GetFeatured(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error)
	GetCategories(ctx context.Context) ([]string, error)
	GetTags(ctx context.Context, limit int) ([]string, error)
	IncrementDownloads(ctx context.Context, id string) error
	IncrementViews(ctx context.Context, id string) error
}

// UserPurchaseRepository defines the interface for user purchase records
type UserPurchaseRepository interface {
	ListPurchasesByUser(ctx context.Context, userID string, offset, limit int) ([]*models.UserPurchase, int64, error)
}

// ResourceService handles resource operations
type ResourceService struct {
	repo         ResourceRepository
	purchaseRepo UserPurchaseRepository
}

// NewResourceService creates a new resource service
func NewResourceService(repo ResourceRepository, purchaseRepo UserPurchaseRepository) *ResourceService {
	return &ResourceService{repo: repo, purchaseRepo: purchaseRepo}
}

// CreateResourceRequest represents a request to create a resource
type CreateResourceRequest struct {
	Type         models.ResourceType `json:"type"`
	Name         string              `json:"name"`
	Description  string              `json:"description"`
	ShortDesc    string              `json:"short_desc"`
	PriceModel   models.PriceModel   `json:"price_model"`
	Price        int64               `json:"price"`
	MonthlyPrice int64               `json:"monthly_price"`
	YearlyPrice  int64               `json:"yearly_price"`
	Tags         []string            `json:"tags"`
	Categories   []string            `json:"categories"`
	Content      interface{}         `json:"content"`
	Metadata     interface{}         `json:"metadata"`
}

// UpdateResourceRequest represents a request to update a resource
type UpdateResourceRequest struct {
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	ShortDesc    string            `json:"short_desc"`
	PriceModel   models.PriceModel `json:"price_model"`
	Price        int64             `json:"price"`
	MonthlyPrice int64             `json:"monthly_price"`
	YearlyPrice  int64             `json:"yearly_price"`
	Tags         []string          `json:"tags"`
	Categories   []string          `json:"categories"`
	Content      interface{}       `json:"content"`
	Metadata     interface{}       `json:"metadata"`
	IsPublic     *bool             `json:"is_public"`
}

// CreateResource creates a new resource
func (s *ResourceService) CreateResource(ctx context.Context, req *CreateResourceRequest, ownerID string) (*models.Resource, error) {
	// Create content JSON
	contentJSON, err := json.Marshal(req.Content)
	if err != nil {
		return nil, err
	}

	// Create metadata JSON
	metadataJSON, err := json.Marshal(req.Metadata)
	if err != nil {
		return nil, err
	}

	// Create resource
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

	if err := resource.Validate(); err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, resource); err != nil {
		return nil, err
	}

	return resource, nil
}

// GetResource gets a resource by ID
func (s *ResourceService) GetResource(ctx context.Context, id string) (*models.Resource, error) {
	return s.repo.GetByID(ctx, id)
}

// GetResourceBySlug gets a resource by slug
func (s *ResourceService) GetResourceBySlug(ctx context.Context, slug string) (*models.Resource, error) {
	return s.repo.GetBySlug(ctx, slug)
}

// UpdateResource updates a resource
func (s *ResourceService) UpdateResource(ctx context.Context, id string, req *UpdateResourceRequest, userID string) (*models.Resource, error) {
	resource, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if resource == nil {
		return nil, errors.New("resource not found")
	}

	// Check ownership
	if resource.OwnerID != userID {
		return nil, errors.New("unauthorized")
	}

	// Update fields
	if req.Name != "" {
		resource.Name = req.Name
	}
	if req.Description != "" {
		resource.Description = req.Description
	}
	if req.ShortDesc != "" {
		resource.ShortDesc = req.ShortDesc
	}
	if req.PriceModel != "" {
		resource.PriceModel = req.PriceModel
	}
	if req.Price >= 0 {
		resource.Price = req.Price
	}
	if req.MonthlyPrice >= 0 {
		resource.MonthlyPrice = req.MonthlyPrice
	}
	if req.YearlyPrice >= 0 {
		resource.YearlyPrice = req.YearlyPrice
	}
	if req.Tags != nil {
		resource.Tags = req.Tags
	}
	if req.Categories != nil {
		resource.Categories = req.Categories
	}
	if req.IsPublic != nil {
		resource.IsPublic = *req.IsPublic
	}

	// Update content
	if req.Content != nil {
		contentJSON, err := json.Marshal(req.Content)
		if err != nil {
			return nil, err
		}
		resource.Content = contentJSON
	}

	// Update metadata
	if req.Metadata != nil {
		metadataJSON, err := json.Marshal(req.Metadata)
		if err != nil {
			return nil, err
		}
		resource.Metadata = metadataJSON
	}

	resource.UpdatedAt = time.Now()

	if err := resource.Validate(); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, resource); err != nil {
		return nil, err
	}

	return resource, nil
}

// DeleteResource deletes a resource
func (s *ResourceService) DeleteResource(ctx context.Context, id string, userID string) error {
	resource, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if resource == nil {
		return errors.New("resource not found")
	}

	// Check ownership
	if resource.OwnerID != userID {
		return errors.New("unauthorized")
	}

	return s.repo.Delete(ctx, id)
}

// ListResources lists resources with filters
func (s *ResourceService) ListResources(ctx context.Context, filters SearchFilters, page, pageSize int) (*SearchResult, error) {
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

	resources, total, err := s.repo.List(ctx, filters, offset, pageSize)
	if err != nil {
		return nil, err
	}

	return &SearchResult{
		Resources: resources,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}, nil
}

// SearchResources searches resources
func (s *ResourceService) SearchResources(ctx context.Context, query string, filters SearchFilters, page, pageSize int) (*SearchResult, error) {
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

	resources, total, err := s.repo.Search(ctx, query, filters, offset, pageSize)
	if err != nil {
		return nil, err
	}

	return &SearchResult{
		Resources: resources,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}, nil
}

// GetTrending gets trending resources
func (s *ResourceService) GetTrending(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return s.repo.GetTrending(ctx, resourceType, limit)
}

// GetNewArrivals gets new arrival resources
func (s *ResourceService) GetNewArrivals(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return s.repo.GetNewArrivals(ctx, resourceType, limit)
}

// GetFeatured gets featured resources
func (s *ResourceService) GetFeatured(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	return s.repo.GetFeatured(ctx, resourceType, limit)
}

// GetCategories gets all categories
func (s *ResourceService) GetCategories(ctx context.Context) ([]string, error) {
	return s.repo.GetCategories(ctx)
}

// GetTags gets popular tags
func (s *ResourceService) GetTags(ctx context.Context, limit int) ([]string, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	return s.repo.GetTags(ctx, limit)
}

// IncrementDownloads increments download count
func (s *ResourceService) IncrementDownloads(ctx context.Context, id string) error {
	return s.repo.IncrementDownloads(ctx, id)
}

// IncrementViews increments view count
func (s *ResourceService) IncrementViews(ctx context.Context, id string) error {
	return s.repo.IncrementViews(ctx, id)
}

// GetPurchasedResourcesByUser gets resources purchased by a user
func (s *ResourceService) GetPurchasedResourcesByUser(ctx context.Context, userID string, resourceType models.ResourceType, page, pageSize int) (*SearchResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	if s.purchaseRepo == nil {
		return &SearchResult{
			Resources: []*models.Resource{},
			Total:     0,
			Page:      page,
			PageSize:  pageSize,
		}, nil
	}

	offset := (page - 1) * pageSize
	purchases, total, err := s.purchaseRepo.ListPurchasesByUser(ctx, userID, offset, pageSize)
	if err != nil {
		return nil, err
	}

	resources := make([]*models.Resource, 0, len(purchases))
	for _, p := range purchases {
		resource, err := s.repo.GetByID(ctx, p.ResourceID)
		if err != nil {
			continue
		}
		if resource == nil {
			continue
		}
		if resourceType != "" && resource.Type != resourceType {
			continue
		}
		resources = append(resources, resource)
	}

	return &SearchResult{
		Resources: resources,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}, nil
}
