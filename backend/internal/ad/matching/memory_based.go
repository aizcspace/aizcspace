package matching

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"gaas-platform/backend/internal/hub/service"
	"gaas-platform/backend/internal/hub/types"
)

// MemoryBasedMatcher provides personalized ad matching based on user memories
type MemoryBasedMatcher struct {
	baseMatcher   *Matcher
	memoryService MemoryService
}

// MemoryService interface for memory operations
type MemoryService interface {
	Get(ctx context.Context, userID, key string) (*types.Memory, error)
	List(ctx context.Context, userID string) ([]*types.Memory, error)
	ListByWorkbench(ctx context.Context, userID, workbenchID string) ([]*types.Memory, error)
}

// MemoryContext holds user memory context for matching
type MemoryContext struct {
	Preferences      []*types.Memory
	Behaviors        []*types.Memory
	Skills           []*types.Memory
	AdHistory        []*types.Memory
	CombinedFeatures map[string]interface{}
}

// NewMemoryBasedMatcher creates a new memory-based matcher
func NewMemoryBasedMatcher(baseMatcher *Matcher, memoryService MemoryService) *MemoryBasedMatcher {
	return &MemoryBasedMatcher{
		baseMatcher:   baseMatcher,
		memoryService: memoryService,
	}
}

// MatchWithMemory performs personalized matching using user memories
func (m *MemoryBasedMatcher) MatchWithMemory(
	ctx context.Context,
	userID string,
	request *MatchRequest,
) (*MatchResult, error) {
	// 1. Get user memory context
	memoryContext, err := m.getMemoryContext(ctx, userID)
	if err != nil {
		// Fallback to base matching
		return m.baseMatcher.Match(ctx, request)
	}

	// 2. Enhance request with memory features
	enhancedRequest := m.enhanceRequest(request, memoryContext)

	// 3. Execute base matching
	result, err := m.baseMatcher.Match(ctx, enhancedRequest)
	if err != nil {
		return nil, err
	}

	// 4. Rerank based on memory relevance
	ranked := m.rerankByMemory(result.Candidates, memoryContext)
	result.Candidates = ranked

	// 5. Add memory-based explanation
	result.Context = m.buildExplanation(memoryContext)

	return result, nil
}

// getMemoryContext retrieves and aggregates user memory context
func (m *MemoryBasedMatcher) getMemoryContext(ctx context.Context, userID string) (*MemoryContext, error) {
	ctx_timeout, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	allMemories, err := m.memoryService.List(ctx_timeout, userID)
	if err != nil {
		return nil, fmt.Errorf("list memories: %w", err)
	}

	memCtx := &MemoryContext{
		Preferences:      make([]*types.Memory, 0),
		Behaviors:        make([]*types.Memory, 0),
		Skills:           make([]*types.Memory, 0),
		AdHistory:        make([]*types.Memory, 0),
		CombinedFeatures: make(map[string]interface{}),
	}

	// Categorize memories
	for _, mem := range allMemories {
		switch mem.Type {
		case "preference":
			memCtx.Preferences = append(memCtx.Preferences, mem)
		case "behavior_pattern":
			memCtx.Behaviors = append(memCtx.Behaviors, mem)
		case "skill_usage":
			memCtx.Skills = append(memCtx.Skills, mem)
		case "ad_interaction":
			memCtx.AdHistory = append(memCtx.AdHistory, mem)
		}
	}

	// Extract combined features
	memCtx.CombinedFeatures = m.extractFeatures(memCtx)

	return memCtx, nil
}

// extractFeatures extracts features from memory context
func (m *MemoryBasedMatcher) extractFeatures(ctx *MemoryContext) map[string]interface{} {
	features := make(map[string]interface{})

	// Extract preferred categories
	categories := make(map[string]int)
	for _, mem := range ctx.Preferences {
		if cat, ok := mem.Metadata["category"].(string); ok {
			categories[cat]++
		}
	}
	features["preferred_categories"] = categories

	// Extract recent behavior patterns
	recentBehaviors := make([]string, 0)
	for _, mem := range ctx.Behaviors {
		if time.Since(mem.CreatedAt) < 24*time.Hour {
			recentBehaviors = append(recentBehaviors, mem.Value)
		}
	}
	features["recent_behaviors"] = recentBehaviors

	// Extract skill interests
	skillInterests := make([]string, 0)
	for _, mem := range ctx.Skills {
		if skill, ok := mem.Metadata["skill_name"].(string); ok {
			skillInterests = append(skillInterests, skill)
		}
	}
	features["skill_interests"] = skillInterests

	// Extract ad engagement patterns
	adClicks := 0
	adImpressions := 0
	for _, mem := range ctx.AdHistory {
		if clicked, ok := mem.Metadata["clicked"].(bool); ok && clicked {
			adClicks++
		}
		adImpressions++
	}
	features["ad_click_rate"] = float64(adClicks) / float64(max(adImpressions, 1))
	features["total_ad_exposure"] = adImpressions

	return features
}

// enhanceRequest enhances the match request with memory features
func (m *MemoryBasedMatcher) enhanceRequest(req *MatchRequest, memCtx *MemoryContext) *MatchRequest {
	enhanced := *req

	if enhanced.Context == nil {
		enhanced.Context = make(map[string]interface{})
	}

	// Add memory features
	for k, v := range memCtx.CombinedFeatures {
		enhanced.Context[k] = v
	}

	// Add category preferences to targeting
	if categories, ok := memCtx.CombinedFeatures["preferred_categories"].(map[string]int); ok {
		preferredCats := make([]string, 0)
		for cat, count := range categories {
			if count >= 2 {
				preferredCats = append(preferredCats, cat)
			}
		}
		enhanced.Context["target_categories"] = preferredCats
	}

	return &enhanced
}

// rerankByMemory reranks candidates based on memory relevance
func (m *MemoryBasedMatcher) rerankByMemory(candidates []*AdCandidate, memCtx *MemoryContext) []*AdCandidate {
	if len(candidates) == 0 {
		return candidates
	}

	// Score each candidate
	scored := make([]*ScoredCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		score := m.calculateRelevanceScore(candidate, memCtx)
		scored = append(scored, &ScoredCandidate{
			Candidate: candidate,
			Score:     score,
		})
	}

	// Sort by score descending
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	// Extract sorted candidates
	result := make([]*AdCandidate, 0, len(candidates))
	for _, s := range scored {
		result = append(result, s.Candidate)
	}

	return result
}

// ScoredCandidate wraps candidate with relevance score
type ScoredCandidate struct {
	Candidate *AdCandidate
	Score     float64
}

// calculateRelevanceScore calculates relevance between candidate and memory context
func (m *MemoryBasedMatcher) calculateRelevanceScore(candidate *AdCandidate, memCtx *MemoryContext) float64 {
	score := candidate.BaseScore // Start with base score

	// Category match
	if categories, ok := memCtx.CombinedFeatures["preferred_categories"].(map[string]int); ok {
		if _, matched := categories[candidate.Category]; matched {
			score += 0.3
		}
	}

	// Skill interest match
	if skillInterests, ok := memCtx.CombinedFeatures["skill_interests"].([]string); ok {
		for _, skill := range skillInterests {
			if strings.Contains(strings.ToLower(candidate.Title), strings.ToLower(skill)) ||
				strings.Contains(strings.ToLower(candidate.Description), strings.ToLower(skill)) {
				score += 0.2
				break
			}
		}
	}

	// Ad fatigue penalty
	if adImpressions, ok := memCtx.CombinedFeatures["total_ad_exposure"].(int); ok && adImpressions > 50 {
		score -= 0.1 // Penalize if user has seen too many ads
	}

	// Recent behavior relevance
	if recentBehaviors, ok := memCtx.CombinedFeatures["recent_behaviors"].([]string); ok {
		for _, behavior := range recentBehaviors {
			if strings.Contains(strings.ToLower(candidate.Description), strings.ToLower(behavior)) {
				score += 0.15
				break
			}
		}
	}

	return score
}

// buildExplanation builds human-readable matching explanation
func (m *MemoryBasedMatcher) buildExplanation(memCtx *MemoryContext) map[string]interface{} {
	explanation := make(map[string]interface{})

	if categories, ok := memCtx.CombinedFeatures["preferred_categories"].(map[string]int); ok && len(categories) > 0 {
		explanation["user_preferences"] = categories
	}

	if skills, ok := memCtx.CombinedFeatures["skill_interests"].([]string); ok && len(skills) > 0 {
		explanation["relevant_skills"] = skills
	}

	if clickRate, ok := memCtx.CombinedFeatures["ad_click_rate"].(float64); ok {
		explanation["user_engagement_level"] = clickRate
	}

	return explanation
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
