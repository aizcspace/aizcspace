// Package middleware provides DeerFlow-inspired middleware chain for agent execution
package middleware

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/agent/config"
	"gaas-platform/backend/internal/openclaw/memory"
)

// Middleware represents a middleware function in the chain
type Middleware func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error)

// MiddlewareFunc is the function type for calling the next middleware
type MiddlewareFunc func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext) (map[string]interface{}, error)

// AgentContext holds the context for agent execution
type AgentContext struct {
	Config        *config.AgentConfig
	UserID        string
	WorkspaceID   string
	SessionID     string
	MemoryContext *memory.MemoryContext
	Metadata      map[string]interface{}
	StartTime     time.Time
}

// Chain represents a middleware chain
type Chain struct {
	middlewares []Middleware
}

// NewChain creates a new middleware chain
func NewChain(middlewares ...Middleware) *Chain {
	return &Chain{middlewares: middlewares}
}

// Execute executes the middleware chain
func (c *Chain) Execute(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, final MiddlewareFunc) (map[string]interface{}, error) {
	// Build the chain in reverse order
	next := final
	for i := len(c.middlewares) - 1; i >= 0; i-- {
		mw := c.middlewares[i]
		next = func(current Middleware, nextFunc MiddlewareFunc) MiddlewareFunc {
			return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext) (map[string]interface{}, error) {
				return current(ctx, input, agentCtx, nextFunc)
			}
		}(mw, next)
	}
	return next(ctx, input, agentCtx)
}

// DefaultChain returns the default middleware chain for agent execution
func DefaultChain(memoryService *memory.LayeredMemoryService, updater *memory.MemoryUpdater) *Chain {
	return NewChain(
		MemoryMiddleware(memoryService),           // Load memory context
		SummarizationMiddleware(memoryService),    // Summarize long inputs
		TodoMiddleware(),                          // Extract and track todos
		SkillLoadingMiddleware(),                  // Load relevant skills
		ExecutionMiddleware(),                     // Execute agent
		ResponseProcessingMiddleware(updater),     // Process and store response
	)
}

// MemoryMiddleware loads memory context before agent execution
func MemoryMiddleware(memoryService *memory.LayeredMemoryService) Middleware {
	return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error) {
		// Get query from input
		query := ""
		if q, ok := input["query"].(string); ok {
			query = q
		} else if msg, ok := input["message"].(string); ok {
			query = msg
		}

		// Load memory context
		memCtx, err := memoryService.GetMemoryContext(
			ctx,
			agentCtx.UserID,
			agentCtx.Config.Memory.Source,
			agentCtx.Config.Memory.SourceID,
			query,
		)
		if err != nil {
			// Log error but continue - memory loading is best-effort
			fmt.Printf("Failed to load memory context: %v\n", err)
		} else {
			agentCtx.MemoryContext = memCtx
			input["memory_context"] = memCtx.ToPromptFormat()
		}

		return next(ctx, input, agentCtx)
	}
}

// SummarizationMiddleware summarizes long inputs for better context
func SummarizationMiddleware(memoryService *memory.LayeredMemoryService) Middleware {
	return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error) {
		// Check if input is too long
		userMessage := ""
		if msg, ok := input["message"].(string); ok {
			userMessage = msg
		}

		// If message is very long, summarize it
		if len(userMessage) > 2000 {
			// In production, use LLM to summarize
			// For now, truncate with note
			input["message_summary"] = userMessage[:2000] + "... [truncated]"
			input["full_message"] = userMessage
		}

		return next(ctx, input, agentCtx)
	}
}

// TodoMiddleware extracts and tracks todos from user input
func TodoMiddleware() Middleware {
	return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error) {
		// Extract potential todos from input
		// In production, use LLM or pattern matching

		message := ""
		if msg, ok := input["message"].(string); ok {
			message = msg
		}

		// Simple pattern matching for todos
		todos := extractTodos(message)
		if len(todos) > 0 {
			input["extracted_todos"] = todos
			agentCtx.Metadata["todos"] = todos
		}

		return next(ctx, input, agentCtx)
	}
}

// extractTodos extracts todo items from message
func extractTodos(message string) []string {
	// Simple extraction - in production use LLM
	var todos []string
	patterns := []string{"todo:", "TODO:", "to do:", "任务:", "待办:"}

	for _, pattern := range patterns {
		if idx := findStringIndex(message, pattern); idx >= 0 {
			// Extract line containing pattern
			start := idx
			end := idx + len(pattern)
			for end < len(message) && message[end] != '\n' {
				end++
			}
			todos = append(todos, message[start:end])
		}
	}

	return todos
}

func findStringIndex(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// SkillLoadingMiddleware loads relevant skills based on context
func SkillLoadingMiddleware() Middleware {
	return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error) {
		// Load skills from agent config
		if agentCtx.Config != nil && len(agentCtx.Config.Skills) > 0 {
			skills := make([]map[string]interface{}, 0, len(agentCtx.Config.Skills))
			for _, skill := range agentCtx.Config.Skills {
				if skill.Enabled {
					skills = append(skills, map[string]interface{}{
						"id":       skill.SkillID,
						"name":     skill.Name,
						"priority": skill.Priority,
					})
				}
			}
			input["available_skills"] = skills
		}

		return next(ctx, input, agentCtx)
	}
}

// ExecutionMiddleware executes the actual agent
func ExecutionMiddleware() Middleware {
	return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error) {
		// This is typically where the LLM call would happen
		// For now, just pass through
		return next(ctx, input, agentCtx)
	}
}

// ResponseProcessingMiddleware processes agent response and updates memory
func ResponseProcessingMiddleware(updater *memory.MemoryUpdater) Middleware {
	return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error) {
		// Execute the chain
		output, err := next(ctx, input, agentCtx)
		if err != nil {
			return output, err
		}

		// Update memory with this interaction
		if updater != nil {
			interaction := &memory.Interaction{
				ID:            generateInteractionID(),
				Timestamp:     time.Now(),
				UserMessage:   getString(input, "message"),
				AgentResponse: getString(output, "response"),
				Action:        getString(input, "action"),
				Outcome:       getString(output, "outcome"),
				Context:       memory.JSONB(agentCtx.Metadata),
			}

			// Run memory update asynchronously
			go func() {
				updateCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()

				if err := updater.UpdateMemory(
					updateCtx,
					agentCtx.UserID,
					agentCtx.Config.Memory.Source,
					agentCtx.Config.Memory.SourceID,
					interaction,
				); err != nil {
					fmt.Printf("Failed to update memory: %v\n", err)
				}
			}()
		}

		return output, nil
	}
}

// Helper functions
func generateInteractionID() string {
	return fmt.Sprintf("int_%d", time.Now().UnixNano())
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// Compose composes multiple middlewares into a single middleware
func Compose(middlewares ...Middleware) Middleware {
	return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error) {
		// Build chain
		chain := NewChain(middlewares...)
		return chain.Execute(ctx, input, agentCtx, next)
	}
}

// ConditionalMiddleware wraps a middleware to conditionally execute
func ConditionalMiddleware(condition func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext) bool, middleware Middleware) Middleware {
	return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error) {
		if condition(ctx, input, agentCtx) {
			return middleware(ctx, input, agentCtx, next)
		}
		return next(ctx, input, agentCtx)
	}
}

// LoggingMiddleware logs request/response
func LoggingMiddleware() Middleware {
	return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error) {
		start := time.Now()
		fmt.Printf("[Agent:%s] Request started at %v\n", agentCtx.Config.Name, start)

		output, err := next(ctx, input, agentCtx)

		duration := time.Since(start)
		if err != nil {
			fmt.Printf("[Agent:%s] Request failed after %v: %v\n", agentCtx.Config.Name, duration, err)
		} else {
			fmt.Printf("[Agent:%s] Request completed in %v\n", agentCtx.Config.Name, duration)
		}

		return output, err
	}
}

// MetricsMiddleware tracks execution metrics
func MetricsMiddleware() Middleware {
	return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error) {
		start := time.Now()

		output, err := next(ctx, input, agentCtx)

		// Store metrics in agent context
		agentCtx.Metadata["execution_duration_ms"] = time.Since(start).Milliseconds()
		agentCtx.Metadata["execution_timestamp"] = start

		return output, err
	}
}

// ValidationMiddleware validates input before processing
func ValidationMiddleware(requiredFields []string) Middleware {
	return func(ctx context.Context, input map[string]interface{}, agentCtx *AgentContext, next MiddlewareFunc) (map[string]interface{}, error) {
		for _, field := range requiredFields {
			if _, ok := input[field]; !ok {
				return nil, fmt.Errorf("required field missing: %s", field)
			}
		}
		return next(ctx, input, agentCtx)
	}
}
