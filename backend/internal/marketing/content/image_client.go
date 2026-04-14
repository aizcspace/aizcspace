package content

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// LiteLLMImageClient implements ImageGenerator using LiteLLM gateway image generation models.
type LiteLLMImageClient struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
}

// NewLiteLLMImageClient creates a new LiteLLM image generation client.
// It reads LITELLM_BASE_URL and LITELLM_API_KEY from environment variables.
func NewLiteLLMImageClient() *LiteLLMImageClient {
	baseURL := os.Getenv("LITELLM_BASE_URL")
	if baseURL == "" {
		baseURL = "http://192.168.15.239:4000/v1"
	}
	apiKey := os.Getenv("LITELLM_API_KEY")
	if apiKey == "" {
		apiKey = "sk-49483041aAxa"
	}
	return &LiteLLMImageClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		model:   "dall-e-3",
		client:  &http.Client{Timeout: 120 * time.Second},
	}
}

// Generate calls the LiteLLM /v1/images/generations endpoint.
func (c *LiteLLMImageClient) Generate(ctx context.Context, prompt string, width, height int) (*ImageResponse, error) {
	type imageRequest struct {
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
		Size   string `json:"size,omitempty"`
		N      int    `json:"n,omitempty"`
	}

	type imageResponse struct {
		Created int64 `json:"created"`
		Data    []struct {
			URL           string `json:"url,omitempty"`
			B64JSON       string `json:"b64_json,omitempty"`
			RevisedPrompt string `json:"revised_prompt,omitempty"`
		} `json:"data"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}

	// Map width/height to supported sizes for DALL-E models.
	size := "1024x1024"
	switch {
	case width == 1792 && height == 1024:
		size = "1792x1024"
	case width == 1024 && height == 1792:
		size = "1024x1792"
	case width == 1024 && height == 1024:
		size = "1024x1024"
	case width == 512 && height == 512:
		size = "512x512"
	case width == 256 && height == 256:
		size = "256x256"
	default:
		// Default to 1024x1024 if dimensions don't match known presets.
		size = "1024x1024"
	}

	reqBody := imageRequest{
		Model:  c.model,
		Prompt: prompt,
		Size:   size,
		N:      1,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal image request: %w", err)
	}

	url := c.baseURL + "/images/generations"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create image request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("image http call: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read image response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image API returned status %d: %s", resp.StatusCode, string(body))
	}

	var imgResp imageResponse
	if err := json.Unmarshal(body, &imgResp); err != nil {
		return nil, fmt.Errorf("unmarshal image response: %w", err)
	}

	if imgResp.Error != nil {
		return nil, fmt.Errorf("image API error: %s", imgResp.Error.Message)
	}

	if len(imgResp.Data) == 0 {
		return nil, fmt.Errorf("no image data in response")
	}

	return &ImageResponse{
		ImageURL: imgResp.Data[0].URL,
	}, nil
}
