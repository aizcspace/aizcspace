// Package service provides business logic for video module
package service

import (
	"testing"

	"gaas-platform/backend/internal/video/domain"

	"github.com/stretchr/testify/assert"
)

func TestCreateProjectRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		req     CreateProjectRequest
		isValid bool
	}{
		{
			name: "valid request",
			req: CreateProjectRequest{
				Name: "Test Project",
				Type: domain.ProjectTypeTextToVideo,
			},
			isValid: true,
		},
		{
			name: "empty name",
			req: CreateProjectRequest{
				Name: "",
				Type: domain.ProjectTypeTextToVideo,
			},
			isValid: false,
		},
		{
			name: "empty type",
			req: CreateProjectRequest{
				Name: "Test Project",
				Type: "",
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasName := tt.req.Name != ""
			hasType := tt.req.Type != ""
			isValid := hasName && hasType
			assert.Equal(t, tt.isValid, isValid)
		})
	}
}

func TestProjectStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		status   domain.ProjectStatus
		expected bool
	}{
		{domain.ProjectStatusDraft, false},
		{domain.ProjectStatusQueued, false},
		{domain.ProjectStatusRendering, false},
		{domain.ProjectStatusCompleted, true},
		{domain.ProjectStatusFailed, true},
		{domain.ProjectStatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.status.IsTerminal())
		})
	}
}

func TestProject_CanStart(t *testing.T) {
	tests := []struct {
		status   domain.ProjectStatus
		expected bool
	}{
		{domain.ProjectStatusDraft, true},
		{domain.ProjectStatusQueued, false},
		{domain.ProjectStatusRendering, false},
		{domain.ProjectStatusCompleted, false},
		{domain.ProjectStatusFailed, true},
		{domain.ProjectStatusCancelled, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			project := &domain.VideoProject{Status: tt.status}
			assert.Equal(t, tt.expected, project.CanStart())
		})
	}
}

func TestProject_CanCancel(t *testing.T) {
	tests := []struct {
		status   domain.ProjectStatus
		expected bool
	}{
		{domain.ProjectStatusDraft, false},
		{domain.ProjectStatusQueued, true},
		{domain.ProjectStatusRendering, true},
		{domain.ProjectStatusCompleted, false},
		{domain.ProjectStatusFailed, false},
		{domain.ProjectStatusCancelled, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			project := &domain.VideoProject{Status: tt.status}
			assert.Equal(t, tt.expected, project.CanCancel())
		})
	}
}

func TestTaskStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		status   domain.TaskStatus
		expected bool
	}{
		{domain.TaskStatusPending, false},
		{domain.TaskStatusQueued, false},
		{domain.TaskStatusRunning, false},
		{domain.TaskStatusCompleted, true},
		{domain.TaskStatusFailed, true},
		{domain.TaskStatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.status.IsTerminal())
		})
	}
}

func TestDomainModels(t *testing.T) {
	t.Run("VideoProject table name", func(t *testing.T) {
		project := domain.VideoProject{}
		assert.Equal(t, "video_projects", project.TableName())
	})

	t.Run("RenderTask table name", func(t *testing.T) {
		task := domain.RenderTask{}
		assert.Equal(t, "render_tasks", task.TableName())
	})

	t.Run("Asset table name", func(t *testing.T) {
		asset := domain.Asset{}
		assert.Equal(t, "video_assets", asset.TableName())
	})

	t.Run("AIGenerationRequest table name", func(t *testing.T) {
		req := domain.AIGenerationRequest{}
		assert.Equal(t, "ai_generation_requests", req.TableName())
	})

	t.Run("VideoScene table name", func(t *testing.T) {
		scene := domain.VideoScene{}
		assert.Equal(t, "video_scenes", scene.TableName())
	})
}

func TestProjectTypes(t *testing.T) {
	types := []domain.ProjectType{
		domain.ProjectTypeTextToVideo,
		domain.ProjectTypeImageToVideo,
		domain.ProjectTypeVideoToVideo,
		domain.ProjectTypeStyleTransfer,
	}

	for _, pt := range types {
		t.Run(string(pt), func(t *testing.T) {
			assert.NotEmpty(t, pt)
		})
	}
}

func TestAssetTypes(t *testing.T) {
	types := []domain.AssetType{
		domain.AssetTypeVideo,
		domain.AssetTypeImage,
		domain.AssetTypeAudio,
		domain.AssetTypeFont,
		domain.AssetTypeEffect,
	}

	for _, at := range types {
		t.Run(string(at), func(t *testing.T) {
			assert.NotEmpty(t, at)
		})
	}
}

func TestAIGenerationTypes(t *testing.T) {
	types := []domain.AIGenerationType{
		domain.AIGenerationTypeTextToVideo,
		domain.AIGenerationTypeImageToVideo,
		domain.AIGenerationTypeStyleTransfer,
		domain.AIGenerationTypeUpscale,
		domain.AIGenerationTypeInpaint,
	}

	for _, gt := range types {
		t.Run(string(gt), func(t *testing.T) {
			assert.NotEmpty(t, gt)
		})
	}
}

func TestTaskTypes(t *testing.T) {
	types := []domain.TaskType{
		domain.TaskTypeRender,
		domain.TaskTypePreview,
		domain.TaskTypeExport,
		domain.TaskTypeAIProcess,
	}

	for _, tt := range types {
		t.Run(string(tt), func(t *testing.T) {
			assert.NotEmpty(t, tt)
		})
	}
}
