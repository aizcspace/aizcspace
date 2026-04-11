package generation

import (
	"context"
	"strings"
	"testing"
)

func TestDefaultGenerationConfig(t *testing.T) {
	config := DefaultGenerationConfig()

	if config.Model != "gpt-4" {
		t.Errorf("Expected model 'gpt-4', got '%s'", config.Model)
	}

	if config.Temperature != 0.7 {
		t.Errorf("Expected temperature 0.7, got %f", config.Temperature)
	}

	if config.MaxTokens != 1000 {
		t.Errorf("Expected max tokens 1000, got %d", config.MaxTokens)
	}

	if config.TopP != 1.0 {
		t.Errorf("Expected top_p 1.0, got %f", config.TopP)
	}

	if config.Stream {
		t.Error("Expected stream to be false by default")
	}
}

func TestRAGGenerator_buildContext(t *testing.T) {
	generator := NewRAGGenerator(nil)

	sources := []*Source{
		{
			ChunkID:       "chunk1",
			DocumentTitle: "Doc 1",
			Content:       "Content from doc 1",
			Score:         0.9,
		},
		{
			ChunkID:       "chunk2",
			DocumentTitle: "Doc 2",
			Content:       "Content from doc 2",
			Score:         0.8,
		},
	}

	context := generator.buildContext(sources)

	if context == "" {
		t.Error("Expected non-empty context")
	}

	if !strings.Contains(context, "Context information:") {
		t.Error("Expected context header")
	}

	if !strings.Contains(context, "Content from doc 1") {
		t.Error("Expected content from doc 1")
	}

	if !strings.Contains(context, "Content from doc 2") {
		t.Error("Expected content from doc 2")
	}
}

func TestRAGGenerator_buildContextEmpty(t *testing.T) {
	generator := NewRAGGenerator(nil)

	context := generator.buildContext(nil)

	if context != "" {
		t.Errorf("Expected empty context, got '%s'", context)
	}
}

func TestRAGGenerator_buildSystemPrompt(t *testing.T) {
	generator := NewRAGGenerator(nil)

	// Test default prompt
	prompt := generator.buildSystemPrompt("")
	if prompt == "" {
		t.Error("Expected non-empty default prompt")
	}

	if !strings.Contains(prompt, "AI assistant") {
		t.Error("Expected AI assistant in default prompt")
	}

	// Test custom prompt
	customPrompt := "Custom system prompt"
	prompt = generator.buildSystemPrompt(customPrompt)
	if prompt != customPrompt {
		t.Errorf("Expected custom prompt, got '%s'", prompt)
	}
}

func TestRAGGenerator_buildUserPrompt(t *testing.T) {
	generator := NewRAGGenerator(nil)

	// Test with context
	context := "Context information"
	query := "What is the answer?"

	prompt := generator.buildUserPrompt(query, context)

	if !strings.Contains(prompt, context) {
		t.Error("Expected context in prompt")
	}

	if !strings.Contains(prompt, query) {
		t.Error("Expected query in prompt")
	}

	// Test without context
	prompt = generator.buildUserPrompt(query, "")
	if prompt != query {
		t.Errorf("Expected query only, got '%s'", prompt)
	}
}

func TestRAGGenerator_postProcessAnswer(t *testing.T) {
	generator := NewRAGGenerator(nil)

	sources := []*Source{
		{ChunkID: "chunk1"},
		{ChunkID: "chunk2"},
	}

	// Test adding citations
	answer := "This is the answer."
	result := generator.postProcessAnswer(answer, sources)

	if !strings.Contains(result, "Sources:") {
		t.Error("Expected sources section")
	}

	if !strings.Contains(result, "[1]") {
		t.Error("Expected citation [1]")
	}

	if !strings.Contains(result, "[2]") {
		t.Error("Expected citation [2]")
	}

	// Test answer that already has citations
	answerWithCitations := "Answer with [1] citation."
	result = generator.postProcessAnswer(answerWithCitations, sources)

	if strings.Contains(result, "Sources:") {
		t.Error("Should not add sources if citations already exist")
	}
}

func TestNewPromptManager(t *testing.T) {
	pm := NewPromptManager()

	// Test default templates
	templates := []string{"rag_default", "rag_detailed", "rag_concise"}
	for _, name := range templates {
		template, err := pm.GetTemplate(name)
		if err != nil {
			t.Errorf("Expected template '%s' to exist: %v", name, err)
		}
		if template.Name != name {
			t.Errorf("Expected template name '%s', got '%s'", name, template.Name)
		}
	}
}

func TestPromptManager_RegisterAndGet(t *testing.T) {
	pm := NewPromptManager()

	// Register new template
	template := &PromptTemplate{
		Name:     "custom_template",
		Template: "Custom {{variable}} template",
	}

	pm.RegisterTemplate(template)

	// Get the template
	retrieved, err := pm.GetTemplate("custom_template")
	if err != nil {
		t.Fatalf("Failed to get template: %v", err)
	}

	if retrieved.Name != "custom_template" {
		t.Errorf("Expected name 'custom_template', got '%s'", retrieved.Name)
	}

	// Get non-existent template
	_, err = pm.GetTemplate("non_existent")
	if err == nil {
		t.Error("Expected error for non-existent template")
	}
}

func TestPromptManager_Render(t *testing.T) {
	pm := NewPromptManager()

	variables := map[string]string{
		"context": "test context",
		"query":   "test query",
	}

	result, err := pm.Render("rag_default", variables)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(result, "test context") {
		t.Error("Expected context variable to be replaced")
	}

	if !strings.Contains(result, "test query") {
		t.Error("Expected query variable to be replaced")
	}
}

func TestNewContextAssembler(t *testing.T) {
	ca := NewContextAssembler()

	if ca.maxContextLength != 4000 {
		t.Errorf("Expected default max context length 4000, got %d", ca.maxContextLength)
	}
}

func TestContextAssembler_Assemble(t *testing.T) {
	ca := NewContextAssembler()
	ca.maxContextLength = 100 // Small limit for testing

	sources := []*Source{
		{Content: "Short content 1", DocumentTitle: "Doc 1"},
		{Content: "Short content 2", DocumentTitle: "Doc 2"},
	}

	context := ca.Assemble(sources)

	if context == "" {
		t.Error("Expected non-empty context")
	}

	if !strings.Contains(context, "[1]") {
		t.Error("Expected [1] marker")
	}

	if !strings.Contains(context, "Short content 1") {
		t.Error("Expected content from source 1")
	}
}

func TestContextAssembler_AssembleEmpty(t *testing.T) {
	ca := NewContextAssembler()

	context := ca.Assemble(nil)

	if context != "" {
		t.Errorf("Expected empty context, got '%s'", context)
	}
}

func TestContextAssembler_AssembleExceedsLimit(t *testing.T) {
	ca := NewContextAssembler()
	ca.maxContextLength = 10 // Very small limit

	sources := []*Source{
		{Content: "This is a very long content that exceeds the limit"},
		{Content: "This should not be included"},
	}

	context := ca.Assemble(sources)

	// Should only include first chunk due to limit
	if strings.Contains(context, "should not be included") {
		t.Error("Should not include second chunk due to limit")
	}
}

func TestNewCitationManager(t *testing.T) {
	sources := []*Source{
		{ChunkID: "chunk1"},
		{ChunkID: "chunk2"},
	}

	cm := NewCitationManager(sources)

	if cm.sources == nil {
		t.Error("Expected sources to be set")
	}
}

func TestCitationManager_ExtractCitations(t *testing.T) {
	sources := []*Source{
		{ChunkID: "chunk1"},
		{ChunkID: "chunk2"},
		{ChunkID: "chunk3"},
	}

	cm := NewCitationManager(sources)

	text := "Answer with citations [1] and [2]. Also [3]."
	citations := cm.ExtractCitations(text)

	if len(citations) != 3 {
		t.Errorf("Expected 3 citations, got %d", len(citations))
	}

	expected := []int{1, 2, 3}
	for i, c := range citations {
		if c != expected[i] {
			t.Errorf("Expected citation %d, got %d", expected[i], c)
		}
	}
}

func TestCitationManager_GetSourceByCitation(t *testing.T) {
	sources := []*Source{
		{ChunkID: "chunk1", Content: "Content 1"},
		{ChunkID: "chunk2", Content: "Content 2"},
	}

	cm := NewCitationManager(sources)

	// Valid citation
	source := cm.GetSourceByCitation(1)
	if source == nil {
		t.Error("Expected source for citation 1")
	}
	if source.ChunkID != "chunk1" {
		t.Errorf("Expected chunk1, got %s", source.ChunkID)
	}

	// Invalid citation
	source = cm.GetSourceByCitation(0)
	if source != nil {
		t.Error("Expected nil for citation 0")
	}

	source = cm.GetSourceByCitation(3)
	if source != nil {
		t.Error("Expected nil for citation 3")
	}
}

func TestCitationManager_AddCitations(t *testing.T) {
	sources := []*Source{
		{ChunkID: "chunk1"},
		{ChunkID: "chunk2"},
	}

	cm := NewCitationManager(sources)

	// Answer without citations
	answer := "This is the answer."
	result := cm.AddCitations(answer)

	if !strings.Contains(result, "Sources:") {
		t.Error("Expected sources section to be added")
	}

	// Answer with citations
	answerWithCitations := "Answer with [1] citation."
	result = cm.AddCitations(answerWithCitations)

	if result != answerWithCitations {
		t.Error("Should not modify answer that already has citations")
	}
}

func TestSimpleLLMProvider_Complete(t *testing.T) {
	provider := NewSimpleLLMProvider()

	// Set a canned response
	provider.SetResponse("test query", "test response")

	ctx := context.Background()
	messages := []Message{
		{Role: "system", Content: "You are helpful"},
		{Role: "user", Content: "test query"},
	}

	config := DefaultGenerationConfig()
	resp, err := provider.Complete(ctx, messages, config)

	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}

	if resp.Content != "test response" {
		t.Errorf("Expected 'test response', got '%s'", resp.Content)
	}
}

func TestSimpleLLMProvider_CompleteUnknownQuery(t *testing.T) {
	provider := NewSimpleLLMProvider()

	ctx := context.Background()
	messages := []Message{
		{Role: "user", Content: "unknown query"},
	}

	config := DefaultGenerationConfig()
	resp, err := provider.Complete(ctx, messages, config)

	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}

	if resp.Content == "" {
		t.Error("Expected non-empty response for unknown query")
	}
}

func TestSimpleLLMProvider_CompleteStream(t *testing.T) {
	provider := NewSimpleLLMProvider()
	provider.SetResponse("stream test", "streaming response")

	ctx := context.Background()
	messages := []Message{
		{Role: "user", Content: "stream test"},
	}

	config := DefaultGenerationConfig()
	config.Stream = true

	chunks, err := provider.CompleteStream(ctx, messages, config)
	if err != nil {
		t.Fatalf("CompleteStream failed: %v", err)
	}

	var receivedContent []string
	for chunk := range chunks {
		if chunk.Done {
			break
		}
		if chunk.Error != nil {
			t.Fatalf("Stream error: %v", chunk.Error)
		}
		receivedContent = append(receivedContent, chunk.Content)
	}

	if len(receivedContent) == 0 {
		t.Error("Expected to receive stream chunks")
	}
}
