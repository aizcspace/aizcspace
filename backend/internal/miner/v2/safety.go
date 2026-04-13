package v2

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// SafetyController implements circuit breaker and stuck detection for miner v2.
// It prevents runaway failures in the 24/7 autonomous miner service.
type SafetyController struct {
	maxConsecutiveFailures int
	maxHealthCheckFailures int

	mu                  sync.RWMutex
	consecutiveFailures int
	status              string // active / tripped
	lastTripReason      string
	trippedAt           *time.Time

	logger *slog.Logger
}

// NewSafetyController creates a new safety controller with defaults.
func NewSafetyController(logger *slog.Logger) *SafetyController {
	if logger == nil {
		logger = slog.Default()
	}
	return &SafetyController{
		maxConsecutiveFailures: 3,
		maxHealthCheckFailures: 5,
		status:                 "active",
		logger:                 logger,
	}
}

// IsSafe returns true if the miner is allowed to continue operation.
func (sc *SafetyController) IsSafe() bool {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	return sc.status != "tripped"
}

// BootstrapCheck runs at module startup to detect stuck/crashed previous execution.
func (sc *SafetyController) BootstrapCheck() error {
	sc.logger.Info("miner-safety: bootstrap check started")
	// In a production system, this would read a heartbeat file or DB record.
	// For now, we just ensure the controller starts in a known good state.
	sc.mu.Lock()
	sc.status = "active"
	sc.consecutiveFailures = 0
	sc.mu.Unlock()
	sc.logger.Info("miner-safety: bootstrap check passed")
	return nil
}

// RecordFailure increments failure count and trips breaker if threshold reached.
func (sc *SafetyController) RecordFailure(ctx context.Context, reason string) bool {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.consecutiveFailures++
	now := time.Now()

	if sc.status != "tripped" && sc.consecutiveFailures >= sc.maxConsecutiveFailures {
		sc.status = "tripped"
		sc.trippedAt = &now
		sc.lastTripReason = fmt.Sprintf("circuit breaker: %d consecutive failures (%s)", sc.consecutiveFailures, reason)
		sc.logger.ErrorContext(ctx, "miner-safety: circuit breaker tripped",
			"reason", sc.lastTripReason,
		)
		return true
	}

	sc.logger.WarnContext(ctx, "miner-safety: failure recorded",
		"consecutive_failures", sc.consecutiveFailures,
		"reason", reason,
	)
	return sc.status == "tripped"
}

// RecordSuccess resets the consecutive failure counter.
func (sc *SafetyController) RecordSuccess() {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if sc.consecutiveFailures > 0 {
		sc.consecutiveFailures = 0
	}
}

// Reset manually resets the safety controller after human review.
func (sc *SafetyController) Reset() {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	sc.status = "active"
	sc.consecutiveFailures = 0
	sc.lastTripReason = ""
	sc.trippedAt = nil
}

// State returns a snapshot of the safety state.
func (sc *SafetyController) State() map[string]interface{} {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	return map[string]interface{}{
		"status":               sc.status,
		"consecutive_failures": sc.consecutiveFailures,
		"last_trip_reason":     sc.lastTripReason,
		"tripped_at":           sc.trippedAt,
	}
}
