// 市场资源仓储实现
// GORM 实现

package resource

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// GormRepository GORM 仓储实现
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository 创建 GORM 仓储
func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}

// Create 创建资源
func (r *GormRepository) Create(ctx context.Context, resource *Resource) error {
	if err := resource.Validate(); err != nil {
		return err
	}
	return r.db.WithContext(ctx).Create(resource).Error
}

// GetByID 根据 ID 获取资源
func (r *GormRepository) GetByID(ctx context.Context, id string) (*Resource, error) {
	var resource Resource
	if err := r.db.WithContext(ctx).First(&resource, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("resource not found")
		}
		return nil, err
	}
	return &resource, nil
}

// GetByAuthor 获取作者的所有资源
func (r *GormRepository) GetByAuthor(ctx context.Context, authorID string) ([]*Resource, error) {
	var resources []*Resource
	if err := r.db.WithContext(ctx).
		Where("author_id = ?", authorID).
		Order("created_at DESC").
		Find(&resources).Error; err != nil {
		return nil, err
	}
	return resources, nil
}

// List 获取资源列表
func (r *GormRepository) List(ctx context.Context, filter *Filter) ([]*Resource, error) {
	if filter == nil {
		filter = DefaultFilter()
	}

	query := r.db.WithContext(ctx).Model(&Resource{})

	// 应用过滤条件
	query = r.applyFilter(query, filter)

	// 应用排序
	orderClause := fmt.Sprintf("%s %s", filter.SortBy, filter.SortOrder)
	query = query.Order(orderClause)

	// 应用分页
	var resources []*Resource
	if err := query.Offset(filter.Offset()).Limit(filter.Limit()).Find(&resources).Error; err != nil {
		return nil, err
	}

	return resources, nil
}

// Update 更新资源
func (r *GormRepository) Update(ctx context.Context, resource *Resource) error {
	return r.db.WithContext(ctx).Save(resource).Error
}

// Delete 删除资源
func (r *GormRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&Resource{}, "id = ?", id).Error
}

// Search 搜索资源
func (r *GormRepository) Search(ctx context.Context, keyword string, filter *Filter) ([]*Resource, error) {
	if filter == nil {
		filter = DefaultFilter()
	}

	query := r.db.WithContext(ctx).Model(&Resource{})

	// 全文搜索
	searchPattern := "%" + strings.ToLower(keyword) + "%"
	query = query.Where(
		"LOWER(name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(category) LIKE ?",
		searchPattern, searchPattern, searchPattern,
	)

	// 应用其他过滤条件
	query = r.applyFilter(query, filter)

	// 应用排序 (搜索时按相关性排序)
	query = query.Order("rating DESC, downloads DESC")

	// 应用分页
	var resources []*Resource
	if err := query.Offset(filter.Offset()).Limit(filter.Limit()).Find(&resources).Error; err != nil {
		return nil, err
	}

	return resources, nil
}

// IncrementDownloads 增加下载数
func (r *GormRepository) IncrementDownloads(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&Resource{}).
		Where("id = ?", id).
		UpdateColumn("downloads", gorm.Expr("downloads + 1")).
		Error
}

// AddReview 添加评价
func (r *GormRepository) AddReview(ctx context.Context, id string, rating float64) error {
	// 获取当前资源
	var resource Resource
	if err := r.db.WithContext(ctx).First(&resource, "id = ?", id).Error; err != nil {
		return err
	}

	// 更新评分
	resource.UpdateRating(rating)

	return r.db.WithContext(ctx).Model(&Resource{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"rating":  resource.Rating,
			"reviews": resource.Reviews,
		}).Error
}

// applyFilter 应用过滤条件
func (r *GormRepository) applyFilter(query *gorm.DB, filter *Filter) *gorm.DB {
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}

	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}

	if filter.AuthorID != "" {
		query = query.Where("author_id = ?", filter.AuthorID)
	}

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if len(filter.Tags) > 0 {
		// PostgreSQL 数组包含查询
		for _, tag := range filter.Tags {
			query = query.Where("? = ANY(tags)", tag)
		}
	}

	if filter.MinPrice != nil {
		query = query.Where("price >= ?", *filter.MinPrice)
	}

	if filter.MaxPrice != nil {
		query = query.Where("price <= ?", *filter.MaxPrice)
	}

	return query
}

// Count 统计资源数量
func (r *GormRepository) Count(ctx context.Context, filter *Filter) (int64, error) {
	if filter == nil {
		filter = DefaultFilter()
	}

	query := r.db.WithContext(ctx).Model(&Resource{})
	query = r.applyFilter(query, filter)

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}

// ListCategories 获取所有分类
func (r *GormRepository) ListCategories(ctx context.Context, resourceType ResourceType) ([]string, error) {
	var categories []string
	query := r.db.WithContext(ctx).Model(&Resource{}).
		Distinct("category").
		Where("status = ?", StatusActive)

	if resourceType != "" {
		query = query.Where("type = ?", resourceType)
	}

	if err := query.Pluck("category", &categories).Error; err != nil {
		return nil, err
	}

	return categories, nil
}

// ListTags 获取热门标签
func (r *GormRepository) ListTags(ctx context.Context, limit int) ([]string, error) {
	// 使用 PostgreSQL 的 unnest 函数展开数组并统计
	var tags []string
	sql := `
		SELECT DISTINCT unnest(tags) as tag
		FROM marketplace_resources
		WHERE status = ?
		LIMIT ?
	`

	if err := r.db.WithContext(ctx).Raw(sql, StatusActive, limit).Pluck("tag", &tags).Error; err != nil {
		return nil, err
	}

	return tags, nil
}
