// Package activity provides activity logging and audit trail for GAAS Platform
package activity

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Activity represents an activity log entry
type Activity struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	UserID     string    `json:"user_id" gorm:"index"`
	Action     string    `json:"action" gorm:"index"` // create, update, delete, login, etc.
	Resource   string    `json:"resource"`            // user, project, order, etc.
	ResourceID string    `json:"resource_id"`
	Metadata   string    `json:"metadata"` // JSON string
	IP         string    `json:"ip"`
	UserAgent  string    `json:"user_agent"`
	Status     string    `json:"status"` // success, failed
	ErrorMsg   string    `json:"error_msg,omitempty"`
	CreatedAt  time.Time `json:"created_at" gorm:"index"`
}

// Repository defines activity repository interface
type Repository interface {
	Create(ctx context.Context, activity *Activity) error
	GetByID(ctx context.Context, id string) (*Activity, error)
	GetByUser(ctx context.Context, userID string, limit, offset int) ([]*Activity, int64, error)
	GetByAction(ctx context.Context, action string, limit, offset int) ([]*Activity, int64, error)
	GetByResource(ctx context.Context, resource, resourceID string) ([]*Activity, error)
	Search(ctx context.Context, filter *Filter) ([]*Activity, int64, error)
}

// Filter represents activity search filter
type Filter struct {
	UserID     string
	Action     string
	Resource   string
	ResourceID string
	StartTime  *time.Time
	EndTime    *time.Time
	Limit      int
	Offset     int
}

// GormRepository implements Repository using GORM
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates a new GormRepository
func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}

// Create creates an activity log
func (r *GormRepository) Create(ctx context.Context, activity *Activity) error {
	return r.db.WithContext(ctx).Create(activity).Error
}

// GetByID gets activity by ID
func (r *GormRepository) GetByID(ctx context.Context, id string) (*Activity, error) {
	var activity Activity
	err := r.db.WithContext(ctx).First(&activity, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &activity, nil
}

// GetByUser gets activities by user
func (r *GormRepository) GetByUser(ctx context.Context, userID string, limit, offset int) ([]*Activity, int64, error) {
	var activities []*Activity
	var count int64

	err := r.db.WithContext(ctx).Model(&Activity{}).Where("user_id = ?", userID).Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&activities).Error
	return activities, count, err
}

// GetByAction gets activities by action
func (r *GormRepository) GetByAction(ctx context.Context, action string, limit, offset int) ([]*Activity, int64, error) {
	var activities []*Activity
	var count int64

	err := r.db.WithContext(ctx).Model(&Activity{}).Where("action = ?", action).Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("action = ?", action).Order("created_at DESC").Limit(limit).Offset(offset).Find(&activities).Error
	return activities, count, err
}

// GetByResource gets activities by resource
func (r *GormRepository) GetByResource(ctx context.Context, resource, resourceID string) ([]*Activity, error) {
	var activities []*Activity
	err := r.db.WithContext(ctx).Where("resource = ? AND resource_id = ?", resource, resourceID).Order("created_at DESC").Find(&activities).Error
	return activities, err
}

// Search searches activities
func (r *GormRepository) Search(ctx context.Context, filter *Filter) ([]*Activity, int64, error) {
	var activities []*Activity
	var count int64

	query := r.db.WithContext(ctx).Model(&Activity{})

	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.Action != "" {
		query = query.Where("action = ?", filter.Action)
	}
	if filter.Resource != "" {
		query = query.Where("resource = ?", filter.Resource)
	}
	if filter.ResourceID != "" {
		query = query.Where("resource_id = ?", filter.ResourceID)
	}
	if filter.StartTime != nil {
		query = query.Where("created_at >= ?", filter.StartTime)
	}
	if filter.EndTime != nil {
		query = query.Where("created_at <= ?", filter.EndTime)
	}

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("created_at DESC").Limit(filter.Limit).Offset(filter.Offset).Find(&activities).Error
	return activities, count, err
}

// Service provides activity business logic
type Service struct {
	repo Repository
}

// NewService creates a new activity service
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// LogActivity logs an activity
func (s *Service) LogActivity(ctx context.Context, userID, action, resource, resourceID, metadata, ip, userAgent, status string) (*Activity, error) {
	activity := &Activity{
		ID:         generateID(),
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Metadata:   metadata,
		IP:         ip,
		UserAgent:  userAgent,
		Status:     status,
		CreatedAt:  time.Now(),
	}

	if err := s.repo.Create(ctx, activity); err != nil {
		return nil, err
	}

	return activity, nil
}

// GetUserActivities gets activities for user
func (s *Service) GetUserActivities(ctx context.Context, userID string, limit, offset int) ([]*Activity, int64, error) {
	return s.repo.GetByUser(ctx, userID, limit, offset)
}

// GetResourceActivities gets activities for resource
func (s *Service) GetResourceActivities(ctx context.Context, resource, resourceID string) ([]*Activity, error) {
	return s.repo.GetByResource(ctx, resource, resourceID)
}

// SearchActivities searches activities
func (s *Service) SearchActivities(ctx context.Context, filter *Filter) ([]*Activity, int64, error) {
	return s.repo.Search(ctx, filter)
}

// Handler handles activity HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates a new activity handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers activity routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	activities := router.Group("/activities")
	{
		activities.GET("", h.ListActivities)
		activities.GET("/search", h.SearchActivities)
		activities.GET("/resource/:resource/:resource_id", h.GetResourceActivities)
	}
}

// ListActivities lists activities for current user
func (h *Handler) ListActivities(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	limit := 20
	offset := 0

	activities, total, err := h.service.GetUserActivities(c.Request.Context(), userID, limit, offset)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": activities,
		"meta": gin.H{
			"total":  total,
			"limit":  limit,
			"offset": offset,
		},
	})
}

// SearchActivitiesRequest represents search activities request
type SearchActivitiesRequest struct {
	Action     string `form:"action"`
	Resource   string `form:"resource"`
	ResourceID string `form:"resource_id"`
	StartTime  string `form:"start_time"`
	EndTime    string `form:"end_time"`
	Limit      int    `form:"limit,default=20"`
	Offset     int    `form:"offset,default=0"`
}

// SearchActivities searches activities
func (h *Handler) SearchActivities(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req SearchActivitiesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	filter := &Filter{
		UserID:     userID,
		Action:     req.Action,
		Resource:   req.Resource,
		ResourceID: req.ResourceID,
		Limit:      req.Limit,
		Offset:     req.Offset,
	}

	if req.StartTime != "" {
		if t, err := time.Parse(time.RFC3339, req.StartTime); err == nil {
			filter.StartTime = &t
		}
	}
	if req.EndTime != "" {
		if t, err := time.Parse(time.RFC3339, req.EndTime); err == nil {
			filter.EndTime = &t
		}
	}

	activities, total, err := h.service.SearchActivities(c.Request.Context(), filter)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": activities,
		"meta": gin.H{
			"total":  total,
			"limit":  req.Limit,
			"offset": req.Offset,
		},
	})
}

// GetResourceActivities gets activities for a resource
func (h *Handler) GetResourceActivities(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	resource := c.Param("resource")
	resourceID := c.Param("resource_id")
	if resource == "" || resourceID == "" {
		c.JSON(400, gin.H{"code": 400, "message": "resource and resource_id required"})
		return
	}

	activities, err := h.service.GetResourceActivities(c.Request.Context(), resource, resourceID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": activities,
	})
}

// Module represents the activity module
type Module struct {
	db      *gorm.DB
	repo    Repository
	service *Service
	handler *Handler
}

// NewModule creates a new activity module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate
	db.AutoMigrate(&Activity{})

	// Initialize
	repo := NewGormRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	return &Module{
		db:      db,
		repo:    repo,
		service: service,
		handler: handler,
	}
}

// RegisterRoutes registers activity routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// Log logs an activity (helper method for other modules)
func (m *Module) Log(ctx context.Context, userID, action, resource, resourceID, metadata, status string) (*Activity, error) {
	return m.service.LogActivity(ctx, userID, action, resource, resourceID, metadata, "", "", status)
}

// generateID generates a unique ID
func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

// randomString generates a random string
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(result)
}
