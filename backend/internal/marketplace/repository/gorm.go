// Package repository provides GORM-based repository implementations for the marketplace
package repository

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"gaas-platform/backend/internal/marketplace/models"
	"gaas-platform/backend/internal/marketplace/services"
)

// GormResourceRepository implements ResourceRepository using GORM
type GormResourceRepository struct {
	db *gorm.DB
}

// NewGormResourceRepository creates a new GORM resource repository
func NewGormResourceRepository(db *gorm.DB) *GormResourceRepository {
	return &GormResourceRepository{db: db}
}

// Create creates a new resource
func (r *GormResourceRepository) Create(ctx context.Context, resource *models.Resource) error {
	return r.db.WithContext(ctx).Create(resource).Error
}

// GetByID gets a resource by ID
func (r *GormResourceRepository) GetByID(ctx context.Context, id string) (*models.Resource, error) {
	var resource models.Resource
	err := r.db.WithContext(ctx).Preload("Versions").Preload("Reviews").First(&resource, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &resource, err
}

// GetBySlug gets a resource by slug
func (r *GormResourceRepository) GetBySlug(ctx context.Context, slug string) (*models.Resource, error) {
	var resource models.Resource
	err := r.db.WithContext(ctx).Preload("Versions").Preload("Reviews").First(&resource, "slug = ?", slug).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &resource, err
}

// Update updates a resource
func (r *GormResourceRepository) Update(ctx context.Context, resource *models.Resource) error {
	return r.db.WithContext(ctx).Save(resource).Error
}

// Delete deletes a resource (soft delete)
func (r *GormResourceRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.Resource{}, "id = ?", id).Error
}

// List lists resources with filters
func (r *GormResourceRepository) List(ctx context.Context, filters services.SearchFilters, offset, limit int) ([]*models.Resource, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Resource{})

	// Apply filters
	if filters.Type != "" {
		query = query.Where("type = ?", filters.Type)
	}
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	} else {
		// Default to approved resources
		query = query.Where("status = ?", models.ResourceStatusApproved)
	}
	if filters.Category != "" {
		query = query.Where("? = ANY(categories)", filters.Category)
	}
	if filters.OwnerID != "" {
		query = query.Where("owner_id = ?", filters.OwnerID)
	}
	if filters.PriceMin > 0 {
		query = query.Where("price >= ?", filters.PriceMin)
	}
	if filters.PriceMax > 0 {
		query = query.Where("price <= ?", filters.PriceMax)
	}
	if filters.RatingMin > 0 {
		query = query.Where("rating >= ?", filters.RatingMin)
	}
	if filters.PriceModel != "" {
		query = query.Where("price_model = ?", filters.PriceModel)
	}
	if filters.ExcludeOwned && filters.UserID != "" {
		query = query.Where("owner_id != ?", filters.UserID)
	}

	// Count total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	sortField := filters.SortBy
	if sortField == "" {
		sortField = "created_at"
	}
	sortOrder := filters.SortOrder
	if sortOrder == "" {
		sortOrder = "desc"
	}
	query = query.Order(fmt.Sprintf("%s %s", sortField, sortOrder))

	// Apply pagination
	query = query.Offset(offset).Limit(limit)

	var resources []*models.Resource
	err := query.Find(&resources).Error
	return resources, total, err
}

// Search performs full-text search
func (r *GormResourceRepository) Search(ctx context.Context, query string, filters services.SearchFilters, offset, limit int) ([]*models.Resource, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&models.Resource{})

	// Full-text search on name and description
	if query != "" {
		searchPattern := "%" + strings.ToLower(query) + "%"
		dbQuery = dbQuery.Where(
			"LOWER(name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(short_desc) LIKE ?",
			searchPattern, searchPattern, searchPattern,
		)
	}

	// Apply filters
	if filters.Type != "" {
		dbQuery = dbQuery.Where("type = ?", filters.Type)
	}
	if filters.Status != "" {
		dbQuery = dbQuery.Where("status = ?", filters.Status)
	} else {
		dbQuery = dbQuery.Where("status = ?", models.ResourceStatusApproved)
	}
	if filters.Category != "" {
		dbQuery = dbQuery.Where("? = ANY(categories)", filters.Category)
	}
	if filters.PriceMin > 0 {
		dbQuery = dbQuery.Where("price >= ?", filters.PriceMin)
	}
	if filters.PriceMax > 0 {
		dbQuery = dbQuery.Where("price <= ?", filters.PriceMax)
	}
	if filters.RatingMin > 0 {
		dbQuery = dbQuery.Where("rating >= ?", filters.RatingMin)
	}

	// Count total
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting - relevance is default for search
	sortField := filters.SortBy
	if sortField == "" || sortField == "relevance" {
		// For relevance, use a combination of factors
		dbQuery = dbQuery.Order("rating DESC, downloads DESC, created_at DESC")
	} else {
		sortOrder := filters.SortOrder
		if sortOrder == "" {
			sortOrder = "desc"
		}
		dbQuery = dbQuery.Order(fmt.Sprintf("%s %s", sortField, sortOrder))
	}

	// Apply pagination
	dbQuery = dbQuery.Offset(offset).Limit(limit)

	var resources []*models.Resource
	err := dbQuery.Find(&resources).Error
	return resources, total, err
}

// FullTextSearch implements full-text search (uses regular search for now)
func (r *GormResourceRepository) FullTextSearch(ctx context.Context, query string, filters services.SearchFilters, offset, limit int) ([]*models.Resource, int64, error) {
	return r.Search(ctx, query, filters, offset, limit)
}

// GetTrending gets trending resources
func (r *GormResourceRepository) GetTrending(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	query := r.db.WithContext(ctx).Where("status = ?", models.ResourceStatusApproved)

	if resourceType != "" {
		query = query.Where("type = ?", resourceType)
	}

	var resources []*models.Resource
	err := query.Order("downloads DESC, rating DESC").Limit(limit).Find(&resources).Error
	return resources, err
}

// GetNewArrivals gets new arrival resources
func (r *GormResourceRepository) GetNewArrivals(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	query := r.db.WithContext(ctx).Where("status = ?", models.ResourceStatusApproved)

	if resourceType != "" {
		query = query.Where("type = ?", resourceType)
	}

	var resources []*models.Resource
	err := query.Order("created_at DESC").Limit(limit).Find(&resources).Error
	return resources, err
}

// GetFeatured gets featured resources
func (r *GormResourceRepository) GetFeatured(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	query := r.db.WithContext(ctx).Where("is_featured = ? AND status = ?", true, models.ResourceStatusApproved)

	if resourceType != "" {
		query = query.Where("type = ?", resourceType)
	}

	var resources []*models.Resource
	err := query.Order("featured_at DESC").Limit(limit).Find(&resources).Error
	return resources, err
}

// GetCategories gets all unique categories
func (r *GormResourceRepository) GetCategories(ctx context.Context) ([]string, error) {
	var categories []string
	err := r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("status = ?", models.ResourceStatusApproved).
		Pluck("DISTINCT UNNEST(categories)", &categories).Error
	return categories, err
}

// GetTags gets popular tags
func (r *GormResourceRepository) GetTags(ctx context.Context, limit int) ([]string, error) {
	var tags []string
	err := r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("status = ?", models.ResourceStatusApproved).
		Pluck("DISTINCT UNNEST(tags)", &tags).Error
	if len(tags) > limit {
		tags = tags[:limit]
	}
	return tags, err
}

// IncrementDownloads increments the download count
func (r *GormResourceRepository) IncrementDownloads(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", id).
		UpdateColumn("downloads", gorm.Expr("downloads + 1")).Error
}

// IncrementViews increments the view count
func (r *GormResourceRepository) IncrementViews(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", id).
		UpdateColumn("views", gorm.Expr("views + 1")).Error
}

// UpdateRating updates the resource's rating and review count
func (r *GormResourceRepository) UpdateRating(ctx context.Context, resourceID string, rating float64, reviewCount int) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", resourceID).
		Updates(map[string]interface{}{
			"rating":       rating,
			"review_count": reviewCount,
		}).Error
}

// UpdateLatestVersion updates the resource's latest version
func (r *GormResourceRepository) UpdateLatestVersion(ctx context.Context, resourceID, version string) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", resourceID).
		Update("latest_version", version).Error
}

// UpdateSecurityScore updates the resource's security score
func (r *GormResourceRepository) UpdateSecurityScore(ctx context.Context, resourceID string, score int) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", resourceID).
		Update("security_score", score).Error
}

// UpdateSecurityReportID updates the resource's security report ID
func (r *GormResourceRepository) UpdateSecurityReportID(ctx context.Context, resourceID, reportID string) error {
	return r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("id = ?", resourceID).
		Update("security_report_id", reportID).Error
}
