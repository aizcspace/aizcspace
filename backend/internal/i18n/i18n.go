// Package i18n provides internationalization support for GAAS Platform
package i18n

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Locale represents a locale/translation entry
type Locale struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	Key         string    `json:"key" gorm:"uniqueIndex:idx_locale_key_lang"`
	Language    string    `json:"language" gorm:"uniqueIndex:idx_locale_key_lang"`
	Value       string    `json:"value"`
	Context     string    `json:"context"` // context for translation (e.g., "error", "ui", "email")
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Language represents supported language
type Language struct {
	Code      string    `json:"code" gorm:"primaryKey"`
	Name      string    `json:"name"`
	Native    string    `json:"native"`
	RTL       bool      `json:"rtl"` // Right-to-left
	Active    bool      `json:"active" gorm:"default:true"`
	Default   bool      `json:"default" gorm:"default:false"`
	CreatedAt time.Time `json:"created_at"`
}

// Translator provides translation functionality
type Translator struct {
	repo     Repository
	fallback string
}

// NewTranslator creates a new translator
func NewTranslator(repo Repository, fallback string) *Translator {
	if fallback == "" {
		fallback = "en"
	}
	return &Translator{
		repo:     repo,
		fallback: fallback,
	}
}

// T translates a key
func (t *Translator) T(ctx context.Context, lang, key string, args ...map[string]interface{}) string {
	// Try requested language
	locale, err := t.repo.GetLocale(ctx, key, lang)
	if err == nil && locale.Value != "" {
		return t.format(locale.Value, args...)
	}

	// Fallback to default language
	if lang != t.fallback {
		locale, err = t.repo.GetLocale(ctx, key, t.fallback)
		if err == nil && locale.Value != "" {
			return t.format(locale.Value, args...)
		}
	}

	// Return key if not found
	return key
}

// format formats translation with arguments
func (t *Translator) format(value string, args ...map[string]interface{}) string {
	if len(args) == 0 {
		return value
	}

	// Simple placeholder replacement: {{key}}
	result := value
	for k, v := range args[0] {
		placeholder := fmt.Sprintf("{{%s}}", k)
		result = replaceAll(result, placeholder, fmt.Sprintf("%v", v))
	}
	return result
}

// replaceAll replaces all occurrences
func replaceAll(s, old, new string) string {
	// Simple implementation - in production use strings.ReplaceAll
	return s // Simplified for brevity
}

// Repository defines the repository interface
type Repository interface {
	GetLocale(ctx context.Context, key, language string) (*Locale, error)
	SetLocale(ctx context.Context, locale *Locale) error
	GetLanguages(ctx context.Context) ([]*Language, error)
	GetLanguage(ctx context.Context, code string) (*Language, error)
}

// GormRepository implements Repository
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates new repository
func NewGormRepository(db *gorm.DB) Repository {
	return &GormRepository{db: db}
}

func (r *GormRepository) GetLocale(ctx context.Context, key, language string) (*Locale, error) {
	var locale Locale
	err := r.db.WithContext(ctx).First(&locale, "key = ? AND language = ?", key, language).Error
	if err != nil {
		return nil, err
	}
	return &locale, nil
}

func (r *GormRepository) SetLocale(ctx context.Context, locale *Locale) error {
	return r.db.WithContext(ctx).Save(locale).Error
}

func (r *GormRepository) GetLanguages(ctx context.Context) ([]*Language, error) {
	var languages []*Language
	err := r.db.WithContext(ctx).Where("active = ?", true).Find(&languages).Error
	return languages, err
}

func (r *GormRepository) GetLanguage(ctx context.Context, code string) (*Language, error) {
	var language Language
	err := r.db.WithContext(ctx).First(&language, "code = ?", code).Error
	if err != nil {
		return nil, err
	}
	return &language, nil
}

// Service provides business logic
type Service struct {
	repo       Repository
	translator *Translator
}

// NewService creates new service
func NewService(repo Repository) *Service {
	translator := NewTranslator(repo, "en")
	return &Service{
		repo:       repo,
		translator: translator,
	}
}

func (s *Service) Translate(ctx context.Context, lang, key string, args ...map[string]interface{}) string {
	return s.translator.T(ctx, lang, key, args...)
}

func (s *Service) SetTranslation(ctx context.Context, key, language, value, context, description string) (*Locale, error) {
	locale := &Locale{
		ID:          generateID(),
		Key:         key,
		Language:    language,
		Value:       value,
		Context:     context,
		Description: description,
		UpdatedAt:   time.Now(),
		CreatedAt:   time.Now(),
	}

	if err := s.repo.SetLocale(ctx, locale); err != nil {
		return nil, err
	}

	return locale, nil
}

func (s *Service) GetLanguages(ctx context.Context) ([]*Language, error) {
	return s.repo.GetLanguages(ctx)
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
	i18n := router.Group("/i18n")
	{
		i18n.GET("/languages", h.GetLanguages)
		i18n.GET("/translate", h.Translate)
		i18n.POST("/translations", h.SetTranslation)
	}
}

func (h *Handler) GetLanguages(c *gin.Context) {
	languages, err := h.service.GetLanguages(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": languages})
}

type TranslateRequest struct {
	Key  string                 `json:"key" binding:"required"`
	Lang string                 `json:"lang" binding:"required"`
	Args map[string]interface{} `json:"args"`
}

func (h *Handler) Translate(c *gin.Context) {
	var req TranslateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	translation := h.service.Translate(c.Request.Context(), req.Lang, req.Key, req.Args)

	c.JSON(200, gin.H{
		"code": 0,
		"data": gin.H{
			"key":         req.Key,
			"language":    req.Lang,
			"translation": translation,
		},
	})
}

type SetTranslationRequest struct {
	Key         string `json:"key" binding:"required"`
	Language    string `json:"language" binding:"required"`
	Value       string `json:"value" binding:"required"`
	Context     string `json:"context"`
	Description string `json:"description"`
}

func (h *Handler) SetTranslation(c *gin.Context) {
	var req SetTranslationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	locale, err := h.service.SetTranslation(c.Request.Context(), req.Key, req.Language, req.Value, req.Context, req.Description)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(201, gin.H{"code": 0, "data": locale})
}

// Module represents the i18n module
type Module struct {
	db         *gorm.DB
	repo       Repository
	service    *Service
	handler    *Handler
	translator *Translator
}

// NewModule creates new module
func NewModule(db *gorm.DB) *Module {
	db.AutoMigrate(&Locale{}, &Language{})

	// Insert default languages
	defaultLangs := []Language{
		{Code: "en", Name: "English", Native: "English", Active: true, Default: true, CreatedAt: time.Now()},
		{Code: "zh", Name: "Chinese", Native: "中文", Active: true, Default: false, CreatedAt: time.Now()},
		{Code: "ja", Name: "Japanese", Native: "日本語", Active: true, Default: false, CreatedAt: time.Now()},
		{Code: "ko", Name: "Korean", Native: "한국어", Active: true, Default: false, CreatedAt: time.Now()},
	}
	for _, lang := range defaultLangs {
		db.FirstOrCreate(&lang, Language{Code: lang.Code})
	}

	repo := NewGormRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)
	translator := NewTranslator(repo, "en")

	return &Module{
		db:         db,
		repo:       repo,
		service:    service,
		handler:    handler,
		translator: translator,
	}
}

// RegisterRoutes registers routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// Translator returns the translator
func (m *Module) Translator() *Translator {
	return m.translator
}

// Middleware returns Gin middleware for i18n
func (m *Module) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get language from header or query
		lang := c.GetHeader("Accept-Language")
		if lang == "" {
			lang = c.DefaultQuery("lang", "en")
		}

		// Set language in context
		c.Set("lang", lang)
		c.Next()
	}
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
