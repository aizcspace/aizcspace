package intent

import (
	"context"
	"fmt"
	"strings"
)

// IntentClassifier classifies user intent
type IntentClassifier struct {
	llm LLMClient
}

// NewIntentClassifier creates a new intent classifier
func NewIntentClassifier(llm LLMClient) *IntentClassifier {
	return &IntentClassifier{llm: llm}
}

// Classify classifies the intent of a user query
func (c *IntentClassifier) Classify(ctx context.Context, query string) (Intent, error) {
	prompt := fmt.Sprintf(`Analyze the user query and determine their intent.

User Query: "%s"

Choose ONE intent from:
- search: Looking for a specific product or service
- recommend: Wants personalized recommendations
- compare: Wants to compare products
- find_similar: Looking for similar products to one they're viewing
- find_bundle: Looking for product bundles or combinations
- q&a: Has a question that needs answering

Return ONLY the intent word, nothing else.`, query)

	resp, err := c.llm.ChatCompletion(ctx, prompt)
	if err != nil {
		return IntentSearch, fmt.Errorf("llm call: %w", err)
	}

	intent := strings.TrimSpace(strings.ToLower(resp))
	switch intent {
	case "search":
		return IntentSearch, nil
	case "recommend":
		return IntentRecommend, nil
	case "compare":
		return IntentCompare, nil
	case "find_similar", "findsimilar", "similar":
		return IntentFindSimilar, nil
	case "find_bundle", "findbundle", "bundle":
		return IntentFindBundle, nil
	case "q&a", "qa", "question":
		return IntentQA, nil
	default:
		return IntentSearch, nil
	}
}
