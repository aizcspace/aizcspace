// Package repository provides data access layer for the marketplace
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gaas-platform/backend/internal/marketplace/models"
	"gaas-platform/backend/internal/marketplace/services"

	"gorm.io/gorm"
)

// ResourceRepository provides data access for resources
type ResourceRepository struct {
	db *gorm.DB
}

// NewResourceRepository creates a new resource repository
func NewResourceRepository(db *gorm.DB) *ResourceRepository {
	return &ResourceRepository{db: db}
}

// Create creates a new resource
func (r *ResourceRepository) Create(ctx context.Context, resource *models.Resource) error {
	if err := resource.Validate(); err != nil {
		return fmt.Errorf("invalid resource: %w", err)
	}
	return r.db.WithContext(ctx).Create(resource).Error
}

// GetByID gets a resource by ID
func (r *ResourceRepository) GetByID(ctx context.Context, id string) (*models.Resource, error) {
	var resource models.Resource
	if err := r.db.WithContext(ctx).Preload("Versions").Preload("Reviews").First(&resource, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &resource, nil
}

// GetBySlug gets a resource by slug
func (r *ResourceRepository) GetBySlug(ctx context.Context, slug string) (*models.Resource, error) {
	var resource models.Resource
	if err := r.db.WithContext(ctx).Preload("Versions").Preload("Reviews").First(&resource, "slug = ?", slug).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &resource, nil
}

// Update updates a resource
func (r *ResourceRepository) Update(ctx context.Context, resource *models.Resource) error {
	return r.db.WithContext(ctx).Save(resource).Error
}

// Delete soft deletes a resource
func (r *ResourceRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.Resource{}, "id = ?", id).Error
}

// List lists resources with pagination
func (r *ResourceRepository) List(ctx context.Context, filters services.SearchFilters, offset, limit int) ([]*models.Resource, int64, error) {
	var resources []*models.Resource
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Resource{})

	// Apply filters
	query = r.applyFilters(query, filters)

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	query = r.applySorting(query, filters.SortBy, filters.SortOrder)

	// Apply pagination
	if err := query.Offset(offset).Limit(limit).Find(&resources).Error; err != nil {
		return nil, 0, err
	}

	return resources, total, nil
}

// Search performs a basic search on resources
func (r *ResourceRepository) Search(ctx context.Context, query string, filters services.SearchFilters, offset, limit int) ([]*models.Resource, int64, error) {
	return r.List(ctx, filters, offset, limit)
}

// FullTextSearch performs a full-text search on resources
func (r *ResourceRepository) FullTextSearch(ctx context.Context, searchQuery string, filters services.SearchFilters, offset, limit int) ([]*models.Resource, int64, error) {
	var resources []*models.Resource
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Resource{})

	// Apply full-text search
	if searchQuery != "" {
		searchPattern := "%" + strings.ToLower(searchQuery) + "%"
		query = query.Where(
			"LOWER(name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(short_desc) LIKE ?",
			searchPattern, searchPattern, searchPattern,
		)
	}

	// Apply filters
	query = r.applyFilters(query, filters)

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	query = r.applySorting(query, filters.SortBy, filters.SortOrder)

	// Apply pagination
	if err := query.Offset(offset).Limit(limit).Find(&resources).Error; err != nil {
		return nil, 0, err
	}

	return resources, total, nil
}

// GetPrice gets the price for a resource based on payment type
func (r *ResourceRepository) GetPrice(ctx context.Context, id string, paymentType models.PaymentType) (int64, error) {
	var resource models.Resource
	if err := r.db.WithContext(ctx).First(&resource, "id = ?", id).Error; err != nil {
		return 0, err
	}

	switch paymentType {
	case models.PaymentTypeOneTime:
		return resource.Price, nil
	case models.PaymentTypeMonthly:
		return resource.MonthlyPrice, nil
	case models.PaymentTypeYearly:
		return resource.YearlyPrice, nil
	default:
		return resource.Price, nil
	}
}

// UpdateRating updates the resource's rating
func (r *ResourceRepository) UpdateRating(ctx context.Context, resourceID string, rating float64, reviewCount int) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", resourceID).
		Updates(map[string]interface{}{
			"rating":       rating,
			"review_count": reviewCount,
		}).Error
}

// UpdateLatestVersion updates the resource's latest version
func (r *ResourceRepository) UpdateLatestVersion(ctx context.Context, resourceID, version string) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", resourceID).
		Update("latest_version", version).Error
}

// UpdateSecurityScore updates the resource's security score
func (r *ResourceRepository) UpdateSecurityScore(ctx context.Context, resourceID string, score int) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", resourceID).
		Update("security_score", score).Error
}

// UpdateSecurityReportID updates the resource's security report ID
func (r *ResourceRepository) UpdateSecurityReportID(ctx context.Context, resourceID, reportID string) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", resourceID).
		Update("security_report_id", reportID).Error
}

// IncrementDownloads increments the download count
func (r *ResourceRepository) IncrementDownloads(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", id).
		UpdateColumn("downloads", gorm.Expr("downloads + 1")).Error
}

// IncrementViews increments the view count
func (r *ResourceRepository) IncrementViews(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", id).
		UpdateColumn("views", gorm.Expr("views + 1")).Error
}

// ListByOwner lists resources by owner
func (r *ResourceRepository) ListByOwner(ctx context.Context, ownerID string, offset, limit int) ([]*models.Resource, int64, error) {
	var resources []*models.Resource
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Resource{}).Where("owner_id = ?", ownerID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&resources).Error; err != nil {
		return nil, 0, err
	}

	return resources, total, nil
}

// ListByType lists resources by type
func (r *ResourceRepository) ListByType(ctx context.Context, resourceType models.ResourceType, offset, limit int) ([]*models.Resource, int64, error) {
	var resources []*models.Resource
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Resource{}).Where("type = ? AND status = ?", resourceType, models.ResourceStatusApproved)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("downloads DESC").Offset(offset).Limit(limit).Find(&resources).Error; err != nil {
		return nil, 0, err
	}

	return resources, total, nil
}

// applyFilters applies filters to the query
func (r *ResourceRepository) applyFilters(query *gorm.DB, filters services.SearchFilters) *gorm.DB {
	if filters.Type != "" {
		query = query.Where("type = ?", filters.Type)
	}

	if filters.Category != "" {
		query = query.Where("? = ANY(categories)", filters.Category)
	}

	if filters.PriceMin > 0 {
		query = query.Where("price >= ?", filters.PriceMin)
	}

	if filters.PriceMax > 0 {
		query = query.Where("price <= ?", filters.PriceMax)
	}

	if filters.PriceModel != "" {
		query = query.Where("price_model = ?", filters.PriceModel)
	}

	if filters.RatingMin > 0 {
		query = query.Where("rating >= ?", filters.RatingMin)
	}

	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	} else {
		// Default to approved resources
		query = query.Where("status = ?", models.ResourceStatusApproved)
	}

	if filters.OwnerID != "" {
		if filters.ExcludeOwned {
			query = query.Where("owner_id != ?", filters.OwnerID)
		} else {
			query = query.Where("owner_id = ?", filters.OwnerID)
		}
	}

	if len(filters.Tags) > 0 {
		for _, tag := range filters.Tags {
			query = query.Where("? = ANY(tags)", tag)
		}
	}

	return query
}

// applySorting applies sorting to the query
func (r *ResourceRepository) applySorting(query *gorm.DB, sortBy, sortOrder string) *gorm.DB {
	sortField := "created_at"
	switch sortBy {
	case "price":
		sortField = "price"
	case "rating":
		sortField = "rating"
	case "downloads":
		sortField = "downloads"
	case "created_at":
		sortField = "created_at"
	case "updated_at":
		sortField = "updated_at"
	case "name":
		sortField = "name"
	}

	sortDirection := "DESC"
	if strings.ToLower(sortOrder) == "asc" {
		sortDirection = "ASC"
	}

	return query.Order(fmt.Sprintf("%s %s", sortField, sortDirection))
}

// GetResourceContent gets the content of a resource
func (r *ResourceRepository) GetResourceContent(ctx context.Context, id string) (*models.ResourceContent, error) {
	var resource models.Resource
	if err := r.db.WithContext(ctx).First(&resource, "id = ?", id).Error; err != nil {
		return nil, err
	}

	if len(resource.Content) == 0 {
		return nil, nil
	}

	return models.ResourceContentFromJSON(resource.Content)
}

// UpdateContent updates the content of a resource
func (r *ResourceRepository) UpdateContent(ctx context.Context, id string, content *models.ResourceContent) error {
	contentJSON := content.ToJSON()
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", id).
		Update("content", contentJSON).Error
}

// ResourceAccessRepository provides data access for resource access
type ResourceAccessRepository struct {
	db *gorm.DB
}

// NewResourceAccessRepository creates a new resource access repository
func NewResourceAccessRepository(db *gorm.DB) *ResourceAccessRepository {
	return &ResourceAccessRepository{db: db}
}

// Create creates a new resource access record
func (r *ResourceAccessRepository) Create(ctx context.Context, access *models.ResourceAccess) error {
	return r.db.WithContext(ctx).Create(access).Error
}

// GetByUserAndResource gets access record by user and resource
func (r *ResourceAccessRepository) GetByUserAndResource(ctx context.Context, userID, resourceID string) (*models.ResourceAccess, error) {
	var access models.ResourceAccess
	if err := r.db.WithContext(ctx).Where("user_id = ? AND resource_id = ?", userID, resourceID).First(&access).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &access, nil
}

// HasAccess checks if a user has access to a resource
func (r *ResourceAccessRepository) HasAccess(ctx context.Context, userID, resourceID string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.ResourceAccess{}).
		Where("user_id = ? AND resource_id = ?", userID, resourceID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// ListByUser lists access records by user
func (r *ResourceAccessRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*models.ResourceAccess, int64, error) {
	var accesses []*models.ResourceAccess
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ResourceAccess{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Resource").Order("created_at DESC").Offset(offset).Limit(limit).Find(&accesses).Error; err != nil {
		return nil, 0, err
	}

	return accesses, total, nil
}

// ResourceFavoriteRepository provides data access for resource favorites
type ResourceFavoriteRepository struct {
	db *gorm.DB
}

// NewResourceFavoriteRepository creates a new resource favorite repository
func NewResourceFavoriteRepository(db *gorm.DB) *ResourceFavoriteRepository {
	return &ResourceFavoriteRepository{db: db}
}

// Create creates a new favorite
func (r *ResourceFavoriteRepository) Create(ctx context.Context, favorite *models.ResourceFavorite) error {
	return r.db.WithContext(ctx).Create(favorite).Error
}

// Delete deletes a favorite
func (r *ResourceFavoriteRepository) Delete(ctx context.Context, userID, resourceID string) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND resource_id = ?", userID, resourceID).Delete(&models.ResourceFavorite{}).Error
}

// IsFavorited checks if a resource is favorited by a user
func (r *ResourceFavoriteRepository) IsFavorited(ctx context.Context, userID, resourceID string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.ResourceFavorite{}).
		Where("user_id = ? AND resource_id = ?", userID, resourceID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// ListByUser lists favorites by user
func (r *ResourceFavoriteRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*models.ResourceFavorite, int64, error) {
	var favorites []*models.ResourceFavorite
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ResourceFavorite{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Resource").Order("created_at DESC").Offset(offset).Limit(limit).Find(&favorites).Error; err != nil {
		return nil, 0, err
	}

	return favorites, total, nil
}

// JSONB is a helper type for JSONB data
type JSONB map[string]interface{}

// Value returns the JSON value
func (j JSONB) Value() (interface{}, error) {
	return json.Marshal(j)
}

// Scan scans the JSON value
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}

	return json.Unmarshal(bytes, j)
}
