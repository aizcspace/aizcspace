package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"gaas-platform/backend/internal/marketplace/models"
)

// Mock implementations for Review Service
type mockReviewRepository struct {
	mock.Mock
}

func (m *mockReviewRepository) Create(ctx context.Context, review *models.Review) error {
	args := m.Called(ctx, review)
	return args.Error(0)
}

func (m *mockReviewRepository) GetByID(ctx context.Context, id string) (*models.Review, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Review), args.Error(1)
}

func (m *mockReviewRepository) GetByUserAndResource(ctx context.Context, userID, resourceID string) (*models.Review, error) {
	args := m.Called(ctx, userID, resourceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Review), args.Error(1)
}

func (m *mockReviewRepository) ListByResource(ctx context.Context, resourceID string, offset, limit int) ([]*models.Review, int64, error) {
	args := m.Called(ctx, resourceID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.Review), args.Get(1).(int64), args.Error(2)
}

func (m *mockReviewRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*models.Review, int64, error) {
	args := m.Called(ctx, userID, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.Review), args.Get(1).(int64), args.Error(2)
}

func (m *mockReviewRepository) Update(ctx context.Context, review *models.Review) error {
	args := m.Called(ctx, review)
	return args.Error(0)
}

func (m *mockReviewRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockReviewRepository) GetVote(ctx context.Context, userID, reviewID string) (*models.ReviewVote, error) {
	args := m.Called(ctx, userID, reviewID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ReviewVote), args.Error(1)
}

func (m *mockReviewRepository) CreateVote(ctx context.Context, vote *models.ReviewVote) error {
	args := m.Called(ctx, vote)
	return args.Error(0)
}

func (m *mockReviewRepository) UpdateVote(ctx context.Context, vote *models.ReviewVote) error {
	args := m.Called(ctx, vote)
	return args.Error(0)
}

func (m *mockReviewRepository) DeleteVote(ctx context.Context, userID, reviewID string) error {
	args := m.Called(ctx, userID, reviewID)
	return args.Error(0)
}

func (m *mockReviewRepository) GetReviewSummary(ctx context.Context, resourceID string) (*models.ReviewSummary, error) {
	args := m.Called(ctx, resourceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ReviewSummary), args.Error(1)
}

type mockTransactionRepositoryForReview struct {
	mock.Mock
}

func (m *mockTransactionRepositoryForReview) HasCompletedTransaction(ctx context.Context, userID, resourceID string) (bool, error) {
	args := m.Called(ctx, userID, resourceID)
	return args.Bool(0), args.Error(1)
}

type mockResourceRepositoryForReview struct {
	mock.Mock
}

func (m *mockResourceRepositoryForReview) GetByID(ctx context.Context, id string) (*models.Resource, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Resource), args.Error(1)
}

func (m *mockResourceRepositoryForReview) UpdateRating(ctx context.Context, resourceID string, rating float64, reviewCount int) error {
	args := m.Called(ctx, resourceID, rating, reviewCount)
	return args.Error(0)
}

func setupReviewService() (*ReviewService, *mockReviewRepository, *mockTransactionRepositoryForReview, *mockResourceRepositoryForReview) {
	reviewRepo := new(mockReviewRepository)
	txRepo := new(mockTransactionRepositoryForReview)
	resourceRepo := new(mockResourceRepositoryForReview)

	service := NewReviewService(reviewRepo, txRepo, resourceRepo)

	return service, reviewRepo, txRepo, resourceRepo
}

func TestReviewService_SubmitReview_Success(t *testing.T) {
	service, reviewRepo, txRepo, resourceRepo := setupReviewService()
	ctx := context.Background()

	txRepo.On("HasCompletedTransaction", ctx, "user-1", "resource-1").Return(true, nil)
	reviewRepo.On("GetByUserAndResource", ctx, "user-1", "resource-1").Return(nil, nil)
	reviewRepo.On("Create", ctx, mock.AnythingOfType("*models.Review")).Return(nil)
	reviewRepo.On("GetReviewSummary", ctx, "resource-1").Return(&models.ReviewSummary{
		ResourceID:    "resource-1",
		AverageRating: 4.0,
		TotalReviews:  5,
	}, nil)
	resourceRepo.On("UpdateRating", ctx, "resource-1", 4.0, 5).Return(nil)

	review, err := service.SubmitReview(ctx, "user-1", "resource-1", "tx-1", 5, "Great!", "Excellent product", []string{"fast"}, []string{"expensive"})

	assert.NoError(t, err)
	assert.NotNil(t, review)
	assert.Equal(t, 5, review.Rating)
	assert.Equal(t, "Great!", review.Title)
	assert.Equal(t, "Excellent product", review.Comment)
	assert.Equal(t, []string{"fast"}, review.Pros)
	assert.Equal(t, []string{"expensive"}, review.Cons)

	reviewRepo.AssertExpectations(t)
	txRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestReviewService_SubmitReview_InvalidRating(t *testing.T) {
	service, _, _, _ := setupReviewService()
	ctx := context.Background()

	tests := []struct {
		name   string
		rating int
	}{
		{
			name:   "rating too low",
			rating: 0,
		},
		{
			name:   "rating too high",
			rating: 6,
		},
		{
			name:   "negative rating",
			rating: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			review, err := service.SubmitReview(ctx, "user-1", "resource-1", "tx-1", tt.rating, "", "", nil, nil)

			assert.Error(t, err)
			assert.Nil(t, review)
			assert.ErrorIs(t, err, ErrInvalidRating)
		})
	}
}

func TestReviewService_SubmitReview_NotPurchased(t *testing.T) {
	service, reviewRepo, txRepo, _ := setupReviewService()
	ctx := context.Background()

	txRepo.On("HasCompletedTransaction", ctx, "user-1", "resource-1").Return(false, nil)

	review, err := service.SubmitReview(ctx, "user-1", "resource-1", "tx-1", 5, "", "", nil, nil)

	assert.Error(t, err)
	assert.Nil(t, review)
	assert.ErrorIs(t, err, ErrNotPurchased)

	txRepo.AssertExpectations(t)
	reviewRepo.AssertNotCalled(t, "Create")
}

func TestReviewService_SubmitReview_AlreadyReviewed(t *testing.T) {
	service, reviewRepo, txRepo, _ := setupReviewService()
	ctx := context.Background()

	existingReview := &models.Review{
		ID:         "review-1",
		UserID:     "user-1",
		ResourceID: "resource-1",
		Rating:     4,
	}

	txRepo.On("HasCompletedTransaction", ctx, "user-1", "resource-1").Return(true, nil)
	reviewRepo.On("GetByUserAndResource", ctx, "user-1", "resource-1").Return(existingReview, nil)

	review, err := service.SubmitReview(ctx, "user-1", "resource-1", "tx-1", 5, "", "", nil, nil)

	assert.Error(t, err)
	assert.Nil(t, review)
	assert.ErrorIs(t, err, ErrAlreadyReviewed)

	txRepo.AssertExpectations(t)
	reviewRepo.AssertExpectations(t)
}

func TestReviewService_SubmitReview_PurchaseCheckError(t *testing.T) {
	service, reviewRepo, txRepo, _ := setupReviewService()
	ctx := context.Background()

	txRepo.On("HasCompletedTransaction", ctx, "user-1", "resource-1").Return(false, errors.New("database error"))

	review, err := service.SubmitReview(ctx, "user-1", "resource-1", "tx-1", 5, "", "", nil, nil)

	assert.Error(t, err)
	assert.Nil(t, review)
	assert.Contains(t, err.Error(), "failed to check purchase status")

	txRepo.AssertExpectations(t)
	reviewRepo.AssertNotCalled(t, "Create")
}

func TestReviewService_GetReview_Success(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	expectedReview := &models.Review{
		ID:         "review-1",
		UserID:     "user-1",
		ResourceID: "resource-1",
		Rating:     5,
		Comment:    "Great product!",
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(expectedReview, nil)

	review, err := service.GetReview(ctx, "review-1")

	assert.NoError(t, err)
	assert.NotNil(t, review)
	assert.Equal(t, expectedReview.ID, review.ID)
	assert.Equal(t, expectedReview.Rating, review.Rating)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_GetReview_NotFound(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	reviewRepo.On("GetByID", ctx, "review-1").Return(nil, nil)

	review, err := service.GetReview(ctx, "review-1")

	assert.Error(t, err)
	assert.Nil(t, review)
	assert.ErrorIs(t, err, ErrReviewNotFound)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_ListReviews_Success(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	reviews := []*models.Review{
		{
			ID:         "review-1",
			UserID:     "user-1",
			ResourceID: "resource-1",
			Rating:     5,
		},
		{
			ID:         "review-2",
			UserID:     "user-2",
			ResourceID: "resource-1",
			Rating:     4,
		},
	}

	reviewRepo.On("ListByResource", ctx, "resource-1", 0, 10).Return(reviews, int64(2), nil)

	result, total, err := service.ListReviews(ctx, "resource-1", 0, 10)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(2), total)
	assert.Equal(t, 2, len(result))

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_ListReviews_InvalidLimit(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	reviewRepo.On("ListByResource", ctx, "resource-1", 0, 10).Return([]*models.Review{}, int64(0), nil)

	result, total, err := service.ListReviews(ctx, "resource-1", 0, 0) // Should default to 10

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(0), total)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_ListReviews_MaxLimit(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	reviewRepo.On("ListByResource", ctx, "resource-1", 0, 100).Return([]*models.Review{}, int64(0), nil)

	result, total, err := service.ListReviews(ctx, "resource-1", 0, 200) // Should be capped at 100

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(0), total)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_ListUserReviews_Success(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	reviews := []*models.Review{
		{
			ID:         "review-1",
			UserID:     "user-1",
			ResourceID: "resource-1",
			Rating:     5,
		},
	}

	reviewRepo.On("ListByUser", ctx, "user-1", 0, 10).Return(reviews, int64(1), nil)

	result, total, err := service.ListUserReviews(ctx, "user-1", 0, 10)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(1), total)
	assert.Equal(t, 1, len(result))

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_UpdateReview_Success(t *testing.T) {
	service, reviewRepo, _, resourceRepo := setupReviewService()
	ctx := context.Background()

	existingReview := &models.Review{
		ID:         "review-1",
		UserID:     "user-1",
		ResourceID: "resource-1",
		Rating:     4,
		Comment:    "Good",
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(existingReview, nil)
	reviewRepo.On("Update", ctx, mock.AnythingOfType("*models.Review")).Return(nil)
	reviewRepo.On("GetReviewSummary", ctx, "resource-1").Return(&models.ReviewSummary{
		ResourceID:    "resource-1",
		AverageRating: 4.5,
		TotalReviews:  10,
	}, nil)
	resourceRepo.On("UpdateRating", ctx, "resource-1", 4.5, 10).Return(nil)

	review, err := service.UpdateReview(ctx, "review-1", "user-1", 5, "Updated", "Excellent!", []string{"pro"}, []string{"con"})

	assert.NoError(t, err)
	assert.NotNil(t, review)
	assert.Equal(t, 5, review.Rating)
	assert.Equal(t, "Updated", review.Title)
	assert.Equal(t, "Excellent!", review.Comment)

	reviewRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestReviewService_UpdateReview_NotFound(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	reviewRepo.On("GetByID", ctx, "review-1").Return(nil, nil)

	review, err := service.UpdateReview(ctx, "review-1", "user-1", 5, "", "", nil, nil)

	assert.Error(t, err)
	assert.Nil(t, review)
	assert.ErrorIs(t, err, ErrReviewNotFound)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_UpdateReview_Unauthorized(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	existingReview := &models.Review{
		ID:         "review-1",
		UserID:     "user-2", // Different user
		ResourceID: "resource-1",
		Rating:     4,
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(existingReview, nil)

	review, err := service.UpdateReview(ctx, "review-1", "user-1", 5, "", "", nil, nil)

	assert.Error(t, err)
	assert.Nil(t, review)
	assert.ErrorIs(t, err, ErrUnauthorized)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_UpdateReview_InvalidRating(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	existingReview := &models.Review{
		ID:         "review-1",
		UserID:     "user-1",
		ResourceID: "resource-1",
		Rating:     4,
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(existingReview, nil)

	review, err := service.UpdateReview(ctx, "review-1", "user-1", 6, "", "", nil, nil) // Invalid rating

	assert.Error(t, err)
	assert.Nil(t, review)
	assert.ErrorIs(t, err, ErrInvalidRating)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_DeleteReview_Success(t *testing.T) {
	service, reviewRepo, _, resourceRepo := setupReviewService()
	ctx := context.Background()

	existingReview := &models.Review{
		ID:         "review-1",
		UserID:     "user-1",
		ResourceID: "resource-1",
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(existingReview, nil)
	reviewRepo.On("Delete", ctx, "review-1").Return(nil)
	reviewRepo.On("GetReviewSummary", ctx, "resource-1").Return(&models.ReviewSummary{
		ResourceID:    "resource-1",
		AverageRating: 4.0,
		TotalReviews:  4,
	}, nil)
	resourceRepo.On("UpdateRating", ctx, "resource-1", 4.0, 4).Return(nil)

	err := service.DeleteReview(ctx, "review-1", "user-1")

	assert.NoError(t, err)

	reviewRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestReviewService_DeleteReview_NotFound(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	reviewRepo.On("GetByID", ctx, "review-1").Return(nil, nil)

	err := service.DeleteReview(ctx, "review-1", "user-1")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrReviewNotFound)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_DeleteReview_Unauthorized(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	existingReview := &models.Review{
		ID:         "review-1",
		UserID:     "user-2", // Different user
		ResourceID: "resource-1",
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(existingReview, nil)

	err := service.DeleteReview(ctx, "review-1", "user-1")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrUnauthorized)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_VoteReview_NewHelpfulVote(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	review := &models.Review{
		ID:         "review-1",
		Helpful:    0,
		NotHelpful: 0,
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(review, nil)
	reviewRepo.On("GetVote", ctx, "user-1", "review-1").Return(nil, nil)
	reviewRepo.On("CreateVote", ctx, mock.AnythingOfType("*models.ReviewVote")).Return(nil)
	reviewRepo.On("Update", ctx, review).Return(nil)

	err := service.VoteReview(ctx, "user-1", "review-1", true)

	assert.NoError(t, err)
	assert.Equal(t, 1, review.Helpful)
	assert.Equal(t, 0, review.NotHelpful)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_VoteReview_NewNotHelpfulVote(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	review := &models.Review{
		ID:         "review-1",
		Helpful:    0,
		NotHelpful: 0,
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(review, nil)
	reviewRepo.On("GetVote", ctx, "user-1", "review-1").Return(nil, nil)
	reviewRepo.On("CreateVote", ctx, mock.AnythingOfType("*models.ReviewVote")).Return(nil)
	reviewRepo.On("Update", ctx, review).Return(nil)

	err := service.VoteReview(ctx, "user-1", "review-1", false)

	assert.NoError(t, err)
	assert.Equal(t, 0, review.Helpful)
	assert.Equal(t, 1, review.NotHelpful)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_VoteReview_ToggleVote(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	review := &models.Review{
		ID:         "review-1",
		Helpful:    1,
		NotHelpful: 0,
	}

	existingVote := &models.ReviewVote{
		UserID:    "user-1",
		ReviewID:  "review-1",
		IsHelpful: true,
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(review, nil)
	reviewRepo.On("GetVote", ctx, "user-1", "review-1").Return(existingVote, nil)
	reviewRepo.On("DeleteVote", ctx, "user-1", "review-1").Return(nil)
	reviewRepo.On("Update", ctx, review).Return(nil)

	err := service.VoteReview(ctx, "user-1", "review-1", true) // Same vote, should toggle off

	assert.NoError(t, err)
	assert.Equal(t, 0, review.Helpful)
	assert.Equal(t, 0, review.NotHelpful)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_VoteReview_ChangeVote(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	review := &models.Review{
		ID:         "review-1",
		Helpful:    1,
		NotHelpful: 0,
	}

	existingVote := &models.ReviewVote{
		UserID:    "user-1",
		ReviewID:  "review-1",
		IsHelpful: true,
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(review, nil)
	reviewRepo.On("GetVote", ctx, "user-1", "review-1").Return(existingVote, nil)
	reviewRepo.On("UpdateVote", ctx, mock.AnythingOfType("*models.ReviewVote")).Return(nil)
	reviewRepo.On("Update", ctx, review).Return(nil)

	err := service.VoteReview(ctx, "user-1", "review-1", false) // Change from helpful to not helpful

	assert.NoError(t, err)
	assert.Equal(t, 0, review.Helpful)
	assert.Equal(t, 1, review.NotHelpful)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_VoteReview_ReviewNotFound(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	reviewRepo.On("GetByID", ctx, "review-1").Return(nil, nil)

	err := service.VoteReview(ctx, "user-1", "review-1", true)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrReviewNotFound)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_RespondToReview_Success(t *testing.T) {
	service, reviewRepo, _, resourceRepo := setupReviewService()
	ctx := context.Background()

	review := &models.Review{
		ID:             "review-1",
		ResourceID:     "resource-1",
		SellerResponse: "",
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "seller-1",
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(review, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)
	reviewRepo.On("Update", ctx, review).Return(nil)

	err := service.RespondToReview(ctx, "review-1", "seller-1", "Thank you for your review!")

	assert.NoError(t, err)
	assert.Equal(t, "Thank you for your review!", review.SellerResponse)
	assert.NotNil(t, review.SellerResponseAt)

	reviewRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestReviewService_RespondToReview_NotFound(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	reviewRepo.On("GetByID", ctx, "review-1").Return(nil, nil)

	err := service.RespondToReview(ctx, "review-1", "seller-1", "Response")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrReviewNotFound)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_RespondToReview_Unauthorized(t *testing.T) {
	service, reviewRepo, _, resourceRepo := setupReviewService()
	ctx := context.Background()

	review := &models.Review{
		ID:         "review-1",
		ResourceID: "resource-1",
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "seller-2", // Different seller
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(review, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)

	err := service.RespondToReview(ctx, "review-1", "seller-1", "Response")

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrUnauthorized)

	reviewRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestReviewService_RespondToReview_AlreadyResponded(t *testing.T) {
	service, reviewRepo, _, resourceRepo := setupReviewService()
	ctx := context.Background()

	review := &models.Review{
		ID:             "review-1",
		ResourceID:     "resource-1",
		SellerResponse: "Already responded",
	}

	resource := &models.Resource{
		ID:      "resource-1",
		OwnerID: "seller-1",
	}

	reviewRepo.On("GetByID", ctx, "review-1").Return(review, nil)
	resourceRepo.On("GetByID", ctx, "resource-1").Return(resource, nil)

	err := service.RespondToReview(ctx, "review-1", "seller-1", "New response")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already responded")

	reviewRepo.AssertExpectations(t)
	resourceRepo.AssertExpectations(t)
}

func TestReviewService_GetReviewSummary_Success(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	summary := &models.ReviewSummary{
		ResourceID:    "resource-1",
		AverageRating: 4.5,
		TotalReviews:  10,
	}

	reviewRepo.On("GetReviewSummary", ctx, "resource-1").Return(summary, nil)

	result, err := service.GetReviewSummary(ctx, "resource-1")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 4.5, result.AverageRating)
	assert.Equal(t, 10, result.TotalReviews)

	reviewRepo.AssertExpectations(t)
}

func TestReviewService_GetReviewSummary_Error(t *testing.T) {
	service, reviewRepo, _, _ := setupReviewService()
	ctx := context.Background()

	reviewRepo.On("GetReviewSummary", ctx, "resource-1").Return(nil, errors.New("database error"))

	result, err := service.GetReviewSummary(ctx, "resource-1")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to get review summary")

	reviewRepo.AssertExpectations(t)
}
