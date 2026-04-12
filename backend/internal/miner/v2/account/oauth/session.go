package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// SessionManager manages OAuth sessions using Redis
type SessionManager struct {
	client *redis.Client
	ttl    time.Duration
}

// NewSessionManager creates a new session manager
func NewSessionManager(redisAddr, password string, db int, ttl time.Duration) (*SessionManager, error) {
	if ttl == 0 {
		ttl = 10 * time.Minute // Default 10 minutes
	}

	client := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: password,
		DB:       db,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &SessionManager{
		client: client,
		ttl:    ttl,
	}, nil
}

// NewSessionManagerWithClient creates a session manager with existing Redis client
func NewSessionManagerWithClient(client *redis.Client, ttl time.Duration) *SessionManager {
	if ttl == 0 {
		ttl = 10 * time.Minute
	}
	return &SessionManager{
		client: client,
		ttl:    ttl,
	}
}

// Create creates a new OAuth session
func (m *SessionManager) Create(ctx context.Context, minerID, provider string) (*Session, error) {
	sessionID, err := GenerateSessionID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session ID: %w", err)
	}

	state, err := GenerateState()
	if err != nil {
		return nil, fmt.Errorf("failed to generate state: %w", err)
	}

	codeVerifier, err := GenerateCodeVerifier()
	if err != nil {
		return nil, fmt.Errorf("failed to generate code verifier: %w", err)
	}

	session := &Session{
		ID:           sessionID,
		MinerID:      minerID,
		Provider:     provider,
		State:        state,
		CodeVerifier: codeVerifier,
		Status:       string(SessionStatusPending),
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(m.ttl),
	}

	if err := m.Save(ctx, session); err != nil {
		return nil, err
	}

	return session, nil
}

// Save saves a session to Redis
func (m *SessionManager) Save(ctx context.Context, session *Session) error {
	key := m.key(session.ID)
	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	ttl := time.Until(session.ExpiresAt)
	if ttl <= 0 {
		ttl = m.ttl
	}

	if err := m.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}

	return nil
}

// Get retrieves a session by ID
func (m *SessionManager) Get(ctx context.Context, sessionID string) (*Session, error) {
	key := m.key(sessionID)
	data, err := m.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, fmt.Errorf("session not found or expired")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	// Check if expired
	if time.Now().After(session.ExpiresAt) {
		_ = m.Delete(ctx, sessionID)
		return nil, fmt.Errorf("session expired")
	}

	return &session, nil
}

// UpdateStatus updates the session status
func (m *SessionManager) UpdateStatus(ctx context.Context, sessionID string, status SessionStatus, accountID string) error {
	session, err := m.Get(ctx, sessionID)
	if err != nil {
		return err
	}

	session.Status = string(status)
	if accountID != "" {
		session.AccountID = accountID
	}

	return m.Save(ctx, session)
}

// Delete deletes a session
func (m *SessionManager) Delete(ctx context.Context, sessionID string) error {
	key := m.key(sessionID)
	return m.client.Del(ctx, key).Err()
}

// key returns the Redis key for a session
func (m *SessionManager) key(sessionID string) string {
	return fmt.Sprintf("oauth:session:%s", sessionID)
}

// Close closes the Redis connection
func (m *SessionManager) Close() error {
	return m.client.Close()
}
