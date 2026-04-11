package ranking

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"gaas-platform/backend/internal/matching/vector"
)

// Reranker reranks products using LiteLLM reranker
type Reranker struct {
	model    string
	apiKey   string
	baseURL  string
}

// NewReranker creates a new reranker using LiteLLM
func NewReranker(model, apiKey, baseURL string) *Reranker {
	if baseURL == "" {
		baseURL = "https://api.litellm.ai"
	}
	return &Reranker{
		model:   model,
		apiKey:  apiKey,
		baseURL: baseURL,
	}
}

// Rerank reranks items based on query relevance using cross-encoder
func (r *Reranker) Rerank(ctx context.Context, query string, items []*RankedItem, topK int) ([]*RankedItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	if topK <= 0 {
		topK = 10
	}

	// Prepare documents for reranking
	docs := make([]string, len(items))
	for i, item := range items {
		docs[i] = r.buildDocText(item.Product)
	}

	// Call LiteLLM rerank endpoint
	reranked, err := r.callRerankAPI(ctx, query, docs)
	if err != nil {
		// Fall back to original order
		return items, nil
	}

	// Reorder based on rerank scores
	result := make([]*RankedItem, 0, len(items))
	used := make(map[int]bool)
	
	for _, idx := range reranked {
		if idx >= 0 && idx < len(items) && !used[idx] {
			items[idx].Score = 1.0 - float64(len(result))/float64(len(items))
			result = append(result, items[idx])
			used[idx] = true
		}
	}
	
	// Add any unused items
	for i, item := range items {
		if !used[i] {
			result = append(result, item)
		}
	}

	if topK < len(result) {
		result = result[:topK]
	}

	return result, nil
}

// buildDocText builds document text for reranking
func (r *Reranker) buildDocText(p *vector.Product) string {
	var parts []string
	parts = append(parts, p.Name)
	parts = append(parts, p.Description)
	if p.CategoryL1 != "" {
		parts = append(parts, p.CategoryL1)
	}
	if p.Brand != "" {
		parts = append(parts, p.Brand)
	}
	if len(p.Tags) > 0 {
		parts = append(parts, strings.Join(p.Tags, " "))
	}
	return strings.Join(parts, " ")
}

// LiteLLM rerank request/response types
type rerankRequest struct {
	Model             string   `json:"model"`
	Query             string   `json:"query"`
	Documents         []string `json:"documents"`
	TopN              int      `json:"top_n"`
	ReturnDocuments   bool     `json:"return_documents"`
}

type rerankResult struct {
	Results []rerankItem `json:"results"`
}

type rerankItem struct {
	Index            int     `json:"index"`
	RelevanceScore   float64 `json:"relevance_score"`
}

// callRerankAPI calls LiteLLM rerank endpoint
func (r *Reranker) callRerankAPI(ctx context.Context, query string, documents []string) ([]int, error) {
	reqBody := rerankRequest{
		Model:           r.model,
		Query:           query,
		Documents:       documents,
		TopN:            len(documents),
		ReturnDocuments: false,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/rerank", r.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", r.apiKey))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result rerankResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	// Sort by relevance score descending
	sort.Slice(result.Results, func(i, j int) bool {
		return result.Results[i].RelevanceScore > result.Results[j].RelevanceScore
	})

	indices := make([]int, len(result.Results))
	for i, item := range result.Results {
		indices[i] = item.Index
	}

	return indices, nil
}
