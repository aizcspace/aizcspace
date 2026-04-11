// Package rag provides metrics collection for the RAG engine
package rag

import (
	"sync"
	"time"
)

// Metrics collects and tracks RAG engine performance metrics
type Metrics struct {
	mu       sync.RWMutex
	counters map[string]int64
	timers   map[string][]float64
	samples  int
}

// NewMetrics creates a new metrics collector
func NewMetrics() *Metrics {
	return &Metrics{
		counters: make(map[string]int64),
		timers:   make(map[string][]float64),
	}
}

// Record records a metric value
func (m *Metrics) Record(name string, value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.timers[name] == nil {
		m.timers[name] = make([]float64, 0, 1000)
	}
	m.timers[name] = append(m.timers[name], value)
	m.samples++

	// Keep only last 10000 samples to prevent memory growth
	if len(m.timers[name]) > 10000 {
		m.timers[name] = m.timers[name][len(m.timers[name])-10000:]
	}
}

// Increment increments a counter metric
func (m *Metrics) Increment(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counters[name]++
}

// GetCounter returns the value of a counter
func (m *Metrics) GetCounter(name string) int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.counters[name]
}

// GetAverage returns the average value of a metric
func (m *Metrics) GetAverage(name string) float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	values := m.timers[name]
	if len(values) == 0 {
		return 0
	}

	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// GetPercentile returns the specified percentile of a metric
func (m *Metrics) GetPercentile(name string, percentile float64) float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	values := m.timers[name]
	if len(values) == 0 {
		return 0
	}

	// Sort values (simplified - in production use proper sorting)
	sorted := make([]float64, len(values))
	copy(sorted, values)
	// Simple bubble sort for small arrays
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	index := int(float64(len(sorted)-1) * percentile / 100.0)
	return sorted[index]
}

// GetAll returns all metrics
func (m *Metrics) GetAll() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]interface{})

	// Add counters
	for name, value := range m.counters {
		result[name] = value
	}

	// Add averages
	for name := range m.timers {
		result[name+"_avg"] = m.GetAverage(name)
		result[name+"_p95"] = m.GetPercentile(name, 95)
		result[name+"_p99"] = m.GetPercentile(name, 99)
	}

	return result
}

// Reset resets all metrics
func (m *Metrics) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.counters = make(map[string]int64)
	m.timers = make(map[string][]float64)
	m.samples = 0
}

// Timer provides a convenient way to time operations
type Timer struct {
	metrics *Metrics
	name    string
	start   time.Time
}

// NewTimer creates a new timer
func (m *Metrics) NewTimer(name string) *Timer {
	return &Timer{
		metrics: m,
		name:    name,
		start:   time.Now(),
	}
}

// Stop stops the timer and records the duration
func (t *Timer) Stop() {
	duration := time.Since(t.start).Milliseconds()
	t.metrics.Record(t.name, float64(duration))
}
