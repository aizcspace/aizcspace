// Package generation provides answer generation with RAG
package generation

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// LLMProvider defines the interface for LLM providers
type LLMProvider interface {
	Complete(ctx context.Context, messages []Message, config *GenerationConfig) (*CompletionResponse, error)
	CompleteStream(ctx context.Context, messages []Message, config *GenerationConfig) (<-chan StreamChunk, error)
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// GenerationConfig contains generation parameters
type GenerationConfig struct {
	Model       string  `json:"model"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens"`
	TopP        float64 `json:"top_p"`
	Stream      bool    `json:"stream"`
}

// DefaultGenerationConfig returns default generation configuration
func DefaultGenerationConfig() *GenerationConfig {
	return &GenerationConfig{
		Model:       "gpt-4",
		Temperature: 0.7,
		MaxTokens:   1000,
		TopP:        1.0,
		Stream:      false,
	}
}

// CompletionResponse represents a completion response
type CompletionResponse struct {
	Content          string `json:"content"`
	PromptTokens     int    `json:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens"`
	TotalTokens      int    `json:"total_tokens"`
}

// StreamChunk represents a chunk of streaming response
type StreamChunk struct {
	Content string `json:"content"`
	Done    bool   `json:"done"`
	Error   error  `json:"error,omitempty"`
}

// Source represents a source document for citation
type Source struct {
	ChunkID       string  `json:"chunk_id"`
	DocumentID    string  `json:"document_id"`
	DocumentTitle string  `json:"document_title"`
	Content       string  `json:"content"`
	Score         float64 `json:"score"`
}

// GenerateRequest represents a generation request
type GenerateRequest struct {
	Query           string            `json:"query"`
	Sources         []*Source         `json:"sources"`
	SystemPrompt    string            `json:"system_prompt,omitempty"`
	ConversationHistory []Message     `json:"conversation_history,omitempty"`
	Config          *GenerationConfig `json:"config,omitempty"`
}

// GenerateResponse represents a generation response
type GenerateResponse struct {
	Answer          string        `json:"answer"`
	Sources         []*Source     `json:"sources"`
	PromptTokens    int           `json:"prompt_tokens"`
	CompletionTokens int          `json:"completion_tokens"`
	TotalTokens     int           `json:"total_tokens"`
	LatencyMs       int64         `json:"latency_ms"`
}

// RAGGenerator generates answers using retrieved context
type RAGGenerator struct {
	llmProvider LLMProvider
}

// NewRAGGenerator creates a new RAG generator
func NewRAGGenerator(llmProvider LLMProvider) *RAGGenerator {
	return &RAGGenerator{
		llmProvider: llmProvider,
	}
}

// Generate generates an answer using retrieved sources
func (g *RAGGenerator) Generate(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error) {
	start := time.Now()

	if req.Config == nil {
		req.Config = DefaultGenerationConfig()
	}

	// Build context from sources
	context := g.buildContext(req.Sources)

	// Build system prompt
	systemPrompt := g.buildSystemPrompt(req.SystemPrompt)

	// Build user prompt with context
	userPrompt := g.buildUserPrompt(req.Query, context)

	// Build messages
	messages := []Message{
		{Role: "system", Content: systemPrompt},
	}

	// Add conversation history if provided
	if len(req.ConversationHistory) > 0 {
		messages = append(messages, req.ConversationHistory...)
	}

	messages = append(messages, Message{Role: "user", Content: userPrompt})

	// Call LLM
	resp, err := g.llmProvider.Complete(ctx, messages, req.Config)
	if err != nil {
		return nil, fmt.Errorf("LLM completion failed: %w", err)
	}

	// Post-process answer (add citations, etc.)
	answer := g.postProcessAnswer(resp.Content, req.Sources)

	return &GenerateResponse{
		Answer:           answer,
		Sources:          req.Sources,
		PromptTokens:     resp.PromptTokens,
		CompletionTokens: len(resp.Content) / 4, // Rough estimate
		TotalTokens:      resp.TotalTokens,
		LatencyMs:        time.Since(start).Milliseconds(),
	}, nil
}

// GenerateStream generates an answer with streaming response
func (g *RAGGenerator) GenerateStream(ctx context.Context, req *GenerateRequest) (<-chan StreamChunk, error) {
	if req.Config == nil {
		req.Config = DefaultGenerationConfig()
	}
	req.Config.Stream = true

	// Build context from sources
	context := g.buildContext(req.Sources)

	// Build system prompt
	systemPrompt := g.buildSystemPrompt(req.SystemPrompt)

	// Build user prompt with context
	userPrompt := g.buildUserPrompt(req.Query, context)

	// Build messages
	messages := []Message{
		{Role: "system", Content: systemPrompt},
	}

	// Add conversation history if provided
	if len(req.ConversationHistory) > 0 {
		messages = append(messages, req.ConversationHistory...)
	}

	messages = append(messages, Message{Role: "user", Content: userPrompt})

	// Call LLM with streaming
	return g.llmProvider.CompleteStream(ctx, messages, req.Config)
}

// buildContext builds context string from sources
func (g *RAGGenerator) buildContext(sources []*Source) string {
	if len(sources) == 0 {
		return ""
	}

	var context strings.Builder
	context.WriteString("Context information:\n\n")

	for i, source := range sources {
		context.WriteString(fmt.Sprintf("[%d] ", i+1))
		if source.DocumentTitle != "" {
			context.WriteString(fmt.Sprintf("Source: %s\n", source.DocumentTitle))
		}
		context.WriteString(source.Content)
		context.WriteString("\n\n")
	}

	return context.String()
}

// buildSystemPrompt builds the system prompt
func (g *RAGGenerator) buildSystemPrompt(customPrompt string) string {
	if customPrompt != "" {
		return customPrompt
	}

	return `You are a helpful AI assistant that answers questions based on the provided context information.

Instructions:
1. Answer the question using ONLY the information provided in the context
2. If the context doesn't contain enough information, say so clearly
3. Cite your sources using [1], [2], etc. when referencing specific information
4. Be concise and accurate
5. If multiple sources provide conflicting information, mention the discrepancy`
}

// buildUserPrompt builds the user prompt with context
func (g *RAGGenerator) buildUserPrompt(query, context string) string {
	if context == "" {
		return query
	}

	return fmt.Sprintf(`%s

Question: %s

Please provide a clear and accurate answer based on the context above.`, context, query)
}

// postProcessAnswer post-processes the generated answer
func (g *RAGGenerator) postProcessAnswer(answer string, sources []*Source) string {
	// Add citations if missing
	// This is a simplified implementation
	// In production, use more sophisticated citation extraction

	// Ensure answer ends with source references if not already present
	if len(sources) > 0 && !strings.Contains(answer, "[") {
		var refs []string
		for i := range sources {
			refs = append(refs, fmt.Sprintf("[%d]", i+1))
		}
		answer += fmt.Sprintf("\n\nSources: %s", strings.Join(refs, ", "))
	}

	return answer
}

// PromptTemplate manages prompt templates
type PromptTemplate struct {
	Name     string `json:"name"`
	Template string `json:"template"`
}

// PromptManager manages prompt templates
type PromptManager struct {
	templates map[string]*PromptTemplate
}

// NewPromptManager creates a new prompt manager
func NewPromptManager() *PromptManager {
	pm := &PromptManager{
		templates: make(map[string]*PromptTemplate),
	}

	// Register default templates
	pm.RegisterTemplate(&PromptTemplate{
		Name: "rag_default",
		Template: `You are a helpful AI assistant that answers questions based on the provided context information.

Context:
{{context}}

Question: {{query}}

Instructions:
1. Answer based ONLY on the provided context
2. Cite sources using [1], [2], etc.
3. If information is insufficient, say so clearly`,
	})

	pm.RegisterTemplate(&PromptTemplate{
		Name: "rag_detailed",
		Template: `You are a knowledgeable AI assistant. Use the following context to answer the user's question comprehensively.

Context Information:
{{context}}

User Question: {{query}}

Please provide:
1. A direct answer to the question
2. Supporting evidence from the context
3. Any relevant caveats or limitations`,
	})

	pm.RegisterTemplate(&PromptTemplate{
		Name: "rag_concise",
		Template: `Context: {{context}}

Question: {{query}}

Provide a brief, accurate answer using only the context above.`,
	})

	return pm
}

// RegisterTemplate registers a prompt template
func (pm *PromptManager) RegisterTemplate(template *PromptTemplate) {
	pm.templates[template.Name] = template
}

// GetTemplate retrieves a prompt template
func (pm *PromptManager) GetTemplate(name string) (*PromptTemplate, error) {
	template, ok := pm.templates[name]
	if !ok {
		return nil, fmt.Errorf("template not found: %s", name)
	}
	return template, nil
}

// Render renders a template with variables
func (pm *PromptManager) Render(templateName string, variables map[string]string) (string, error) {
	template, err := pm.GetTemplate(templateName)
	if err != nil {
		return "", err
	}

	result := template.Template
	for key, value := range variables {
		placeholder := fmt.Sprintf("{{%s}}", key)
		result = strings.ReplaceAll(result, placeholder, value)
	}

	return result, nil
}

// ContextAssembler assembles context from retrieved chunks
type ContextAssembler struct {
	maxContextLength int
	chunkSeparator   string
}

// NewContextAssembler creates a new context assembler
func NewContextAssembler() *ContextAssembler {
	return &ContextAssembler{
		maxContextLength: 4000, // Default max context length in tokens (rough estimate)
		chunkSeparator:   "\n\n",
	}
}

// SetMaxContextLength sets the maximum context length
func (ca *ContextAssembler) SetMaxContextLength(length int) {
	ca.maxContextLength = length
}

// Assemble assembles context from sources
func (ca *ContextAssembler) Assemble(sources []*Source) string {
	if len(sources) == 0 {
		return ""
	}

	var context strings.Builder
	currentLength := 0

	for i, source := range sources {
		chunk := fmt.Sprintf("[%d] %s", i+1, source.Content)
		chunkLength := len(chunk) / 4 // Rough token estimate

		if currentLength+chunkLength > ca.maxContextLength && currentLength > 0 {
			// Would exceed max length, stop adding chunks
			break
		}

		if context.Len() > 0 {
			context.WriteString(ca.chunkSeparator)
		}
		context.WriteString(chunk)
		currentLength += chunkLength
	}

	return context.String()
}

// AssembleWithPriority assembles context with priority ordering
func (ca *ContextAssembler) AssembleWithPriority(sources []*Source, priorityFunc func(*Source) float64) string {
	if len(sources) == 0 {
		return ""
	}

	// Sort by priority
	sorted := make([]*Source, len(sources))
	copy(sorted, sources)

	// Simple bubble sort by priority
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if priorityFunc(sorted[j]) > priorityFunc(sorted[i]) {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	return ca.Assemble(sorted)
}

// CitationManager manages citations in generated answers
type CitationManager struct {
	sources []*Source
}

// NewCitationManager creates a new citation manager
func NewCitationManager(sources []*Source) *CitationManager {
	return &CitationManager{
		sources: sources,
	}
}

// ExtractCitations extracts citations from generated text
func (cm *CitationManager) ExtractCitations(text string) []int {
	var citations []int
	// Simple regex-like extraction for [1], [2], etc.
	for i := 0; i < len(text); i++ {
		if text[i] == '[' {
			j := i + 1
			for j < len(text) && text[j] >= '0' && text[j] <= '9' {
				j++
			}
			if j < len(text) && text[j] == ']' {
				// Found a citation
				num := 0
				for k := i + 1; k < j; k++ {
					num = num*10 + int(text[k]-'0')
				}
				if num > 0 && num <= len(cm.sources) {
					citations = append(citations, num)
				}
			}
		}
	}
	return citations
}

// GetSourceByCitation gets the source for a citation number
func (cm *CitationManager) GetSourceByCitation(citationNum int) *Source {
	if citationNum < 1 || citationNum > len(cm.sources) {
		return nil
	}
	return cm.sources[citationNum-1]
}

// AddCitations adds citation references to text if missing
func (cm *CitationManager) AddCitations(text string) string {
	// If text doesn't contain citations but we have sources, add them
	if len(cm.sources) > 0 && !strings.Contains(text, "[") {
		var refs []string
		for i := range cm.sources {
			refs = append(refs, fmt.Sprintf("[%d]", i+1))
		}
		text += fmt.Sprintf("\n\nSources: %s", strings.Join(refs, ", "))
	}
	return text
}

// SimpleLLMProvider is a simple implementation of LLMProvider for testing
type SimpleLLMProvider struct {
	responses map[string]string
}

// NewSimpleLLMProvider creates a new simple LLM provider
func NewSimpleLLMProvider() *SimpleLLMProvider {
	return &SimpleLLMProvider{
		responses: make(map[string]string),
	}
}

// SetResponse sets a canned response for a query
func (p *SimpleLLMProvider) SetResponse(query, response string) {
	p.responses[query] = response
}

// Complete implements LLMProvider
func (p *SimpleLLMProvider) Complete(ctx context.Context, messages []Message, config *GenerationConfig) (*CompletionResponse, error) {
	// Extract query from last user message
	var query string
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			query = messages[i].Content
			break
		}
	}

	// Get response
	response, ok := p.responses[query]
	if !ok {
		response = "Based on the provided context, I can tell you that this is a mock response for testing purposes."
	}

	return &CompletionResponse{
		Content:      response,
		PromptTokens: len(query) / 4,
		TotalTokens:  (len(query) + len(response)) / 4,
	}, nil
}

// CompleteStream implements LLMProvider
func (p *SimpleLLMProvider) CompleteStream(ctx context.Context, messages []Message, config *GenerationConfig) (<-chan StreamChunk, error) {
	resp, err := p.Complete(ctx, messages, config)
	if err != nil {
		return nil, err
	}

	chunks := make(chan StreamChunk, 10)
	go func() {
		defer close(chunks)

		// Split response into words
		words := strings.Fields(resp.Content)
		for i, word := range words {
			content := word
			if i < len(words)-1 {
				content += " "
			}
			chunks <- StreamChunk{Content: content, Done: false}
		}
		chunks <- StreamChunk{Done: true}
	}()

	return chunks, nil
}
