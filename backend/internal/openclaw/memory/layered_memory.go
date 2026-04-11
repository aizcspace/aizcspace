// Package memory provides DeerFlow-inspired layered memory system
// Adapted for multi-tenant GAAS Platform architecture
package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LayeredMemory implements DeerFlow's 6-layer memory structure
// Adapted for multi-user × multi-workspace architecture
//
// Memory Hierarchy (from most recent to oldest):
// 1. WorkContext      - Current session/workspace context
// 2. TopOfMind        - Recent important memories (last 10 interactions)
// 3. RecentContext    - Last 30 days memories
// 4. LongTermContext  - Older important memories
// 5. Background       - General user preferences and facts
// 6. Facts           - Immutable learned facts about user
//
// Isolation Strategy:
// - UserID: Multi-tenant isolation
// - Source: Workbench type (financial, video, dev, etc.)
// - SourceID: Specific workspace instance
type LayeredMemory struct {
	ID         string    `json:"id" gorm:"primaryKey;type:uuid"`
	UserID     string    `json:"user_id" gorm:"index:idx_user_layer,priority:1;not null"`
	Source     string    `json:"source" gorm:"index:idx_user_layer,priority:2"`     // workbench type
	SourceID   string    `json:"source_id" gorm:"index:idx_user_layer,priority:3"` // workspace ID
	Layer      LayerType `json:"layer" gorm:"index:idx_user_layer,priority:4"`      // memory layer
	Type       string    `json:"type" gorm:"index"`                                 // memory type tag
	Key        string    `json:"key" gorm:"index"`                                  // searchable key
	Content    string    `json:"content" gorm:"type:text"`                          // memory content
	Importance int       `json:"importance"`                                        // 1-10 importance score
	AccessCount int      `json:"access_count"`                                      // access frequency for ranking
	LastAccessed time.Time `json:"last_accessed"`
	Metadata   JSONB     `json:"metadata" gorm:"type:jsonb"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// LayerType represents the memory layer in hierarchy
type LayerType string

const (
	// LayerWorkContext - Current active session/workspace context
	// Contains: current task, active files, conversation context
	// TTL: Session duration
	// Size: Limited to most recent context
	LayerWorkContext LayerType = "work_context"

	// LayerTopOfMind - Important recent memories
	// Contains: Key decisions, important snippets from recent interactions
	// TTL: 7 days or until replaced
	// Size: Max 10 items
	LayerTopOfMind LayerType = "top_of_mind"

	// LayerRecentContext - Recent memories from last 30 days
	// Contains: Conversation history, actions, queries
	// TTL: 30 days
	// Size: Auto-summarized when full
	LayerRecentContext LayerType = "recent_context"

	// LayerLongTermContext - Important older memories
	// Contains: Summarized memories from RecentContext, important milestones
	// TTL: 1 year
	// Size: Summarized from RecentContext
	LayerLongTermContext LayerType = "long_term_context"

	// LayerBackground - General user preferences and settings
	// Contains: User preferences, learned behaviors, default settings
	// TTL: Permanent
	// Size: Key-value preferences
	LayerBackground LayerType = "background"

	// LayerFacts - Immutable learned facts about user
	// Contains: Verified facts, skills, preferences that don't change
	// TTL: Permanent
	// Size: Limited to important facts
	LayerFacts LayerType = "facts"
)

// MemoryType represents categorization tags for memories
type MemoryType string

const (
	MemoryTypeConversation MemoryType = "conversation" // Chat/message content
	MemoryTypeAction       MemoryType = "action"       // User actions
	MemoryTypeDecision     MemoryType = "decision"     // Important decisions
	MemoryTypePreference   MemoryType = "preference"   // User preferences
	MemoryTypeSkill        MemoryType = "skill"        // Learned skills
	MemoryTypeFact         MemoryType = "fact"         // Immutable facts
	MemoryTypeQuery        MemoryType = "query"        // User queries
	MemoryTypeResult       MemoryType = "result"       // Operation results
	MemoryTypeContext      MemoryType = "context"      // Long-term context
	MemoryTypeSession      MemoryType = "session"      // Session context
	MemoryTypeHistory      MemoryType = "history"      // Action history
)

// LayeredMemoryService provides DeerFlow-inspired memory management
type LayeredMemoryService struct {
	db *gorm.DB
}

// NewLayeredMemoryService creates a new layered memory service
func NewLayeredMemoryService(db *gorm.DB) *LayeredMemoryService {
	return &LayeredMemoryService{db: db}
}

// AutoMigrate runs database migration
func (s *LayeredMemoryService) AutoMigrate() error {
	return s.db.AutoMigrate(&LayeredMemory{})
}

// Store stores a memory in the appropriate layer
func (s *LayeredMemoryService) Store(ctx context.Context, mem *LayeredMemory) (*LayeredMemory, error) {
	if mem.ID == "" {
		mem.ID = uuid.New().String()
	}
	if mem.CreatedAt.IsZero() {
		mem.CreatedAt = time.Now()
	}
	mem.UpdatedAt = time.Now()
	mem.LastAccessed = time.Now()

	if err := s.db.WithContext(ctx).Create(mem).Error; err != nil {
		return nil, err
	}

	// Auto-manage layer sizes after storing
	s.autoManageLayer(ctx, mem.UserID, mem.Source, mem.SourceID, mem.Layer)

	return mem, nil
}

// GetMemoryContext retrieves the complete memory context for an agent/session
// This implements DeerFlow's memory context building
func (s *LayeredMemoryService) GetMemoryContext(ctx context.Context, userID, source, sourceID string, query string) (*MemoryContext, error) {
	context := &MemoryContext{
		UserID:     userID,
		Source:     source,
		SourceID:   sourceID,
		Query:      query,
		RetrievedAt: time.Now(),
		Layers:     make(map[LayerType][]*LayeredMemory),
	}

	// 1. Get WorkContext (current session)
	workContext, err := s.getLayerMemories(ctx, userID, source, sourceID, LayerWorkContext, 50)
	if err != nil {
		return nil, fmt.Errorf("failed to get work context: %w", err)
	}
	context.WorkContext = workContext
	context.Layers[LayerWorkContext] = workContext

	// 2. Get TopOfMind (recent important)
	topOfMind, err := s.getTopOfMind(ctx, userID, source, sourceID, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to get top of mind: %w", err)
	}
	context.TopOfMind = topOfMind
	context.Layers[LayerTopOfMind] = topOfMind

	// 3. Get RecentContext (last 30 days, relevance ranked)
	recentContext, err := s.getRelevantMemories(ctx, userID, source, sourceID, LayerRecentContext, query, 20)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent context: %w", err)
	}
	context.RecentContext = recentContext
	context.Layers[LayerRecentContext] = recentContext

	// 4. Get LongTermContext (older important)
	longTermContext, err := s.getRelevantMemories(ctx, userID, source, sourceID, LayerLongTermContext, query, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to get long term context: %w", err)
	}
	context.LongTermContext = longTermContext
	context.Layers[LayerLongTermContext] = longTermContext

	// 5. Get Background (preferences)
	background, err := s.getLayerMemories(ctx, userID, source, sourceID, LayerBackground, 20)
	if err != nil {
		return nil, fmt.Errorf("failed to get background: %w", err)
	}
	context.Background = background
	context.Layers[LayerBackground] = background

	// 6. Get Facts (immutable facts)
	facts, err := s.getLayerMemories(ctx, userID, source, sourceID, LayerFacts, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to get facts: %w", err)
	}
	context.Facts = facts
	context.Layers[LayerFacts] = facts

	return context, nil
}

// QueryRequest represents a memory query request
type QueryRequest struct {
	UserID   string     `json:"user_id"`
	Source   string     `json:"source"`
	SourceID string     `json:"source_id"`
	Query    string     `json:"query"`
	Types    []string   `json:"types"`
	Layers   []LayerType `json:"layers"`
	Limit    int        `json:"limit"`
}

// Query searches memories using query text with relevance ranking
func (s *LayeredMemoryService) Query(ctx context.Context, req *QueryRequest) ([]*LayeredMemory, error) {
	if req.Limit == 0 {
		req.Limit = 20
	}

	// Build query with filters
	query := s.db.WithContext(ctx).Model(&LayeredMemory{}).
		Where("user_id = ?", req.UserID)

	if req.Source != "" {
		query = query.Where("source = ?", req.Source)
	}

	if req.SourceID != "" {
		query = query.Where("source_id = ?", req.SourceID)
	}

	if len(req.Layers) > 0 {
		query = query.Where("layer IN ?", req.Layers)
	}

	if len(req.Types) > 0 {
		query = query.Where("type IN ?", req.Types)
	}

	// Search in content and key
	if req.Query != "" {
		searchPattern := "%" + req.Query + "%"
		query = query.Where("content ILIKE ? OR key ILIKE ?", searchPattern, searchPattern)
	}

	// Order by importance and recency
	var memories []*LayeredMemory
	err := query.Order("importance DESC, last_accessed DESC").
		Limit(req.Limit).
		Find(&memories).Error

	return memories, err
}

// MemoryContext represents the complete memory context for an agent
// This is the DeerFlow-inspired context structure
type MemoryContext struct {
	UserID        string                     `json:"user_id"`
	Source        string                     `json:"source"`
	SourceID      string                     `json:"source_id"`
	Query         string                     `json:"query,omitempty"`
	RetrievedAt   time.Time                  `json:"retrieved_at"`
	WorkContext   []*LayeredMemory           `json:"work_context"`    // Current session
	TopOfMind     []*LayeredMemory           `json:"top_of_mind"`     // Recent important
	RecentContext []*LayeredMemory           `json:"recent_context"`  // Last 30 days
	LongTermContext []*LayeredMemory         `json:"long_term_context"` // Older important
	Background    []*LayeredMemory           `json:"background"`      // Preferences
	Facts         []*LayeredMemory           `json:"facts"`           // Immutable facts
	Layers        map[LayerType][]*LayeredMemory `json:"layers"`      // All layers
}

// ToPromptFormat converts memory context to LLM prompt format
// This creates the context section that gets injected into agent prompts
func (mc *MemoryContext) ToPromptFormat() string {
	var sections []string

	// Facts (highest priority, always included)
	if len(mc.Facts) > 0 {
		sections = append(sections, mc.formatLayer("FACTS (Important things I know about you)", mc.Facts))
	}

	// Background (user preferences)
	if len(mc.Background) > 0 {
		sections = append(sections, mc.formatLayer("BACKGROUND (Your preferences and settings)", mc.Background))
	}

	// LongTermContext (older important memories)
	if len(mc.LongTermContext) > 0 {
		sections = append(sections, mc.formatLayer("LONG TERM CONTEXT (Important past memories)", mc.LongTermContext))
	}

	// RecentContext (last 30 days)
	if len(mc.RecentContext) > 0 {
		sections = append(sections, mc.formatLayer("RECENT CONTEXT (Recent conversations and actions)", mc.RecentContext))
	}

	// TopOfMind (recent important)
	if len(mc.TopOfMind) > 0 {
		sections = append(sections, mc.formatLayer("TOP OF MIND (Recent important things)", mc.TopOfMind))
	}

	// WorkContext (current session)
	if len(mc.WorkContext) > 0 {
		sections = append(sections, mc.formatLayer("CURRENT CONTEXT (Current session)", mc.WorkContext))
	}

	if len(sections) == 0 {
		return ""
	}

	return "## Memory Context\n\n" + joinStrings(sections, "\n\n---\n\n")
}

func (mc *MemoryContext) formatLayer(title string, memories []*LayeredMemory) string {
	if len(memories) == 0 {
		return ""
	}

	content := fmt.Sprintf("### %s\n", title)
	for _, mem := range memories {
		content += fmt.Sprintf("- [%s] %s\n", mem.Type, mem.Content)
	}
	return content
}

// getLayerMemories retrieves memories from a specific layer
func (s *LayeredMemoryService) getLayerMemories(ctx context.Context, userID, source, sourceID string, layer LayerType, limit int) ([]*LayeredMemory, error) {
	var memories []*LayeredMemory
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND source = ? AND source_id = ? AND layer = ?",
			userID, source, sourceID, layer).
		Order("importance DESC, last_accessed DESC").
		Limit(limit).
		Find(&memories).Error

	// Update access counts
	for _, mem := range memories {
		s.db.Model(mem).UpdateColumn("access_count", gorm.Expr("access_count + 1"))
		s.db.Model(mem).UpdateColumn("last_accessed", time.Now())
	}

	return memories, err
}

// getTopOfMind retrieves the most important recent memories
func (s *LayeredMemoryService) getTopOfMind(ctx context.Context, userID, source, sourceID string, limit int) ([]*LayeredMemory, error) {
	// Get memories from last 7 days with highest importance
	var memories []*LayeredMemory
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND source = ? AND source_id = ? AND layer IN ? AND created_at > ?",
			userID, source, sourceID, []LayerType{LayerTopOfMind, LayerRecentContext}, time.Now().AddDate(0, 0, -7)).
		Order("importance DESC, access_count DESC").
		Limit(limit).
		Find(&memories).Error

	return memories, err
}

// getRelevantMemories searches memories with relevance to query
func (s *LayeredMemoryService) getRelevantMemories(ctx context.Context, userID, source, sourceID string, layer LayerType, query string, limit int) ([]*LayeredMemory, error) {
	// Simple relevance: search in content
	// In production, this could use vector similarity
	var memories []*LayeredMemory
	dbQuery := s.db.WithContext(ctx).
		Where("user_id = ? AND source = ? AND source_id = ? AND layer = ?",
			userID, source, sourceID, layer)

	if query != "" {
		searchPattern := "%" + query + "%"
		dbQuery = dbQuery.Where("content ILIKE ? OR key ILIKE ?", searchPattern, searchPattern)
	}

	err := dbQuery.Order("importance DESC, last_accessed DESC").
		Limit(limit).
		Find(&memories).Error

	return memories, err
}

// autoManageLayer manages layer size limits and promotions
func (s *LayeredMemoryService) autoManageLayer(ctx context.Context, userID, source, sourceID string, layer LayerType) {
	// Layer-specific size limits
	limits := map[LayerType]int{
		LayerWorkContext:     50,
		LayerTopOfMind:       10,
		LayerRecentContext:   100,
		LayerLongTermContext: 50,
		LayerBackground:      20,
		LayerFacts:           10,
	}

	limit := limits[layer]
	if limit == 0 {
		return
	}

	// Count memories in layer
	var count int64
	s.db.WithContext(ctx).Model(&LayeredMemory{}).
		Where("user_id = ? AND source = ? AND source_id = ? AND layer = ?",
			userID, source, sourceID, layer).
		Count(&count)

	// If exceeded limit, summarize or delete oldest
	if int(count) > limit {
		s.summarizeOldestMemories(ctx, userID, source, sourceID, layer, int(count)-limit)
	}
}

// summarizeOldestMemories summarizes and moves old memories to next layer
func (s *LayeredMemoryService) summarizeOldestMemories(ctx context.Context, userID, source, sourceID string, layer LayerType, count int) {
	// Get oldest memories
	var oldMemories []*LayeredMemory
	s.db.WithContext(ctx).
		Where("user_id = ? AND source = ? AND source_id = ? AND layer = ?",
			userID, source, sourceID, layer).
		Order("last_accessed ASC").
		Limit(count).
		Find(&oldMemories)

	// For RecentContext, summarize and move to LongTermContext
	if layer == LayerRecentContext {
		// Mark for summarization (in production, use LLM)
		for _, mem := range oldMemories {
			mem.Layer = LayerLongTermContext
			mem.Importance = max(mem.Importance-1, 1) // Decrease importance
			s.db.WithContext(ctx).Save(mem)
		}
	} else {
		// Delete old memories
		for _, mem := range oldMemories {
			s.db.WithContext(ctx).Delete(mem)
		}
	}
}

// Importance constants for memory ranking
const (
	ImportanceCritical = 10 // Critical decisions, facts
	ImportanceHigh     = 8  // Important preferences, skills
	ImportanceMedium   = 5  // Regular context
	ImportanceLow      = 3  // Background info
	ImportanceMinimal  = 1  // Temporary data
)

// Helper functions
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func joinStrings(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}

// StoreSimple provides a simple interface for storing memories
func (s *LayeredMemoryService) StoreSimple(ctx context.Context, userID, source, sourceID string, layer LayerType, memType string, key, content string, importance int) (*LayeredMemory, error) {
	mem := &LayeredMemory{
		UserID:     userID,
		Source:     source,
		SourceID:   sourceID,
		Layer:      layer,
		Type:       memType,
		Key:        key,
		Content:    content,
		Importance: importance,
		AccessCount: 1,
	}
	return s.Store(ctx, mem)
}

// UpdateImportance updates memory importance based on access patterns
func (s *LayeredMemoryService) UpdateImportance(ctx context.Context, memoryID string, delta int) error {
	return s.db.WithContext(ctx).Model(&LayeredMemory{}).
		Where("id = ?", memoryID).
		UpdateColumn("importance", gorm.Expr("importance + ?", delta)).Error
}

// PromoteToTopOfMind promotes a memory to TopOfMind layer
func (s *LayeredMemoryService) PromoteToTopOfMind(ctx context.Context, memoryID string) error {
	return s.db.WithContext(ctx).Model(&LayeredMemory{}).
		Where("id = ?", memoryID).
		Updates(map[string]interface{}{
			"layer":       LayerTopOfMind,
			"importance":  ImportanceHigh,
			"updated_at":  time.Now(),
		}).Error
}

// JSON marshaling helpers
func (mc *MemoryContext) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"user_id":         mc.UserID,
		"source":          mc.Source,
		"source_id":       mc.SourceID,
		"query":           mc.Query,
		"retrieved_at":    mc.RetrievedAt,
		"work_context":    mc.WorkContext,
		"top_of_mind":     mc.TopOfMind,
		"recent_context":  mc.RecentContext,
		"long_term_context": mc.LongTermContext,
		"background":      mc.Background,
		"facts":           mc.Facts,
	})
}

// DeleteExpired deletes all expired memories
func (s *LayeredMemoryService) DeleteExpired(ctx context.Context) error {
	return s.db.Where("expires_at IS NOT NULL AND expires_at < ?", time.Now()).Delete(&LayeredMemory{}).Error
}
