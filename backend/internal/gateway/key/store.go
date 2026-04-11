// Package key provides storage implementations for virtual API keys
package key

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisKeyStore implements KeyStore using Redis
type RedisKeyStore struct {
	client *redis.Client
	prefix string
}

// NewRedisKeyStore creates a new Redis-backed key store
func NewRedisKeyStore(client *redis.Client, prefix string) *RedisKeyStore {
	if prefix == "" {
		prefix = "gaas:key"
	}
	return &RedisKeyStore{
		client: client,
		prefix: prefix,
	}
}

// Create stores a new key
func (s *RedisKeyStore) Create(ctx context.Context, key *VirtualKey) error {
	data, err := json.Marshal(key)
	if err != nil {
		return fmt.Errorf("failed to marshal key: %w", err)
	}
	
	// Store by hash
	hashKey := fmt.Sprintf("%s:hash:%s", s.prefix, key.KeyHash)
	if err := s.client.Set(ctx, hashKey, data, 0).Err(); err != nil {
		return fmt.Errorf("failed to store key: %w", err)
	}
	
	// Store by prefix for lookup
	prefixKey := fmt.Sprintf("%s:prefix:%s", s.prefix, key.Prefix)
	if err := s.client.Set(ctx, prefixKey, key.KeyHash, 0).Err(); err != nil {
		return fmt.Errorf("failed to store prefix: %w", err)
	}
	
	// Add to user's key list
	userKey := fmt.Sprintf("%s:user:%s", s.prefix, key.UserID)
	if err := s.client.SAdd(ctx, userKey, key.KeyHash).Err(); err != nil {
		return fmt.Errorf("failed to add to user list: %w", err)
	}
	
	return nil
}

// Get retrieves a key by its hash
func (s *RedisKeyStore) Get(ctx context.Context, keyHash string) (*VirtualKey, error) {
	hashKey := fmt.Sprintf("%s:hash:%s", s.prefix, keyHash)
	data, err := s.client.Get(ctx, hashKey).Bytes()
	if err == redis.Nil {
		return nil, fmt.Errorf("key not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get key: %w", err)
	}
	
	var key VirtualKey
	if err := json.Unmarshal(data, &key); err != nil {
		return nil, fmt.Errorf("failed to unmarshal key: %w", err)
	}
	
	return &key, nil
}

// GetByPrefix retrieves a key by its prefix
func (s *RedisKeyStore) GetByPrefix(ctx context.Context, prefix string) (*VirtualKey, error) {
	prefixKey := fmt.Sprintf("%s:prefix:%s", s.prefix, prefix)
	keyHash, err := s.client.Get(ctx, prefixKey).Result()
	if err == redis.Nil {
		return nil, fmt.Errorf("key not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get prefix: %w", err)
	}
	
	return s.Get(ctx, keyHash)
}

// Update updates a key
func (s *RedisKeyStore) Update(ctx context.Context, key *VirtualKey) error {
	key.UpdatedAt = time.Now()
	
	data, err := json.Marshal(key)
	if err != nil {
		return fmt.Errorf("failed to marshal key: %w", err)
	}
	
	hashKey := fmt.Sprintf("%s:hash:%s", s.prefix, key.KeyHash)
	if err := s.client.Set(ctx, hashKey, data, 0).Err(); err != nil {
		return fmt.Errorf("failed to update key: %w", err)
	}
	
	return nil
}

// Delete removes a key
func (s *RedisKeyStore) Delete(ctx context.Context, keyHash string) error {
	// Get key first to find user
	key, err := s.Get(ctx, keyHash)
	if err != nil {
		return err
	}
	
	// Remove from user's key list
	userKey := fmt.Sprintf("%s:user:%s", s.prefix, key.UserID)
	s.client.SRem(ctx, userKey, keyHash)
	
	// Remove prefix mapping
	prefixKey := fmt.Sprintf("%s:prefix:%s", s.prefix, key.Prefix)
	s.client.Del(ctx, prefixKey)
	
	// Remove key data
	hashKey := fmt.Sprintf("%s:hash:%s", s.prefix, keyHash)
	return s.client.Del(ctx, hashKey).Err()
}

// List lists keys for a user
func (s *RedisKeyStore) List(ctx context.Context, userID string) ([]*VirtualKey, error) {
	userKey := fmt.Sprintf("%s:user:%s", s.prefix, userID)
	hashes, err := s.client.SMembers(ctx, userKey).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get user keys: %w", err)
	}
	
	keys := make([]*VirtualKey, 0, len(hashes))
	for _, hash := range hashes {
		key, err := s.Get(ctx, hash)
		if err != nil {
			continue // Skip keys that can't be loaded
		}
		keys = append(keys, key)
	}
	
	return keys, nil
}

// IncrementUsage increments usage counters
func (s *RedisKeyStore) IncrementUsage(ctx context.Context, keyHash string, tokens int, cost float64) error {
	now := time.Now()
	today := now.Format("2006-01-02")
	month := now.Format("2006-01")
	
	// Get current key data
	key, err := s.Get(ctx, keyHash)
	if err != nil {
		return err
	}
	
	// Update usage
	if key.Usage == nil {
		key.Usage = &KeyUsage{}
	}
	
	key.Usage.TotalRequests++
	key.Usage.TotalTokens += int64(tokens)
	key.Usage.TotalCost += cost
	
	// Check if we need to reset daily/monthly counters
	lastUsed := key.LastUsedAt.Format("2006-01-02")
	if lastUsed != today {
		key.Usage.TodayRequests = 0
		key.Usage.TodayTokens = 0
		key.Usage.TodayCost = 0
	}
	
	lastMonth := key.LastUsedAt.Format("2006-01")
	if lastMonth != month {
		key.Usage.MonthRequests = 0
		key.Usage.MonthTokens = 0
		key.Usage.MonthCost = 0
	}
	
	key.Usage.TodayRequests++
	key.Usage.TodayTokens += int64(tokens)
	key.Usage.TodayCost += cost
	key.Usage.MonthRequests++
	key.Usage.MonthTokens += int64(tokens)
	key.Usage.MonthCost += cost
	
	key.LastUsedAt = now
	
	// Store updated key
	return s.Update(ctx, key)
}

// InMemoryKeyStore is an in-memory implementation for testing
type InMemoryKeyStore struct {
	keysByHash   map[string]*VirtualKey
	keysByPrefix map[string]string
	keysByUser   map[string][]string
}

// NewInMemoryKeyStore creates a new in-memory key store
func NewInMemoryKeyStore() *InMemoryKeyStore {
	return &InMemoryKeyStore{
		keysByHash:   make(map[string]*VirtualKey),
		keysByPrefix: make(map[string]string),
		keysByUser:   make(map[string][]string),
	}
}

// Create implements KeyStore.Create
func (s *InMemoryKeyStore) Create(ctx context.Context, key *VirtualKey) error {
	s.keysByHash[key.KeyHash] = key
	s.keysByPrefix[key.Prefix] = key.KeyHash
	s.keysByUser[key.UserID] = append(s.keysByUser[key.UserID], key.KeyHash)
	return nil
}

// Get implements KeyStore.Get
func (s *InMemoryKeyStore) Get(ctx context.Context, keyHash string) (*VirtualKey, error) {
	key, exists := s.keysByHash[keyHash]
	if !exists {
		return nil, fmt.Errorf("key not found")
	}
	return key, nil
}

// GetByPrefix implements KeyStore.GetByPrefix
func (s *InMemoryKeyStore) GetByPrefix(ctx context.Context, prefix string) (*VirtualKey, error) {
	keyHash, exists := s.keysByPrefix[prefix]
	if !exists {
		return nil, fmt.Errorf("key not found")
	}
	return s.Get(ctx, keyHash)
}

// Update implements KeyStore.Update
func (s *InMemoryKeyStore) Update(ctx context.Context, key *VirtualKey) error {
	s.keysByHash[key.KeyHash] = key
	return nil
}

// Delete implements KeyStore.Delete
func (s *InMemoryKeyStore) Delete(ctx context.Context, keyHash string) error {
	key, exists := s.keysByHash[keyHash]
	if !exists {
		return fmt.Errorf("key not found")
	}
	
	delete(s.keysByHash, keyHash)
	delete(s.keysByPrefix, key.Prefix)
	
	// Remove from user list
	userKeys := s.keysByUser[key.UserID]
	for i, k := range userKeys {
		if k == keyHash {
			s.keysByUser[key.UserID] = append(userKeys[:i], userKeys[i+1:]...)
			break
		}
	}
	
	return nil
}

// List implements KeyStore.List
func (s *InMemoryKeyStore) List(ctx context.Context, userID string) ([]*VirtualKey, error) {
	hashes := s.keysByUser[userID]
	keys := make([]*VirtualKey, 0, len(hashes))
	for _, hash := range hashes {
		if key, exists := s.keysByHash[hash]; exists {
			keys = append(keys, key)
		}
	}
	return keys, nil
}

// IncrementUsage implements KeyStore.IncrementUsage
func (s *InMemoryKeyStore) IncrementUsage(ctx context.Context, keyHash string, tokens int, cost float64) error {
	key, exists := s.keysByHash[keyHash]
	if !exists {
		return fmt.Errorf("key not found")
	}
	
	if key.Usage == nil {
		key.Usage = &KeyUsage{}
	}
	
	key.Usage.TotalRequests++
	key.Usage.TotalTokens += int64(tokens)
	key.Usage.TotalCost += cost
	
	return nil
}
