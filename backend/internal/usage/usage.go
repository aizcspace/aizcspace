// Package usage provides usage tracking and analytics for GAAS Platform
package usage

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// UsageRecord represents a usage record
type UsageRecord struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	UserID       string    `json:"user_id" gorm:"index"`
	ResourceType string    `json:"resource_type" gorm:"index"` // model, api, storage, compute
	ResourceID   string    `json:"resource_id"`
	Action       string    `json:"action"` // inference, training, storage, transfer
	Quantity     float64   `json:"quantity"`
	Unit         string    `json:"unit"` // tokens, requests, bytes, seconds
	Cost         float64   `json:"cost"` // AIZC cost
	Metadata     string    `json:"metadata"` // JSON
	CreatedAt    time.Time `json:"created_at" gorm:"index"`
}

// DailyUsage represents daily aggregated usage
type DailyUsage struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	UserID       string    `json:"user_id" gorm:"index"`
	Date         time.Time `json:"date" gorm:"index"`
	ResourceType string    `json:"resource_type"`
	TotalQuantity float64  `json:"total_quantity"`
	TotalCost    float64   `json:"total_cost"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Repository defines the repository interface
type Repository interface {
	CreateUsage(ctx context.Context, usage *UsageRecord) error
	GetUsageByUser(ctx context.Context, userID string, start, end time.Time) ([]*UsageRecord, error)
	GetDailyUsage(ctx context.Context, userID string, days int) ([]*DailyUsage, error)
	GetTotalUsage(ctx context.Context, userID string, resourceType string, start, end time.Time) (float64, float64, error)
}

// GormRepository implements Repository
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates new repository
func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}

func (r *GormRepository) CreateUsage(ctx context.Context, usage *UsageRecord) error {
	return r.db.WithContext(ctx).Create(usage).Error
}

func (r *GormRepository) GetUsageByUser(ctx context.Context, userID string, start, end time.Time) ([]*UsageRecord, error) {
	var records []*UsageRecord
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND created_at >= ? AND created_at <= ?", userID, start, end).
		Order("created_at DESC").
		Find(&records).Error
	return records, err
}

func (r *GormRepository) GetDailyUsage(ctx context.Context, userID string, days int) ([]*DailyUsage, error) {
	var records []*DailyUsage
	startDate := time.Now().AddDate(0, 0, -days)
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND date >= ?", userID, startDate).
		Order("date DESC").
		Find(&records).Error
	return records, err
}

func (r *GormRepository) GetTotalUsage(ctx context.Context, userID string, resourceType string, start, end time.Time) (float64, float64, error) {
	var result struct {
		TotalQuantity float64
		TotalCost     float64
	}

	query := r.db.WithContext(ctx).Model(&UsageRecord{}).
		Select("COALESCE(SUM(quantity), 0) as total_quantity, COALESCE(SUM(cost), 0) as total_cost").
		Where("user_id = ? AND created_at >= ? AND created_at <= ?", userID, start, end)

	if resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}

	err := query.Scan(&result).Error
	return result.TotalQuantity, result.TotalCost, err
}

// Service provides business logic
type Service struct {
	repo Repository
}

// NewService creates new service
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) RecordUsage(ctx context.Context, userID, resourceType, resourceID, action string, quantity float64, unit string, cost float64, metadata string) (*UsageRecord, error) {
	usage := &UsageRecord{
		ID:           generateID(),
		UserID:       userID,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Action:       action,
		Quantity:     quantity,
		Unit:         unit,
		Cost:         cost,
		Metadata:     metadata,
		CreatedAt:    time.Now(),
	}

	if err := s.repo.CreateUsage(ctx, usage); err != nil {
		return nil, err
	}

	return usage, nil
}

func (s *Service) GetUsageReport(ctx context.Context, userID string, days int) (*UsageReport, error) {
	start := time.Now().AddDate(0, 0, -days)
	end := time.Now()

	// Get daily usage
	daily, err := s.repo.GetDailyUsage(ctx, userID, days)
	if err != nil {
		return nil, err
	}

	// Get totals by resource type
	resourceTypes := []string{"model", "api", "storage", "compute"}
	byResource := make(map[string]*ResourceUsage)

	for _, rt := range resourceTypes {
		quantity, cost, _ := s.repo.GetTotalUsage(ctx, userID, rt, start, end)
		byResource[rt] = &ResourceUsage{
			ResourceType: rt,
			Quantity:     quantity,
			Cost:         cost,
		}
	}

	// Get overall total
	totalQuantity, totalCost, _ := s.repo.GetTotalUsage(ctx, userID, "", start, end)

	return &UsageReport{
		UserID:        userID,
		Period:        days,
		TotalQuantity: totalQuantity,
		TotalCost:     totalCost,
		DailyUsage:    daily,
		ByResource:    byResource,
	}, nil
}

// UsageReport represents usage report
type UsageReport struct {
	UserID        string                    `json:"user_id"`
	Period        int                       `json:"period"`
	TotalQuantity float64                   `json:"total_quantity"`
	TotalCost     float64                   `json:"total_cost"`
	DailyUsage    []*DailyUsage             `json:"daily_usage"`
	ByResource    map[string]*ResourceUsage `json:"by_resource"`
}

// ResourceUsage represents usage by resource type
type ResourceUsage struct {
	ResourceType string  `json:"resource_type"`
	Quantity     float64 `json:"quantity"`
	Cost         float64 `json:"cost"`
}

// Handler handles HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates new handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	usage := router.Group("/usage")
	{
		usage.GET("/report", h.GetUsageReport)
		usage.GET("/history", h.GetUsageHistory)
	}
}

func (h *Handler) GetUsageReport(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	days := 30 // Default 30 days

	report, err := h.service.GetUsageReport(c.Request.Context(), userID, days)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": report})
}

func (h *Handler) GetUsageHistory(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	start := time.Now().AddDate(0, 0, -30)
	end := time.Now()

	records, err := h.service.repo.GetUsageByUser(c.Request.Context(), userID, start, end)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": records})
}

// Module represents the usage module
type Module struct {
	db      *gorm.DB
	repo    Repository
	service *Service
	handler *Handler
}

// NewModule creates new module
func NewModule(db *gorm.DB) *Module {
	db.AutoMigrate(&UsageRecord{}, &DailyUsage{})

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

// RegisterRoutes registers routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// RecordUsage records usage (helper for other modules)
func (m *Module) RecordUsage(ctx context.Context, userID, resourceType, resourceID, action string, quantity float64, unit string, cost float64, metadata string) (*UsageRecord, error) {
	return m.service.RecordUsage(ctx, userID, resourceType, resourceID, action, quantity, unit, cost, metadata)
}

func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(result)
}
