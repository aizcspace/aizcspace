package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// LiteLLMVisionModel implements VisionModel using LiteLLM
type LiteLLMVisionModel struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

// NewLiteLLMVisionModel creates a new LiteLLM vision model
func NewLiteLLMVisionModel() *LiteLLMVisionModel {
	baseURL := os.Getenv("LITELLM_BASE_URL")
	if baseURL == "" {
		baseURL = "http://192.168.15.239:4000/v1"
	}
	apiKey := os.Getenv("LITELLM_API_KEY")
	if apiKey == "" {
		apiKey = "sk-49483041aAxa"
	}
	return &LiteLLMVisionModel{
		baseURL:    baseURL,
		apiKey:     apiKey,
		model:      "gpt-4o-mini",
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

// Analyze analyzes an image using a vision model
func (m *LiteLLMVisionModel) Analyze(ctx context.Context, imageBase64 string, prompt string) (string, error) {
	reqBody := map[string]interface{}{
		"model": m.model,
		"messages": []map[string]interface{}{
			{
				"role": "user",
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": prompt,
					},
					{
						"type": "image_url",
						"image_url": map[string]interface{}{
							"url": "data:image/png;base64," + imageBase64,
						},
					},
				},
			},
		},
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", m.baseURL+"/chat/completions", bytes.NewReader(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+m.apiKey)

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("vision model API returned status %d", resp.StatusCode)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no response from vision model")
	}
	return result.Choices[0].Message.Content, nil
}
