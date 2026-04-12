package minerrouter

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// UserMinerPreference stores user's preferred miner for a specific provider
// This allows users to select a specific miner in the AI model market
type UserMinerPreference struct {
	UserID     string    `json:"user_id"`
	Provider   string    `json:"provider"`    // openai, anthropic, etc.
	MinerID    string    `json:"miner_id"`    // selected miner
	ModelID    string    `json:"model_id"`    // optional: specific model
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	ExpiresAt  time.Time `json:"expires_at"`  // preference expiration
}

// UserPreferenceStore manages user-miner preferences
type UserPreferenceStore struct {
	redis *redis.Client
	ttl   time.Duration
}

// NewUserPreferenceStore creates a new preference store
func NewUserPreferenceStore(redisClient *redis.Client, ttl time.Duration) *UserPreferenceStore {
	if ttl == 0 {
		ttl = 24 * time.Hour // default 24 hours
	}
	return &UserPreferenceStore{
		redis: redisClient,
		ttl:   ttl,
	}
}

// key generates Redis key for user preference
func (s *UserPreferenceStore) key(userID, provider string) string {
	return fmt.Sprintf("user:%s:miner_preference:%s", userID, provider)
}

// SetPreference sets user's preferred miner
func (s *UserPreferenceStore) SetPreference(ctx context.Context, pref *UserMinerPreference) error {
	pref.UpdatedAt = time.Now()
	if pref.CreatedAt.IsZero() {
		pref.CreatedAt = pref.UpdatedAt
	}
	if pref.ExpiresAt.IsZero() {
		pref.ExpiresAt = pref.UpdatedAt.Add(s.ttl)
	}

	data, err := json.Marshal(pref)
	if err != nil {
		return fmt.Errorf("failed to marshal preference: %w", err)
	}

	key := s.key(pref.UserID, pref.Provider)
	return s.redis.Set(ctx, key, data, s.ttl).Err()
}

// GetPreference gets user's preferred miner
func (s *UserPreferenceStore) GetPreference(ctx context.Context, userID, provider string) (*UserMinerPreference, error) {
	key := s.key(userID, provider)
	data, err := s.redis.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // no preference set
		}
		return nil, fmt.Errorf("failed to get preference: %w", err)
	}

	var pref UserMinerPreference
	if err := json.Unmarshal(data, &pref); err != nil {
		return nil, fmt.Errorf("failed to unmarshal preference: %w", err)
	}

	// Check if expired
	if time.Now().After(pref.ExpiresAt) {
		s.redis.Del(ctx, key)
		return nil, nil
	}

	return &pref, nil
}

// DeletePreference removes user's preference
func (s *UserPreferenceStore) DeletePreference(ctx context.Context, userID, provider string) error {
	key := s.key(userID, provider)
	return s.redis.Del(ctx, key).Err()
}

// GetAllPreferences gets all preferences for a user
func (s *UserPreferenceStore) GetAllPreferences(ctx context.Context, userID string) (map[string]*UserMinerPreference, error) {
	pattern := fmt.Sprintf("user:%s:miner_preference:*", userID)
	keys, err := s.redis.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get preference keys: %w", err)
	}

	result := make(map[string]*UserMinerPreference)
	for _, key := range keys {
		data, err := s.redis.Get(ctx, key).Bytes()
		if err != nil {
			continue
		}

		var pref UserMinerPreference
		if err := json.Unmarshal(data, &pref); err != nil {
			continue
		}

		// Check if expired
		if time.Now().After(pref.ExpiresAt) {
			s.redis.Del(ctx, key)
			continue
		}

		result[pref.Provider] = &pref
	}

	return result, nil
}

// MinerSelectionRequest represents a request to select a miner
type MinerSelectionRequest struct {
	UserID   string `json:"user_id"`
	Provider string `json:"provider"`
	MinerID  string `json:"miner_id"`
	ModelID  string `json:"model_id,omitempty"`
}

// MinerSelectionResponse represents the response after selecting a miner
type MinerSelectionResponse struct {
	Success     bool      `json:"success"`
	Message     string    `json:"message,omitempty"`
	MinerID     string    `json:"miner_id"`
	Provider    string    `json:"provider"`
	ValidUntil  time.Time `json:"valid_until"`
}

// ValidatePreference validates if a miner preference is still valid
func (s *UserPreferenceStore) ValidatePreference(ctx context.Context, userID, provider, minerID string) (bool, error) {
	pref, err := s.GetPreference(ctx, userID, provider)
	if err != nil {
		return false, err
	}
	if pref == nil {
		return false, nil
	}
	return pref.MinerID == minerID, nil
}
