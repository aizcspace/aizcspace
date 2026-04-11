// Package repository provides file storage implementations
package repository

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/knowledge/domain"
)

// MemoryFileStore implements FileStore using in-memory storage (for development)
type MemoryFileStore struct {
	files map[string]*fileEntry
	mu    sync.RWMutex
}

type fileEntry struct {
	data        []byte
	contentType string
	createdAt   time.Time
}

// NewMemoryFileStore creates a new memory file store
func NewMemoryFileStore() *MemoryFileStore {
	return &MemoryFileStore{
		files: make(map[string]*fileEntry),
	}
}

// Upload uploads a file to storage
func (s *MemoryFileStore) Upload(ctx context.Context, key string, data []byte, contentType string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.files[key] = &fileEntry{
		data:        data,
		contentType: contentType,
		createdAt:   time.Now(),
	}
	return nil
}

// Download downloads a file from storage
func (s *MemoryFileStore) Download(ctx context.Context, key string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, ok := s.files[key]
	if !ok {
		return nil, fmt.Errorf("file not found: %s", key)
	}

	return entry.data, nil
}

// Delete deletes a file from storage
func (s *MemoryFileStore) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.files, key)
	return nil
}

// GetURL gets a URL for file access (returns memory:// URL for in-memory store)
func (s *MemoryFileStore) GetURL(ctx context.Context, key string, expiry int) (string, error) {
	return fmt.Sprintf("memory://%s", key), nil
}

// Ensure MemoryFileStore implements FileStore
var _ domain.FileStore = (*MemoryFileStore)(nil)
