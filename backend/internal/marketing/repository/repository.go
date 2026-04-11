package repository

import (
	"context"
	"time"

	"gaas-platform/backend/internal/marketing/types"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repository 营销模块仓储接口
type Repository interface {
	// Content operations
	CreateContent(ctx context.Context, content *types.MarketingContent) error
	GetContent(ctx context.Context, id uuid.UUID) (*types.MarketingContent, error)
	UpdateContent(ctx context.Context, content *types.MarketingContent) error
	DeleteContent(ctx context.Context, id uuid.UUID) error
	ListContents(ctx context.Context, projectID uuid.UUID, contentType types.ContentType, limit, offset int) ([]types.MarketingContent, int64, error)

	// Template operations
	CreateTemplate(ctx context.Context, template *types.ContentTemplate) error
	GetTemplate(ctx context.Context, id uuid.UUID) (*types.ContentTemplate, error)
	ListTemplates(ctx context.Context, contentType types.ContentType, isPublic bool, limit, offset int) ([]types.ContentTemplate, int64, error)

	// Scheduled Post operations
	CreateScheduledPost(ctx context.Context, post *types.ScheduledPost) error
	GetScheduledPost(ctx context.Context, id uuid.UUID) (*types.ScheduledPost, error)
	UpdateScheduledPost(ctx context.Context, post *types.ScheduledPost) error
	DeleteScheduledPost(ctx context.Context, id uuid.UUID) error
	ListScheduledPosts(ctx context.Context, projectID uuid.UUID, status types.PostStatus, limit, offset int) ([]types.ScheduledPost, int64, error)
	GetPendingPosts(ctx context.Context, before time.Time) ([]types.ScheduledPost, error)

	// Social Account operations
	CreateSocialAccount(ctx context.Context, account *types.SocialAccount) error
	GetSocialAccount(ctx context.Context, id uuid.UUID) (*types.SocialAccount, error)
	ListSocialAccounts(ctx context.Context, projectID uuid.UUID, platform types.SocialPlatform) ([]types.SocialAccount, error)
	UpdateSocialAccount(ctx context.Context, account *types.SocialAccount) error
	DeleteSocialAccount(ctx context.Context, id uuid.UUID) error

	// Campaign operations (types types)
	CreateCampaign(ctx context.Context, campaign *types.AdCampaign) error
	GetCampaign(ctx context.Context, id uuid.UUID) (*types.AdCampaign, error)
	UpdateCampaign(ctx context.Context, campaign *types.AdCampaign) error
	DeleteCampaign(ctx context.Context, id uuid.UUID) error
	ListCampaigns(ctx context.Context, projectID uuid.UUID, status types.CampaignStatus, limit, offset int) ([]types.AdCampaign, int64, error)

	// Audience operations
	CreateAudienceSegment(ctx context.Context, segment *types.AudienceSegment) error
	GetAudienceSegment(ctx context.Context, id uuid.UUID) (*types.AudienceSegment, error)
	UpdateAudienceSegment(ctx context.Context, segment *types.AudienceSegment) error
	DeleteAudienceSegment(ctx context.Context, id uuid.UUID) error
	ListAudienceSegments(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]types.AudienceSegment, int64, error)

	// CRM operations
	CreateContact(ctx context.Context, contact *types.CRMContact) error
	GetContact(ctx context.Context, id uuid.UUID) (*types.CRMContact, error)
	UpdateContact(ctx context.Context, contact *types.CRMContact) error
	DeleteContact(ctx context.Context, id uuid.UUID) error
	ListContacts(ctx context.Context, projectID uuid.UUID, status types.ContactStatus, limit, offset int) ([]types.CRMContact, int64, error)

	// Dashboard stats
	GetDashboardStats(ctx context.Context, projectID uuid.UUID) (*types.DashboardStats, error)
}

// GormRepository GORM实现的营销仓储
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository 创建新的GORM仓储
func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}

// CreateContent 创建营销内容
func (r *GormRepository) CreateContent(ctx context.Context, content *types.MarketingContent) error {
	return r.db.WithContext(ctx).Create(content).Error
}

// GetContent 获取营销内容
func (r *GormRepository) GetContent(ctx context.Context, id uuid.UUID) (*types.MarketingContent, error) {
	var content types.MarketingContent
	if err := r.db.WithContext(ctx).First(&content, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &content, nil
}

// UpdateContent 更新营销内容
func (r *GormRepository) UpdateContent(ctx context.Context, content *types.MarketingContent) error {
	return r.db.WithContext(ctx).Save(content).Error
}

// DeleteContent 删除营销内容
func (r *GormRepository) DeleteContent(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&types.MarketingContent{}, "id = ?", id).Error
}

// ListContents 列出营销内容
func (r *GormRepository) ListContents(ctx context.Context, projectID uuid.UUID, contentType types.ContentType, limit, offset int) ([]types.MarketingContent, int64, error) {
	var contents []types.MarketingContent
	var total int64

	query := r.db.WithContext(ctx).Model(&types.MarketingContent{}).Where("project_id = ?", projectID)
	if contentType != "" {
		query = query.Where("type = ?", contentType)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&contents).Error; err != nil {
		return nil, 0, err
	}

	return contents, total, nil
}

// CreateTemplate 创建内容模板
func (r *GormRepository) CreateTemplate(ctx context.Context, template *types.ContentTemplate) error {
	return r.db.WithContext(ctx).Create(template).Error
}

// GetTemplate 获取内容模板
func (r *GormRepository) GetTemplate(ctx context.Context, id uuid.UUID) (*types.ContentTemplate, error) {
	var template types.ContentTemplate
	if err := r.db.WithContext(ctx).First(&template, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &template, nil
}

// ListTemplates 列出内容模板
func (r *GormRepository) ListTemplates(ctx context.Context, contentType types.ContentType, isPublic bool, limit, offset int) ([]types.ContentTemplate, int64, error) {
	var templates []types.ContentTemplate
	var total int64

	query := r.db.WithContext(ctx).Model(&types.ContentTemplate{})
	if contentType != "" {
		query = query.Where("type = ?", contentType)
	}
	if isPublic {
		query = query.Where("is_public = ?", true)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&templates).Error; err != nil {
		return nil, 0, err
	}

	return templates, total, nil
}

// CreateScheduledPost 创建排期发布
func (r *GormRepository) CreateScheduledPost(ctx context.Context, post *types.ScheduledPost) error {
	return r.db.WithContext(ctx).Create(post).Error
}

// GetScheduledPost 获取排期发布
func (r *GormRepository) GetScheduledPost(ctx context.Context, id uuid.UUID) (*types.ScheduledPost, error) {
	var post types.ScheduledPost
	if err := r.db.WithContext(ctx).First(&post, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

// UpdateScheduledPost 更新排期发布
func (r *GormRepository) UpdateScheduledPost(ctx context.Context, post *types.ScheduledPost) error {
	return r.db.WithContext(ctx).Save(post).Error
}

// DeleteScheduledPost 删除排期发布
func (r *GormRepository) DeleteScheduledPost(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&types.ScheduledPost{}, "id = ?", id).Error
}

// ListScheduledPosts 列出排期发布
func (r *GormRepository) ListScheduledPosts(ctx context.Context, projectID uuid.UUID, status types.PostStatus, limit, offset int) ([]types.ScheduledPost, int64, error) {
	var posts []types.ScheduledPost
	var total int64

	query := r.db.WithContext(ctx).Model(&types.ScheduledPost{}).Where("project_id = ?", projectID)
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("scheduled_at DESC").Limit(limit).Offset(offset).Find(&posts).Error; err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}

// GetPendingPosts 获取待发布的帖子
func (r *GormRepository) GetPendingPosts(ctx context.Context, before time.Time) ([]types.ScheduledPost, error) {
	var posts []types.ScheduledPost
	if err := r.db.WithContext(ctx).
		Where("status = ? AND scheduled_at <= ?", types.PostStatusPending, before).
		Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

// CreateSocialAccount 创建社交账号
func (r *GormRepository) CreateSocialAccount(ctx context.Context, account *types.SocialAccount) error {
	return r.db.WithContext(ctx).Create(account).Error
}

// GetSocialAccount 获取社交账号
func (r *GormRepository) GetSocialAccount(ctx context.Context, id uuid.UUID) (*types.SocialAccount, error) {
	var account types.SocialAccount
	if err := r.db.WithContext(ctx).First(&account, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// ListSocialAccounts 列出社交账号
func (r *GormRepository) ListSocialAccounts(ctx context.Context, projectID uuid.UUID, platform types.SocialPlatform) ([]types.SocialAccount, error) {
	var accounts []types.SocialAccount
	query := r.db.WithContext(ctx).Where("project_id = ?", projectID)
	if platform != "" {
		query = query.Where("platform = ?", platform)
	}
	if err := query.Find(&accounts).Error; err != nil {
		return nil, err
	}
	return accounts, nil
}

// UpdateSocialAccount 更新社交账号
func (r *GormRepository) UpdateSocialAccount(ctx context.Context, account *types.SocialAccount) error {
	return r.db.WithContext(ctx).Save(account).Error
}

// DeleteSocialAccount 删除社交账号
func (r *GormRepository) DeleteSocialAccount(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&types.SocialAccount{}, "id = ?", id).Error
}

// CreateCampaign 创建广告活动 (types types)
func (r *GormRepository) CreateCampaign(ctx context.Context, campaign *types.AdCampaign) error {
	return r.db.WithContext(ctx).Create(campaign).Error
}

// GetCampaign 获取广告活动 (types types)
func (r *GormRepository) GetCampaign(ctx context.Context, id uuid.UUID) (*types.AdCampaign, error) {
	var campaign types.AdCampaign
	if err := r.db.WithContext(ctx).First(&campaign, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &campaign, nil
}

// UpdateCampaign 更新广告活动 (types types)
func (r *GormRepository) UpdateCampaign(ctx context.Context, campaign *types.AdCampaign) error {
	return r.db.WithContext(ctx).Save(campaign).Error
}

// DeleteCampaign 删除广告活动 (types types)
func (r *GormRepository) DeleteCampaign(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&types.AdCampaign{}, "id = ?", id).Error
}

// ListCampaigns 列出广告活动 (types types)
func (r *GormRepository) ListCampaigns(ctx context.Context, projectID uuid.UUID, status types.CampaignStatus, limit, offset int) ([]types.AdCampaign, int64, error) {
	var campaigns []types.AdCampaign
	var total int64

	query := r.db.WithContext(ctx).Model(&types.AdCampaign{}).Where("project_id = ?", projectID)
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&campaigns).Error; err != nil {
		return nil, 0, err
	}

	return campaigns, total, nil
}

// CreateAudienceSegment 创建受众群体
func (r *GormRepository) CreateAudienceSegment(ctx context.Context, segment *types.AudienceSegment) error {
	return r.db.WithContext(ctx).Create(segment).Error
}

// GetAudienceSegment 获取受众群体
func (r *GormRepository) GetAudienceSegment(ctx context.Context, id uuid.UUID) (*types.AudienceSegment, error) {
	var segment types.AudienceSegment
	if err := r.db.WithContext(ctx).First(&segment, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &segment, nil
}

// UpdateAudienceSegment 更新受众群体
func (r *GormRepository) UpdateAudienceSegment(ctx context.Context, segment *types.AudienceSegment) error {
	return r.db.WithContext(ctx).Save(segment).Error
}

// DeleteAudienceSegment 删除受众群体
func (r *GormRepository) DeleteAudienceSegment(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&types.AudienceSegment{}, "id = ?", id).Error
}

// ListAudienceSegments 列出受众群体
func (r *GormRepository) ListAudienceSegments(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]types.AudienceSegment, int64, error) {
	var segments []types.AudienceSegment
	var total int64

	query := r.db.WithContext(ctx).Model(&types.AudienceSegment{}).Where("project_id = ?", projectID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&segments).Error; err != nil {
		return nil, 0, err
	}

	return segments, total, nil
}

// CreateContact 创建CRM联系人
func (r *GormRepository) CreateContact(ctx context.Context, contact *types.CRMContact) error {
	return r.db.WithContext(ctx).Create(contact).Error
}

// GetContact 获取CRM联系人
func (r *GormRepository) GetContact(ctx context.Context, id uuid.UUID) (*types.CRMContact, error) {
	var contact types.CRMContact
	if err := r.db.WithContext(ctx).First(&contact, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &contact, nil
}

// UpdateContact 更新CRM联系人
func (r *GormRepository) UpdateContact(ctx context.Context, contact *types.CRMContact) error {
	return r.db.WithContext(ctx).Save(contact).Error
}

// DeleteContact 删除CRM联系人
func (r *GormRepository) DeleteContact(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&types.CRMContact{}, "id = ?", id).Error
}

// ListContacts 列出CRM联系人
func (r *GormRepository) ListContacts(ctx context.Context, projectID uuid.UUID, status types.ContactStatus, limit, offset int) ([]types.CRMContact, int64, error) {
	var contacts []types.CRMContact
	var total int64

	query := r.db.WithContext(ctx).Model(&types.CRMContact{}).Where("project_id = ?", projectID)
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&contacts).Error; err != nil {
		return nil, 0, err
	}

	return contacts, total, nil
}

// GetDashboardStats 获取仪表板统计
func (r *GormRepository) GetDashboardStats(ctx context.Context, projectID uuid.UUID) (*types.DashboardStats, error) {
	var stats types.DashboardStats

	// 统计活动数量
	var totalCount int64
	r.db.WithContext(ctx).Model(&types.AdCampaign{}).
		Where("project_id = ?", projectID).
		Count(&totalCount)
	stats.TotalCampaigns = int(totalCount)

	var activeCount int64
	r.db.WithContext(ctx).Model(&types.AdCampaign{}).
		Where("project_id = ? AND status = ?", projectID, types.CampaignStatusActive).
		Count(&activeCount)
	stats.ActiveCampaigns = int(activeCount)

	// 统计预算和花费
	r.db.WithContext(ctx).Model(&types.AdCampaign{}).
		Where("project_id = ?", projectID).
		Select("COALESCE(SUM(budget), 0) as total_budget, COALESCE(SUM(spent), 0) as total_spent").
		Row().Scan(&stats.TotalBudget, &stats.TotalSpent)

	// 统计指标 (从JSON字段中提取)
	// 这里简化处理，实际应该使用更复杂的查询

	return &stats, nil
}
