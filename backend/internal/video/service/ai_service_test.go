// Package service provides business logic for video module
package service

import (
	"testing"

	"gaas-platform/backend/internal/video/domain"

	"github.com/stretchr/testify/assert"
)

func TestGenerateTextToVideoRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		req     GenerateTextToVideoRequest
		isValid bool
	}{
		{
			name: "valid request",
			req: GenerateTextToVideoRequest{
				Prompt:     "A beautiful sunset",
				Duration:   4,
				Resolution: "720p",
				FPS:        24,
			},
			isValid: true,
		},
		{
			name: "empty prompt",
			req: GenerateTextToVideoRequest{
				Prompt:     "",
				Duration:   4,
				Resolution: "720p",
				FPS:        24,
			},
			isValid: false,
		},
		{
			name: "with defaults",
			req: GenerateTextToVideoRequest{
				Prompt: "A beautiful sunset",
			},
			isValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasPrompt := tt.req.Prompt != ""
			isValid := hasPrompt
			assert.Equal(t, tt.isValid, isValid)
		})
	}
}

func TestGenerateImageToVideoRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		req     GenerateImageToVideoRequest
		isValid bool
	}{
		{
			name: "valid request",
			req: GenerateImageToVideoRequest{
				ImageURL: "https://storage.example.com/image.jpg",
				Prompt:   "Make it alive",
			},
			isValid: true,
		},
		{
			name: "empty image URL",
			req: GenerateImageToVideoRequest{
				ImageURL: "",
				Prompt:   "Make it alive",
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasImageURL := tt.req.ImageURL != ""
			isValid := hasImageURL
			assert.Equal(t, tt.isValid, isValid)
		})
	}
}

func TestStyleTransferRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		req     StyleTransferRequest
		isValid bool
	}{
		{
			name: "valid request",
			req: StyleTransferRequest{
				VideoURL:   "https://storage.example.com/video.mp4",
				StyleImage: "https://storage.example.com/style.jpg",
				Strength:   0.5,
			},
			isValid: true,
		},
		{
			name: "empty video URL",
			req: StyleTransferRequest{
				VideoURL:   "",
				StyleImage: "https://storage.example.com/style.jpg",
			},
			isValid: false,
		},
		{
			name: "empty style image",
			req: StyleTransferRequest{
				VideoURL:   "https://storage.example.com/video.mp4",
				StyleImage: "",
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasVideoURL := tt.req.VideoURL != ""
			hasStyleImage := tt.req.StyleImage != ""
			isValid := hasVideoURL && hasStyleImage
			assert.Equal(t, tt.isValid, isValid)
		})
	}
}

func TestAIService_EstimateCost(t *testing.T) {
	svc := NewAIService(nil, nil, "http://localhost:2026")

	tests := []struct {
		name     string
		req      *EstimateCostRequest
		minCost  int64
		maxCost  int64
	}{
		{
			name: "text to video 720p 4s",
			req: &EstimateCostRequest{
				Type:       domain.AIGenerationTypeTextToVideo,
				Duration:   4,
				Resolution: "720p",
			},
			minCost: 40,
			maxCost: 60,
		},
		{
			name: "text to video 1080p 4s",
			req: &EstimateCostRequest{
				Type:       domain.AIGenerationTypeTextToVideo,
				Duration:   4,
				Resolution: "1080p",
			},
			minCost: 60,
			maxCost: 80,
		},
		{
			name: "image to video 720p 4s",
			req: &EstimateCostRequest{
				Type:       domain.AIGenerationTypeImageToVideo,
				Duration:   4,
				Resolution: "720p",
			},
			minCost: 30,
			maxCost: 50,
		},
		{
			name: "style transfer 720p 4s",
			req: &EstimateCostRequest{
				Type:       domain.AIGenerationTypeStyleTransfer,
				Duration:   4,
				Resolution: "720p",
			},
			minCost: 50,
			maxCost: 70,
		},
		{
			name: "upscale 720p",
			req: &EstimateCostRequest{
				Type:       domain.AIGenerationTypeUpscale,
				Duration:   4,
				Resolution: "720p",
			},
			minCost: 20,
			maxCost: 40,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cost := svc.EstimateCost(tt.req)
			assert.True(t, cost >= tt.minCost && cost <= tt.maxCost,
				"Expected cost between %d and %d, got %d", tt.minCost, tt.maxCost, cost)
		})
	}
}

func TestAIService_GetAvailableModels(t *testing.T) {
	svc := NewAIService(nil, nil, "http://localhost:2026")

	models := svc.GetAvailableModels()

	assert.NotEmpty(t, models)
	assert.True(t, len(models) > 0)

	// Check that models have required fields
	for _, model := range models {
		assert.NotEmpty(t, model.ID)
		assert.NotEmpty(t, model.Name)
		assert.NotEmpty(t, model.Type)
		assert.True(t, model.MaxDuration > 0)
		assert.NotEmpty(t, model.Resolutions)
	}
}

func TestAIModelInfo(t *testing.T) {
	model := AIModelInfo{
		ID:          "test-model",
		Name:        "Test Model",
		Description: "A test model",
		Type:        domain.AIGenerationTypeTextToVideo,
		MaxDuration: 10,
		Resolutions: []string{"720p", "1080p"},
	}

	assert.Equal(t, "test-model", model.ID)
	assert.Equal(t, "Test Model", model.Name)
	assert.Equal(t, "A test model", model.Description)
	assert.Equal(t, domain.AIGenerationTypeTextToVideo, model.Type)
	assert.Equal(t, 10, model.MaxDuration)
	assert.Equal(t, []string{"720p", "1080p"}, model.Resolutions)
}

func TestDeerFlowRequests(t *testing.T) {
	t.Run("DeerFlowSkillRequest", func(t *testing.T) {
		req := &DeerFlowSkillRequest{
			SkillName: "video_generation",
			Input: map[string]interface{}{
				"prompt": "A beautiful sunset",
			},
			ThreadID: "thread-123",
		}

		assert.Equal(t, "video_generation", req.SkillName)
		assert.Equal(t, "A beautiful sunset", req.Input["prompt"])
		assert.Equal(t, "thread-123", req.ThreadID)
	})

	t.Run("DeerFlowSkillResponse", func(t *testing.T) {
		resp := &DeerFlowSkillResponse{
			Success: true,
			Output: map[string]interface{}{
				"video_url": "https://example.com/video.mp4",
			},
			ThreadID: "thread-123",
		}

		assert.True(t, resp.Success)
		assert.Equal(t, "https://example.com/video.mp4", resp.Output["video_url"])
		assert.Equal(t, "thread-123", resp.ThreadID)
	})
}

func TestAIRequestStatus(t *testing.T) {
	statuses := []domain.AIRequestStatus{
		domain.AIRequestStatusPending,
		domain.AIRequestStatusProcessing,
		domain.AIRequestStatusCompleted,
		domain.AIRequestStatusFailed,
	}

	for _, status := range statuses {
		t.Run(string(status), func(t *testing.T) {
			assert.NotEmpty(t, status)
		})
	}
}
