// Package agent_marketplace provides AI Agent marketplace functionality for GAAS Platform
package agent_marketplace

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Agent represents an AI Agent listing in the marketplace
type Agent struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	AuthorID    string    `json:"author_id" gorm:"index"`
	Category    string    `json:"category" gorm:"index"`
	Tags        string    `json:"tags"` // JSON array
	Price       float64   `json:"price"` // AIZC tokens
	PriceModel  string    `json:"price_model"` // free, onetime, subscription, usage
	Status      string    `json:"status" gorm:"default:pending"` // pending, active, suspended, delisted
	Version     string    `json:"version"`
	Downloads   int64     `json:"downloads"`
	Rating      float64   `json:"rating"`
	ReviewCount int       `json:"review_count"`
	Config      string    `json:"config"` // JSON configuration
	Icon        string    `json:"icon"`
	Screenshots string    `json:"screenshots"` // JSON array
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AgentReview represents a review for an agent
type AgentReview struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	AgentID   string    `json:"agent_id" gorm:"index"`
	UserID    string    `json:"user_id"`
	Rating    int       `json:"rating"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

// AgentPurchase represents a purchase record
type AgentPurchase struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	AgentID   string    `json:"agent_id" gorm:"index"`
	UserID    string    `json:"user_id" gorm:"index"`
	Price     float64   `json:"price"`
	Status    string    `json:"status" gorm:"default:active"` // active, refunded
	CreatedAt time.Time `json:"created_at"`
}

// Repository defines the repository interface
type Repository interface {
	CreateAgent(ctx context.Context, agent *Agent) error
	GetAgentByID(ctx context.Context, id string) (*Agent, error)
	ListAgents(ctx context.Context, filter *AgentFilter) ([]*Agent, int64, error)
	UpdateAgent(ctx context.Context, agent *Agent) error
	DeleteAgent(ctx context.Context, id string) error
	IncrementDownloads(ctx context.Context, id string) error

	CreateReview(ctx context.Context, review *AgentReview) error
	GetReviewsByAgent(ctx context.Context, agentID string) ([]*AgentReview, error)

	CreatePurchase(ctx context.Context, purchase *AgentPurchase) error
	GetPurchase(ctx context.Context, agentID, userID string) (*AgentPurchase, error)
}

// AgentFilter represents filter options
type AgentFilter struct {
	Category   string
	AuthorID   string
	Status     string
	MinPrice   float64
	MaxPrice   float64
	Search     string
	SortBy     string // rating, downloads, newest
	Limit      int
	Offset     int
}

// GormRepository implements Repository using GORM
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates a new repository
func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}

func (r *GormRepository) CreateAgent(ctx context.Context, agent *Agent) error {
	return r.db.WithContext(ctx).Create(agent).Error
}

func (r *GormRepository) GetAgentByID(ctx context.Context, id string) (*Agent, error) {
	var agent Agent
	err := r.db.WithContext(ctx).First(&agent, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &agent, nil
}

func (r *GormRepository) ListAgents(ctx context.Context, filter *AgentFilter) ([]*Agent, int64, error) {
	var agents []*Agent
	var count int64

	query := r.db.WithContext(ctx).Model(&Agent{})

	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.AuthorID != "" {
		query = query.Where("author_id = ?", filter.AuthorID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.MinPrice > 0 {
		query = query.Where("price >= ?", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		query = query.Where("price <= ?", filter.MaxPrice)
	}
	if filter.Search != "" {
		query = query.Where("name ILIKE ? OR description ILIKE ?", "%"+filter.Search+"%", "%"+filter.Search+"%")
	}

	err := query.Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	// Sort
	switch filter.SortBy {
	case "rating":
		query = query.Order("rating DESC")
	case "downloads":
		query = query.Order("downloads DESC")
	case "newest":
		query = query.Order("created_at DESC")
	default:
		query = query.Order("created_at DESC")
	}

	err = query.Limit(filter.Limit).Offset(filter.Offset).Find(&agents).Error
	return agents, count, err
}

func (r *GormRepository) UpdateAgent(ctx context.Context, agent *Agent) error {
	return r.db.WithContext(ctx).Save(agent).Error
}

func (r *GormRepository) DeleteAgent(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&Agent{}, "id = ?", id).Error
}

func (r *GormRepository) IncrementDownloads(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&Agent{}).Where("id = ?", id).UpdateColumn("downloads", gorm.Expr("downloads + 1")).Error
}

func (r *GormRepository) CreateReview(ctx context.Context, review *AgentReview) error {
	return r.db.WithContext(ctx).Create(review).Error
}

func (r *GormRepository) GetReviewsByAgent(ctx context.Context, agentID string) ([]*AgentReview, error) {
	var reviews []*AgentReview
	err := r.db.WithContext(ctx).Where("agent_id = ?", agentID).Order("created_at DESC").Find(&reviews).Error
	return reviews, err
}

func (r *GormRepository) CreatePurchase(ctx context.Context, purchase *AgentPurchase) error {
	return r.db.WithContext(ctx).Create(purchase).Error
}

func (r *GormRepository) GetPurchase(ctx context.Context, agentID, userID string) (*AgentPurchase, error) {
	var purchase AgentPurchase
	err := r.db.WithContext(ctx).First(&purchase, "agent_id = ? AND user_id = ?", agentID, userID).Error
	if err != nil {
		return nil, err
	}
	return &purchase, nil
}

// Service provides business logic
type Service struct {
	repo Repository
}

// NewService creates a new service
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateAgent(ctx context.Context, authorID string, req *CreateAgentRequest) (*Agent, error) {
	agent := &Agent{
		ID:          generateID(),
		Name:        req.Name,
		Description: req.Description,
		AuthorID:    authorID,
		Category:    req.Category,
		Tags:        req.Tags,
		Price:       req.Price,
		PriceModel:  req.PriceModel,
		Status:      "pending",
		Version:     req.Version,
		Config:      req.Config,
		Icon:        req.Icon,
		Screenshots: req.Screenshots,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.CreateAgent(ctx, agent); err != nil {
		return nil, err
	}

	return agent, nil
}

func (s *Service) GetAgent(ctx context.Context, id string) (*Agent, error) {
	return s.repo.GetAgentByID(ctx, id)
}

func (s *Service) ListAgents(ctx context.Context, filter *AgentFilter) ([]*Agent, int64, error) {
	return s.repo.ListAgents(ctx, filter)
}

func (s *Service) UpdateAgent(ctx context.Context, agent *Agent) error {
	agent.UpdatedAt = time.Now()
	return s.repo.UpdateAgent(ctx, agent)
}

func (s *Service) DeleteAgent(ctx context.Context, id string) error {
	return s.repo.DeleteAgent(ctx, id)
}

func (s *Service) PurchaseAgent(ctx context.Context, agentID, userID string) (*AgentPurchase, error) {
	// Check if already purchased
	_, err := s.repo.GetPurchase(ctx, agentID, userID)
	if err == nil {
		return nil, context.Canceled // Already purchased
	}

	// Get agent
	agent, err := s.repo.GetAgentByID(ctx, agentID)
	if err != nil {
		return nil, err
	}

	// Create purchase
	purchase := &AgentPurchase{
		ID:        generateID(),
		AgentID:   agentID,
		UserID:    userID,
		Price:     agent.Price,
		Status:    "active",
		CreatedAt: time.Now(),
	}

	if err := s.repo.CreatePurchase(ctx, purchase); err != nil {
		return nil, err
	}

	// Increment downloads
	s.repo.IncrementDownloads(ctx, agentID)

	return purchase, nil
}

func (s *Service) AddReview(ctx context.Context, agentID, userID string, rating int, comment string) (*AgentReview, error) {
	review := &AgentReview{
		ID:        generateID(),
		AgentID:   agentID,
		UserID:    userID,
		Rating:    rating,
		Comment:   comment,
		CreatedAt: time.Now(),
	}

	if err := s.repo.CreateReview(ctx, review); err != nil {
		return nil, err
	}

	// Update agent rating
	reviews, _ := s.repo.GetReviewsByAgent(ctx, agentID)
	if len(reviews) > 0 {
		total := 0
		for _, r := range reviews {
			total += r.Rating
		}
		avgRating := float64(total) / float64(len(reviews))

		agent, _ := s.repo.GetAgentByID(ctx, agentID)
		agent.Rating = avgRating
		agent.ReviewCount = len(reviews)
		s.repo.UpdateAgent(ctx, agent)
	}

	return review, nil
}

// CreateAgentRequest represents create agent request
type CreateAgentRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Tags        string  `json:"tags"`
	Price       float64 `json:"price"`
	PriceModel  string  `json:"price_model"`
	Version     string  `json:"version"`
	Config      string  `json:"config"`
	Icon        string  `json:"icon"`
	Screenshots string  `json:"screenshots"`
}

// Handler handles HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates a new handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	agents := router.Group("/agent-marketplace")
	{
		agents.POST("", h.CreateAgent)
		agents.GET("", h.ListAgents)
		agents.GET("/:id", h.GetAgent)
		agents.PUT("/:id", h.UpdateAgent)
		agents.DELETE("/:id", h.DeleteAgent)
		agents.POST("/:id/purchase", h.PurchaseAgent)
		agents.POST("/:id/reviews", h.AddReview)
		agents.GET("/:id/reviews", h.GetReviews)
	}
}

func (h *Handler) CreateAgent(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req CreateAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	agent, err := h.service.CreateAgent(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(201, gin.H{"code": 0, "data": agent})
}

func (h *Handler) ListAgents(c *gin.Context) {
	filter := &AgentFilter{
		Category: c.Query("category"),
		Status:   "active",
		Search:   c.Query("search"),
		SortBy:   c.DefaultQuery("sort_by", "newest"),
		Limit:    20,
		Offset:   0,
	}

	agents, total, err := h.service.ListAgents(c.Request.Context(), filter)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": agents,
		"meta": gin.H{"total": total},
	})
}

func (h *Handler) GetAgent(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "agent id required"})
		return
	}

	agent, err := h.service.GetAgent(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": agent})
}

func (h *Handler) UpdateAgent(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "agent id required"})
		return
	}

	agent, err := h.service.GetAgent(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	// Check ownership
	if agent.AuthorID != userID {
		c.JSON(403, gin.H{"code": 403, "message": "forbidden"})
		return
	}

	var req CreateAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	agent.Name = req.Name
	agent.Description = req.Description
	agent.Category = req.Category
	agent.Tags = req.Tags
	agent.Price = req.Price
	agent.Version = req.Version
	agent.Config = req.Config

	if err := h.service.UpdateAgent(c.Request.Context(), agent); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": agent})
}

func (h *Handler) DeleteAgent(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "agent id required"})
		return
	}

	agent, err := h.service.GetAgent(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	if agent.AuthorID != userID {
		c.JSON(403, gin.H{"code": 403, "message": "forbidden"})
		return
	}

	if err := h.service.DeleteAgent(c.Request.Context(), id); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "message": "deleted"})
}

func (h *Handler) PurchaseAgent(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "agent id required"})
		return
	}

	purchase, err := h.service.PurchaseAgent(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": purchase})
}

type AddReviewRequest struct {
	Rating  int    `json:"rating" binding:"required,min=1,max=5"`
	Comment string `json:"comment"`
}

func (h *Handler) AddReview(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "agent id required"})
		return
	}

	var req AddReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	review, err := h.service.AddReview(c.Request.Context(), id, userID, req.Rating, req.Comment)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(201, gin.H{"code": 0, "data": review})
}

func (h *Handler) GetReviews(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "agent id required"})
		return
	}

	reviews, err := h.service.repo.GetReviewsByAgent(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": reviews})
}

// Module represents the agent marketplace module
type Module struct {
	db      *gorm.DB
	repo    Repository
	service *Service
	handler *Handler
}

// NewModule creates a new module
func NewModule(db *gorm.DB) *Module {
	db.AutoMigrate(&Agent{}, &AgentReview{}, &AgentPurchase{})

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
