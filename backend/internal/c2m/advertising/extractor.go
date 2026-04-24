// Package advertising provides C2M advertising demand extraction
package advertising

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gaas-platform/backend/internal/hub/service"
	"gaas-platform/backend/internal/hub/types"
	synctypes "gaas-platform/backend/internal/hub/types/sync"
)

// DemandExtractor extracts C2M demands from user memories
type DemandExtractor struct {
	memoryService *service.MemoryService
	adEngine      AdMatchingEngine
}

// AdMatchingEngine interface for ad engine integration
type AdMatchingEngine interface {
	TargetAudience(ctx context.Context, audience *AdAudience) error
}

// AdAudience represents targeted ad audience
type AdAudience struct {
	UserID   string                 `json:"user_id"`
	Segments []string               `json:"segments"`
	Features map[string]interface{} `json:"features"`
}

// NewDemandExtractor creates a new demand extractor
func NewDemandExtractor(memoryService *service.MemoryService, adEngine AdMatchingEngine) *DemandExtractor {
	return &DemandExtractor{
		memoryService: memoryService,
		adEngine:      adEngine,
	}
}

// ExtractDemandFromMemory analyzes user memories to extract potential C2M demands
func (e *DemandExtractor) ExtractDemandFromMemory(
	ctx context.Context,
	userID string,
	minConfidence float64,
) ([]*synctypes.PotentialDemand, error) {
	// 1. Query user behavior memories
	memories, err := e.queryBehaviorMemories(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("query behavior memories: %w", err)
	}

	// 2. Analyze memories and extract demand signals
	demands := make([]*synctypes.PotentialDemand, 0)
	for _, mem := range memories {
		demand := e.analyzeMemoryForDemand(mem)
		if demand != nil && demand.Confidence >= minConfidence {
			demands = append(demands, demand)
		}
	}

	// 3. Merge similar demands
	demands = e.mergeSimilarDemands(demands)

	return demands, nil
}

// queryBehaviorMemories queries behavior-related memories
func (e *DemandExtractor) queryBehaviorMemories(ctx context.Context, userID string) ([]*types.Memory, error) {
	// Query all memory types that might contain demand signals
	allMemories := make([]*types.Memory, 0)

	// Query behavior patterns
	behaviors, _ := e.memoryService.List(ctx, userID)
	for _, mem := range behaviors {
		if mem.Type == "behavior_pattern" ||
			mem.Type == "skill_usage" ||
			mem.Type == "task_trajectory" ||
			mem.Type == "ad_interaction" {
			allMemories = append(allMemories, mem)
		}
	}

	return allMemories, nil
}

// analyzeMemoryForDemand analyzes a single memory for demand signals
func (e *DemandExtractor) analyzeMemoryForDemand(mem *types.Memory) *synctypes.PotentialDemand {
	metadata := mem.Metadata
	if metadata == nil {
		metadata = make(types.JSONB)
	}

	// Calculate demand confidence
	confidence := 0.0
	signals := make([]synctypes.DemandSignal, 0)

	// Signal 1: High search frequency
	if searchCount, ok := getFloat64(metadata, "search_count"); ok {
		if searchCount > 5 {
			weight := min(0.3, (searchCount-5)*0.02)
			confidence += weight
			signals = append(signals, synctypes.DemandSignal{
				Type:   "high_search_frequency",
				Weight: weight,
				Data: map[string]interface{}{
					"query": metadata["last_query"],
					"count": searchCount,
				},
			})
		}
	}

	// Signal 2: High failure rate
	if failureRate, ok := getFloat64(metadata, "failure_rate"); ok {
		if failureRate > 0.3 {
			weight := min(0.4, failureRate*0.5)
			confidence += weight
			signals = append(signals, synctypes.DemandSignal{
				Type:   "high_failure_rate",
				Weight: weight,
				Data: map[string]interface{}{
					"task_type":    metadata["task_type"],
					"failure_rate": failureRate,
				},
			})
		}
	}

	// Signal 3: Time investment
	if timeSpent, ok := getFloat64(metadata, "time_spent_minutes"); ok {
		if timeSpent > 60 {
			weight := min(0.2, (timeSpent-60)*0.001)
			confidence += weight
			signals = append(signals, synctypes.DemandSignal{
				Type:   "high_time_investment",
				Weight: weight,
				Data: map[string]interface{}{
					"minutes": timeSpent,
				},
			})
		}
	}

	// Signal 4: Repeated task execution
	if taskCount, ok := getFloat64(metadata, "task_count"); ok {
		if taskCount > 3 {
			weight := min(0.15, (taskCount-3)*0.02)
			confidence += weight
			signals = append(signals, synctypes.DemandSignal{
				Type:   "repeated_task_execution",
				Weight: weight,
				Data: map[string]interface{}{
					"task_type": metadata["task_type"],
					"count":     taskCount,
				},
			})
		}
	}

	// Signal 5: Ad interaction patterns
	if adClicks, ok := getFloat64(metadata, "ad_clicks"); ok {
		if adClicks > 2 {
			weight := min(0.15, adClicks*0.03)
			confidence += weight
			signals = append(signals, synctypes.DemandSignal{
				Type:   "ad_interest",
				Weight: weight,
				Data: map[string]interface{}{
					"ad_category": metadata["ad_category"],
					"click_count": adClicks,
				},
			})
		}
	}

	if confidence < 0.5 {
		return nil
	}

	return &synctypes.PotentialDemand{
		UserID:         mem.UserID,
		Category:       e.inferCategory(mem),
		Description:    e.generateDescription(mem, signals),
		Confidence:     confidence,
		Signals:        signals,
		SourceMemoryID: mem.ID,
		EstimatedValue: e.estimateValue(mem, signals),
		Urgency:        e.calculateUrgency(mem, signals),
		CreatedAt:      mem.CreatedAt,
	}
}

// inferCategory infers demand category from memory
func (e *DemandExtractor) inferCategory(mem *types.Memory) string {
	metadata := mem.Metadata
	if metadata == nil {
		return "general"
	}

	// Check explicit category
	if category, ok := metadata["category"].(string); ok && category != "" {
		return category
	}

	// Infer from content
	content := strings.ToLower(mem.Value)
	categoryKeywords := map[string][]string{
		"ai_model":    {"model", "training", "inference", "llm"},
		"development": {"code", "debug", "programming", "development"},
		"video":       {"video", "editing", "rendering", "stream"},
		"financial":   {"trading", "investment", "finance", "crypto"},
		"marketing":   {"marketing", "ad", "promotion", "seo"},
		"ecommerce":   {"product", "shop", "store", "inventory"},
	}

	for category, keywords := range categoryKeywords {
		for _, keyword := range keywords {
			if strings.Contains(content, keyword) {
				return category
			}
		}
	}

	return "general"
}

// generateDescription generates human-readable demand description
func (e *DemandExtractor) generateDescription(mem *types.Memory, signals []synctypes.DemandSignal) string {
	parts := make([]string, 0)
	for _, signal := range signals {
		switch signal.Type {
		case "high_search_frequency":
			if query, ok := signal.Data["query"].(string); ok {
				parts = append(parts, fmt.Sprintf("frequently searches for '%s'", query))
			}
		case "high_failure_rate":
			if taskType, ok := signal.Data["task_type"].(string); ok {
				parts = append(parts, fmt.Sprintf("struggles with %s tasks", taskType))
			}
		case "high_time_investment":
			if minutes, ok := signal.Data["minutes"].(float64); ok {
				parts = append(parts, fmt.Sprintf("spends %.0f minutes on related tasks", minutes))
			}
		case "repeated_task_execution":
			if taskType, ok := signal.Data["task_type"].(string); ok {
				parts = append(parts, fmt.Sprintf("repeatedly executes %s tasks", taskType))
			}
		}
	}

	if len(parts) == 0 {
		return "potential demand detected from behavior patterns"
	}

	return strings.Join(parts, "; ")
}

// estimateValue estimates potential value of the demand
func (e *DemandExtractor) estimateValue(mem *types.Memory, signals []synctypes.DemandSignal) float64 {
	baseValue := 100.0

	for _, signal := range signals {
		switch signal.Type {
		case "high_search_frequency":
			if count, ok := signal.Data["count"].(float64); ok {
				baseValue += count * 10
			}
		case "high_time_investment":
			if minutes, ok := signal.Data["minutes"].(float64); ok {
				baseValue += minutes * 2
			}
		case "ad_interest":
			baseValue *= 1.5
		}
	}

	return baseValue
}

// calculateUrgency calculates demand urgency
func (e *DemandExtractor) calculateUrgency(mem *types.Memory, signals []synctypes.DemandSignal) float64 {
	urgency := 0.0

	for _, signal := range signals {
		urgency += signal.Weight * 0.5
	}

	// Time decay - older memories are less urgent
	age := time.Since(mem.CreatedAt).Hours()
	if age > 168 { // 7 days
		urgency *= 0.5
	} else if age > 72 { // 3 days
		urgency *= 0.8
	}

	return min(1.0, urgency)
}

// mergeSimilarDemands merges similar demand signals
func (e *DemandExtractor) mergeSimilarDemands(demands []*synctypes.PotentialDemand) []*synctypes.PotentialDemand {
	if len(demands) <= 1 {
		return demands
	}

	merged := make([]*synctypes.PotentialDemand, 0)
	used := make(map[int]bool)

	for i, d1 := range demands {
		if used[i] {
			continue
		}

		mergedDemand := d1
		for j := i + 1; j < len(demands); j++ {
			if used[j] {
				continue
			}

			d2 := demands[j]
			if d1.Category == d2.Category && e.similarity(d1, d2) > 0.7 {
				// Merge signals
				mergedDemand.Signals = append(mergedDemand.Signals, d2.Signals...)
				mergedDemand.Confidence = min(1.0, mergedDemand.Confidence+d2.Confidence*0.5)
				mergedDemand.EstimatedValue += d2.EstimatedValue * 0.3
				used[j] = true
			}
		}

		merged = append(merged, mergedDemand)
	}

	return merged
}

// similarity calculates similarity between two demands
func (e *DemandExtractor) similarity(d1, d2 *synctypes.PotentialDemand) float64 {
	if d1.Category != d2.Category {
		return 0.0
	}

	// Simple text similarity
	words1 := strings.Fields(strings.ToLower(d1.Description))
	words2 := strings.Fields(strings.ToLower(d2.Description))

	if len(words1) == 0 || len(words2) == 0 {
		return 0.0
	}

	// Count common words
	common := 0
	wordSet := make(map[string]bool)
	for _, w := range words1 {
		wordSet[w] = true
	}
	for _, w := range words2 {
		if wordSet[w] {
			common++
		}
	}

	return float64(common) / float64(max(len(words1), len(words2)))
}

// PushToAdEngine pushes extracted demands to ad engine
func (e *DemandExtractor) PushToAdEngine(
	ctx context.Context,
	demand *synctypes.PotentialDemand,
) error {
	// Convert to ad audience targeting
	audience := &AdAudience{
		UserID: demand.UserID,
		Segments: []string{
			fmt.Sprintf("c2m_potential_%s", demand.Category),
			"high_intent",
			"federated_learned",
		},
		Features: map[string]interface{}{
			"demand_confidence":  demand.Confidence,
			"demand_signals":     demand.Signals,
			"estimated_value":    demand.EstimatedValue,
			"urgency":            demand.Urgency,
			"category":           demand.Category,
			"source_memory_id":   demand.SourceMemoryID,
		},
	}

	return e.adEngine.TargetAudience(ctx, audience)
}

// Helper functions
func getFloat64(m types.JSONB, key string) (float64, bool) {
	if m == nil {
		return 0, false
	}
	v, ok := m[key]
	if !ok {
		return 0, false
	}
	switch val := v.(type) {
	case float64:
		return val, true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	default:
		return 0, false
	}
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
