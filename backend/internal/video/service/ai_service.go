// Package service provides business logic for video module
package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/video/domain"
	"gaas-platform/backend/internal/video/repository"

	"github.com/google/uuid"
)

// AIService handles AI video generation business logic
type AIService struct {
	aiRepo      *repository.AIGenerationRepository
	projectRepo *repository.VideoProjectRepository
	deerflowURL string
}

// NewAIService creates a new AI service
func NewAIService(aiRepo *repository.AIGenerationRepository, projectRepo *repository.VideoProjectRepository, deerflowURL string) *AIService {
	return &AIService{
		aiRepo:      aiRepo,
		projectRepo: projectRepo,
		deerflowURL: deerflowURL,
	}
}

// GenerateTextToVideoRequest represents a request to generate video from text
type GenerateTextToVideoRequest struct {
	Prompt         string                 `json:"prompt" binding:"required"`
	NegativePrompt string                 `json:"negative_prompt"`
	Duration       int                    `json:"duration"`  // seconds, default 4
	Resolution     string                 `json:"resolution"` // 720p, 1080p, etc.
	FPS            int                    `json:"fps"`
	Params         map[string]interface{} `json:"params"`
}

// GenerateTextToVideo generates a video from text prompt
func (s *AIService) GenerateTextToVideo(ctx context.Context, userID string, req *GenerateTextToVideoRequest) (*domain.AIGenerationRequest, error) {
	// Set defaults
	duration := req.Duration
	if duration <= 0 {
		duration = 4
	}
	resolution := req.Resolution
	if resolution == "" {
		resolution = "720p"
	}
	fps := req.FPS
	if fps <= 0 {
		fps = 24
	}

	// Create generation request
	generationReq := &domain.AIGenerationRequest{
		ID:             uuid.New().String(),
		UserID:         userID,
		Type:           domain.AIGenerationTypeTextToVideo,
		Prompt:         req.Prompt,
		NegativePrompt: req.NegativePrompt,
		Params: map[string]interface{}{
			"duration":   duration,
			"resolution": resolution,
			"fps":        fps,
			"extra":      req.Params,
		},
		Status:    domain.AIRequestStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.aiRepo.Create(ctx, generationReq); err != nil {
		return nil, fmt.Errorf("failed to create generation request: %w", err)
	}

	// Trigger async processing
	go s.processGenerationRequest(generationReq)

	return generationReq, nil
}

// GenerateImageToVideoRequest represents a request to generate video from image
type GenerateImageToVideoRequest struct {
	ImageURL       string                 `json:"image_url" binding:"required"`
	Prompt         string                 `json:"prompt"`
	Duration       int                    `json:"duration"`
	FPS            int                    `json:"fps"`
	MotionStrength float64                `json:"motion_strength"` // 0-1
	Params         map[string]interface{} `json:"params"`
}

// GenerateImageToVideo generates a video from image
func (s *AIService) GenerateImageToVideo(ctx context.Context, userID string, req *GenerateImageToVideoRequest) (*domain.AIGenerationRequest, error) {
	duration := req.Duration
	if duration <= 0 {
		duration = 4
	}
	fps := req.FPS
	if fps <= 0 {
		fps = 24
	}

	generationReq := &domain.AIGenerationRequest{
		ID:     uuid.New().String(),
		UserID: userID,
		Type:   domain.AIGenerationTypeImageToVideo,
		Prompt: req.Prompt,
		Params: map[string]interface{}{
			"image_url":       req.ImageURL,
			"duration":        duration,
			"fps":             fps,
			"motion_strength": req.MotionStrength,
			"extra":           req.Params,
		},
		Status:    domain.AIRequestStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.aiRepo.Create(ctx, generationReq); err != nil {
		return nil, fmt.Errorf("failed to create generation request: %w", err)
	}

	go s.processGenerationRequest(generationReq)

	return generationReq, nil
}

// StyleTransferRequest represents a request for video style transfer
type StyleTransferRequest struct {
	VideoURL   string                 `json:"video_url" binding:"required"`
	StyleImage string                 `json:"style_image" binding:"required"`
	Strength   float64                `json:"strength"` // 0-1
	Params     map[string]interface{} `json:"params"`
}

// StyleTransfer applies style transfer to a video
func (s *AIService) StyleTransfer(ctx context.Context, userID string, req *StyleTransferRequest) (*domain.AIGenerationRequest, error) {
	strength := req.Strength
	if strength <= 0 || strength > 1 {
		strength = 0.5
	}

	generationReq := &domain.AIGenerationRequest{
		ID:     uuid.New().String(),
		UserID: userID,
		Type:   domain.AIGenerationTypeStyleTransfer,
		Params: map[string]interface{}{
			"video_url":   req.VideoURL,
			"style_image": req.StyleImage,
			"strength":    strength,
			"extra":       req.Params,
		},
		Status:    domain.AIRequestStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.aiRepo.Create(ctx, generationReq); err != nil {
		return nil, fmt.Errorf("failed to create generation request: %w", err)
	}

	go s.processGenerationRequest(generationReq)

	return generationReq, nil
}

// GetGenerationRequest gets a generation request by ID
func (s *AIService) GetGenerationRequest(ctx context.Context, userID, id string) (*domain.AIGenerationRequest, error) {
	req, err := s.aiRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to generation request")
	}
	return req, nil
}

// ListGenerationRequests lists generation requests for a user
func (s *AIService) ListGenerationRequests(ctx context.Context, userID string, page, pageSize int) ([]domain.AIGenerationRequest, int64, error) {
	return s.aiRepo.ListByUserID(ctx, userID, page, pageSize)
}

// processGenerationRequest processes an AI generation request
// This is a placeholder implementation that simulates processing
// In production, this would integrate with DeerFlow Agent
func (s *AIService) processGenerationRequest(req *domain.AIGenerationRequest) {
	ctx := context.Background()

	// Update status to processing
	if err := s.aiRepo.UpdateStatus(ctx, req.ID, domain.AIRequestStatusProcessing, "", "", 0); err != nil {
		return
	}

	// TODO: Integrate with DeerFlow Agent for actual processing
	// This would involve:
	// 1. Sending request to DeerFlow Agent
	// 2. Polling for completion
	// 3. Downloading result
	// 4. Updating status

	// Simulate processing time
	time.Sleep(30 * time.Second)

	// For now, simulate a successful result
	resultURL := fmt.Sprintf("https://storage.gaas.com/ai-generated/%s.mp4", req.ID)
	cost := int64(100) // AIZC tokens

	s.aiRepo.UpdateStatus(ctx, req.ID, domain.AIRequestStatusCompleted, resultURL, "", cost)
}

// DeerFlowSkillRequest represents a request to DeerFlow skill
type DeerFlowSkillRequest struct {
	SkillName string                 `json:"skill_name"`
	Input     map[string]interface{} `json:"input"`
	ThreadID  string                 `json:"thread_id,omitempty"`
}

// DeerFlowSkillResponse represents a response from DeerFlow skill
type DeerFlowSkillResponse struct {
	Success  bool                   `json:"success"`
	Output   map[string]interface{} `json:"output"`
	Error    string                 `json:"error,omitempty"`
	ThreadID string                 `json:"thread_id"`
}

// CallDeerFlowSkill calls a DeerFlow skill
// This is a placeholder for DeerFlow Agent integration
func (s *AIService) CallDeerFlowSkill(ctx context.Context, req *DeerFlowSkillRequest) (*DeerFlowSkillResponse, error) {
	// TODO: Implement actual DeerFlow Agent integration
	// This would make an HTTP call to the DeerFlow service

	return &DeerFlowSkillResponse{
		Success:  true,
		Output:   map[string]interface{}{"result": "placeholder"},
		ThreadID: req.ThreadID,
	}, nil
}

// GetAvailableModels gets available AI models for video generation
func (s *AIService) GetAvailableModels() []AIModelInfo {
	return []AIModelInfo{
		{
			ID:          "cogvideo",
			Name:        "CogVideo",
			Description: "High-quality text-to-video generation",
			Type:        domain.AIGenerationTypeTextToVideo,
			MaxDuration: 6,
			Resolutions: []string{"480p", "720p"},
		},
		{
			ID:          "stable-video-diffusion",
			Name:        "Stable Video Diffusion",
			Description: "Image-to-video generation with smooth motion",
			Type:        domain.AIGenerationTypeImageToVideo,
			MaxDuration: 4,
			Resolutions: []string{"576x1024"},
		},
		{
			ID:          "animatediff",
			Name:        "AnimateDiff",
			Description: "Animate images with various motion patterns",
			Type:        domain.AIGenerationTypeImageToVideo,
			MaxDuration: 8,
			Resolutions: []string{"512x512", "768x768"},
		},
		{
			ID:          "style-transfer",
			Name:        "Neural Style Transfer",
			Description: "Apply artistic styles to videos",
			Type:        domain.AIGenerationTypeStyleTransfer,
			MaxDuration: 60,
			Resolutions: []string{"720p", "1080p"},
		},
	}
}

// AIModelInfo represents AI model information
type AIModelInfo struct {
	ID          string                  `json:"id"`
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	Type        domain.AIGenerationType `json:"type"`
	MaxDuration int                     `json:"max_duration"`
	Resolutions []string                `json:"resolutions"`
}

// EstimateCost estimates the cost for an AI generation
type EstimateCostRequest struct {
	Type       domain.AIGenerationType `json:"type"`
	Duration   int                     `json:"duration"`
	Resolution string                  `json:"resolution"`
}

// EstimateCost estimates the AIZC cost for a generation request
func (s *AIService) EstimateCost(req *EstimateCostRequest) int64 {
	// Base cost
	baseCost := int64(50)

	// Duration multiplier
	durationMultiplier := float64(req.Duration) / 4.0 // 4 seconds is base

	// Resolution multiplier
	resolutionMultiplier := 1.0
	switch req.Resolution {
	case "480p":
		resolutionMultiplier = 0.75
	case "720p":
		resolutionMultiplier = 1.0
	case "1080p":
		resolutionMultiplier = 1.5
	case "4k":
		resolutionMultiplier = 3.0
	}

	// Type multiplier
	typeMultiplier := 1.0
	switch req.Type {
	case domain.AIGenerationTypeTextToVideo:
		typeMultiplier = 1.0
	case domain.AIGenerationTypeImageToVideo:
		typeMultiplier = 0.8
	case domain.AIGenerationTypeStyleTransfer:
		typeMultiplier = 1.2
	case domain.AIGenerationTypeUpscale:
		typeMultiplier = 0.5
	}

	return int64(float64(baseCost) * durationMultiplier * resolutionMultiplier * typeMultiplier)
}

// CreateProjectFromGeneration creates a video project from an AI generation result
func (s *AIService) CreateProjectFromGeneration(ctx context.Context, userID, generationID, projectName string) (*domain.VideoProject, error) {
	// Get generation request
	genReq, err := s.aiRepo.GetByID(ctx, generationID)
	if err != nil {
		return nil, err
	}
	if genReq.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to generation request")
	}
	if genReq.Status != domain.AIRequestStatusCompleted {
		return nil, fmt.Errorf("generation request is not completed")
	}

	// Create project
	now := time.Now()
	project := &domain.VideoProject{
		ID:          uuid.New().String(),
		UserID:      userID,
		Name:        projectName,
		Description: fmt.Sprintf("Generated from AI: %s", genReq.Prompt),
		Type:        domain.ProjectTypeTextToVideo,
		Status:      domain.ProjectStatusCompleted,
		OutputURL:   genReq.ResultURL,
		Config: map[string]interface{}{
			"source_generation_id": generationID,
			"prompt":               genReq.Prompt,
		},
		CreatedAt:   now,
		UpdatedAt:   now,
		CompletedAt: &now,
	}

	if err := s.projectRepo.Create(ctx, project); err != nil {
		return nil, fmt.Errorf("failed to create project: %w", err)
	}

	return project, nil
}
