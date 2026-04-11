package usage

import (
	"context"
	"testing"
	"time"
)

func TestNewTracker(t *testing.T) {
	config := DefaultConfig()
	tracker := NewTracker(config, nil)

	if tracker == nil {
		t.Fatal("NewTracker returned nil")
	}

	stats := tracker.GetStats()
	if stats == nil {
		t.Fatal("GetStats returned nil")
	}
}

func TestTracker_TrackSimple(t *testing.T) {
	config := DefaultConfig()
	config.EnableRealtimeAggregation = false
	tracker := NewTracker(config, nil)
	ctx := context.Background()

	err := tracker.TrackSimple(ctx, "user-1", "user", "api_call", 100, "requests")
	if err != nil {
		t.Errorf("TrackSimple failed: %v", err)
	}
}

func TestTracker_Track(t *testing.T) {
	config := DefaultConfig()
	config.EnableRealtimeAggregation = false
	tracker := NewTracker(config, nil)
	ctx := context.Background()

	record := &Record{
		ID:          "rec-1",
		EntityID:    "user-1",
		EntityType:  "user",
		Resource:    "api_call",
		Amount:      100,
		Unit:        "requests",
		Cost:        50,
		Timestamp:   time.Now(),
	}

	err := tracker.Track(ctx, record)
	if err != nil {
		t.Errorf("Track failed: %v", err)
	}

	// Track with auto-generated ID
	record2 := &Record{
		EntityID:   "user-2",
		EntityType: "user",
		Resource:   "token",
		Amount:     500,
		Unit:       "tokens",
	}

	err = tracker.Track(ctx, record2)
	if err != nil {
		t.Errorf("Track with auto-ID failed: %v", err)
	}
}

func TestTracker_Query(t *testing.T) {
	config := DefaultConfig()
	config.EnableRealtimeAggregation = false
	tracker := NewTracker(config, nil)
	ctx := context.Background()

	// Add some records
	tracker.TrackSimple(ctx, "user-1", "user", "api_call", 100, "requests")
	tracker.TrackSimple(ctx, "user-1", "user", "token", 500, "tokens")
	tracker.TrackSimple(ctx, "user-2", "user", "api_call", 200, "requests")

	// Query all records for user-1
	filter := QueryFilter{
		EntityID:   "user-1",
		EntityType: "user",
	}

	records, err := tracker.Query(ctx, filter)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}

	if len(records) != 2 {
		t.Errorf("expected 2 records for user-1, got %d", len(records))
	}

	// Query with limit
	filter.Limit = 1
	records, err = tracker.Query(ctx, filter)
	if err != nil {
		t.Fatalf("Query with limit failed: %v", err)
	}
	if len(records) != 1 {
		t.Errorf("expected 1 record with limit, got %d", len(records))
	}
}

func TestTracker_GetAggregation(t *testing.T) {
	config := DefaultConfig()
	config.EnableRealtimeAggregation = false
	tracker := NewTracker(config, nil)
	ctx := context.Background()

	tracker.TrackSimple(ctx, "user-1", "user", "api_call", 100, "requests")
	tracker.TrackSimple(ctx, "user-1", "user", "api_call", 200, "requests")

	now := time.Now()
	agg, err := tracker.GetAggregation(ctx, "user-1", "user", "api_call", "hour", now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatalf("GetAggregation failed: %v", err)
	}

	if agg.EntityID != "user-1" {
		t.Errorf("expected EntityID user-1, got %s", agg.EntityID)
	}
}

func TestMemoryStorage_SaveAndQuery(t *testing.T) {
	storage := NewMemoryStorage()
	ctx := context.Background()

	record := &Record{
		ID:         "test-1",
		EntityID:   "user-1",
		EntityType: "user",
		Resource:   "api_call",
		Amount:     100,
		Unit:       "requests",
		Timestamp:  time.Now(),
	}

	err := storage.Save(ctx, record)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	results, err := storage.Query(ctx, QueryFilter{EntityID: "user-1"})
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
}

func TestMemoryStorage_Aggregate(t *testing.T) {
	storage := NewMemoryStorage()
	ctx := context.Background()

	storage.Save(ctx, &Record{
		ID:         "r1",
		EntityID:   "user-1",
		EntityType: "user",
		Resource:   "api_call",
		Amount:     100,
		Cost:       10,
		Timestamp:  time.Now(),
	})
	storage.Save(ctx, &Record{
		ID:         "r2",
		EntityID:   "user-1",
		EntityType: "user",
		Resource:   "api_call",
		Amount:     200,
		Cost:       20,
		Timestamp:  time.Now(),
	})

	aggs, err := storage.Aggregate(ctx, QueryFilter{EntityID: "user-1"}, "hour")
	if err != nil {
		t.Fatalf("Aggregate failed: %v", err)
	}

	if len(aggs) == 0 {
		t.Fatal("expected at least one aggregation")
	}

	agg := aggs[0]
	if agg.TotalAmount != 300 {
		t.Errorf("expected TotalAmount 300, got %d", agg.TotalAmount)
	}
	if agg.TotalCost != 30 {
		t.Errorf("expected TotalCost 30, got %d", agg.TotalCost)
	}
	if agg.RequestCount != 2 {
		t.Errorf("expected RequestCount 2, got %d", agg.RequestCount)
	}
}

func TestTruncateToPeriod(t *testing.T) {
	base := time.Date(2024, 6, 15, 14, 35, 22, 0, time.UTC)

	tests := []struct {
		period string
		expect time.Time
	}{
		{"hour", time.Date(2024, 6, 15, 14, 0, 0, 0, time.UTC)},
		{"day", time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)},
		{"month", time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)},
	}

	for _, tt := range tests {
		t.Run(tt.period, func(t *testing.T) {
			got := truncateToPeriod(base, tt.period)
			if !got.Equal(tt.expect) {
				t.Errorf("truncateToPeriod(%s): expected %v, got %v", tt.period, tt.expect, got)
			}
		})
	}
}

func TestTracker_Stop(t *testing.T) {
	config := DefaultConfig()
	config.EnableRealtimeAggregation = true
	tracker := NewTracker(config, nil)

	// Should not panic
	tracker.Stop()
}
