package profile

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// Config holds profile service configuration
type Config struct {
	RedisHost string
	RedisPort string
}

// ProfileService provides user and product profile services
type ProfileService struct {
	config *Config
	redis  *redis.Client
}

// UserProfile represents a user profile
type UserProfile struct {
	UserID        string
	Interests     []string
	Tags          []string
	PreferredCategories  []string `json:"preferred_categories"`
	PreferredPriceRange *PriceRange `json:"preferred_price_range"`
	BrandPreferences    []string    `json:"brand_preferences"`

	ViewCount    int `json:"view_count"`
	PurchaseCount int `json:"purchase_count"`

	AvgOrderValue int64 `json:"avg_order_value"`
	TotalSpend    int64 `json:"total_spend"`

	LastActiveTime time.Time `json:"last_active"`
	ActiveDays30   int       `json:"active_days_30"`

	AILifecycle string   `json:"ai_lifecycle"`
	 AISkills   []string `json:"ai_skills"`

	InterestEmbedding []float32 `json:"interest_embedding"`
}

// PriceRange represents a price range
type PriceRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

// New creates a new profile service
func New(ctx context.Context, cfg *Config) (*ProfileService, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
	})

	// Test connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		// Redis might not be available, continue anyway
	}

	return &ProfileService{
		config: cfg,
		redis:  rdb,
	}, nil
}

// GetUserProfile retrieves a user profile
func (s *ProfileService) GetUserProfile(ctx context.Context, userID string) (*UserProfile, error) {
	// First try cache
	key := fmt.Sprintf("profile:user:%s", userID)
	data, err := s.redis.Get(ctx, key).Bytes()
	if err == nil {
		var profile UserProfile
		if err := unmarshalProfile(data, &profile); err == nil {
			return &profile, nil
		}
	}

	// Fall back to a default profile with some inferred defaults
	profile := &UserProfile{
		UserID:              userID,
		Interests:           []string{},
		Tags:                []string{"new_user"},
		PreferredCategories: []string{},
		PreferredPriceRange: &PriceRange{Min: 0, Max: 10000},
		BrandPreferences:    []string{},
		AILifecycle:         "active",
		AISkills:            []string{},
		LastActiveTime:      time.Now(),
		ActiveDays30:        1,
	}

	// Cache the default profile for 5 minutes
	_ = s.cacheProfile(ctx, key, profile, 5*time.Minute)

	return profile, nil
}

// cacheProfile caches a profile in Redis
func (s *ProfileService) cacheProfile(ctx context.Context, key string, profile *UserProfile, ttl time.Duration) error {
	data, err := marshalProfile(profile)
	if err != nil {
		return err
	}
	return s.redis.Set(ctx, key, data, ttl).Err()
}

// FindSimilarUsers finds users with similar interests
func (s *ProfileService) FindSimilarUsers(ctx context.Context, embedding []float32, limit int) ([]*UserProfile, error) {
	// In production, this would use pgvector to find similar user interest embeddings
	// SELECT user_id FROM user_vectors ORDER BY interest_embedding <=> $1 LIMIT $2

	return []*UserProfile{}, nil
}

// UpdateUserProfile updates a user profile
func (s *ProfileService) UpdateUserProfile(ctx context.Context, profile *UserProfile) error {
	key := fmt.Sprintf("profile:user:%s", profile.UserID)
	data, err := marshalProfile(profile)
	if err != nil {
		return err
	}

	// Cache for 1 hour
	return s.redis.Set(ctx, key, data, time.Hour).Err()
}

// OnUserAction handles user action events
func (s *ProfileService) OnUserAction(ctx context.Context, userID string, action string, productID string) error {
	profile, err := s.GetUserProfile(ctx, userID)
	if err != nil {
		return err
	}

	switch action {
	case "view":
		profile.ViewCount++
	case "purchase":
		profile.PurchaseCount++
	}

	profile.LastActiveTime = time.Now()
	profile.ActiveDays30++

	return s.UpdateUserProfile(ctx, profile)
}

// GetUserPreferences gets user preferences
func (s *ProfileService) GetUserPreferences(ctx context.Context, userID string) (*UserPreferences, error) {
	profile, err := s.GetUserProfile(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &UserPreferences{
		PreferredCategories:  profile.PreferredCategories,
		PreferredPriceRange: profile.PreferredPriceRange,
		BrandPreferences:    profile.BrandPreferences,
		UserID:              userID,
	}, nil
}

// UserPreferences represents user preferences
type UserPreferences struct {
	UserID              string
	PreferredCategories []string
	PreferredPriceRange *PriceRange
	BrandPreferences    []string
}

// Close closes the service
func (s *ProfileService) Close(ctx context.Context) error {
	return s.redis.Close()
}

// marshalProfile marshals a profile to JSON bytes
func marshalProfile(p *UserProfile) ([]byte, error) {
	return json.Marshal(p)
}

// unmarshalProfile unmarshals profile from JSON bytes
func unmarshalProfile(data []byte, p *UserProfile) error {
	return json.Unmarshal(data, p)
}
