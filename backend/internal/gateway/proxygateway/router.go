// Package proxygateway provides routing logic for proxy gateway
package proxygateway

import (
	"errors"
	"sync"
	"time"
)

// Router handles request routing logic
type Router struct {
	sessions     map[string]*Session // miner_id -> session
	sessionMu    sync.RWMutex
	rateLimiters map[string]*RateLimiter // miner_id -> rate limiter
}

// RateLimiter implements token bucket rate limiting
type RateLimiter struct {
	minerID      string
	rate         int       // tokens per minute
	bucket       float64   // current tokens
	lastRefill   time.Time // last refill time
	mu           sync.Mutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(minerID string, rate int) *RateLimiter {
	return &RateLimiter{
		minerID:    minerID,
		rate:       rate,
		bucket:     float64(rate),
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed
func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Refill bucket
	now := time.Now()
	elapsed := now.Sub(rl.lastRefill).Minutes()
	rl.bucket += elapsed * float64(rl.rate)
	if rl.bucket > float64(rl.rate) {
		rl.bucket = float64(rl.rate)
	}
	rl.lastRefill = now

	// Check if request allowed
	if rl.bucket >= 1 {
		rl.bucket--
		return true
	}
	return false
}

// GetRateLimiter returns or creates a rate limiter for a miner
func (r *Router) GetRateLimiter(minerID string, rate int) *RateLimiter {
	if r.rateLimiters == nil {
		r.rateLimiters = make(map[string]*RateLimiter)
	}

	if rl, exists := r.rateLimiters[minerID]; exists {
		return rl
	}

	rl := NewRateLimiter(minerID, rate)
	r.rateLimiters[minerID] = rl
	return rl
}

// GetOrCreateSession gets existing session or creates new one
func (r *Router) GetOrCreateSession(minerID, ipID string, ttl time.Duration) *Session {
	r.sessionMu.Lock()
	defer r.sessionMu.Unlock()

	if r.sessions == nil {
		r.sessions = make(map[string]*Session)
	}

	session, exists := r.sessions[minerID]
	if exists && time.Since(session.CreatedAt) < ttl {
		session.LastUsedAt = time.Now()
		session.RequestCount++
		return session
	}

	// Create new session
	session = &Session{
		SessionID:    generateSessionID(),
		MinerID:      minerID,
		IPID:         ipID,
		CreatedAt:    time.Now(),
		LastUsedAt:   time.Now(),
		RequestCount: 1,
	}
	r.sessions[minerID] = session
	return session
}

// GetSession gets existing session
func (r *Router) GetSession(minerID string) (*Session, error) {
	r.sessionMu.RLock()
	defer r.sessionMu.RUnlock()

	session, exists := r.sessions[minerID]
	if !exists {
		return nil, errors.New("session not found")
	}
	return session, nil
}

// CleanExpiredSessions removes expired sessions
func (r *Router) CleanExpiredSessions(ttl time.Duration) {
	r.sessionMu.Lock()
	defer r.sessionMu.Unlock()

	now := time.Now()
	for minerID, session := range r.sessions {
		if now.Sub(session.CreatedAt) > ttl {
			delete(r.sessions, minerID)
		}
	}
}

func generateSessionID() string {
	return time.Now().Format("20060102150405") + randomString(6)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
