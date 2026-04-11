package intent

import (
	"context"
)

// Config holds intent service configuration
type Config struct {
	EmbeddingModel string
	LLMAPIKey      string
	LLMBaseURL     string
}

// IntentService provides intent understanding
type IntentService struct {
	config     *Config
	classifier *IntentClassifier
	extractor  *EntityExtractor
	parser     *QueryParser
}

// Intent represents user intent
type Intent string

const (
	IntentSearch       Intent = "search"       // Search for specific product
	IntentRecommend    Intent = "recommend"    // Request recommendation
	IntentCompare      Intent = "compare"      // Compare products
	IntentFindSimilar  Intent = "find_similar" // Find similar products
	IntentFindBundle   Intent = "find_bundle"  // Find bundle products
	IntentQA           Intent = "q&a"          // Q&A question
)

// New creates a new intent service
func New(ctx context.Context, cfg *Config) (*IntentService, error) {
	llm := NewLiteLLMClient(cfg.LLMAPIKey, cfg.LLMBaseURL)

	svc := &IntentService{
		config:     cfg,
		classifier: NewIntentClassifier(llm),
		extractor:  NewEntityExtractor(llm),
	}

	svc.parser = NewQueryParser(svc.classifier, svc.extractor)

	return svc, nil
}

// ParsedQuery represents a parsed user query
type ParsedQuery struct {
	Original   string
	Intent     Intent
	Entities   *ExtractedEntities
	QueryText  string
	Filters    *SearchFilters
}

// SearchFilters holds search filter parameters
type SearchFilters struct {
	Category   string
	Brands     []string
	PriceRange *PriceRange
}

// PriceRange represents a price range
type PriceRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

// Parse parses a user query into structured intent
func (s *IntentService) Parse(ctx context.Context, query string) (*ParsedQuery, error) {
	return s.parser.Parse(ctx, query)
}

// Classify returns just the intent for a query
func (s *IntentService) Classify(ctx context.Context, query string) (Intent, error) {
	return s.classifier.Classify(ctx, query)
}

// Extract extracts entities from a query
func (s *IntentService) Extract(ctx context.Context, query string) (*ExtractedEntities, error) {
	return s.extractor.Extract(ctx, query)
}
