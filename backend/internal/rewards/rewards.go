// Package rewards provides rewards and loyalty program for GAAS Platform
package rewards

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Reward represents a reward record
type Reward struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	UserID      string    `json:"user_id" gorm:"index"`
	Type        string    `json:"type"` // signup, referral, purchase, daily, task
	Points      int64     `json:"points"`
	Description string    `json:"description"`
	ReferenceID string    `json:"reference_id"`
	Status      string    `json:"status" gorm:"default:pending"` // pending, credited, revoked
	CreditedAt  *time.Time `json:"credited_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Balance represents user reward balance
type Balance struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	UserID       string    `json:"user_id" gorm:"uniqueIndex"`
	TotalPoints  int64     `json:"total_points"`
	UsedPoints   int64     `json:"used_points"`
	ExpiredPoints int64    `json:"expired_points"`
	LastUpdated  time.Time `json:"last_updated"`
	CreatedAt    time.Time `json:"created_at"`
}

// Redemption represents a reward redemption
type Redemption struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	UserID     string    `json:"user_id" gorm:"index"`
	Points     int64     `json:"points"`
	RewardType string    `json:"reward_type"` // token_discount, free_tier, merchandise
	RewardValue string   `json:"reward_value"`
	Status     string    `json:"status" gorm:"default:pending"` // pending, completed, cancelled
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// Repository defines rewards repository interface
type Repository interface {
	// Rewards
	CreateReward(ctx context.Context, reward *Reward) error
	GetRewardByID(ctx context.Context, id string) (*Reward, error)
	GetRewardsByUser(ctx context.Context, userID string, limit, offset int) ([]*Reward, int64, error)
	UpdateReward(ctx context.Context, reward *Reward) error

	// Balance
	GetBalance(ctx context.Context, userID string) (*Balance, error)
	UpdateBalance(ctx context.Context, balance *Balance) error
	CreateBalance(ctx context.Context, balance *Balance) error

	// Redemptions
	CreateRedemption(ctx context.Context, redemption *Redemption) error
	GetRedemptionByID(ctx context.Context, id string) (*Redemption, error)
	GetRedemptionsByUser(ctx context.Context, userID string) ([]*Redemption, error)
	UpdateRedemption(ctx context.Context, redemption *Redemption) error
}

// GormRepository implements Repository using GORM
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates a new GormRepository
func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}

// CreateReward creates a reward
func (r *GormRepository) CreateReward(ctx context.Context, reward *Reward) error {
	return r.db.WithContext(ctx).Create(reward).Error
}

// GetRewardByID gets reward by ID
func (r *GormRepository) GetRewardByID(ctx context.Context, id string) (*Reward, error) {
	var reward Reward
	err := r.db.WithContext(ctx).First(&reward, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &reward, nil
}

// GetRewardsByUser gets rewards by user
func (r *GormRepository) GetRewardsByUser(ctx context.Context, userID string, limit, offset int) ([]*Reward, int64, error) {
	var rewards []*Reward
	var count int64

	err := r.db.WithContext(ctx).Model(&Reward{}).Where("user_id = ?", userID).Count(&count).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&rewards).Error
	return rewards, count, err
}

// UpdateReward updates a reward
func (r *GormRepository) UpdateReward(ctx context.Context, reward *Reward) error {
	return r.db.WithContext(ctx).Save(reward).Error
}

// GetBalance gets user balance
func (r *GormRepository) GetBalance(ctx context.Context, userID string) (*Balance, error) {
	var balance Balance
	err := r.db.WithContext(ctx).First(&balance, "user_id = ?", userID).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create default balance
			balance = Balance{
				ID:           generateID(),
				UserID:       userID,
				TotalPoints:  0,
				UsedPoints:   0,
				ExpiredPoints: 0,
				LastUpdated:  time.Now(),
				CreatedAt:    time.Now(),
			}
			if err := r.db.WithContext(ctx).Create(&balance).Error; err != nil {
				return nil, err
			}
			return &balance, nil
		}
		return nil, err
	}
	return &balance, nil
}

// UpdateBalance updates balance
func (r *GormRepository) UpdateBalance(ctx context.Context, balance *Balance) error {
	balance.LastUpdated = time.Now()
	return r.db.WithContext(ctx).Save(balance).Error
}

// CreateBalance creates balance
func (r *GormRepository) CreateBalance(ctx context.Context, balance *Balance) error {
	return r.db.WithContext(ctx).Create(balance).Error
}

// CreateRedemption creates a redemption
func (r *GormRepository) CreateRedemption(ctx context.Context, redemption *Redemption) error {
	return r.db.WithContext(ctx).Create(redemption).Error
}

// GetRedemptionByID gets redemption by ID
func (r *GormRepository) GetRedemptionByID(ctx context.Context, id string) (*Redemption, error) {
	var redemption Redemption
	err := r.db.WithContext(ctx).First(&redemption, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &redemption, nil
}

// GetRedemptionsByUser gets redemptions by user
func (r *GormRepository) GetRedemptionsByUser(ctx context.Context, userID string) ([]*Redemption, error) {
	var redemptions []*Redemption
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&redemptions).Error
	return redemptions, err
}

// UpdateRedemption updates redemption
func (r *GormRepository) UpdateRedemption(ctx context.Context, redemption *Redemption) error {
	return r.db.WithContext(ctx).Save(redemption).Error
}

// Service provides rewards business logic
type Service struct {
	repo Repository
}

// NewService creates a new rewards service
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// AwardPoints awards points to user
func (s *Service) AwardPoints(ctx context.Context, userID, rewardType string, points int64, description, referenceID string) (*Reward, error) {
	reward := &Reward{
		ID:          generateID(),
		UserID:      userID,
		Type:        rewardType,
		Points:      points,
		Description: description,
		ReferenceID: referenceID,
		Status:      "credited",
		CreditedAt:  &time.Time{},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	*reward.CreditedAt = time.Now()

	if err := s.repo.CreateReward(ctx, reward); err != nil {
		return nil, err
	}

	// Update balance
	balance, err := s.repo.GetBalance(ctx, userID)
	if err != nil {
		return nil, err
	}

	balance.TotalPoints += points
	if err := s.repo.UpdateBalance(ctx, balance); err != nil {
		return nil, err
	}

	return reward, nil
}

// GetBalance gets user balance
func (s *Service) GetBalance(ctx context.Context, userID string) (*Balance, error) {
	return s.repo.GetBalance(ctx, userID)
}

// GetAvailablePoints gets available points
func (s *Service) GetAvailablePoints(ctx context.Context, userID string) (int64, error) {
	balance, err := s.repo.GetBalance(ctx, userID)
	if err != nil {
		return 0, err
	}
	return balance.TotalPoints - balance.UsedPoints - balance.ExpiredPoints, nil
}

// RedeemPoints redeems points
func (s *Service) RedeemPoints(ctx context.Context, userID string, points int64, rewardType, rewardValue string) (*Redemption, error) {
	// Check balance
	available, err := s.GetAvailablePoints(ctx, userID)
	if err != nil {
		return nil, err
	}

	if available < points {
		return nil, context.Canceled
	}

	// Create redemption
	redemption := &Redemption{
		ID:          generateID(),
		UserID:      userID,
		Points:      points,
		RewardType:  rewardType,
		RewardValue: rewardValue,
		Status:      "pending",
		CreatedAt:   time.Now(),
	}

	if err := s.repo.CreateRedemption(ctx, redemption); err != nil {
		return nil, err
	}

	// Deduct points
	balance, _ := s.repo.GetBalance(ctx, userID)
	balance.UsedPoints += points
	if err := s.repo.UpdateBalance(ctx, balance); err != nil {
		return nil, err
	}

	return redemption, nil
}

// GetRewards gets user rewards
func (s *Service) GetRewards(ctx context.Context, userID string, limit, offset int) ([]*Reward, int64, error) {
	return s.repo.GetRewardsByUser(ctx, userID, limit, offset)
}

// GetRedemptions gets user redemptions
func (s *Service) GetRedemptions(ctx context.Context, userID string) ([]*Redemption, error) {
	return s.repo.GetRedemptionsByUser(ctx, userID)
}

// Handler handles rewards HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates a new rewards handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers rewards routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	rewards := router.Group("/rewards")
	{
		rewards.GET("/balance", h.GetBalance)
		rewards.GET("/history", h.GetRewards)
		rewards.POST("/redeem", h.RedeemPoints)
		rewards.GET("/redemptions", h.GetRedemptions)
	}
}

// GetBalance gets user balance
func (h *Handler) GetBalance(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	balance, err := h.service.GetBalance(c.Request.Context(), userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	available, _ := h.service.GetAvailablePoints(c.Request.Context(), userID)

	c.JSON(200, gin.H{
		"code": 0,
		"data": gin.H{
			"balance":   balance,
			"available": available,
		},
	})
}

// GetRewards gets user rewards
func (h *Handler) GetRewards(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	limit := 20
	offset := 0

	rewards, total, err := h.service.GetRewards(c.Request.Context(), userID, limit, offset)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": rewards,
		"meta": gin.H{
			"total":  total,
			"limit":  limit,
			"offset": offset,
		},
	})
}

// RedeemPointsRequest represents redeem points request
type RedeemPointsRequest struct {
	Points      int64  `json:"points" binding:"required,min=1"`
	RewardType  string `json:"reward_type" binding:"required"`
	RewardValue string `json:"reward_value" binding:"required"`
}

// RedeemPoints redeems points
func (h *Handler) RedeemPoints(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req RedeemPointsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	redemption, err := h.service.RedeemPoints(c.Request.Context(), userID, req.Points, req.RewardType, req.RewardValue)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(201, gin.H{
		"code": 0,
		"data": redemption,
	})
}

// GetRedemptions gets user redemptions
func (h *Handler) GetRedemptions(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	redemptions, err := h.service.GetRedemptions(c.Request.Context(), userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": redemptions,
	})
}

// Module represents the rewards module
type Module struct {
	db      *gorm.DB
	repo    Repository
	service *Service
	handler *Handler
}

// NewModule creates a new rewards module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate
	db.AutoMigrate(&Reward{}, &Balance{}, &Redemption{})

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

// RegisterRoutes registers rewards routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// AwardPoints awards points (helper for other modules)
func (m *Module) AwardPoints(ctx context.Context, userID, rewardType string, points int64, description, referenceID string) (*Reward, error) {
	return m.service.AwardPoints(ctx, userID, rewardType, points, description, referenceID)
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
