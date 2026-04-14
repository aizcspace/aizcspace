// Package service provides business logic for video module
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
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

// processGenerationRequest processes an AI generation request via DeerFlow
func (s *AIService) processGenerationRequest(req *domain.AIGenerationRequest) {
	ctx := context.Background()

	// Update status to processing
	if err := s.aiRepo.UpdateStatus(ctx, req.ID, domain.AIRequestStatusProcessing, "", "", 0); err != nil {
		slog.Error("failed to update generation status to processing", "id", req.ID, "error", err)
		return
	}

	// Map generation type to DeerFlow skill name
	skillName := map[domain.AIGenerationType]string{
		domain.AIGenerationTypeTextToVideo:   "text-to-video",
		domain.AIGenerationTypeImageToVideo:  "image-to-video",
		domain.AIGenerationTypeStyleTransfer: "style-transfer",
	}[req.Type]
	if skillName == "" {
		skillName = "text-to-video"
	}

	deerReq := &DeerFlowSkillRequest{
		SkillName: skillName,
		Input: map[string]interface{}{
			"prompt":          req.Prompt,
			"negative_prompt": req.NegativePrompt,
			"params":          req.Params,
		},
	}

	resp, err := s.CallDeerFlowSkill(ctx, deerReq)
	if err != nil {
		slog.Error("DeerFlow skill call failed", "id", req.ID, "error", err)
		_ = s.aiRepo.UpdateStatus(ctx, req.ID, domain.AIRequestStatusFailed, "", err.Error(), 0)
		return
	}
	if !resp.Success {
		slog.Error("DeerFlow skill returned failure", "id", req.ID, "error", resp.Error)
		_ = s.aiRepo.UpdateStatus(ctx, req.ID, domain.AIRequestStatusFailed, "", resp.Error, 0)
		return
	}

	// Check for immediate result
	resultURL := extractResultURL(resp.Output)
	if resultURL != "" {
		cost := extractCost(resp.Output)
		_ = s.aiRepo.UpdateStatus(ctx, req.ID, domain.AIRequestStatusCompleted, resultURL, "", cost)
		return
	}

	// Async polling if thread_id / job_id is returned
	threadID := resp.ThreadID
	if threadID == "" {
		threadID = extractString(resp.Output, "job_id")
	}
	if threadID == "" {
		slog.Warn("DeerFlow returned no result_url and no thread_id", "id", req.ID)
		_ = s.aiRepo.UpdateStatus(ctx, req.ID, domain.AIRequestStatusFailed, "", "no result or thread_id from DeerFlow", 0)
		return
	}

	// Poll for completion
	pollCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-pollCtx.Done():
			_ = s.aiRepo.UpdateStatus(ctx, req.ID, domain.AIRequestStatusFailed, "", " DeerFlow polling timeout", 0)
			return
		case <-ticker.C:
			statusResp, err := s.pollDeerFlowStatus(ctx, threadID)
			if err != nil {
				slog.Warn("failed to poll DeerFlow status", "id", req.ID, "thread_id", threadID, "error", err)
				continue
			}
			status := extractString(statusResp, "status")
			if status == "completed" || status == "success" {
				resultURL := extractResultURL(statusResp)
				if resultURL == "" {
					resultURL = extractResultURL(resp.Output) // fallback
				}
				cost := extractCost(statusResp)
				_ = s.aiRepo.UpdateStatus(ctx, req.ID, domain.AIRequestStatusCompleted, resultURL, "", cost)
				return
			}
			if status == "failed" || status == "error" {
				errMsg := extractString(statusResp, "error")
				if errMsg == "" {
					errMsg = "DeerFlow processing failed"
				}
				_ = s.aiRepo.UpdateStatus(ctx, req.ID, domain.AIRequestStatusFailed, "", errMsg, 0)
				return
			}
		}
	}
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
func (s *AIService) CallDeerFlowSkill(ctx context.Context, req *DeerFlowSkillRequest) (*DeerFlowSkillResponse, error) {
	url := fmt.Sprintf("%s/api/skills/execute", s.deerflowURL)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to call DeerFlow: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("DeerFlow returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result DeerFlowSkillResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to decode DeerFlow response: %w", err)
	}

	return &result, nil
}

// pollDeerFlowStatus polls DeerFlow for async task status
func (s *AIService) pollDeerFlowStatus(ctx context.Context, threadID string) (map[string]interface{}, error) {
	// Try common status endpoints; DeerFlow may use /api/threads/{id} or /api/skills/execute/status
	endpoints := []string{
		fmt.Sprintf("%s/api/threads/%s", s.deerflowURL, threadID),
		fmt.Sprintf("%s/api/skills/execute/status?thread_id=%s", s.deerflowURL, threadID),
	}

	for _, url := range endpoints {
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			continue
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			var result map[string]interface{}
			if err := json.Unmarshal(body, &result); err == nil {
				return result, nil
			}
		}
	}

	return nil, fmt.Errorf("failed to poll DeerFlow status for thread %s", threadID)
}

func extractResultURL(m map[string]interface{}) string {
	if url, ok := m["result_url"].(string); ok && url != "" {
		return url
	}
	if out, ok := m["output"].(map[string]interface{}); ok {
		return extractResultURL(out)
	}
	if url, ok := m["video_url"].(string); ok {
		return url
	}
	return ""
}

func extractCost(m map[string]interface{}) int64 {
	if c, ok := m["cost"].(float64); ok {
		return int64(c)
	}
	if c, ok := m["cost"].(int64); ok {
		return c
	}
	return 100
}

func extractString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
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
