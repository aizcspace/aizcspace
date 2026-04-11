// Package store provides storage abstraction layer for GAAS Platform
package store

import (
	"context"
	"io"
	"time"

	"gorm.io/gorm"
)

// DataStore defines the interface for data storage
type DataStore interface {
	// Key-Value operations
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)

	// Hash operations
	HGet(ctx context.Context, key, field string) (string, error)
	HSet(ctx context.Context, key, field string, value string) error
	HGetAll(ctx context.Context, key string) (map[string]string, error)

	// List operations
	LPush(ctx context.Context, key string, values ...string) error
	RPush(ctx context.Context, key string, values ...string) error
	LRange(ctx context.Context, key string, start, stop int) ([]string, error)

	// Set operations
	SAdd(ctx context.Context, key string, members ...string) error
	SMembers(ctx context.Context, key string) ([]string, error)
	SIsMember(ctx context.Context, key, member string) (bool, error)

	// Sorted set operations
	ZAdd(ctx context.Context, key string, score float64, member string) error
	ZRange(ctx context.Context, key string, start, stop int) ([]string, error)
	ZRangeByScore(ctx context.Context, key string, min, max float64) ([]string, error)

	// Expiration
	Expire(ctx context.Context, key string, ttl time.Duration) error
	TTL(ctx context.Context, key string) (time.Duration, error)

	// Pub/Sub
	Publish(ctx context.Context, channel string, message string) error
	Subscribe(ctx context.Context, channels ...string) (Subscription, error)
}

// Subscription represents a pub/sub subscription
type Subscription interface {
	Channel() <-chan string
	Unsubscribe() error
}

// FileStore defines the interface for file storage
type FileStore interface {
	// Upload uploads a file
	Upload(ctx context.Context, bucket, key string, reader io.Reader, size int64) error

	// Download downloads a file
	Download(ctx context.Context, bucket, key string) (io.ReadCloser, error)

	// Delete deletes a file
	Delete(ctx context.Context, bucket, key string) error

	// Exists checks if a file exists
	Exists(ctx context.Context, bucket, key string) (bool, error)

	// GetURL gets a presigned URL
	GetURL(ctx context.Context, bucket, key string, expiry time.Duration) (string, error)

	// List lists files in a bucket
	List(ctx context.Context, bucket, prefix string) ([]FileInfo, error)
}

// FileInfo represents file information
type FileInfo struct {
	Key          string    `json:"key"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	ContentType  string    `json:"content_type"`
}

// DatabaseStore defines the interface for database storage
type DatabaseStore interface {
	// Transaction
	Transaction(ctx context.Context, fn func(tx *gorm.DB) error) error

	// Raw query
	Raw(ctx context.Context, sql string, values ...interface{}) (*gorm.DB, error)

	// Health check
	Health(ctx context.Context) error

	// Stats returns database stats
	Stats(ctx context.Context) (map[string]interface{}, error)
}

// CacheStore defines the interface for cache storage
type CacheStore interface {
	// Get gets a value from cache
	Get(ctx context.Context, key string, dest interface{}) error

	// Set sets a value in cache
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// Delete deletes a value from cache
	Delete(ctx context.Context, key string) error

	// Clear clears all cache
	Clear(ctx context.Context) error

	// Keys returns all keys matching pattern
	Keys(ctx context.Context, pattern string) ([]string, error)
}

// SearchStore defines the interface for search storage
type SearchStore interface {
	// Index indexes a document
	Index(ctx context.Context, index, id string, doc map[string]interface{}) error

	// Search searches documents
	Search(ctx context.Context, index string, query string, options SearchOptions) (*SearchResult, error)

	// Delete deletes a document
	Delete(ctx context.Context, index, id string) error

	// CreateIndex creates an index
	CreateIndex(ctx context.Context, index string, mapping map[string]interface{}) error
}

// SearchOptions represents search options
type SearchOptions struct {
	Filters map[string]interface{} `json:"filters"`
	Sort    []SortField            `json:"sort"`
	Limit   int                    `json:"limit"`
	Offset  int                    `json:"offset"`
}

// SortField represents a sort field
type SortField struct {
	Field string `json:"field"`
	Order string `json:"order"` // asc, desc
}

// SearchResult represents search results
type SearchResult struct {
	Total int                      `json:"total"`
	Hits  []map[string]interface{} `json:"hits"`
}

// Store provides unified storage interface
type Store struct {
	Data    DataStore
	File    FileStore
	DB      DatabaseStore
	Cache   CacheStore
	Search  SearchStore
}

// NewStore creates a new store
func NewStore(data DataStore, file FileStore, db DatabaseStore, cache CacheStore, search SearchStore) *Store {
	return &Store{
		Data:   data,
		File:   file,
		DB:     db,
		Cache:  cache,
		Search: search,
	}
}

// Health checks all storage health
func (s *Store) Health(ctx context.Context) map[string]error {
	results := make(map[string]error)

	if s.DB != nil {
		results["db"] = s.DB.Health(ctx)
	}
	if s.Cache != nil {
		results["cache"] = s.Cache.Delete(ctx, "health_check")
	}

	return results
}

// Module represents the store module
type Module struct {
	store *Store
}

// NewModule creates a new store module
func NewModule(store *Store) *Module {
	return &Module{store: store}
}

// Store returns the store instance
func (m *Module) Store() *Store {
	return m.store
}
