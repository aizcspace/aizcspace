package intent

import (
	"context"
	"strings"
)

// QueryParser parses user queries into structured form
type QueryParser struct {
	classifier *IntentClassifier
	extractor  *EntityExtractor
}

// NewQueryParser creates a new query parser
func NewQueryParser(classifier *IntentClassifier, extractor *EntityExtractor) *QueryParser {
	return &QueryParser{
		classifier: classifier,
		extractor:  extractor,
	}
}

// Parse parses a user query into structured intent
func (p *QueryParser) Parse(ctx context.Context, query string) (*ParsedQuery, error) {
	// 1. Classify intent
	intent, err := p.classifier.Classify(ctx, query)
	if err != nil {
		intent = IntentSearch
	}

	// 2. Extract entities
	entities, err := p.extractor.Extract(ctx, query)
	if err != nil {
		entities = &ExtractedEntities{}
	}

	// 3. Build search text
	queryText := buildSearchText(entities)

	// 4. Build filters
	var filters *SearchFilters
	if entities != nil {
		filters = &SearchFilters{
			Category:   getFirst(entities.Categories),
			PriceRange: entities.PriceRange,
		}
		if len(entities.Brands) > 0 {
			filters.Brands = entities.Brands
		}
	}

	return &ParsedQuery{
		Original:  query,
		Intent:    intent,
		Entities:  entities,
		QueryText: queryText,
		Filters:   filters,
	}, nil
}

// buildSearchText builds a search text from entities
func buildSearchText(entities *ExtractedEntities) string {
	if entities == nil {
		return ""
	}

	var parts []string

	if len(entities.Categories) > 0 {
		parts = append(parts, entities.Categories...)
	}
	if len(entities.Features) > 0 {
		parts = append(parts, entities.Features...)
	}
	if len(entities.UseCases) > 0 {
		parts = append(parts, entities.UseCases...)
	}
	if len(entities.TargetUsers) > 0 {
		parts = append(parts, entities.TargetUsers...)
	}

	return strings.Join(parts, " ")
}

// getFirst returns the first element or empty string
func getFirst(arr []string) string {
	if len(arr) == 0 {
		return ""
	}
	return arr[0]
}
