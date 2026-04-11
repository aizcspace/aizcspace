// Package repository provides data access layer for the marketplace
package repository

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/marketplace/models"

	"gorm.io/gorm"
)

// ReviewRepository provides data access for reviews
type ReviewRepository struct {
	db *gorm.DB
}

// NewReviewRepository creates a new review repository
func NewReviewRepository(db *gorm.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

// Create creates a new review
func (r *ReviewRepository) Create(ctx context.Context, review *models.Review) error {
	return r.db.WithContext(ctx).Create(review).Error
}

// GetByID gets a review by ID
func (r *ReviewRepository) GetByID(ctx context.Context, id string) (*models.Review, error) {
	var review models.Review
	if err := r.db.WithContext(ctx).First(&review, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &review, nil
}

// GetByUserAndResource gets a review by user and resource
func (r *ReviewRepository) GetByUserAndResource(ctx context.Context, userID, resourceID string) (*models.Review, error) {
	var review models.Review
	if err := r.db.WithContext(ctx).Where("user_id = ? AND resource_id = ?", userID, resourceID).First(&review).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &review, nil
}

// ListByResource lists reviews by resource with pagination
func (r *ReviewRepository) ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*models.Review, int64, error) {
	var reviews []*models.Review
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Review{}).Where("resource_id = ? AND status = ?", resourceID, models.ReviewStatusApproved)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&reviews).Error; err != nil {
		return nil, 0, err
	}

	return reviews, total, nil
}

// ListByUser lists reviews by user with pagination
func (r *ReviewRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*models.Review, int64, error) {
	var reviews []*models.Review
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Review{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&reviews).Error; err != nil {
		return nil, 0, err
	}

	return reviews, total, nil
}

// Update updates a review
func (r *ReviewRepository) Update(ctx context.Context, review *models.Review) error {
	return r.db.WithContext(ctx).Save(review).Error
}

// Delete deletes a review
func (r *ReviewRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.Review{}, "id = ?", id).Error
}

// GetReviewSummary gets the review summary for a resource
func (r *ReviewRepository) GetReviewSummary(ctx context.Context, resourceID string) (*models.ReviewSummary, error) {
	summary := &models.ReviewSummary{
		ResourceID: resourceID,
	}

	// Get total reviews and average rating
	var result struct {
		Total   int64
		Average float64
	}

	if err := r.db.WithContext(ctx).Model(&models.Review{}).
		Where("resource_id = ? AND status = ?", resourceID, models.ReviewStatusApproved).
		Select("COUNT(*) as total, COALESCE(AVG(rating), 0) as average").
		Scan(&result).Error; err != nil {
		return nil, err
	}

	summary.TotalReviews = int(result.Total)
	summary.AverageRating = result.Average

	// Get rating distribution
	var ratingCounts []struct {
		Rating int
		Count  int64
	}

	if err := r.db.WithContext(ctx).Model(&models.Review{}).
		Where("resource_id = ? AND status = ?", resourceID, models.ReviewStatusApproved).
		Select("rating, COUNT(*) as count").
		Group("rating").
		Scan(&ratingCounts).Error; err != nil {
		return nil, err
	}

	for _, rc := range ratingCounts {
		switch rc.Rating {
		case 5:
			summary.FiveStarCount = int(rc.Count)
		case 4:
			summary.FourStarCount = int(rc.Count)
		case 3:
			summary.ThreeStarCount = int(rc.Count)
		case 2:
			summary.TwoStarCount = int(rc.Count)
		case 1:
			summary.OneStarCount = int(rc.Count)
		}
	}

	return summary, nil
}

// GetVote gets a vote by user and review
func (r *ReviewRepository) GetVote(ctx context.Context, userID, reviewID string) (*models.ReviewVote, error) {
	var vote models.ReviewVote
	if err := r.db.WithContext(ctx).Where("user_id = ? AND review_id = ?", userID, reviewID).First(&vote).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &vote, nil
}

// CreateVote creates a new vote
func (r *ReviewRepository) CreateVote(ctx context.Context, vote *models.ReviewVote) error {
	return r.db.WithContext(ctx).Create(vote).Error
}

// UpdateVote updates a vote
func (r *ReviewRepository) UpdateVote(ctx context.Context, vote *models.ReviewVote) error {
	return r.db.WithContext(ctx).Save(vote).Error
}

// DeleteVote deletes a vote
func (r *ReviewRepository) DeleteVote(ctx context.Context, userID, reviewID string) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND review_id = ?", userID, reviewID).Delete(&models.ReviewVote{}).Error
}

// ReviewVoteRepository provides data access for review votes
type ReviewVoteRepository struct {
	db *gorm.DB
}

// NewReviewVoteRepository creates a new review vote repository
func NewReviewVoteRepository(db *gorm.DB) *ReviewVoteRepository {
	return &ReviewVoteRepository{db: db}
}

// GetVote gets a vote by user and review
func (r *ReviewVoteRepository) GetVote(ctx context.Context, userID, reviewID string) (*models.ReviewVote, error) {
	var vote models.ReviewVote
	if err := r.db.WithContext(ctx).Where("user_id = ? AND review_id = ?", userID, reviewID).First(&vote).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &vote, nil
}

// CreateVote creates a new vote
func (r *ReviewVoteRepository) CreateVote(ctx context.Context, vote *models.ReviewVote) error {
	return r.db.WithContext(ctx).Create(vote).Error
}

// UpdateVote updates a vote
func (r *ReviewVoteRepository) UpdateVote(ctx context.Context, vote *models.ReviewVote) error {
	return r.db.WithContext(ctx).Save(vote).Error
}

// DeleteVote deletes a vote
func (r *ReviewVoteRepository) DeleteVote(ctx context.Context, userID, reviewID string) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND review_id = ?", userID, reviewID).Delete(&models.ReviewVote{}).Error
}

// VersionRepository provides data access for versions
type VersionRepository struct {
	db *gorm.DB
}

// NewVersionRepository creates a new version repository
func NewVersionRepository(db *gorm.DB) *VersionRepository {
	return &VersionRepository{db: db}
}

// Create creates a new version
func (r *VersionRepository) Create(ctx context.Context, version *models.ResourceVersion) error {
	return r.db.WithContext(ctx).Create(version).Error
}

// GetByID gets a version by ID
func (r *VersionRepository) GetByID(ctx context.Context, id string) (*models.ResourceVersion, error) {
	var version models.ResourceVersion
	if err := r.db.WithContext(ctx).First(&version, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &version, nil
}

// GetByResourceAndVersion gets a version by resource ID and version string
func (r *VersionRepository) GetByResourceAndVersion(ctx context.Context, resourceID, version string) (*models.ResourceVersion, error) {
	var v models.ResourceVersion
	if err := r.db.WithContext(ctx).Where("resource_id = ? AND version = ?", resourceID, version).First(&v).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

// ListByResource lists versions by resource
func (r *VersionRepository) ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*models.ResourceVersion, int64, error) {
	var versions []*models.ResourceVersion
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ResourceVersion{}).Where("resource_id = ?", resourceID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&versions).Error; err != nil {
		return nil, 0, err
	}

	return versions, total, nil
}

// GetLatest gets the latest published version for a resource
func (r *VersionRepository) GetLatest(ctx context.Context, resourceID string) (*models.ResourceVersion, error) {
	var version models.ResourceVersion
	if err := r.db.WithContext(ctx).Where("resource_id = ? AND status = ?", resourceID, models.VersionStatusPublished).Order("created_at DESC").First(&version).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &version, nil
}

// Update updates a version
func (r *VersionRepository) Update(ctx context.Context, version *models.ResourceVersion) error {
	return r.db.WithContext(ctx).Save(version).Error
}

// Delete deletes a version
func (r *VersionRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.ResourceVersion{}, "id = ?", id).Error
}

// VersionExists checks if a version exists
func (r *VersionRepository) VersionExists(ctx context.Context, resourceID, version string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.ResourceVersion{}).Where("resource_id = ? AND version = ?", resourceID, version).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// SecurityReportRepository provides data access for security reports
type SecurityReportRepository struct {
	db *gorm.DB
}

// NewSecurityReportRepository creates a new security report repository
func NewSecurityReportRepository(db *gorm.DB) *SecurityReportRepository {
	return &SecurityReportRepository{db: db}
}

// Create creates a new security report
func (r *SecurityReportRepository) Create(ctx context.Context, report *models.SecurityReport) error {
	return r.db.WithContext(ctx).Create(report).Error
}

// GetByID gets a security report by ID
func (r *SecurityReportRepository) GetByID(ctx context.Context, id string) (*models.SecurityReport, error) {
	var report models.SecurityReport
	if err := r.db.WithContext(ctx).First(&report, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &report, nil
}

// GetByResource gets the security report for a resource
func (r *SecurityReportRepository) GetByResource(ctx context.Context, resourceID string) (*models.SecurityReport, error) {
	var report models.SecurityReport
	if err := r.db.WithContext(ctx).Where("resource_id = ?", resourceID).Order("created_at DESC").First(&report).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &report, nil
}

// Update updates a security report
func (r *SecurityReportRepository) Update(ctx context.Context, report *models.SecurityReport) error {
	return r.db.WithContext(ctx).Save(report).Error
}

// ListByStatus lists security reports by status
func (r *SecurityReportRepository) ListByStatus(ctx context.Context, status string, offset, limit int) ([]*models.SecurityReport, int64, error) {
	var reports []*models.SecurityReport
	var total int64

	query := r.db.WithContext(ctx).Model(&models.SecurityReport{}).Where("status = ?", status)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&reports).Error; err != nil {
		return nil, 0, err
	}

	return reports, total, nil
}

// Ensure ReviewRepository implements the required interface
var _ interface {
	Create(ctx context.Context, review *models.Review) error
	GetByID(ctx context.Context, id string) (*models.Review, error)
	GetByUserAndResource(ctx context.Context, userID, resourceID string) (*models.Review, error)
	ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*models.Review, int64, error)
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*models.Review, int64, error)
	Update(ctx context.Context, review *models.Review) error
	Delete(ctx context.Context, id string) error
	GetReviewSummary(ctx context.Context, resourceID string) (*models.ReviewSummary, error)
	GetVote(ctx context.Context, userID, reviewID string) (*models.ReviewVote, error)
	CreateVote(ctx context.Context, vote *models.ReviewVote) error
	UpdateVote(ctx context.Context, vote *models.ReviewVote) error
	DeleteVote(ctx context.Context, userID, reviewID string) error
} = (*ReviewRepository)(nil)

// Ensure VersionRepository implements the required interface
var _ interface {
	Create(ctx context.Context, version *models.ResourceVersion) error
	GetByID(ctx context.Context, id string) (*models.ResourceVersion, error)
	GetByResourceAndVersion(ctx context.Context, resourceID, version string) (*models.ResourceVersion, error)
	ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*models.ResourceVersion, int64, error)
	GetLatest(ctx context.Context, resourceID string) (*models.ResourceVersion, error)
	Update(ctx context.Context, version *models.ResourceVersion) error
	Delete(ctx context.Context, id string) error
	VersionExists(ctx context.Context, resourceID, version string) (bool, error)
} = (*VersionRepository)(nil)

// Ensure SecurityReportRepository implements the required interface
var _ interface {
	Create(ctx context.Context, report *models.SecurityReport) error
	GetByID(ctx context.Context, id string) (*models.SecurityReport, error)
	GetByResource(ctx context.Context, resourceID string) (*models.SecurityReport, error)
	Update(ctx context.Context, report *models.SecurityReport) error
	ListByStatus(ctx context.Context, status string, offset, limit int) ([]*models.SecurityReport, int64, error)
} = (*SecurityReportRepository)(nil)
