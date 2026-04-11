package intent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// EntityExtractor extracts entities from user queries
type EntityExtractor struct {
	llm LLMClient
}

// ExtractedEntities represents extracted entities from a query
type ExtractedEntities struct {
	Categories   []string          `json:"categories"`
	Brands       []string          `json:"brands"`
	PriceRange   *PriceRange       `json:"price_range,omitempty"`
	Attributes   map[string]string `json:"attributes"`
	Features     []string          `json:"features"`
	UseCases     []string          `json:"use_cases"`
	TargetUsers  []string          `json:"target_users"`
}

// NewEntityExtractor creates a new entity extractor
func NewEntityExtractor(llm LLMClient) *EntityExtractor {
	return &EntityExtractor{llm: llm}
}

// Extract extracts entities from a query
func (e *EntityExtractor) Extract(ctx context.Context, query string) (*ExtractedEntities, error) {
	prompt := fmt.Sprintf(`Extract structured information from this user query.

Query: "%s"

Output a JSON object with these fields:
- categories: Product categories (array)
- brands: Brand names mentioned (array)
- price_range: {min, max} if price mentioned, null otherwise
- attributes: Key-value pairs like {"color": "red", "size": "XL"}
- features: Product features mentioned (array)
- use_cases: Use cases mentioned (array)
- target_users: Target user types mentioned (array)

Return ONLY the JSON object, no markdown formatting.`, query)

	resp, err := e.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("llm call: %w", err)
	}

	// Parse JSON response
	resp = strings.TrimSpace(resp)
	// Remove markdown code blocks if present
	resp = removeMarkdownJSON(resp)

	var entities ExtractedEntities
	if err := json.Unmarshal([]byte(resp), &entities); err != nil {
		// Return empty entities on parse failure
		return &ExtractedEntities{
			Categories: []string{},
			Brands:     []string{},
			Attributes: make(map[string]string),
			Features:   []string{},
			UseCases:   []string{},
		}, nil
	}

	return &entities, nil
}

// removeMarkdownJSON removes markdown code blocks from JSON
func removeMarkdownJSON(s string) string {
	s = strings.TrimSpace(s)
	// Remove ```json ... ```
	if strings.HasPrefix(s, "```json") {
		s = s[7:]
	} else if strings.HasPrefix(s, "```") {
		s = s[3:]
	}
	if strings.HasSuffix(s, "```") {
		s = s[:len(s)-3]
	}
	return strings.TrimSpace(s)
}
