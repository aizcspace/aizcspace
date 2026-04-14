// Package api provides HTTP handlers for the marketplace
package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gaas-platform/backend/internal/marketplace/models"
	"gaas-platform/backend/internal/marketplace/services"
)

// Handler provides HTTP handlers for marketplace operations
type Handler struct {
	resourceService  ResourceService
	paymentService   PaymentService
	reviewService    ReviewService
	searchService    SearchService
	versionService   VersionService
	securityService  SecurityService
}

// NewHandler creates a new marketplace handler
func NewHandler(
	resourceService ResourceService,
	paymentService PaymentService,
	reviewService ReviewService,
	searchService SearchService,
	versionService VersionService,
	securityService SecurityService,
) *Handler {
	return &Handler{
		resourceService:  resourceService,
		paymentService:   paymentService,
		reviewService:    reviewService,
		searchService:    searchService,
		versionService:   versionService,
		securityService:  securityService,
	}
}

// ResourceService defines the interface for resource operations
type ResourceService interface {
	CreateResource(ctx context.Context, req *services.CreateResourceRequest, ownerID string) (*models.Resource, error)
	GetResource(ctx context.Context, id string) (*models.Resource, error)
	UpdateResource(ctx context.Context, id string, req *services.UpdateResourceRequest, userID string) (*models.Resource, error)
	DeleteResource(ctx context.Context, id string, userID string) error
	ListResources(ctx context.Context, filters services.SearchFilters, page, pageSize int) (*services.SearchResult, error)
	GetPurchasedResourcesByUser(ctx context.Context, userID string, resourceType models.ResourceType, page, pageSize int) (*services.SearchResult, error)
}

// PaymentService defines the interface for payment operations
type PaymentService interface {
	Purchase(ctx context.Context, userID string, resourceID string, paymentType models.PaymentType) (*services.PurchaseResult, error)
	CheckAccess(ctx context.Context, userID string, resourceID string) (bool, error)
	GetTransaction(ctx context.Context, transactionID string) (*models.Transaction, error)
}

// ReviewService defines the interface for review operations
type ReviewService interface {
	SubmitReview(ctx context.Context, userID string, resourceID string, txID string, rating int, title string, comment string, pros []string, cons []string) (*models.Review, error)
	ListReviews(ctx context.Context, resourceID string, offset int, limit int) ([]*models.Review, int64, error)
	VoteReview(ctx context.Context, userID string, reviewID string, isHelpful bool) error
	GetReviewSummary(ctx context.Context, resourceID string) (*models.ReviewSummary, error)
}

// SearchService defines the interface for search operations
type SearchService interface {
	Search(ctx context.Context, query string, filters services.SearchFilters, page int, pageSize int) (*services.SearchResult, error)
	GetRecommendations(ctx context.Context, userID string, limit int) ([]*models.Resource, error)
	GetTrending(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error)
	GetNewArrivals(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error)
	GetFeatured(ctx context.Context, resourceType models.ResourceType, limit int) ([]*models.Resource, error)
	GetCategories(ctx context.Context) ([]string, error)
	GetTags(ctx context.Context, limit int) ([]string, error)
}

// VersionService defines the interface for version operations
type VersionService interface {
	CreateVersion(ctx context.Context, resourceID string, version string, changelog string, content []byte, metadata []byte, userID string) (*models.ResourceVersion, error)
	ListVersions(ctx context.Context, resourceID string, offset int, limit int) ([]*models.ResourceVersion, int64, error)
	GetVersion(ctx context.Context, versionID string) (*models.ResourceVersion, error)
	PublishVersion(ctx context.Context, versionID string, userID string) error
	DeprecateVersion(ctx context.Context, versionID string, userID string, reason string) error
}

// SecurityService defines the interface for security operations
type SecurityService interface {
	ScanResource(ctx context.Context, resourceID string, resourceType models.ResourceType, content []byte) (*models.SecurityReport, error)
	GetReport(ctx context.Context, reportID string) (*models.SecurityReport, error)
	GetResourceSecurityReport(ctx context.Context, resourceID string) (*models.SecurityReport, error)
	ApproveReport(ctx context.Context, reportID string, reviewerID string, notes string) error
	RejectReport(ctx context.Context, reportID string, reviewerID string, reason string) error
	ListPendingReports(ctx context.Context, offset int, limit int) ([]*models.SecurityReport, int64, error)
}

// CreateResourceRequest represents a request to create a resource
type CreateResourceRequest struct {
	Type         models.ResourceType `json:"type" binding:"required"`
	Name         string              `json:"name" binding:"required,max=100"`
	Description  string              `json:"description" binding:"max=5000"`
	ShortDesc    string              `json:"short_desc" binding:"max=200"`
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
	Name         string      `json:"name" binding:"max=100"`
	Description  string      `json:"description" binding:"max=5000"`
	ShortDesc    string      `json:"short_desc" binding:"max=200"`
	PriceModel   models.PriceModel `json:"price_model"`
	Price        int64       `json:"price"`
	MonthlyPrice int64       `json:"monthly_price"`
	YearlyPrice  int64       `json:"yearly_price"`
	Tags         []string    `json:"tags"`
	Categories   []string    `json:"categories"`
	Content      interface{} `json:"content"`
	Metadata     interface{} `json:"metadata"`
	IsPublic     *bool       `json:"is_public"`
}

// ListResourcesResponse represents the response for listing resources
type ListResourcesResponse struct {
	Data  []*models.Resource `json:"data"`
	Total int64              `json:"total"`
	Page  int                `json:"page"`
	Size  int                `json:"size"`
}

// CreateResource handles creating a new resource
func (h *Handler) CreateResource(c *gin.Context) {
	var req CreateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Convert to service request
	serviceReq := &services.CreateResourceRequest{
		Type:         req.Type,
		Name:         req.Name,
		Description:  req.Description,
		ShortDesc:    req.ShortDesc,
		PriceModel:   req.PriceModel,
		Price:        req.Price,
		MonthlyPrice: req.MonthlyPrice,
		YearlyPrice:  req.YearlyPrice,
		Tags:         req.Tags,
		Categories:   req.Categories,
		Content:      req.Content,
		Metadata:     req.Metadata,
	}

	resource, err := h.resourceService.CreateResource(c.Request.Context(), serviceReq, userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resource)
}

// GetResource handles getting a resource by ID
func (h *Handler) GetResource(c *gin.Context) {
	id := c.Param("id")

	resource, err := h.resourceService.GetResource(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if resource == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
		return
	}

	c.JSON(http.StatusOK, resource)
}

// GetMyPurchasedResources handles getting resources purchased by the current user
func (h *Handler) GetMyPurchasedResources(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	resourceType := models.ResourceType(c.Query("type"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	result, err := h.resourceService.GetPurchasedResourcesByUser(c.Request.Context(), userID.(string), resourceType, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ListResourcesResponse{
		Data:  result.Resources,
		Total: result.Total,
		Page:  result.Page,
		Size:  result.PageSize,
	})
}

// UpdateResource handles updating a resource
func (h *Handler) UpdateResource(c *gin.Context) {
	id := c.Param("id")

	var req UpdateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Convert to service request
	serviceReq := &services.UpdateResourceRequest{
		Name:         req.Name,
		Description:  req.Description,
		ShortDesc:    req.ShortDesc,
		PriceModel:   req.PriceModel,
		Price:        req.Price,
		MonthlyPrice: req.MonthlyPrice,
		YearlyPrice:  req.YearlyPrice,
		Tags:         req.Tags,
		Categories:   req.Categories,
		Content:      req.Content,
		Metadata:     req.Metadata,
		IsPublic:     req.IsPublic,
	}

	resource, err := h.resourceService.UpdateResource(c.Request.Context(), id, serviceReq, userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resource)
}

// DeleteResource handles deleting a resource
func (h *Handler) DeleteResource(c *gin.Context) {
	id := c.Param("id")

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.resourceService.DeleteResource(c.Request.Context(), id, userID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// ListResources handles listing resources
func (h *Handler) ListResources(c *gin.Context) {
	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filters := services.SearchFilters{
		Type:       models.ResourceType(c.Query("type")),
		Category:   c.Query("category"),
		SortBy:     c.DefaultQuery("sort_by", "created_at"),
		SortOrder:  c.DefaultQuery("sort_order", "desc"),
		Status:     models.ResourceStatusApproved,
	}

	if priceMin := c.Query("price_min"); priceMin != "" {
		filters.PriceMin, _ = strconv.ParseInt(priceMin, 10, 64)
	}
	if priceMax := c.Query("price_max"); priceMax != "" {
		filters.PriceMax, _ = strconv.ParseInt(priceMax, 10, 64)
	}
	if ratingMin := c.Query("rating_min"); ratingMin != "" {
		filters.RatingMin, _ = strconv.ParseFloat(ratingMin, 64)
	}

	result, err := h.resourceService.ListResources(c.Request.Context(), filters, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ListResourcesResponse{
		Data:  result.Resources,
		Total: result.Total,
		Page:  result.Page,
		Size:  result.PageSize,
	})
}

// SearchResources handles searching resources
func (h *Handler) SearchResources(c *gin.Context) {
	query := c.Query("q")
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if err != nil || pageSize < 1 {
		pageSize = 20
	}

	filters := services.SearchFilters{
		Type:         models.ResourceType(c.Query("type")),
		Category:     c.Query("category"),
		SortBy:       c.DefaultQuery("sort_by", "relevance"),
		SortOrder:    c.DefaultQuery("sort_order", "desc"),
		UseAIRanking: c.Query("ai_ranking") == "true",
	}

	result, err := h.searchService.Search(c.Request.Context(), query, filters, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ListResourcesResponse{
		Data:  result.Resources,
		Total: result.Total,
		Page:  result.Page,
		Size:  result.PageSize,
	})
}

// GetRecommendations handles getting AI recommendations
func (h *Handler) GetRecommendations(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	userID, exists := c.Get("userID")
	if !exists {
		// For anonymous users, return trending resources instead
		resources, err := h.searchService.GetTrending(c.Request.Context(), "", limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": resources})
		return
	}

	resources, err := h.searchService.GetRecommendations(c.Request.Context(), userID.(string), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resources})
}

// PurchaseRequest represents a purchase request
type PurchaseRequest struct {
	PaymentType models.PaymentType `json:"payment_type" binding:"required"`
}

// PurchaseResource handles purchasing a resource
func (h *Handler) PurchaseResource(c *gin.Context) {
	resourceID := c.Param("id")

	var req PurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	result, err := h.paymentService.Purchase(c.Request.Context(), userID.(string), resourceID, req.PaymentType)
	if err != nil {
		switch err {
		case services.ErrInsufficientBalance:
			c.JSON(http.StatusPaymentRequired, gin.H{"error": err.Error()})
		case services.ErrAlreadyPurchased:
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		case services.ErrResourceNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, result)
}

// SubmitReviewRequest represents a request to submit a review
type SubmitReviewRequest struct {
	Rating  int      `json:"rating" binding:"required,min=1,max=5"`
	Title   string   `json:"title" binding:"max=200"`
	Comment string   `json:"comment" binding:"max=5000"`
	Pros    []string `json:"pros"`
	Cons    []string `json:"cons"`
}

// SubmitReview handles submitting a review
func (h *Handler) SubmitReview(c *gin.Context) {
	resourceID := c.Param("id")

	var req SubmitReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Get transaction ID for this purchase
	// In a real implementation, you'd look up the transaction
	txID := c.Query("tx_id")

	review, err := h.reviewService.SubmitReview(
		c.Request.Context(),
		userID.(string),
		resourceID,
		txID,
		req.Rating,
		req.Title,
		req.Comment,
		req.Pros,
		req.Cons,
	)
	if err != nil {
		switch err {
		case services.ErrNotPurchased:
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case services.ErrAlreadyReviewed:
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, review)
}

// ListReviews handles listing reviews for a resource
func (h *Handler) ListReviews(c *gin.Context) {
	resourceID := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	offset := (page - 1) * pageSize

	reviews, total, err := h.reviewService.ListReviews(c.Request.Context(), resourceID, offset, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  reviews,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

// VoteReviewRequest represents a request to vote on a review
type VoteReviewRequest struct {
	IsHelpful bool `json:"is_helpful"`
}

// VoteReview handles voting on a review
func (h *Handler) VoteReview(c *gin.Context) {
	reviewID := c.Param("reviewId")

	var req VoteReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.reviewService.VoteReview(c.Request.Context(), userID.(string), reviewID, req.IsHelpful); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "vote recorded"})
}

// CreateVersionRequest represents a request to create a version
type CreateVersionRequest struct {
	Version  string      `json:"version" binding:"required"`
	Changelog string     `json:"changelog"`
	Content  interface{} `json:"content"`
	Metadata interface{} `json:"metadata"`
}

// CreateVersion handles creating a new version
func (h *Handler) CreateVersion(c *gin.Context) {
	resourceID := c.Param("id")

	var req CreateVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Convert content and metadata to JSON
	contentJSON, _ := json.Marshal(req.Content)
	metadataJSON, _ := json.Marshal(req.Metadata)

	version, err := h.versionService.CreateVersion(
		c.Request.Context(),
		resourceID,
		req.Version,
		req.Changelog,
		contentJSON,
		metadataJSON,
		userID.(string),
	)
	if err != nil {
		switch err {
		case services.ErrInvalidVersion:
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case services.ErrVersionExists:
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, version)
}

// ListVersions handles listing versions for a resource
func (h *Handler) ListVersions(c *gin.Context) {
	resourceID := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	offset := (page - 1) * pageSize

	versions, total, err := h.versionService.ListVersions(c.Request.Context(), resourceID, offset, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  versions,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

// GetTrending handles getting trending resources
func (h *Handler) GetTrending(c *gin.Context) {
	resourceType := models.ResourceType(c.Query("type"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	resources, err := h.searchService.GetTrending(c.Request.Context(), resourceType, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resources})
}

// GetNewArrivals handles getting new arrival resources
func (h *Handler) GetNewArrivals(c *gin.Context) {
	resourceType := models.ResourceType(c.Query("type"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	resources, err := h.searchService.GetNewArrivals(c.Request.Context(), resourceType, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resources})
}

// GetFeatured handles getting featured resources
func (h *Handler) GetFeatured(c *gin.Context) {
	resourceType := models.ResourceType(c.Query("type"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	resources, err := h.searchService.GetFeatured(c.Request.Context(), resourceType, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resources})
}

// GetCategories handles getting all categories
func (h *Handler) GetCategories(c *gin.Context) {
	categories, err := h.searchService.GetCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": categories})
}

// GetTags handles getting popular tags
func (h *Handler) GetTags(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	tags, err := h.searchService.GetTags(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": tags})
}

// ScanResourceRequest represents a request to scan a resource for security issues
type ScanResourceRequest struct {
	Content []byte `json:"content"`
}

// ScanResource handles scanning a resource for security issues
func (h *Handler) ScanResource(c *gin.Context) {
	resourceID := c.Param("id")

	var req ScanResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get resource to determine type
	resource, err := h.resourceService.GetResource(c.Request.Context(), resourceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if resource == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
		return
	}

	// Perform security scan
	report, err := h.securityService.ScanResource(c.Request.Context(), resourceID, resource.Type, req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, report)
}

// GetSecurityReport handles getting a security report by ID
func (h *Handler) GetSecurityReport(c *gin.Context) {
	reportID := c.Param("reportId")

	report, err := h.securityService.GetReport(c.Request.Context(), reportID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if report == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "security report not found"})
		return
	}

	c.JSON(http.StatusOK, report)
}

// GetResourceSecurityReport handles getting the security report for a resource
func (h *Handler) GetResourceSecurityReport(c *gin.Context) {
	resourceID := c.Param("id")

	report, err := h.securityService.GetResourceSecurityReport(c.Request.Context(), resourceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if report == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "security report not found"})
		return
	}

	c.JSON(http.StatusOK, report)
}

// ApproveSecurityReportRequest represents a request to approve a security report
type ApproveSecurityReportRequest struct {
	Notes string `json:"notes"`
}

// ApproveSecurityReport handles approving a security report
func (h *Handler) ApproveSecurityReport(c *gin.Context) {
	reportID := c.Param("reportId")

	var req ApproveSecurityReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get reviewer ID from context (set by auth middleware)
	reviewerID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.securityService.ApproveReport(c.Request.Context(), reportID, reviewerID.(string), req.Notes); err != nil {
		switch err {
		case services.ErrSecurityReportNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "security report approved"})
}

// RejectSecurityReportRequest represents a request to reject a security report
type RejectSecurityReportRequest struct {
	Reason string `json:"reason"`
}

// RejectSecurityReport handles rejecting a security report
func (h *Handler) RejectSecurityReport(c *gin.Context) {
	reportID := c.Param("reportId")

	var req RejectSecurityReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get reviewer ID from context
	reviewerID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.securityService.RejectReport(c.Request.Context(), reportID, reviewerID.(string), req.Reason); err != nil {
		switch err {
		case services.ErrSecurityReportNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "security report rejected"})
}

// ListPendingSecurityReports handles listing pending security reports (admin only)
func (h *Handler) ListPendingSecurityReports(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	offset := (page - 1) * pageSize

	reports, total, err := h.securityService.ListPendingReports(c.Request.Context(), offset, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  reports,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}
