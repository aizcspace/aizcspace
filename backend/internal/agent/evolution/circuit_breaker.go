package evolution

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// CircuitBreaker implements the OpenHarness circuit breaker pattern for the evolver
// to prevent runaway API costs from infinite retry loops.
type CircuitBreaker struct {
	maxConsecutiveFailures int
	maxCompactionFailures  int

	mu                 sync.RWMutex
	consecutiveFailures int
	compactionFailures  int
	status              string // off / tripped
	lastTripReason      string
	trippedAt           *time.Time
}

// NewCircuitBreaker creates a new circuit breaker with defaults
func NewCircuitBreaker(maxFailures, maxCompactionFailures int) *CircuitBreaker {
	if maxFailures <= 0 {
		maxFailures = 3
	}
	if maxCompactionFailures <= 0 {
		maxCompactionFailures = 3
	}
	return &CircuitBreaker{
		maxConsecutiveFailures: maxFailures,
		maxCompactionFailures:  maxCompactionFailures,
		status:                 "off",
	}
}

// IsTripped returns true if execution should be blocked
func (cb *CircuitBreaker) IsTripped() bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.status == "tripped"
}

// RecordFailure increments failure counters and trips if threshold reached
func (cb *CircuitBreaker) RecordFailure(ctx context.Context, logger *slog.Logger) bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.consecutiveFailures++
	now := time.Now()

	if cb.status != "tripped" && cb.consecutiveFailures >= cb.maxConsecutiveFailures {
		cb.status = "tripped"
		cb.trippedAt = &now
		cb.lastTripReason = fmt.Sprintf("circuit breaker: %d consecutive failures", cb.consecutiveFailures)
		logger.ErrorContext(ctx, "evolver: circuit breaker tripped",
			"reason", cb.lastTripReason,
			"consecutive_failures", cb.consecutiveFailures,
		)
		return true
	}

	logger.WarnContext(ctx, "evolver: failure recorded",
		"consecutive_failures", cb.consecutiveFailures,
		"max_allowed", cb.maxConsecutiveFailures,
	)
	return cb.status == "tripped"
}

// RecordSuccess resets consecutive failures
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if cb.consecutiveFailures > 0 {
		cb.consecutiveFailures = 0
	}
}

// RecordCompactionFailure increments compaction-specific counter
func (cb *CircuitBreaker) RecordCompactionFailure(ctx context.Context, logger *slog.Logger) bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.compactionFailures++
	now := time.Now()

	if cb.status != "tripped" && cb.compactionFailures >= cb.maxCompactionFailures {
		cb.status = "tripped"
		cb.trippedAt = &now
		cb.lastTripReason = fmt.Sprintf("compaction circuit breaker: %d compaction failures", cb.compactionFailures)
		logger.ErrorContext(ctx, "evolver: compaction circuit breaker tripped",
			"reason", cb.lastTripReason,
		)
		return true
	}
	return cb.status == "tripped"
}

// Reset manually resets the circuit breaker (requires human intervention)
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.status = "off"
	cb.consecutiveFailures = 0
	cb.compactionFailures = 0
	cb.lastTripReason = ""
	cb.trippedAt = nil
}

// State returns a snapshot of the current breaker state
func (cb *CircuitBreaker) State() map[string]interface{} {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return map[string]interface{}{
		"status":                cb.status,
		"consecutive_failures":  cb.consecutiveFailures,
		"compaction_failures":   cb.compactionFailures,
		"last_trip_reason":      cb.lastTripReason,
		"tripped_at":            cb.trippedAt,
		"max_failures":          cb.maxConsecutiveFailures,
		"max_compaction_failures": cb.maxCompactionFailures,
	}
}

// StuckDetector detects if a previous evolver execution crashed while "running"
type StuckDetector struct {
	mu          sync.RWMutex
	lastStatus  string
	lastStep    string
	lastUpdate  time.Time
}

// NewStuckDetector creates a stuck detector
func NewStuckDetector() *StuckDetector {
	return &StuckDetector{
		lastStatus: "idle",
	}
}

// Checkpoint updates the detector with current execution state
func (sd *StuckDetector) Checkpoint(status, step string) {
	sd.mu.Lock()
	defer sd.mu.Unlock()
	sd.lastStatus = status
	sd.lastStep = step
	sd.lastUpdate = time.Now()
}

// Detect returns true if the previous execution appears stuck in "running"
func (sd *StuckDetector) Detect() (bool, string) {
	sd.mu.RLock()
	defer sd.mu.RUnlock()
	if sd.lastStatus == "running" {
		return true, sd.lastStep
	}
	return false, ""
}

// Recover resets status to idle and returns the previous state for logging
func (sd *StuckDetector) Recover() (prevStatus, prevStep string) {
	sd.mu.Lock()
	defer sd.mu.Unlock()
	prevStatus = sd.lastStatus
	prevStep = sd.lastStep
	sd.lastStatus = "idle"
	sd.lastStep = ""
	return
}
