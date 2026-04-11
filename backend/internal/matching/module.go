// Package matching provides the intelligent matching engine for product recommendations.
package matching

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"log/slog"

	"gaas-platform/backend/internal/matching/engine"
	"gaas-platform/backend/internal/matching/intent"
	"gaas-platform/backend/internal/matching/profile"
	"gaas-platform/backend/internal/matching/ranking"
	"gaas-platform/backend/internal/matching/trigger"
	"gaas-platform/backend/internal/matching/vector"
)

// Module represents the matching module
type Module struct {
	config     *Config
	engine     *engine.MatchingEngine
	vector     *vector.VectorService
	intent     *intent.IntentService
	profile    *profile.ProfileService
	ranking    *ranking.RankingService
	trigger    *trigger.TriggerService
	handler    *Handler
	logger     *slog.Logger
}

// Config holds the matching module configuration
type Config struct {
	// Vector config
	VectorDimension int
	VectorIndexType string // "hnsw" or "ivfflat"

	// LLM config for LiteLLM
	LLMAPIKey     string
	LLMBaseURL    string
	EmbeddingModel string // e.g., "bge-m3"
	RerankerModel string // e.g., "rerank" model

	// Matching config
	MaxRetrieveCount int
	MinScore         float64
	RankTopK         int

	// Database
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// Redis
	RedisHost string
	RedisPort string

	// Logger
	Logger *slog.Logger
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		VectorDimension: 1024, // BGE-M3 dimension
		VectorIndexType: "hnsw",
		EmbeddingModel:  "bge-m3",
		RerankerModel:   "rerank",
		MaxRetrieveCount: 100,
		MinScore:        0.5,
		RankTopK:        20,
	}
}

// New creates a new matching module
func New(ctx context.Context, cfg *Config) (*Module, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	m := &Module{config: cfg}

	// Initialize vector service
	vectorSvc, err := vector.New(ctx, &vector.Config{
		DBHost:           cfg.DBHost,
		DBPort:           cfg.DBPort,
		DBUser:           cfg.DBUser,
		DBPassword:       cfg.DBPassword,
		DBName:           cfg.DBName,
		Dimension:        cfg.VectorDimension,
		IndexType:        cfg.VectorIndexType,
		EmbeddingModel:   cfg.EmbeddingModel,
		LLMAPIKey:        cfg.LLMAPIKey,
		LLMBaseURL:       cfg.LLMBaseURL,
	})
	if err != nil {
		return nil, fmt.Errorf("init vector service: %w", err)
	}
	m.vector = vectorSvc

	// Initialize intent service
	intentSvc, err := intent.New(ctx, &intent.Config{
		EmbeddingModel: cfg.EmbeddingModel,
		LLMAPIKey:     cfg.LLMAPIKey,
		LLMBaseURL:    cfg.LLMBaseURL,
	})
	if err != nil {
		return nil, fmt.Errorf("init intent service: %w", err)
	}
	m.intent = intentSvc

	// Initialize profile service
	profileSvc, err := profile.New(ctx, &profile.Config{
		RedisHost: cfg.RedisHost,
		RedisPort: cfg.RedisPort,
	})
	if err != nil {
		return nil, fmt.Errorf("init profile service: %w", err)
	}
	m.profile = profileSvc

	// Initialize ranking service
	rankingSvc, err := ranking.New(ctx, &ranking.Config{
		LLMAPIKey:      cfg.LLMAPIKey,
		LLMBaseURL:     cfg.LLMBaseURL,
		RerankerModel:  cfg.RerankerModel,
	})
	if err != nil {
		return nil, fmt.Errorf("init ranking service: %w", err)
	}
	m.ranking = rankingSvc

	// Initialize trigger service
	triggerSvc, err := trigger.New(ctx, &trigger.Config{})
	if err != nil {
		return nil, fmt.Errorf("init trigger service: %w", err)
	}
	m.trigger = triggerSvc

	// Initialize matching engine
	engineSvc, err := engine.New(ctx, &engine.Config{
		VectorSvc:      m.vector,
		IntentSvc:      m.intent,
		ProfileSvc:     m.profile,
		RankingSvc:     m.ranking,
		TriggerSvc:     m.trigger,
		MaxRetrieve:    cfg.MaxRetrieveCount,
		MinScore:       cfg.MinScore,
		RankTopK:       cfg.RankTopK,
	})
	if err != nil {
		return nil, fmt.Errorf("init matching engine: %w", err)
	}
	m.engine = engineSvc

	// Create handler
	m.handler = NewHandler(engineSvc, cfg.Logger)

	return m, nil
}

// Engine returns the matching engine
func (m *Module) Engine() *engine.MatchingEngine {
	return m.engine
}

// Vector returns the vector service
func (m *Module) Vector() *vector.VectorService {
	return m.vector
}

// Intent returns the intent service
func (m *Module) Intent() *intent.IntentService {
	return m.intent
}

// Profile returns the profile service
func (m *Module) Profile() *profile.ProfileService {
	return m.profile
}

// Ranking returns the ranking service
func (m *Module) Ranking() *ranking.RankingService {
	return m.ranking
}

// Trigger returns the trigger service
func (m *Module) Trigger() *trigger.TriggerService {
	return m.trigger
}

// RegisterRoutes registers matching routes with Gin router
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	if m.handler != nil {
		m.handler.RegisterRoutes(router)
	}
}

// Close closes all services
func (m *Module) Close(ctx context.Context) error {
	if m.vector != nil {
		m.vector.Close(ctx)
	}
	if m.profile != nil {
		m.profile.Close(ctx)
	}
	return nil
}

// WarmUp preloads necessary data
func (m *Module) WarmUp(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Warm up vector index
	if err := m.vector.WarmUp(ctx); err != nil {
		return fmt.Errorf("warmup vector: %w", err)
	}

	// Warm up ranking models
	if err := m.ranking.WarmUp(ctx); err != nil {
		return fmt.Errorf("warmup ranking: %w", err)
	}

	return nil
}
