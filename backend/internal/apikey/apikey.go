// Package apikey provides API key management for GAAS Platform
package apikey

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// APIKey represents an API key
type APIKey struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	UserID      string    `json:"user_id" gorm:"index"`
	Name        string    `json:"name"`
	KeyHash     string    `json:"-" gorm:"uniqueIndex"` // Hashed key, not exposed
	KeyPrefix   string    `json:"key_prefix"`            // First 8 chars for identification
	Scopes      string    `json:"scopes"`                // JSON array of scopes
	RateLimit   int       `json:"rate_limit"`            // Requests per minute
	LastUsedAt  *time.Time `json:"last_used_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	Status      string    `json:"status" gorm:"default:active"` // active, revoked, expired
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Repository defines API key repository interface
type Repository interface {
	Create(ctx context.Context, key *APIKey) error
	GetByID(ctx context.Context, id string) (*APIKey, error)
	GetByKeyHash(ctx context.Context, keyHash string) (*APIKey, error)
	GetByUser(ctx context.Context, userID string) ([]*APIKey, error)
	Update(ctx context.Context, key *APIKey) error
	Delete(ctx context.Context, id string) error
	UpdateLastUsed(ctx context.Context, id string) error
}

// GormRepository implements Repository using GORM
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates a new GormRepository
func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}

// Create creates an API key
func (r *GormRepository) Create(ctx context.Context, key *APIKey) error {
	return r.db.WithContext(ctx).Create(key).Error
}

// GetByID gets API key by ID
func (r *GormRepository) GetByID(ctx context.Context, id string) (*APIKey, error) {
	var key APIKey
	err := r.db.WithContext(ctx).First(&key, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &key, nil
}

// GetByKeyHash gets API key by key hash
func (r *GormRepository) GetByKeyHash(ctx context.Context, keyHash string) (*APIKey, error) {
	var key APIKey
	err := r.db.WithContext(ctx).First(&key, "key_hash = ?", keyHash).Error
	if err != nil {
		return nil, err
	}
	return &key, nil
}

// GetByUser gets API keys by user
func (r *GormRepository) GetByUser(ctx context.Context, userID string) ([]*APIKey, error) {
	var keys []*APIKey
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&keys).Error
	return keys, err
}

// Update updates an API key
func (r *GormRepository) Update(ctx context.Context, key *APIKey) error {
	return r.db.WithContext(ctx).Save(key).Error
}

// Delete deletes an API key
func (r *GormRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&APIKey{}, "id = ?", id).Error
}

// UpdateLastUsed updates last used timestamp
func (r *GormRepository) UpdateLastUsed(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&APIKey{}).Where("id = ?", id).Update("last_used_at", time.Now()).Error
}

// Service provides API key business logic
type Service struct {
	repo Repository
}

// NewService creates a new API key service
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// GenerateKey generates a new API key
func (s *Service) GenerateKey() (string, string) {
	// Generate 32-byte random key
	keyBytes := make([]byte, 32)
	rand.Read(keyBytes)
	key := "gaas_" + hex.EncodeToString(keyBytes)

	// Hash for storage
	hash := hex.EncodeToString(keyBytes)

	return key, hash
}

// CreateAPIKey creates a new API key
func (s *Service) CreateAPIKey(ctx context.Context, userID, name string, scopes []string, rateLimit int, expiresAt *time.Time) (*APIKey, string, error) {
	key, hash := s.GenerateKey()

	apiKey := &APIKey{
		ID:        generateID(),
		UserID:    userID,
		Name:      name,
		KeyHash:   hash,
		KeyPrefix: key[:12],
		Scopes:    scopesToString(scopes),
		RateLimit: rateLimit,
		ExpiresAt: expiresAt,
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, apiKey); err != nil {
		return nil, "", err
	}

	return apiKey, key, nil
}

// GetAPIKey gets API key by ID
func (s *Service) GetAPIKey(ctx context.Context, id string) (*APIKey, error) {
	return s.repo.GetByID(ctx, id)
}

// GetUserAPIKeys gets all API keys for user
func (s *Service) GetUserAPIKeys(ctx context.Context, userID string) ([]*APIKey, error) {
	return s.repo.GetByUser(ctx, userID)
}

// RevokeAPIKey revokes an API key
func (s *Service) RevokeAPIKey(ctx context.Context, id string) error {
	key, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	key.Status = "revoked"
	key.UpdatedAt = time.Now()
	return s.repo.Update(ctx, key)
}

// UpdateAPIKey updates an API key
func (s *Service) UpdateAPIKey(ctx context.Context, id string, name string) (*APIKey, error) {
	key, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		key.Name = name
	}
	key.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, key); err != nil {
		return nil, err
	}
	return key, nil
}

// DeleteAPIKey deletes an API key
func (s *Service) DeleteAPIKey(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// ValidateAPIKey validates an API key
func (s *Service) ValidateAPIKey(ctx context.Context, key string) (*APIKey, error) {
	// Extract hash from key (remove "gaas_" prefix)
	if len(key) < 6 || key[:5] != "gaas_" {
		return nil, context.Canceled
	}

	hash := key[5:]
	apiKey, err := s.repo.GetByKeyHash(ctx, hash)
	if err != nil {
		return nil, err
	}

	// Check status
	if apiKey.Status != "active" {
		return nil, context.Canceled
	}

	// Check expiration
	if apiKey.ExpiresAt != nil && time.Now().After(*apiKey.ExpiresAt) {
		apiKey.Status = "expired"
		s.repo.Update(ctx, apiKey)
		return nil, context.DeadlineExceeded
	}

	// Update last used
	s.repo.UpdateLastUsed(ctx, apiKey.ID)

	return apiKey, nil
}

// Handler handles API key HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates a new API key handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers API key routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	keys := router.Group("/api-keys")
	{
		keys.POST("", h.CreateAPIKey)
		keys.GET("", h.ListAPIKeys)
		keys.GET("/:id", h.GetAPIKey)
		keys.PUT("/:id", h.UpdateAPIKey)
		keys.POST("/:id/revoke", h.RevokeAPIKey)
		keys.DELETE("/:id", h.DeleteAPIKey)
	}
}

// CreateAPIKeyRequest represents create API key request
type CreateAPIKeyRequest struct {
	Name      string     `json:"name" binding:"required"`
	Scopes    []string   `json:"scopes"`
	RateLimit int        `json:"rate_limit"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// CreateAPIKey creates a new API key
func (h *Handler) CreateAPIKey(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	apiKey, key, err := h.service.CreateAPIKey(c.Request.Context(), userID, req.Name, req.Scopes, req.RateLimit, req.ExpiresAt)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(201, gin.H{
		"code": 0,
		"data": gin.H{
			"api_key":   apiKey,
			"key_value": key,
		},
	})
}

// ListAPIKeys lists API keys for user
func (h *Handler) ListAPIKeys(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	keys, err := h.service.GetUserAPIKeys(c.Request.Context(), userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": keys})
}

// GetAPIKey gets API key by ID
func (h *Handler) GetAPIKey(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "key id required"})
		return
	}

	apiKey, err := h.service.GetAPIKey(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": apiKey})
}

// UpdateAPIKeyRequest represents update API key request
type UpdateAPIKeyRequest struct {
	Name string `json:"name"`
}

// UpdateAPIKey updates API key
func (h *Handler) UpdateAPIKey(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "key id required"})
		return
	}

	var req UpdateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	apiKey, err := h.service.UpdateAPIKey(c.Request.Context(), id, req.Name)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": apiKey})
}

// RevokeAPIKey revokes API key
func (h *Handler) RevokeAPIKey(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "key id required"})
		return
	}

	if err := h.service.RevokeAPIKey(c.Request.Context(), id); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "message": "key revoked"})
}

// DeleteAPIKey deletes API key
func (h *Handler) DeleteAPIKey(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "key id required"})
		return
	}

	if err := h.service.DeleteAPIKey(c.Request.Context(), id); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "message": "key deleted"})
}

// Module represents the API key module
type Module struct {
	db      *gorm.DB
	repo    Repository
	service *Service
	handler *Handler
}

// NewModule creates a new API key module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate
	db.AutoMigrate(&APIKey{})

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

// RegisterRoutes registers API key routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// scopesToString converts scopes slice to string
func scopesToString(scopes []string) string {
	if len(scopes) == 0 {
		return "[]"
	}
	result := "["
	for i, s := range scopes {
		if i > 0 {
			result += ","
		}
		result += "\"" + s + "\""
	}
	result += "]"
	return result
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
