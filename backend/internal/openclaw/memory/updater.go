// Package memory provides DeerFlow-inspired memory updater service
// Automatically maintains and updates memory layers using LLM
package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// MemoryUpdater automatically manages memory layers using LLM
// This implements DeerFlow's automatic memory summarization
type MemoryUpdater struct {
	memoryService *LayeredMemoryService
	llmClient     LLMClient
	db            *gorm.DB
}

// LLMClient interface for LLM interactions
type LLMClient interface {
	Complete(ctx context.Context, prompt string, options ...CompletionOption) (string, error)
}

// CompletionOption represents LLM completion options
type CompletionOption func(*CompletionRequest)

// CompletionRequest represents an LLM completion request
type CompletionRequest struct {
	Model       string  `json:"model"`
	MaxTokens   int     `json:"max_tokens"`
	Temperature float64 `json:"temperature"`
}

// NewMemoryUpdater creates a new memory updater
func NewMemoryUpdater(db *gorm.DB, llmClient LLMClient) *MemoryUpdater {
	return &MemoryUpdater{
		memoryService: NewLayeredMemoryService(db),
		llmClient:     llmClient,
		db:            db,
	}
}

// UpdateMemory processes an interaction and updates memory layers
// This is called after each agent interaction to maintain memory
func (mu *MemoryUpdater) UpdateMemory(ctx context.Context, userID, source, sourceID string, interaction *Interaction) error {
	// 1. Store the interaction in WorkContext
	if err := mu.storeInteraction(ctx, userID, source, sourceID, interaction); err != nil {
		return fmt.Errorf("failed to store interaction: %w", err)
	}

	// 2. Extract important memories using LLM
	importantMems, err := mu.extractImportantMemories(ctx, userID, source, sourceID, interaction)
	if err != nil {
		// Log error but continue - memory extraction is best-effort
		fmt.Printf("Failed to extract memories: %v\n", err)
	}

	// 3. Store extracted memories in appropriate layers
	for _, mem := range importantMems {
		mem.UserID = userID
		mem.Source = source
		mem.SourceID = sourceID
		if _, err := mu.memoryService.Store(ctx, mem); err != nil {
			fmt.Printf("Failed to store extracted memory: %v\n", err)
		}
	}

	// 4. Check if summarization is needed
	if mu.shouldSummarize(ctx, userID, source, sourceID) {
		if err := mu.summarizeMemories(ctx, userID, source, sourceID); err != nil {
			fmt.Printf("Failed to summarize memories: %v\n", err)
		}
	}

	return nil
}

// Interaction represents a user-agent interaction
type Interaction struct {
	ID          string    `json:"id"`
	Timestamp   time.Time `json:"timestamp"`
	UserMessage string    `json:"user_message"`
	AgentResponse string  `json:"agent_response"`
	Action      string    `json:"action,omitempty"`      // e.g., "code_edit", "file_read", "search"
	Outcome     string    `json:"outcome,omitempty"`     // e.g., "success", "error", "cancelled"
	Context     JSONB     `json:"context,omitempty"`     // Additional context (files, tools used, etc.)
}

// storeInteraction stores the raw interaction in WorkContext
func (mu *MemoryUpdater) storeInteraction(ctx context.Context, userID, source, sourceID string, interaction *Interaction) error {
	content, _ := json.Marshal(interaction)
	mem := &LayeredMemory{
		UserID:     userID,
		Source:     source,
		SourceID:   sourceID,
		Layer:      LayerWorkContext,
		Type:       string(MemoryTypeConversation),
		Key:        fmt.Sprintf("interaction_%s", interaction.ID),
		Content:    string(content),
		Importance: ImportanceMedium,
		Metadata: JSONB{
			"interaction_id": interaction.ID,
			"timestamp":      interaction.Timestamp,
			"action":         interaction.Action,
			"outcome":        interaction.Outcome,
		},
	}
	_, err := mu.memoryService.Store(ctx, mem)
	return err
}

// ExtractedMemory represents a memory extracted from interaction
type ExtractedMemory struct {
	Layer       LayerType `json:"layer"`
	Type        string    `json:"type"`
	Key         string    `json:"key"`
	Content     string    `json:"content"`
	Importance  int       `json:"importance"`
	Reason      string    `json:"reason"`      // Why this memory is important
}

// extractImportantMemories uses LLM to extract important information
func (mu *MemoryUpdater) extractImportantMemories(ctx context.Context, userID, source, sourceID string, interaction *Interaction) ([]*LayeredMemory, error) {
	if mu.llmClient == nil {
		return nil, nil
	}

	// Build prompt for memory extraction
	prompt := mu.buildExtractionPrompt(interaction)

	// Call LLM
	response, err := mu.llmClient.Complete(ctx, prompt,
		func(req *CompletionRequest) {
			req.MaxTokens = 2000
			req.Temperature = 0.3
		},
	)
	if err != nil {
		return nil, err
	}

	// Parse extracted memories
	var extracted []*ExtractedMemory
	if err := json.Unmarshal([]byte(response), &extracted); err != nil {
		// Try to extract from markdown code block
		extracted = mu.parseMemoriesFromText(response)
	}

	// Convert to LayeredMemory
	var memories []*LayeredMemory
	for _, ext := range extracted {
		mem := &LayeredMemory{
			UserID:     userID,
			Source:     source,
			SourceID:   sourceID,
			Layer:      ext.Layer,
			Type:       ext.Type,
			Key:        ext.Key,
			Content:    ext.Content,
			Importance: ext.Importance,
			Metadata: JSONB{
				"extracted_from": interaction.ID,
				"extraction_reason": ext.Reason,
				"extraction_time": time.Now(),
			},
		}
		memories = append(memories, mem)
	}

	return memories, nil
}

// buildExtractionPrompt builds the LLM prompt for memory extraction
func (mu *MemoryUpdater) buildExtractionPrompt(interaction *Interaction) string {
	return fmt.Sprintf(`Analyze the following user-agent interaction and extract important memories that should be preserved.

INTERACTION:
User: %s
Agent: %s
Action: %s
Outcome: %s

Extract memories in the following JSON format:
[
  {
    "layer": "top_of_mind|recent_context|background|facts",
    "type": "conversation|decision|preference|skill|fact",
    "key": "short-unique-key",
    "content": "The memory content",
    "importance": 1-10,
    "reason": "Why this memory is important"
  }
]

Guidelines:
- Layer "facts": Immutable truths about the user (name, preferences, skills)
- Layer "background": User preferences and settings
- Layer "top_of_mind": Very recent important information (last few interactions)
- Layer "recent_context": Important context from current conversation
- Importance 8-10: Critical decisions, user preferences, errors
- Importance 5-7: Useful context, partial solutions
- Importance 1-4: General information

Only extract memories that provide lasting value. Do not extract transient information.
`, interaction.UserMessage, interaction.AgentResponse, interaction.Action, interaction.Outcome)
}

// parseMemoriesFromText attempts to parse memories from free text
func (mu *MemoryUpdater) parseMemoriesFromText(text string) []*ExtractedMemory {
	// Simple heuristic parsing - in production, use more sophisticated parsing
	// This is a fallback when JSON parsing fails
	return nil
}

// shouldSummarize determines if memory summarization is needed
func (mu *MemoryUpdater) shouldSummarize(ctx context.Context, userID, source, sourceID string) bool {
	// Check RecentContext count
	var count int64
	mu.db.WithContext(ctx).Model(&LayeredMemory{}).
		Where("user_id = ? AND source = ? AND source_id = ? AND layer = ?",
			userID, source, sourceID, LayerRecentContext).
		Count(&count)

	// Summarize when exceeding threshold
	return count > 80 // Trigger at 80, limit is 100
}

// summarizeMemories summarizes old RecentContext memories into LongTermContext
func (mu *MemoryUpdater) summarizeMemories(ctx context.Context, userID, source, sourceID string) error {
	// Get oldest RecentContext memories
	var oldMemories []*LayeredMemory
	mu.db.WithContext(ctx).
		Where("user_id = ? AND source = ? AND source_id = ? AND layer = ?",
			userID, source, sourceID, LayerRecentContext).
		Order("last_accessed ASC").
		Limit(30).
		Find(&oldMemories)

	if len(oldMemories) < 10 {
		return nil // Not enough to summarize
	}

	// Build summarization prompt
	prompt := mu.buildSummarizationPrompt(oldMemories)

	// Call LLM for summarization
	summary, err := mu.llmClient.Complete(ctx, prompt,
		func(req *CompletionRequest) {
			req.MaxTokens = 1500
			req.Temperature = 0.5
		},
	)
	if err != nil {
		return err
	}

	// Create summarized memory in LongTermContext
	summaryMem := &LayeredMemory{
		UserID:     userID,
		Source:     source,
		SourceID:   sourceID,
		Layer:      LayerLongTermContext,
		Type:       string(MemoryTypeContext),
		Key:        fmt.Sprintf("summary_%d", time.Now().Unix()),
		Content:    summary,
		Importance: ImportanceMedium,
		Metadata: JSONB{
			"summarized_from": len(oldMemories),
			"summary_date":    time.Now(),
			"original_layer":  string(LayerRecentContext),
		},
	}

	if _, err := mu.memoryService.Store(ctx, summaryMem); err != nil {
		return err
	}

	// Mark original memories as summarized (or delete them)
	for _, mem := range oldMemories {
		// Option 1: Delete
		mu.db.WithContext(ctx).Delete(mem)

		// Option 2: Mark as summarized
		// mem.Metadata["summarized"] = true
		// mu.db.WithContext(ctx).Save(mem)
	}

	return nil
}

// buildSummarizationPrompt builds the LLM prompt for memory summarization
func (mu *MemoryUpdater) buildSummarizationPrompt(memories []*LayeredMemory) string {
	content := "Summarize the following memories into a concise summary:\n\n"
	for _, mem := range memories {
		content += fmt.Sprintf("- [%s] %s\n", mem.Type, mem.Content)
	}
	content += "\nProvide a summary that captures:\n"
	content += "1. Key decisions made\n"
	content += "2. Important preferences revealed\n"
	content += "3. Patterns or recurring themes\n"
	content += "4. Outstanding issues or todos\n"
	return content
}

// PromoteMemory promotes important memories to higher layers
func (mu *MemoryUpdater) PromoteMemory(ctx context.Context, memoryID string, targetLayer LayerType) error {
	var mem LayeredMemory
	if err := mu.db.WithContext(ctx).First(&mem, "id = ?", memoryID).Error; err != nil {
		return err
	}

	mem.Layer = targetLayer
	mem.Importance = min(mem.Importance+2, 10) // Boost importance
	mem.UpdatedAt = time.Now()

	return mu.db.WithContext(ctx).Save(&mem).Error
}

// AutoUpdate runs automatic memory maintenance tasks
func (mu *MemoryUpdater) AutoUpdate(ctx context.Context) error {
	// 1. Clean up expired memories
	if err := mu.memoryService.DeleteExpired(ctx); err != nil {
		return fmt.Errorf("failed to delete expired memories: %w", err)
	}

	// 2. Update importance based on access patterns
	if err := mu.updateImportanceFromAccess(ctx); err != nil {
		return fmt.Errorf("failed to update importance: %w", err)
	}

	// 3. Promote frequently accessed memories
	if err := mu.promoteFrequentMemories(ctx); err != nil {
		return fmt.Errorf("failed to promote memories: %w", err)
	}

	return nil
}

// updateImportanceFromAccess updates memory importance based on access frequency
func (mu *MemoryUpdater) updateImportanceFromAccess(ctx context.Context) error {
	// Decay importance for rarely accessed memories
	return mu.db.WithContext(ctx).Model(&LayeredMemory{}).
		Where("last_accessed < ?", time.Now().AddDate(0, -1, 0)).
		UpdateColumn("importance", gorm.Expr("GREATEST(importance - 1, 1)")).Error
}

// promoteFrequentMemories promotes frequently accessed memories to TopOfMind
func (mu *MemoryUpdater) promoteFrequentMemories(ctx context.Context) error {
	// Find memories with high access count in recent days
	var highAccessMemories []*LayeredMemory
	mu.db.WithContext(ctx).
		Where("access_count > ? AND layer = ? AND last_accessed > ?",
			5, LayerRecentContext, time.Now().AddDate(0, 0, -7)).
		Find(&highAccessMemories)

	for _, mem := range highAccessMemories {
		mu.PromoteMemory(ctx, mem.ID, LayerTopOfMind)
	}

	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// SimpleLLMClient is a simple implementation of LLMClient for testing
type SimpleLLMClient struct{}

// Complete implements LLMClient
func (c *SimpleLLMClient) Complete(ctx context.Context, prompt string, options ...CompletionOption) (string, error) {
	// Placeholder implementation - return empty JSON array
	return "[]", nil
}

// SetLLMClient sets the LLM client for memory extraction
func (mu *MemoryUpdater) SetLLMClient(client LLMClient) {
	mu.llmClient = client
}
