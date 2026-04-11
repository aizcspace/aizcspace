package ranking

import (
	"math"
	"strings"
	"unicode"

	"gaas-platform/backend/internal/matching/vector"
)

// RelevanceScorer scores products by relevance to query
type RelevanceScorer struct{}

// NewRelevanceScorer creates a new relevance scorer
func NewRelevanceScorer() *RelevanceScorer {
	return &RelevanceScorer{}
}

// Score calculates relevance score
func (s *RelevanceScorer) Score(query string, product *vector.Product) float64 {
	if product == nil {
		return 0
	}

	// If product has pre-computed embedding, use it
	// In production, would compute cosine similarity with query embedding
	if len(product.Embedding) > 0 {
		// Placeholder - would use actual embedding similarity
		return 0.5
	}

	// Keyword matching bonus
	return s.keywordMatchBonus(query, product)
}

// keywordMatchBonus calculates bonus based on keyword matching
func (s *RelevanceScorer) keywordMatchBonus(query string, product *vector.Product) float64 {
	if query == "" || product == nil {
		return 0.5
	}

	queryWords := tokenize(strings.ToLower(query))
	if len(queryWords) == 0 {
		return 0.5
	}

	matchCount := 0
	productText := strings.ToLower(product.Name + " " + product.Description)

	for _, word := range queryWords {
		if strings.Contains(productText, word) {
			matchCount++
		}
	}

	// Return match ratio capped at 0.8
	return math.Min(float64(matchCount)/float64(len(queryWords))*0.3+0.5, 1.0)
}

// tokenize splits text into words
func tokenize(text string) []string {
	var words []string
	var current []rune
	
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			current = append(current, unicode.ToLower(r))
		} else if len(current) > 0 {
			words = append(words, string(current))
			current = nil
		}
	}
	
	if len(current) > 0 {
		words = append(words, string(current))
	}
	
	// Filter short words
	var result []string
	for _, w := range words {
		if len(w) > 1 {
			result = append(result, w)
		}
	}
	
	return result
}
