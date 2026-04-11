// Package ai provides AI-powered workflow generation capabilities
package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// Generator generates workflows using AI
type Generator struct {
	client LLMClient
	logger *slog.Logger
}

// LLMClient interface for LLM interactions
type LLMClient interface {
	Generate(ctx context.Context, prompt string, options *GenerateOptions) (*GenerateResponse, error)
}

// GenerateOptions represents generation options
type GenerateOptions struct {
	Model        string
	Temperature  float64
	MaxTokens    int
	SystemPrompt string
}

// GenerateResponse represents LLM generation response
type GenerateResponse struct {
	Content string
	Usage   TokenUsage
}

// TokenUsage represents token usage
type TokenUsage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// NewGenerator creates a new workflow generator
func NewGenerator(client LLMClient, logger *slog.Logger) *Generator {
	if logger == nil {
		logger = slog.Default()
	}
	return &Generator{
		client: client,
		logger: logger,
	}
}

// GenerateFromPrompt generates a workflow from a natural language prompt
func (g *Generator) GenerateFromPrompt(ctx context.Context, prompt string) (*models.Workflow, error) {
	g.logger.Info("Generating workflow from prompt", "prompt", prompt)

	// Build generation prompt
	generationPrompt := g.buildGenerationPrompt(prompt)

	// Call LLM
	resp, err := g.client.Generate(ctx, generationPrompt, &GenerateOptions{
		Temperature:  0.7,
		MaxTokens:    4000,
		SystemPrompt: WorkflowGenerationSystemPrompt,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate workflow: %w", err)
	}

	// Parse response
	workflow, err := g.parseWorkflowResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse workflow: %w", err)
	}

	// Set metadata
	workflow.Name = g.generateName(prompt)
	workflow.Description = prompt
	workflow.CreatedAt = time.Now()
	workflow.UpdatedAt = time.Now()

	// Validate
	if err := workflow.Validate(); err != nil {
		return nil, fmt.Errorf("generated workflow is invalid: %w", err)
	}

	g.logger.Info("Successfully generated workflow", "name", workflow.Name)
	return workflow, nil
}

// GenerateFromTemplate generates a workflow from a template
func (g *Generator) GenerateFromTemplate(ctx context.Context, template *WorkflowTemplate, params map[string]interface{}) (*models.Workflow, error) {
	g.logger.Info("Generating workflow from template", "template", template.Name)

	// Create workflow from template
	workflow := models.NewWorkflow(template.Name, template.Description)
	workflow.Nodes = template.Nodes
	workflow.Edges = template.Edges
	workflow.Variables = template.Variables
	workflow.Settings = template.Settings

	// Apply parameters
	if err := g.applyParameters(workflow, params); err != nil {
		return nil, fmt.Errorf("failed to apply parameters: %w", err)
	}

	return workflow, nil
}

// OptimizeWorkflow optimizes an existing workflow
func (g *Generator) OptimizeWorkflow(ctx context.Context, workflow *models.Workflow, goals []string) (*models.Workflow, error) {
	g.logger.Info("Optimizing workflow", "workflow_id", workflow.ID)

	// Serialize workflow
	workflowJSON, err := json.Marshal(workflow)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal workflow: %w", err)
	}

	// Build optimization prompt
	prompt := fmt.Sprintf(WorkflowOptimizationPrompt,
		string(workflowJSON),
		strings.Join(goals, "\n"),
	)

	// Call LLM
	resp, err := g.client.Generate(ctx, prompt, &GenerateOptions{
		Temperature:  0.5,
		MaxTokens:    4000,
		SystemPrompt: WorkflowOptimizationSystemPrompt,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to optimize workflow: %w", err)
	}

	// Parse response
	optimized, err := g.parseWorkflowResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse optimized workflow: %w", err)
	}

	// Preserve metadata
	optimized.ID = workflow.ID
	optimized.Name = workflow.Name
	optimized.Version = workflow.Version + 1
	optimized.CreatedBy = workflow.CreatedBy

	return optimized, nil
}

// AnalyzeWorkflow analyzes a workflow and provides recommendations
func (g *Generator) AnalyzeWorkflow(ctx context.Context, workflow *models.Workflow) (*WorkflowAnalysis, error) {
	g.logger.Info("Analyzing workflow", "workflow_id", workflow.ID)

	// Serialize workflow
	workflowJSON, err := json.Marshal(workflow)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal workflow: %w", err)
	}

	// Build analysis prompt
	prompt := fmt.Sprintf(WorkflowAnalysisPrompt, string(workflowJSON))

	// Call LLM
	resp, err := g.client.Generate(ctx, prompt, &GenerateOptions{
		Temperature:  0.3,
		MaxTokens:    2000,
		SystemPrompt: WorkflowAnalysisSystemPrompt,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to analyze workflow: %w", err)
	}

	// Parse analysis
	analysis, err := g.parseAnalysisResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse analysis: %w", err)
	}

	return analysis, nil
}

// SuggestNodes suggests nodes based on workflow context
func (g *Generator) SuggestNodes(ctx context.Context, currentWorkflow *models.Workflow, targetGoal string) ([]NodeSuggestion, error) {
	g.logger.Info("Suggesting nodes", "goal", targetGoal)

	// Serialize current workflow
	var workflowJSON string
	if currentWorkflow != nil {
		data, err := json.Marshal(currentWorkflow)
		if err != nil {
			return nil, err
		}
		workflowJSON = string(data)
	}

	// Build suggestion prompt
	prompt := fmt.Sprintf(NodeSuggestionPrompt, workflowJSON, targetGoal)

	// Call LLM
	resp, err := g.client.Generate(ctx, prompt, &GenerateOptions{
		Temperature:  0.7,
		MaxTokens:    2000,
		SystemPrompt: NodeSuggestionSystemPrompt,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to suggest nodes: %w", err)
	}

	// Parse suggestions
	suggestions, err := g.parseNodeSuggestions(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse suggestions: %w", err)
	}

	return suggestions, nil
}

// buildGenerationPrompt builds the prompt for workflow generation
func (g *Generator) buildGenerationPrompt(userPrompt string) string {
	return fmt.Sprintf(WorkflowGenerationPrompt, userPrompt)
}

// parseWorkflowResponse parses LLM response into a workflow
func (g *Generator) parseWorkflowResponse(content string) (*models.Workflow, error) {
	// Extract JSON from response (handle markdown code blocks)
	jsonStr := g.extractJSON(content)

	var workflow models.Workflow
	if err := json.Unmarshal([]byte(jsonStr), &workflow); err != nil {
		return nil, fmt.Errorf("failed to unmarshal workflow: %w", err)
	}

	return &workflow, nil
}

// parseAnalysisResponse parses LLM response into workflow analysis
func (g *Generator) parseAnalysisResponse(content string) (*WorkflowAnalysis, error) {
	jsonStr := g.extractJSON(content)

	var analysis WorkflowAnalysis
	if err := json.Unmarshal([]byte(jsonStr), &analysis); err != nil {
		return nil, err
	}

	return &analysis, nil
}

// parseNodeSuggestions parses LLM response into node suggestions
func (g *Generator) parseNodeSuggestions(content string) ([]NodeSuggestion, error) {
	jsonStr := g.extractJSON(content)

	var suggestions []NodeSuggestion
	if err := json.Unmarshal([]byte(jsonStr), &suggestions); err != nil {
		return nil, err
	}

	return suggestions, nil
}

// extractJSON extracts JSON from markdown code blocks or raw string
func (g *Generator) extractJSON(content string) string {
	// Try to extract from markdown code block
	if strings.Contains(content, "```json") {
		parts := strings.Split(content, "```json")
		if len(parts) > 1 {
			endParts := strings.Split(parts[1], "```")
			if len(endParts) > 0 {
				return strings.TrimSpace(endParts[0])
			}
		}
	}

	// Try generic code block
	if strings.Contains(content, "```") {
		parts := strings.Split(content, "```")
		if len(parts) > 1 {
			return strings.TrimSpace(parts[1])
		}
	}

	return strings.TrimSpace(content)
}

// generateName generates a name from the prompt
func (g *Generator) generateName(prompt string) string {
	// Truncate and clean prompt for name
	name := prompt
	if len(name) > 50 {
		name = name[:50]
	}
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, "\n", " ")
	return name
}

// applyParameters applies parameters to a workflow
func (g *Generator) applyParameters(workflow *models.Workflow, params map[string]interface{}) error {
	// Apply to node configs
	for i := range workflow.Nodes {
		for key, value := range params {
			if workflow.Nodes[i].Config == nil {
				workflow.Nodes[i].Config = make(map[string]interface{})
			}
			// Only set if the key exists in config
			if _, exists := workflow.Nodes[i].Config[key]; exists {
				workflow.Nodes[i].Config[key] = value
			}
		}
	}
	return nil
}

// WorkflowAnalysis represents workflow analysis results
type WorkflowAnalysis struct {
	Score       float64         `json:"score"`
	Issues      []WorkflowIssue `json:"issues"`
	Suggestions []string        `json:"suggestions"`
	Metrics     WorkflowMetrics `json:"metrics"`
}

// WorkflowIssue represents a workflow issue
type WorkflowIssue struct {
	Severity       string `json:"severity"`
	NodeID         string `json:"node_id,omitempty"`
	Description    string `json:"description"`
	Recommendation string `json:"recommendation"`
}

// WorkflowMetrics represents workflow metrics
type WorkflowMetrics struct {
	NodeCount       int `json:"node_count"`
	ComplexityScore int `json:"complexity_score"`
	EstimatedTime   int `json:"estimated_time_seconds"`
}

// NodeSuggestion represents a suggested node
type NodeSuggestion struct {
	Type        string                 `json:"type"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Reason      string                 `json:"reason"`
	Config      map[string]interface{} `json:"config,omitempty"`
}

// WorkflowTemplate represents a workflow template
type WorkflowTemplate struct {
	Name        string                     `json:"name"`
	Description string                     `json:"description"`
	Category    string                     `json:"category"`
	Nodes       []models.Node              `json:"nodes"`
	Edges       []models.Edge              `json:"edges"`
	Variables   map[string]models.Variable `json:"variables"`
	Settings    models.WorkflowSettings    `json:"settings"`
}
