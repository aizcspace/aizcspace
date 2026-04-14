// Package api provides integration tests for the marketplace API
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"gaas-platform/backend/internal/marketplace/models"
	"gaas-platform/backend/internal/marketplace/services"
)

// Mock implementations for services

type mockResourceService struct {
	mock.Mock
}

func (m *mockResourceService) CreateResource(ctx context.Context, req *services.CreateResourceRequest, ownerID string) (*models.Resource, error) {
	args := m.Called(ctx, req, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Resource), args.Error(1)
}

func (m *mockResourceService) GetResource(ctx context.Context, id string) (*models.Resource, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Resource), args.Error(1)
}

func (m *mockResourceService) UpdateResource(ctx context.Context, id string, req *services.UpdateResourceRequest, userID string) (*models.Resource, error) {
	args := m.Called(ctx, id, req, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Resource), args.Error(1)
}

func (m *mockResourceService) DeleteResource(ctx context.Context, id string, userID string) error {
	args := m.Called(ctx, id, userID)
	return args.Error(0)
}

func (m *mockResourceService) ListResources(ctx context.Context, filters services.SearchFilters, page, pageSize int) (*services.SearchResult, error) {
	args := m.Called(ctx, filters, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.SearchResult), args.Error(1)
}

func (m *mockResourceService) GetPurchasedResourcesByUser(ctx context.Context, userID string, resourceType models.ResourceType, page, pageSize int) (*services.SearchResult, error) {
	args := m.Called(ctx, userID, resourceType, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.SearchResult), args.Error(1)
}

type mockPaymentService struct {
	mock.Mock
}

func (m *mockPaymentService) Purchase(ctx context.Context, userID string, resourceID string, paymentType models.PaymentType) (*services.PurchaseResult, error) {
	args := m.Called(ctx, userID, resourceID, paymentType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.PurchaseResult), args.Error(1)
}

func (m *mockPaymentService) CheckAccess(ctx context.Context, userID string, resourceID string) (bool, error) {
	args := m.Called(ctx, userID, resourceID)
	return args.Bool(0), args.Error(1)
}

func (m *mockPaymentService) GetTransaction(ctx context.Context, transactionID string) (*models.Transaction, error) {
	args := m.Called(ctx, transactionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Transaction), args.Error(1)
}

type mockReviewService struct {
	mock.Mock
}

func (m *mockReviewService) SubmitReview(ctx context.Context, userID string, resourceID string, txID string, rating int, title string, comment string, pros []string, cons []string) (*models.Review, error) {
	args := m.Called(ctx, userID, resourceID, txID, rating, title, comment, pros, cons)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Review), args.Error(1)
}

func (m *mockReviewService) ListReviews(ctx context.Context, resourceID string, offset int, limit int) ([]*models.Review, int64, error) {
	args := m.Called(ctx, resourceID, offset, limit)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*models.Review), args.Get(1).(int64), args.Error(2)
}

func (m *mockReviewService) VoteReview(ctx context.Context, userID string, reviewID string, isHelpful bool) error {
	args := m.Called(ctx, userID, reviewID, isHelpful)
	return args.Error(0)
}

func (m *mockReviewService) GetReviewSummary(ctx context.Context, resourceID string) (*models.ReviewSummary, error) {
	args := m.Called(ctx, resourceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ReviewSummary), args.Error(1)
}

type mockSearchService struct {
	mock.Mock
}

func (m *mockSearchService) Search(ctx context.Context, query string, filters services.SearchFilters, page int, pageSize int) (*services.SearchResult, error) {
	args := m.Called(ctx, query, filters, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.SearchResult), args.Error(1)
}

func (m *mockSearchService) GetRecommendations(ctx context.Context, userID string, limit int) ([]*models.Resource, error) {
	args := m.Called(ctx, userID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Resource), args.Error(1)
}

func (m *mockSearchService) GetTrending(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	args := m.Called(ctx, resourceType, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Resource), args.Error(1)
}

func (m *mockSearchService) GetNewArrivals(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	args := m.Called(ctx, resourceType, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Resource), args.Error(1)
}

func (m *mockSearchService) GetFeatured(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error) {
	args := m.Called(ctx, resourceType, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Resource), args.Error(1)
}

func (m *mockSearchService) GetCategories(ctx context.Context) ([]string, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *mockSearchService) GetTags(ctx context.Context, limit int) ([]string, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

type mockVersionService struct {
	mock.Mock
}

func (m *mockVersionService) CreateVersion(ctx context.Context, resourceID string, version string, changelog string, content []byte, metadata []byte, createdBy string) (*models.ResourceVersion, error) {
	args := m.Called(ctx, resourceID, version, changelog, content, metadata, createdBy)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ResourceVersion), args.Error(1)
}

func (m *mockVersionService) ListVersions(ctx context.Context, resourceID string, offset int, limit int) ([]*models.ResourceVersion, int64, error) {
	args := m.Called(ctx, resourceID, offset, limit)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*models.ResourceVersion), args.Get(1).(int64), args.Error(2)
}

func (m *mockVersionService) GetVersion(ctx context.Context, versionID string) (*models.ResourceVersion, error) {
	args := m.Called(ctx, versionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ResourceVersion), args.Error(1)
}

func (m *mockVersionService) PublishVersion(ctx context.Context, versionID string, userID string) error {
	args := m.Called(ctx, versionID, userID)
	return args.Error(0)
}

func (m *mockVersionService) DeprecateVersion(ctx context.Context, versionID string, userID string, reason string) error {
	args := m.Called(ctx, versionID, userID, reason)
	return args.Error(0)
}

type mockSecurityService struct {
	mock.Mock
}

func (m *mockSecurityService) ScanResource(ctx context.Context, resourceID string, resourceType models.ResourceType, content []byte) (*models.SecurityReport, error) {
	args := m.Called(ctx, resourceID, resourceType, content)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.SecurityReport), args.Error(1)
}

func (m *mockSecurityService) GetReport(ctx context.Context, reportID string) (*models.SecurityReport, error) {
	args := m.Called(ctx, reportID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.SecurityReport), args.Error(1)
}

func (m *mockSecurityService) ApproveReport(ctx context.Context, reportID string, reviewerID string, notes string) error {
	args := m.Called(ctx, reportID, reviewerID, notes)
	return args.Error(0)
}

func (m *mockSecurityService) RejectReport(ctx context.Context, reportID string, reviewerID string, reason string) error {
	args := m.Called(ctx, reportID, reviewerID, reason)
	return args.Error(0)
}

func (m *mockSecurityService) GetResourceSecurityReport(ctx context.Context, resourceID string) (*models.SecurityReport, error) {
	args := m.Called(ctx, resourceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.SecurityReport), args.Error(1)
}

func (m *mockSecurityService) ListPendingReports(ctx context.Context, offset int, limit int) ([]*models.SecurityReport, int64, error) {
	args := m.Called(ctx, offset, limit)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.SecurityReport), args.Get(1).(int64), args.Error(2)
}

// IntegrationTestSuite is the test suite for marketplace API integration tests
type IntegrationTestSuite struct {
	suite.Suite
	router            *gin.Engine
	resourceService   *mockResourceService
	paymentService    *mockPaymentService
	reviewService     *mockReviewService
	searchService     *mockSearchService
	versionService    *mockVersionService
	securityService   *mockSecurityService
	handler           *Handler
	testUserID        string
	testResourceID    string
	testReviewID      string
}

func (s *IntegrationTestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)
	s.testUserID = "user-123"
	s.testResourceID = "resource-456"
	s.testReviewID = "review-789"
}

func (s *IntegrationTestSuite) SetupTest() {
	s.resourceService = new(mockResourceService)
	s.paymentService = new(mockPaymentService)
	s.reviewService = new(mockReviewService)
	s.searchService = new(mockSearchService)
	s.versionService = new(mockVersionService)
	s.securityService = new(mockSecurityService)

	s.handler = NewHandler(
		s.resourceService,
		s.paymentService,
		s.reviewService,
		s.searchService,
		s.versionService,
		s.securityService,
	)

	s.router = gin.New()
	s.setupRoutes()
}

func (s *IntegrationTestSuite) TearDownTest() {
	s.resourceService.AssertExpectations(s.T())
	s.paymentService.AssertExpectations(s.T())
	s.reviewService.AssertExpectations(s.T())
	s.searchService.AssertExpectations(s.T())
	s.versionService.AssertExpectations(s.T())
}

func (s *IntegrationTestSuite) setupRoutes() {
	// Public routes
	public := s.router.Group("/marketplace")
	{
		public.GET("/resources", s.handler.ListResources)
		public.GET("/resources/:id", s.handler.GetResource)
		public.GET("/resources/:id/reviews", s.handler.ListReviews)
		public.GET("/resources/:id/versions", s.handler.ListVersions)
		public.GET("/search", s.handler.SearchResources)
		public.GET("/recommend", s.handler.GetRecommendations)
		public.GET("/trending", s.handler.GetTrending)
		public.GET("/new-arrivals", s.handler.GetNewArrivals)
		public.GET("/featured", s.handler.GetFeatured)
		public.GET("/categories", s.handler.GetCategories)
		public.GET("/tags", s.handler.GetTags)
	}

	// Protected routes (with auth middleware simulation)
	protected := s.router.Group("/marketplace")
	protected.Use(s.authMiddleware())
	{
		protected.POST("/resources", s.handler.CreateResource)
		protected.PUT("/resources/:id", s.handler.UpdateResource)
		protected.DELETE("/resources/:id", s.handler.DeleteResource)
		protected.POST("/resources/:id/purchase", s.handler.PurchaseResource)
		protected.POST("/resources/:id/reviews", s.handler.SubmitReview)
		protected.POST("/reviews/:reviewId/vote", s.handler.VoteReview)
		protected.POST("/resources/:id/versions", s.handler.CreateVersion)
	}
}

func (s *IntegrationTestSuite) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("userID", s.testUserID)
		c.Next()
	}
}

func (s *IntegrationTestSuite) makeRequest(method, path string, body interface{}) *httptest.ResponseRecorder {
	var reqBody []byte
	if body != nil {
		var err error
		reqBody, err = json.Marshal(body)
		s.Require().NoError(err)
	}

	req := httptest.NewRequest(method, path, bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)
	return w
}

// ==================== Resource Publishing Flow Tests ====================

func (s *IntegrationTestSuite) TestResourcePublishingFlow() {
	s.Run("Complete resource lifecycle", func() {
		// Step 1: Create resource
		createReq := CreateResourceRequest{
			Type:         models.ResourceTypeSkill,
			Name:         "Test Skill",
			Description:  "A test skill for automation",
			ShortDesc:    "Test automation skill",
			PriceModel:   models.PriceModelOneTime,
			Price:        1000,
			Tags:         []string{"automation", "test"},
			Categories:   []string{"Developer Tools"},
		}

		createdResource := &models.Resource{
			ID:          s.testResourceID,
			Type:        models.ResourceTypeSkill,
			Name:        "Test Skill",
			Description: "A test skill for automation",
			OwnerID:     s.testUserID,
			Price:       1000,
			Status:      models.ResourceStatusDraft,
		}

		s.resourceService.On("CreateResource", mock.Anything, &services.CreateResourceRequest{
			Type:        createReq.Type,
			Name:        createReq.Name,
			Description: createReq.Description,
			ShortDesc:   createReq.ShortDesc,
			PriceModel:  createReq.PriceModel,
			Price:       createReq.Price,
			Tags:        createReq.Tags,
			Categories:  createReq.Categories,
		}, s.testUserID).
			Return(createdResource, nil).Once()

		w := s.makeRequest("POST", "/marketplace/resources", createReq)
		s.Equal(http.StatusCreated, w.Code)

		var createResp models.Resource
		s.NoError(json.Unmarshal(w.Body.Bytes(), &createResp))
		s.Equal("Test Skill", createResp.Name)

		// Step 2: Get resource
		s.resourceService.On("GetResource", mock.Anything, s.testResourceID).
			Return(createdResource, nil).Once()

		w = s.makeRequest("GET", fmt.Sprintf("/marketplace/resources/%s", s.testResourceID), nil)
		s.Equal(http.StatusOK, w.Code)

		var getResp models.Resource
		s.NoError(json.Unmarshal(w.Body.Bytes(), &getResp))
		s.Equal(s.testResourceID, getResp.ID)

		// Step 3: Update resource
		updateReq := UpdateResourceRequest{
			Name:        "Updated Test Skill",
			Description: "Updated description",
		}

		updatedResource := &models.Resource{
			ID:          s.testResourceID,
			Type:        models.ResourceTypeSkill,
			Name:        "Updated Test Skill",
			Description: "Updated description",
			OwnerID:     s.testUserID,
			Price:       1000,
		}

		s.resourceService.On("UpdateResource", mock.Anything, s.testResourceID, &services.UpdateResourceRequest{
			Name:        updateReq.Name,
			Description: updateReq.Description,
		}, s.testUserID).
			Return(updatedResource, nil).Once()

		w = s.makeRequest("PUT", fmt.Sprintf("/marketplace/resources/%s", s.testResourceID), updateReq)
		s.Equal(http.StatusOK, w.Code)

		var updateResp models.Resource
		s.NoError(json.Unmarshal(w.Body.Bytes(), &updateResp))
		s.Equal("Updated Test Skill", updateResp.Name)

		// Step 4: Delete resource
		s.resourceService.On("DeleteResource", mock.Anything, s.testResourceID, s.testUserID).
			Return(nil).Once()

		w = s.makeRequest("DELETE", fmt.Sprintf("/marketplace/resources/%s", s.testResourceID), nil)
		s.Equal(http.StatusNoContent, w.Code)
	})
}

func (s *IntegrationTestSuite) TestCreateResourceValidation() {
	s.Run("Invalid request - missing required fields", func() {
		invalidReq := CreateResourceRequest{
			// Missing Type and Name
			Description: "Test description",
		}

		w := s.makeRequest("POST", "/marketplace/resources", invalidReq)
		s.Equal(http.StatusBadRequest, w.Code)
	})

	s.Run("Unauthorized - no user ID", func() {
		// Create router without auth middleware
		router := gin.New()
		router.POST("/marketplace/resources", s.handler.CreateResource)

		reqBody, _ := json.Marshal(CreateResourceRequest{
			Type: models.ResourceTypeSkill,
			Name: "Test",
		})

		req := httptest.NewRequest("POST", "/marketplace/resources", bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		s.Equal(http.StatusUnauthorized, w.Code)
	})
}

// ==================== Purchase Flow Tests ====================

func (s *IntegrationTestSuite) TestPurchaseFlow() {
	s.Run("Successful purchase", func() {
		purchaseReq := PurchaseRequest{
			PaymentType: models.PaymentTypeOneTime,
		}

		purchaseResult := &services.PurchaseResult{
			TransactionID: "tx-123",
			TxHash:        "0xabc123",
			Status:        models.TransactionStatusCompleted,
			Amount:        1000,
			PlatformFee:   200,
			DeveloperFee:  800,
		}

		s.paymentService.On("Purchase", mock.Anything, s.testUserID, s.testResourceID, models.PaymentTypeOneTime).
			Return(purchaseResult, nil).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/purchase", s.testResourceID), purchaseReq)
		s.Equal(http.StatusOK, w.Code)

		var resp services.PurchaseResult
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal("tx-123", resp.TransactionID)
		s.Equal(int64(1000), resp.Amount)
	})

	s.Run("Insufficient balance", func() {
		purchaseReq := PurchaseRequest{
			PaymentType: models.PaymentTypeOneTime,
		}

		s.paymentService.On("Purchase", mock.Anything, s.testUserID, s.testResourceID, models.PaymentTypeOneTime).
			Return(nil, services.ErrInsufficientBalance).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/purchase", s.testResourceID), purchaseReq)
		s.Equal(http.StatusPaymentRequired, w.Code)
	})

	s.Run("Already purchased", func() {
		purchaseReq := PurchaseRequest{
			PaymentType: models.PaymentTypeOneTime,
		}

		s.paymentService.On("Purchase", mock.Anything, s.testUserID, s.testResourceID, models.PaymentTypeOneTime).
			Return(nil, services.ErrAlreadyPurchased).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/purchase", s.testResourceID), purchaseReq)
		s.Equal(http.StatusConflict, w.Code)
	})

	s.Run("Resource not found", func() {
		purchaseReq := PurchaseRequest{
			PaymentType: models.PaymentTypeOneTime,
		}

		s.paymentService.On("Purchase", mock.Anything, s.testUserID, s.testResourceID, models.PaymentTypeOneTime).
			Return(nil, services.ErrResourceNotFound).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/purchase", s.testResourceID), purchaseReq)
		s.Equal(http.StatusNotFound, w.Code)
	})

	s.Run("Invalid payment type", func() {
		purchaseReq := PurchaseRequest{
			// Invalid empty payment type
		}

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/purchase", s.testResourceID), purchaseReq)
		s.Equal(http.StatusBadRequest, w.Code)
	})
}

// ==================== Review System Tests ====================

func (s *IntegrationTestSuite) TestReviewSystemFlow() {
	s.Run("Submit and list reviews", func() {
		// Step 1: Submit review
		reviewReq := SubmitReviewRequest{
			Rating:  5,
			Title:   "Great resource!",
			Comment: "This is exactly what I needed.",
			Pros:    []string{"Easy to use", "Well documented"},
			Cons:    []string{"None"},
		}

		review := &models.Review{
			ID:         s.testReviewID,
			UserID:     s.testUserID,
			ResourceID: s.testResourceID,
			Rating:     5,
			Title:      "Great resource!",
			Comment:    "This is exactly what I needed.",
			Pros:       []string{"Easy to use", "Well documented"},
			Cons:       []string{"None"},
		}

		s.reviewService.On("SubmitReview", mock.Anything, s.testUserID, s.testResourceID, "", 5, "Great resource!", "This is exactly what I needed.", []string{"Easy to use", "Well documented"}, []string{"None"}).
			Return(review, nil).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/reviews", s.testResourceID), reviewReq)
		s.Equal(http.StatusCreated, w.Code)

		var submitResp models.Review
		s.NoError(json.Unmarshal(w.Body.Bytes(), &submitResp))
		s.Equal(5, submitResp.Rating)

		// Step 2: List reviews
		reviews := []*models.Review{review}
		s.reviewService.On("ListReviews", mock.Anything, s.testResourceID, 0, 20).
			Return(reviews, int64(1), nil).Once()

		w = s.makeRequest("GET", fmt.Sprintf("/marketplace/resources/%s/reviews", s.testResourceID), nil)
		s.Equal(http.StatusOK, w.Code)

		var listResp map[string]interface{}
		s.NoError(json.Unmarshal(w.Body.Bytes(), &listResp))
		s.Equal(float64(1), listResp["total"])
	})

	s.Run("Vote on review", func() {
		voteReq := VoteReviewRequest{
			IsHelpful: true,
		}

		s.reviewService.On("VoteReview", mock.Anything, s.testUserID, s.testReviewID, true).
			Return(nil).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/reviews/%s/vote", s.testReviewID), voteReq)
		s.Equal(http.StatusOK, w.Code)
	})

	s.Run("Not purchased - cannot review", func() {
		reviewReq := SubmitReviewRequest{
			Rating:  5,
			Comment: "Test review",
		}

		s.reviewService.On("SubmitReview", mock.Anything, s.testUserID, s.testResourceID, "", 5, "", "Test review", []string(nil), []string(nil)).
			Return(nil, services.ErrNotPurchased).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/reviews", s.testResourceID), reviewReq)
		s.Equal(http.StatusForbidden, w.Code)
	})

	s.Run("Already reviewed", func() {
		reviewReq := SubmitReviewRequest{
			Rating:  5,
			Comment: "Test review",
		}

		s.reviewService.On("SubmitReview", mock.Anything, s.testUserID, s.testResourceID, "", 5, "", "Test review", []string(nil), []string(nil)).
			Return(nil, services.ErrAlreadyReviewed).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/reviews", s.testResourceID), reviewReq)
		s.Equal(http.StatusConflict, w.Code)
	})

	s.Run("Invalid rating", func() {
		reviewReq := SubmitReviewRequest{
			Rating:  6, // Invalid: should be 1-5
			Comment: "Test review",
		}

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/reviews", s.testResourceID), reviewReq)
		s.Equal(http.StatusBadRequest, w.Code)
	})
}

// ==================== Search and Discovery Tests ====================

func (s *IntegrationTestSuite) TestSearchAndDiscovery() {
	s.Run("Search resources", func() {
		resources := []*models.Resource{
			{
				ID:   "res-1",
				Name: "AI Model",
				Type: models.ResourceTypeAIModel,
			},
			{
				ID:   "res-2",
				Name: "API Wrapper",
				Type: models.ResourceTypeAPI,
			},
		}

		result := &services.SearchResult{
			Resources: resources,
			Total:     2,
			Page:      1,
			PageSize:  20,
		}

		s.searchService.On("Search", mock.Anything, "ai", mock.Anything, 1, 20).
			Return(result, nil).Once()

		w := s.makeRequest("GET", "/marketplace/search?q=ai", nil)
		s.Equal(http.StatusOK, w.Code)

		var resp ListResourcesResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(int64(2), resp.Total)
		s.Len(resp.Data, 2)
	})

	s.Run("Get recommendations", func() {
		resources := []*models.Resource{
			{
				ID:   "rec-1",
				Name: "Recommended Resource 1",
			},
			{
				ID:   "rec-2",
				Name: "Recommended Resource 2",
			},
		}

		// For anonymous users, GetRecommendations calls GetTrending
		s.searchService.On("GetTrending", mock.Anything, models.ResourceType(""), 10).
			Return(resources, nil).Once()

		w := s.makeRequest("GET", "/marketplace/recommend", nil)
		s.Equal(http.StatusOK, w.Code)

		var resp map[string][]models.Resource
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Len(resp["data"], 2)
	})

	s.Run("Get trending", func() {
		resources := []*models.Resource{
			{
				ID:   "trend-1",
				Name: "Trending Resource",
			},
		}

		s.searchService.On("GetTrending", mock.Anything, models.ResourceType(""), 10).
			Return(resources, nil).Once()

		w := s.makeRequest("GET", "/marketplace/trending", nil)
		s.Equal(http.StatusOK, w.Code)
	})

	s.Run("Get new arrivals", func() {
		resources := []*models.Resource{
			{
				ID:   "new-1",
				Name: "New Resource",
			},
		}

		s.searchService.On("GetNewArrivals", mock.Anything, models.ResourceType(""), 10).
			Return(resources, nil).Once()

		w := s.makeRequest("GET", "/marketplace/new-arrivals", nil)
		s.Equal(http.StatusOK, w.Code)
	})

	s.Run("Get featured", func() {
		resources := []*models.Resource{
			{
				ID:   "feat-1",
				Name: "Featured Resource",
			},
		}

		s.searchService.On("GetFeatured", mock.Anything, models.ResourceType(""), 10).
			Return(resources, nil).Once()

		w := s.makeRequest("GET", "/marketplace/featured", nil)
		s.Equal(http.StatusOK, w.Code)
	})

	s.Run("Get categories", func() {
		categories := []string{"AI/ML", "Data Processing", "Automation"}

		s.searchService.On("GetCategories", mock.Anything).
			Return(categories, nil).Once()

		w := s.makeRequest("GET", "/marketplace/categories", nil)
		s.Equal(http.StatusOK, w.Code)

		var resp map[string][]string
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Len(resp["data"], 3)
	})

	s.Run("Get tags", func() {
		tags := []string{"llm", "api", "automation"}

		s.searchService.On("GetTags", mock.Anything, 20).
			Return(tags, nil).Once()

		w := s.makeRequest("GET", "/marketplace/tags", nil)
		s.Equal(http.StatusOK, w.Code)

		var resp map[string][]string
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Len(resp["data"], 3)
	})
}

// ==================== Version Management Tests ====================

func (s *IntegrationTestSuite) TestVersionManagement() {
	s.Run("Create and list versions", func() {
		// Step 1: Create version
		versionReq := CreateVersionRequest{
			Version:   "1.0.0",
			Changelog: "Initial release",
			Content:   map[string]string{"entry": "main.py"},
		}

		version := &models.ResourceVersion{
			ID:         "ver-1",
			ResourceID: s.testResourceID,
			Version:    "1.0.0",
			Changelog:  "Initial release",
			Status:     models.VersionStatusDraft,
		}

		s.versionService.On("CreateVersion", mock.Anything, s.testResourceID, "1.0.0", "Initial release", mock.Anything, mock.Anything, s.testUserID).
			Return(version, nil).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/versions", s.testResourceID), versionReq)
		s.Equal(http.StatusCreated, w.Code)

		var createResp models.ResourceVersion
		s.NoError(json.Unmarshal(w.Body.Bytes(), &createResp))
		s.Equal("1.0.0", createResp.Version)

		// Step 2: List versions
		versions := []*models.ResourceVersion{version}
		s.versionService.On("ListVersions", mock.Anything, s.testResourceID, 0, 20).
			Return(versions, int64(1), nil).Once()

		w = s.makeRequest("GET", fmt.Sprintf("/marketplace/resources/%s/versions", s.testResourceID), nil)
		s.Equal(http.StatusOK, w.Code)

		var listResp map[string]interface{}
		s.NoError(json.Unmarshal(w.Body.Bytes(), &listResp))
		s.Equal(float64(1), listResp["total"])
	})

	s.Run("Invalid version format", func() {
		versionReq := CreateVersionRequest{
			Version:   "invalid-version",
			Changelog: "Test",
		}

		s.versionService.On("CreateVersion", mock.Anything, s.testResourceID, "invalid-version", "Test", mock.Anything, mock.Anything, s.testUserID).
			Return(nil, services.ErrInvalidVersion).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/versions", s.testResourceID), versionReq)
		s.Equal(http.StatusBadRequest, w.Code)
	})

	s.Run("Version already exists", func() {
		versionReq := CreateVersionRequest{
			Version:   "1.0.0",
			Changelog: "Test",
		}

		s.versionService.On("CreateVersion", mock.Anything, s.testResourceID, "1.0.0", "Test", mock.Anything, mock.Anything, s.testUserID).
			Return(nil, services.ErrVersionExists).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/versions", s.testResourceID), versionReq)
		s.Equal(http.StatusConflict, w.Code)
	})
}

// ==================== Error Handling and Edge Cases ====================

func (s *IntegrationTestSuite) TestErrorHandling() {
	s.Run("Resource not found", func() {
		s.resourceService.On("GetResource", mock.Anything, "non-existent").
			Return(nil, nil).Once()

		w := s.makeRequest("GET", "/marketplace/resources/non-existent", nil)
		s.Equal(http.StatusNotFound, w.Code)
	})

	s.Run("Internal server error", func() {
		s.resourceService.On("GetResource", mock.Anything, "error-id").
			Return(nil, errors.New("database connection failed")).Once()

		w := s.makeRequest("GET", "/marketplace/resources/error-id", nil)
		s.Equal(http.StatusInternalServerError, w.Code)
	})

	s.Run("Invalid JSON body", func() {
		req := httptest.NewRequest("POST", "/marketplace/resources", bytes.NewBufferString("invalid json"))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusBadRequest, w.Code)
	})

	s.Run("Invalid query parameters", func() {
		// Test with invalid page parameter - should still work with defaults
		result := &services.SearchResult{
			Resources: []*models.Resource{},
			Total:     0,
			Page:      1,
			PageSize:  20,
		}

		s.searchService.On("Search", mock.Anything, "", mock.Anything, 1, 20).
			Return(result, nil).Once()

		w := s.makeRequest("GET", "/marketplace/search?page=invalid", nil)
		s.Equal(http.StatusOK, w.Code)
	})
}

// ==================== Pagination Tests ====================

func (s *IntegrationTestSuite) TestPagination() {
	s.Run("List resources with pagination", func() {
		resources := []*models.Resource{
			{ID: "res-1", Name: "Resource 1"},
			{ID: "res-2", Name: "Resource 2"},
		}

		result := &services.SearchResult{
			Resources: resources,
			Total:     100,
			Page:      2,
			PageSize:  20,
		}

		s.resourceService.On("ListResources", mock.Anything, mock.Anything, 2, 20).
			Return(result, nil).Once()

		w := s.makeRequest("GET", "/marketplace/resources?page=2&page_size=20", nil)
		s.Equal(http.StatusOK, w.Code)

		var resp ListResourcesResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(int64(100), resp.Total)
		s.Equal(2, resp.Page)
		s.Equal(20, resp.Size)
	})

	s.Run("Search with filters", func() {
		resources := []*models.Resource{
			{ID: "res-1", Name: "AI Model", Type: models.ResourceTypeAIModel},
		}

		result := &services.SearchResult{
			Resources: resources,
			Total:     1,
			Page:      1,
			PageSize:  10,
		}

		s.searchService.On("Search", mock.Anything, "ai", mock.MatchedBy(func(filters services.SearchFilters) bool {
			return filters.Type == models.ResourceTypeAIModel && filters.Category == "AI/ML"
		}), 1, 10).
			Return(result, nil).Once()

		w := s.makeRequest("GET", "/marketplace/search?q=ai&type=ai-model&category=AI/ML&page=1&page_size=10", nil)
		s.Equal(http.StatusOK, w.Code)

		var resp ListResourcesResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(int64(1), resp.Total)
	})
}

// ==================== Resource Type Tests ====================

func (s *IntegrationTestSuite) TestResourceTypes() {
	s.Run("Create different resource types", func() {
		testCases := []struct {
			name         string
			resourceType models.ResourceType
		}{
			{"Recipe", models.ResourceTypeRecipe},
			{"MCP", models.ResourceTypeMCP},
			{"API", models.ResourceTypeAPI},
			{"Skill", models.ResourceTypeSkill},
			{"CLI", models.ResourceTypeCLI},
			{"AIModel", models.ResourceTypeAIModel},
			{"Talent", models.ResourceTypeTalent},
		}

		for _, tc := range testCases {
			s.Run(tc.name, func() {
				createReq := CreateResourceRequest{
					Type: tc.resourceType,
					Name: fmt.Sprintf("Test %s", tc.name),
				}

				createdResource := &models.Resource{
					ID:     fmt.Sprintf("res-%s", tc.name),
					Type:   tc.resourceType,
					Name:   fmt.Sprintf("Test %s", tc.name),
					OwnerID: s.testUserID,
				}

				s.resourceService.On("CreateResource", mock.Anything, &services.CreateResourceRequest{
					Type: createReq.Type,
					Name: createReq.Name,
				}, s.testUserID).
					Return(createdResource, nil).Once()

				w := s.makeRequest("POST", "/marketplace/resources", createReq)
				s.Equal(http.StatusCreated, w.Code)

				var resp models.Resource
				s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
				s.Equal(tc.resourceType, resp.Type)
			})
		}
	})
}

// ==================== API Contract Tests ====================

func (s *IntegrationTestSuite) TestAPIContract() {
	s.Run("Response format validation", func() {
		resource := &models.Resource{
			ID:            s.testResourceID,
			Type:          models.ResourceTypeSkill,
			Name:          "Test Resource",
			Description:   "Test Description",
			ShortDesc:     "Short desc",
			OwnerID:       s.testUserID,
			Price:         1000,
			MonthlyPrice:  500,
			YearlyPrice:   5000,
			Downloads:     100,
			Rating:        4.5,
			ReviewCount:   10,
			LatestVersion: "1.0.0",
			Status:        models.ResourceStatusApproved,
			Tags:          []string{"test", "skill"},
			Categories:    []string{"Developer Tools"},
			IsPublic:      true,
			IsVerified:    true,
		}

		s.resourceService.On("GetResource", mock.Anything, s.testResourceID).
			Return(resource, nil).Once()

		w := s.makeRequest("GET", fmt.Sprintf("/marketplace/resources/%s", s.testResourceID), nil)
		s.Equal(http.StatusOK, w.Code)

		var resp map[string]interface{}
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))

		// Verify all expected fields are present
		s.NotNil(resp["id"])
		s.NotNil(resp["type"])
		s.NotNil(resp["name"])
		s.NotNil(resp["description"])
		s.NotNil(resp["owner_id"])
		s.NotNil(resp["price"])
		s.NotNil(resp["rating"])
		s.NotNil(resp["status"])
	})

	s.Run("Error response format", func() {
		s.resourceService.On("GetResource", mock.Anything, "error-id").
			Return(nil, errors.New("internal error")).Once()

		w := s.makeRequest("GET", "/marketplace/resources/error-id", nil)
		s.Equal(http.StatusInternalServerError, w.Code)

		var resp map[string]string
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.NotEmpty(resp["error"])
	})
}

// ==================== Performance Tests ====================

func (s *IntegrationTestSuite) TestPerformance() {
	s.Run("Concurrent requests", func() {
		resource := &models.Resource{
			ID:   s.testResourceID,
			Name: "Test Resource",
		}

		s.resourceService.On("GetResource", mock.Anything, s.testResourceID).
			Return(resource, nil).Times(10)

		// Simulate concurrent requests
		done := make(chan bool, 10)
		for i := 0; i < 10; i++ {
			go func() {
				w := s.makeRequest("GET", fmt.Sprintf("/marketplace/resources/%s", s.testResourceID), nil)
				s.Equal(http.StatusOK, w.Code)
				done <- true
			}()
		}

		// Wait for all requests to complete
		for i := 0; i < 10; i++ {
			<-done
		}
	})
}

// ==================== Security Tests ====================

func (s *IntegrationTestSuite) TestSecurity() {
	s.Run("SQL injection attempt", func() {
		// Attempt SQL injection in search query
		result := &services.SearchResult{
			Resources: []*models.Resource{},
			Total:     0,
		}

		s.searchService.On("Search", mock.Anything, "'; DROP TABLE resources; --", mock.Anything, 1, 20).
			Return(result, nil).Once()

		w := s.makeRequest("GET", "/marketplace/search?q=%27%3B%20DROP%20TABLE%20resources%3B%20--", nil)
		s.Equal(http.StatusOK, w.Code)
	})

	s.Run("XSS attempt in review", func() {
		reviewReq := SubmitReviewRequest{
			Rating:  5,
			Comment: "<script>alert('xss')</script>",
		}

		review := &models.Review{
			ID:      s.testReviewID,
			Rating:  5,
			Comment: "<script>alert('xss')</script>",
		}

		s.reviewService.On("SubmitReview", mock.Anything, s.testUserID, s.testResourceID, "", 5, "", "<script>alert('xss')</script>", []string(nil), []string(nil)).
			Return(review, nil).Once()

		w := s.makeRequest("POST", fmt.Sprintf("/marketplace/resources/%s/reviews", s.testResourceID), reviewReq)
		s.Equal(http.StatusCreated, w.Code)
	})
}

// ==================== End-to-End Workflow Tests ====================

func (s *IntegrationTestSuite) TestEndToEndWorkflow() {
	s.Run("Complete marketplace workflow", func() {
		// 1. Create resource
		createReq := CreateResourceRequest{
			Type:        models.ResourceTypeSkill,
			Name:        "E2E Test Skill",
			Description: "End-to-end test resource",
			PriceModel:  models.PriceModelOneTime,
			Price:       5000,
			Tags:        []string{"e2e", "test"},
		}

		createdResource := &models.Resource{
			ID:     "e2e-res-1",
			Type:   models.ResourceTypeSkill,
			Name:   "E2E Test Skill",
			OwnerID: s.testUserID,
			Price:  5000,
			Status: models.ResourceStatusDraft,
		}

		s.resourceService.On("CreateResource", mock.Anything, &services.CreateResourceRequest{
			Type:        createReq.Type,
			Name:        createReq.Name,
			Description: createReq.Description,
			ShortDesc:   createReq.ShortDesc,
			PriceModel:  createReq.PriceModel,
			Price:       createReq.Price,
			Tags:        createReq.Tags,
			Categories:  createReq.Categories,
		}, s.testUserID).
			Return(createdResource, nil).Once()

		w := s.makeRequest("POST", "/marketplace/resources", createReq)
		s.Equal(http.StatusCreated, w.Code)

		// 2. Create version
		versionReq := CreateVersionRequest{
			Version:   "1.0.0",
			Changelog: "Initial release",
		}

		version := &models.ResourceVersion{
			ID:         "e2e-ver-1",
			ResourceID: "e2e-res-1",
			Version:    "1.0.0",
		}

		s.versionService.On("CreateVersion", mock.Anything, "e2e-res-1", "1.0.0", "Initial release", mock.Anything, mock.Anything, s.testUserID).
			Return(version, nil).Once()

		w = s.makeRequest("POST", "/marketplace/resources/e2e-res-1/versions", versionReq)
		s.Equal(http.StatusCreated, w.Code)

		// 3. Purchase resource
		purchaseReq := PurchaseRequest{
			PaymentType: models.PaymentTypeOneTime,
		}

		purchaseResult := &services.PurchaseResult{
			TransactionID: "e2e-tx-1",
			Status:        models.TransactionStatusCompleted,
			Amount:        5000,
		}

		s.paymentService.On("Purchase", mock.Anything, s.testUserID, "e2e-res-1", models.PaymentTypeOneTime).
			Return(purchaseResult, nil).Once()

		w = s.makeRequest("POST", "/marketplace/resources/e2e-res-1/purchase", purchaseReq)
		s.Equal(http.StatusOK, w.Code)

		// 4. Submit review
		reviewReq := SubmitReviewRequest{
			Rating:  5,
			Title:   "Excellent!",
			Comment: "Works perfectly",
		}

		review := &models.Review{
			ID:      "e2e-review-1",
			Rating:  5,
			Title:   "Excellent!",
			Comment: "Works perfectly",
		}

		s.reviewService.On("SubmitReview", mock.Anything, s.testUserID, "e2e-res-1", "", 5, "Excellent!", "Works perfectly", []string(nil), []string(nil)).
			Return(review, nil).Once()

		w = s.makeRequest("POST", "/marketplace/resources/e2e-res-1/reviews", reviewReq)
		s.Equal(http.StatusCreated, w.Code)
	})
}

// Run the test suite
func TestIntegrationSuite(t *testing.T) {
	suite.Run(t, new(IntegrationTestSuite))
}

// ==================== Benchmark Tests ====================

func BenchmarkListResources(b *testing.B) {
	gin.SetMode(gin.TestMode)

	resourceService := new(mockResourceService)
	paymentService := new(mockPaymentService)
	reviewService := new(mockReviewService)
	searchService := new(mockSearchService)
	versionService := new(mockVersionService)
	securityService := new(mockSecurityService)

	handler := NewHandler(
		resourceService,
		paymentService,
		reviewService,
		searchService,
		versionService,
		securityService,
	)

	router := gin.New()
	router.GET("/marketplace/resources", handler.ListResources)

	result := &services.SearchResult{
		Resources: []*models.Resource{
			{ID: "1", Name: "Resource 1"},
			{ID: "2", Name: "Resource 2"},
		},
		Total:    2,
		Page:     1,
		PageSize: 20,
	}

	resourceService.On("ListResources", mock.Anything, mock.Anything, 1, 20).
		Return(result, nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/marketplace/resources", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}

func BenchmarkSearchResources(b *testing.B) {
	gin.SetMode(gin.TestMode)

	resourceService := new(mockResourceService)
	paymentService := new(mockPaymentService)
	reviewService := new(mockReviewService)
	searchService := new(mockSearchService)
	versionService := new(mockVersionService)
	securityService := new(mockSecurityService)

	handler := NewHandler(
		resourceService,
		paymentService,
		reviewService,
		searchService,
		versionService,
		securityService,
	)

	router := gin.New()
	router.GET("/marketplace/search", handler.SearchResources)

	result := &services.SearchResult{
		Resources: []*models.Resource{
			{ID: "1", Name: "AI Model"},
		},
		Total:    1,
		Page:     1,
		PageSize: 20,
	}

	searchService.On("Search", mock.Anything, "ai", mock.Anything, 1, 20).
		Return(result, nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/marketplace/search?q=ai", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}

// ==================== Helper Functions ====================

func createTestResource(id string, resourceType models.ResourceType) *models.Resource {
	return &models.Resource{
		ID:          id,
		Type:        resourceType,
		Name:        fmt.Sprintf("Test %s", resourceType),
		Description: "Test description",
		OwnerID:     "test-user",
		Price:       1000,
		Status:      models.ResourceStatusApproved,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func createTestReview(id string, resourceID string, userID string) *models.Review {
	return &models.Review{
		ID:         id,
		ResourceID: resourceID,
		UserID:     userID,
		Rating:     5,
		Comment:    "Great resource!",
		CreatedAt:  time.Now(),
	}
}

func createTestVersion(id string, resourceID string, version string) *models.ResourceVersion {
	return &models.ResourceVersion{
		ID:         id,
		ResourceID: resourceID,
		Version:    version,
		Status:     models.VersionStatusPublished,
		CreatedAt:  time.Now(),
	}
}
