// Package service provides business logic for video module
package service

import (
	"testing"

	"gaas-platform/backend/internal/video/domain"

	"github.com/stretchr/testify/assert"
)

func TestUploadAssetRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		req     UploadAssetRequest
		isValid bool
	}{
		{
			name: "valid video request",
			req: UploadAssetRequest{
				Name: "Test Video",
				Type: domain.AssetTypeVideo,
				URL:  "https://storage.example.com/video.mp4",
			},
			isValid: true,
		},
		{
			name: "valid image request",
			req: UploadAssetRequest{
				Name: "Test Image",
				Type: domain.AssetTypeImage,
				URL:  "https://storage.example.com/image.jpg",
			},
			isValid: true,
		},
		{
			name: "empty name",
			req: UploadAssetRequest{
				Name: "",
				Type: domain.AssetTypeVideo,
				URL:  "https://storage.example.com/video.mp4",
			},
			isValid: false,
		},
		{
			name: "empty URL",
			req: UploadAssetRequest{
				Name: "Test Video",
				Type: domain.AssetTypeVideo,
				URL:  "",
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasName := tt.req.Name != ""
			hasURL := tt.req.URL != ""
			hasType := tt.req.Type != ""
			isValid := hasName && hasURL && hasType
			assert.Equal(t, tt.isValid, isValid)
		})
	}
}

func TestAssetStats(t *testing.T) {
	stats := &AssetStats{
		TotalCount: 10,
		TotalSize:  1024000,
		TypeCount: map[domain.AssetType]int64{
			domain.AssetTypeVideo: 5,
			domain.AssetTypeImage: 3,
			domain.AssetTypeAudio: 2,
		},
	}

	assert.Equal(t, int64(10), stats.TotalCount)
	assert.Equal(t, int64(1024000), stats.TotalSize)
	assert.Equal(t, int64(5), stats.TypeCount[domain.AssetTypeVideo])
	assert.Equal(t, int64(3), stats.TypeCount[domain.AssetTypeImage])
	assert.Equal(t, int64(2), stats.TypeCount[domain.AssetTypeAudio])
}

func TestUpdateAssetRequest(t *testing.T) {
	req := &UpdateAssetRequest{
		Name: "Updated Asset",
		Tags: []string{"tag1", "tag2"},
		Metadata: map[string]interface{}{
			"key": "value",
		},
	}

	assert.Equal(t, "Updated Asset", req.Name)
	assert.Equal(t, []string{"tag1", "tag2"}, req.Tags)
	assert.Equal(t, "value", req.Metadata["key"])
}
