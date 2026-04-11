// Package services provides business logic for the marketplace review system.
package services

import (
	"context"
	"errors"
	"fmt"

	"gaas-platform/backend/internal/marketplace/models"
)

var (
	// ErrNotPurchased is returned when the user has not purchased the resource
	ErrNotPurchased = errors.New("user has not purchased this resource")
	// ErrAlreadyReviewed is returned when the user has already reviewed the resource
	ErrAlreadyReviewed = errors.New("user has already reviewed this resource")
	// ErrInvalidRating is returned when the rating is invalid
	ErrInvalidRating = errors.New("rating must be between 1 and 5")
	// ErrReviewNotFound is returned when the review is not found
	ErrReviewNotFound = errors.New("review not found")
	// ErrUnauthorized is returned when the user is not authorized
	ErrUnauthorized = errors.New("unauthorized")
)

// ReviewRepository defines the interface for review data access
type ReviewRepository interface {
	Create(ctx context.Context, review *models.Review) error
	GetByID(ctx context.Context, id string) (*models.Review, error)
	GetByUserAndResource(ctx context.Context, userID, resourceID string) (*models.Review, error)
	ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*models.Review, int64, error)
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*models.Review, int64, error)
	Update(ctx context.Context, review *models.Review) error
	Delete(ctx context.Context, id string) error

	// Review votes
	GetVote(ctx context.Context, userID, reviewID string) (*models.ReviewVote, error)
	CreateVote(ctx context.Context, vote *models.ReviewVote) error
	UpdateVote(ctx context.Context, vote *models.ReviewVote) error
	DeleteVote(ctx context.Context, userID, reviewID string) error

	// Statistics
	GetReviewSummary(ctx context.Context, resourceID string) (*models.ReviewSummary, error)
}

// TransactionRepository defines the interface for transaction data access
type TransactionRepositoryForReview interface {
	HasCompletedTransaction(ctx context.Context, userID, resourceID string) (bool, error)
}

// ResourceRepository defines the interface for resource data access
type ResourceRepositoryForReview interface {
	GetByID(ctx context.Context, id string) (*models.Resource, error)
	UpdateRating(ctx context.Context, resourceID string, rating float64, reviewCount int) error
}

// ReviewService handles review operations in the marketplace
type ReviewService struct {
	reviewRepo  ReviewRepository
	txRepo      TransactionRepositoryForReview
	resourceRepo ResourceRepositoryForReview
}

// NewReviewService creates a new review service
func NewReviewService(
	reviewRepo ReviewRepository,
	txRepo TransactionRepositoryForReview,
	resourceRepo ResourceRepositoryForReview,
) *ReviewService {
	return &ReviewService{
		reviewRepo:   reviewRepo,
		txRepo:       txRepo,
		resourceRepo: resourceRepo,
	}
}

// SubmitReview submits a new review for a resource
// Users can only submit reviews after purchasing the resource
func (s *ReviewService) SubmitReview(
	ctx context.Context,
	userID string,
	resourceID string,
	txID string,
	rating int,
	title string,
	comment string,
	pros []string,
	cons []string,
) (*models.Review, error) {
	// 1. Validate rating
	if rating < 1 || rating > 5 {
		return nil, ErrInvalidRating
	}

	// 2. Check if user has purchased the resource
	purchased, err := s.txRepo.HasCompletedTransaction(ctx, userID, resourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to check purchase status: %w", err)
	}
	if !purchased {
		return nil, ErrNotPurchased
	}

	// 3. Check if user has already reviewed
	existingReview, err := s.reviewRepo.GetByUserAndResource(ctx, userID, resourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing review: %w", err)
	}
	if existingReview != nil {
		return nil, ErrAlreadyReviewed
	}

	// 4. Create review
	review := models.NewReview(userID, resourceID, txID, rating, comment)
	review.Title = title
	review.Pros = pros
	review.Cons = cons

	if err := s.reviewRepo.Create(ctx, review); err != nil {
		return nil, fmt.Errorf("failed to create review: %w", err)
	}

	// 5. Update resource rating
	if err := s.updateResourceRating(ctx, resourceID); err != nil {
		// Log error but don't fail the review submission
		fmt.Printf("Failed to update resource rating: %v\n", err)
	}

	return review, nil
}

// GetReview gets a review by ID
func (s *ReviewService) GetReview(ctx context.Context, reviewID string) (*models.Review, error) {
	review, err := s.reviewRepo.GetByID(ctx, reviewID)
	if err != nil {
		return nil, fmt.Errorf("failed to get review: %w", err)
	}
	if review == nil {
		return nil, ErrReviewNotFound
	}
	return review, nil
}

// ListReviews lists reviews for a resource
func (s *ReviewService) ListReviews(
	ctx context.Context,
	resourceID string,
	offset int,
	limit int,
) ([]*models.Review, int64, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	reviews, total, err := s.reviewRepo.ListByResource(ctx, resourceID, offset, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list reviews: %w", err)
	}

	return reviews, total, nil
}

// ListUserReviews lists reviews by a user
func (s *ReviewService) ListUserReviews(
	ctx context.Context,
	userID string,
	offset int,
	limit int,
) ([]*models.Review, int64, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	reviews, total, err := s.reviewRepo.ListByUser(ctx, userID, offset, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list user reviews: %w", err)
	}

	return reviews, total, nil
}

// UpdateReview updates a review
func (s *ReviewService) UpdateReview(
	ctx context.Context,
	reviewID string,
	userID string,
	rating int,
	title string,
	comment string,
	pros []string,
	cons []string,
) (*models.Review, error) {
	// 1. Get review
	review, err := s.reviewRepo.GetByID(ctx, reviewID)
	if err != nil {
		return nil, fmt.Errorf("failed to get review: %w", err)
	}
	if review == nil {
		return nil, ErrReviewNotFound
	}

	// 2. Check ownership
	if review.UserID != userID {
		return nil, ErrUnauthorized
	}

	// 3. Validate rating
	if rating < 1 || rating > 5 {
		return nil, ErrInvalidRating
	}

	// 4. Update review
	review.Rating = rating
	review.Title = title
	review.Comment = comment
	review.Pros = pros
	review.Cons = cons

	if err := s.reviewRepo.Update(ctx, review); err != nil {
		return nil, fmt.Errorf("failed to update review: %w", err)
	}

	// 5. Update resource rating
	if err := s.updateResourceRating(ctx, review.ResourceID); err != nil {
		fmt.Printf("Failed to update resource rating: %v\n", err)
	}

	return review, nil
}

// DeleteReview deletes a review
func (s *ReviewService) DeleteReview(ctx context.Context, reviewID string, userID string) error {
	// 1. Get review
	review, err := s.reviewRepo.GetByID(ctx, reviewID)
	if err != nil {
		return fmt.Errorf("failed to get review: %w", err)
	}
	if review == nil {
		return ErrReviewNotFound
	}

	// 2. Check ownership
	if review.UserID != userID {
		return ErrUnauthorized
	}

	// 3. Delete review
	if err := s.reviewRepo.Delete(ctx, reviewID); err != nil {
		return fmt.Errorf("failed to delete review: %w", err)
	}

	// 4. Update resource rating
	if err := s.updateResourceRating(ctx, review.ResourceID); err != nil {
		fmt.Printf("Failed to update resource rating: %v\n", err)
	}

	return nil
}

// VoteReview votes on a review (helpful or not helpful)
func (s *ReviewService) VoteReview(
	ctx context.Context,
	userID string,
	reviewID string,
	isHelpful bool,
) error {
	// 1. Get review
	review, err := s.reviewRepo.GetByID(ctx, reviewID)
	if err != nil {
		return fmt.Errorf("failed to get review: %w", err)
	}
	if review == nil {
		return ErrReviewNotFound
	}

	// 2. Check if user has already voted
	existingVote, err := s.reviewRepo.GetVote(ctx, userID, reviewID)
	if err != nil {
		return fmt.Errorf("failed to check existing vote: %w", err)
	}

	if existingVote != nil {
		// Update existing vote
		if existingVote.IsHelpful == isHelpful {
			// Same vote, remove it (toggle)
			if err := s.reviewRepo.DeleteVote(ctx, userID, reviewID); err != nil {
				return fmt.Errorf("failed to remove vote: %w", err)
			}
			// Update counts
			if isHelpful {
				review.Helpful--
			} else {
				review.NotHelpful--
			}
		} else {
			// Change vote
			existingVote.IsHelpful = isHelpful
			if err := s.reviewRepo.UpdateVote(ctx, existingVote); err != nil {
				return fmt.Errorf("failed to update vote: %w", err)
			}
			// Update counts
			if isHelpful {
				review.Helpful++
				review.NotHelpful--
			} else {
				review.Helpful--
				review.NotHelpful++
			}
		}
	} else {
		// Create new vote
		vote := &models.ReviewVote{
			UserID:    userID,
			ReviewID:  reviewID,
			IsHelpful: isHelpful,
		}
		if err := s.reviewRepo.CreateVote(ctx, vote); err != nil {
			return fmt.Errorf("failed to create vote: %w", err)
		}
		// Update counts
		if isHelpful {
			review.Helpful++
		} else {
			review.NotHelpful++
		}
	}

	// 3. Update review counts
	if err := s.reviewRepo.Update(ctx, review); err != nil {
		return fmt.Errorf("failed to update review: %w", err)
	}

	return nil
}

// RespondToReview allows the seller to respond to a review
func (s *ReviewService) RespondToReview(
	ctx context.Context,
	reviewID string,
	sellerID string,
	response string,
) error {
	// 1. Get review
	review, err := s.reviewRepo.GetByID(ctx, reviewID)
	if err != nil {
		return fmt.Errorf("failed to get review: %w", err)
	}
	if review == nil {
		return ErrReviewNotFound
	}

	// 2. Get resource to check ownership
	resource, err := s.resourceRepo.GetByID(ctx, review.ResourceID)
	if err != nil {
		return fmt.Errorf("failed to get resource: %w", err)
	}

	// 3. Check if seller owns the resource
	if resource.OwnerID != sellerID {
		return ErrUnauthorized
	}

	// 4. Check if already responded
	if review.SellerResponse != "" {
		return errors.New("already responded to this review")
	}

	// 5. Add response
	review.AddSellerResponse(response)

	if err := s.reviewRepo.Update(ctx, review); err != nil {
		return fmt.Errorf("failed to update review: %w", err)
	}

	return nil
}

// GetReviewSummary gets the review summary for a resource
func (s *ReviewService) GetReviewSummary(ctx context.Context, resourceID string) (*models.ReviewSummary, error) {
	summary, err := s.reviewRepo.GetReviewSummary(ctx, resourceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get review summary: %w", err)
	}
	return summary, nil
}

// updateResourceRating updates the resource's average rating
func (s *ReviewService) updateResourceRating(ctx context.Context, resourceID string) error {
	summary, err := s.reviewRepo.GetReviewSummary(ctx, resourceID)
	if err != nil {
		return fmt.Errorf("failed to get review summary: %w", err)
	}

	if err := s.resourceRepo.UpdateRating(ctx, resourceID, summary.AverageRating, summary.TotalReviews); err != nil {
		return fmt.Errorf("failed to update resource rating: %w", err)
	}

	return nil
}
