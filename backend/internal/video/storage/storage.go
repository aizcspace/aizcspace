// Package storage provides video workbench storage operations
package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"gaas-platform/backend/pkg/storage"
)

// VideoStorage handles video-related storage operations
type VideoStorage struct {
	client *storage.Client
	bucket string
}

// NewVideoStorage creates a new video storage instance
func NewVideoStorage(client *storage.Client) *VideoStorage {
	return &VideoStorage{
		client: client,
		bucket: storage.BucketVideos,
	}
}

// AssetUploadRequest represents an asset upload request
type AssetUploadRequest struct {
	UserID      string
	ProjectID   string
	Filename    string
	Reader      io.Reader
	Size        int64
	ContentType string
	AssetType   string // video, image, audio, font, effect
}

// UploadAsset uploads a video asset
func (s *VideoStorage) UploadAsset(ctx context.Context, req *AssetUploadRequest) (string, error) {
	subPath := fmt.Sprintf("assets/%s", req.AssetType)
	key := storage.GenerateKey(req.UserID, subPath, req.Filename)

	if err := s.client.Upload(ctx, s.bucket, key, req.Reader, req.Size, req.ContentType); err != nil {
		return "", fmt.Errorf("failed to upload asset: %w", err)
	}

	return key, nil
}

// UploadProjectFile uploads a project file
func (s *VideoStorage) UploadProjectFile(ctx context.Context, userID, projectID, filename string, data []byte) (string, error) {
	subPath := fmt.Sprintf("projects/%s", projectID)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := "application/json"
	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload project file: %w", err)
	}

	return key, nil
}

// UploadRenderOutput uploads rendered video output
func (s *VideoStorage) UploadRenderOutput(ctx context.Context, userID, projectID, filename string, reader io.Reader, size int64, contentType string) (string, error) {
	subPath := fmt.Sprintf("renders/%s", projectID)
	key := storage.GenerateKey(userID, subPath, filename)

	if err := s.client.Upload(ctx, s.bucket, key, reader, size, contentType); err != nil {
		return "", fmt.Errorf("failed to upload render: %w", err)
	}

	return key, nil
}

// UploadThumbnail uploads a thumbnail
func (s *VideoStorage) UploadThumbnail(ctx context.Context, userID, assetID string, data []byte) (string, error) {
	filename := fmt.Sprintf("%s.jpg", assetID)
	key := storage.GenerateKey(userID, "thumbnails", filename)

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, "image/jpeg"); err != nil {
		return "", fmt.Errorf("failed to upload thumbnail: %w", err)
	}

	return key, nil
}

// DownloadAsset downloads an asset
func (s *VideoStorage) DownloadAsset(ctx context.Context, userID, key string) (io.ReadCloser, error) {
	if !storage.ValidateKey(key, userID) {
		return nil, fmt.Errorf("unauthorized access to asset")
	}

	return s.client.Download(ctx, s.bucket, key)
}

// DeleteAsset deletes an asset
func (s *VideoStorage) DeleteAsset(ctx context.Context, userID, key string) error {
	if !storage.ValidateKey(key, userID) {
		return fmt.Errorf("unauthorized: cannot delete other user's asset")
	}

	return s.client.Delete(ctx, s.bucket, key)
}

// ListUserAssets lists all assets for a user
func (s *VideoStorage) ListUserAssets(ctx context.Context, userID string) ([]minio.ObjectInfo, error) {
	return s.client.ListUserObjects(ctx, "videos", userID)
}

// GetAssetURL generates a presigned URL for asset access
func (s *VideoStorage) GetAssetURL(ctx context.Context, userID, key string, expiry time.Duration) (string, error) {
	if !storage.ValidateKey(key, userID) {
		return "", fmt.Errorf("unauthorized access to asset")
	}

	return s.client.GetURL(ctx, s.bucket, key, expiry)
}

// AssetInfo holds asset metadata
type AssetInfo struct {
	Key          string
	Size         int64
	ContentType  string
	LastModified time.Time
	ETag         string
}

// GetAssetInfo gets asset metadata
func (s *VideoStorage) GetAssetInfo(ctx context.Context, userID, key string) (*AssetInfo, error) {
	if !storage.ValidateKey(key, userID) {
		return nil, fmt.Errorf("unauthorized access to asset")
	}

	info, err := s.client.Stat(ctx, s.bucket, key)
	if err != nil {
		return nil, err
	}

	return &AssetInfo{
		Key:          info.Key,
		Size:         info.Size,
		ContentType:  info.ContentType,
		LastModified: info.LastModified,
		ETag:         info.ETag,
	}, nil
}

// CopyAsset copies an asset within the same user's storage
func (s *VideoStorage) CopyAsset(ctx context.Context, userID, srcKey, dstSubPath, dstFilename string) (string, error) {
	if !storage.ValidateKey(srcKey, userID) {
		return "", fmt.Errorf("unauthorized access to source asset")
	}

	dstKey := storage.GenerateKey(userID, dstSubPath, dstFilename)

	if err := s.client.Copy(ctx, s.bucket, srcKey, s.bucket, dstKey); err != nil {
		return "", fmt.Errorf("failed to copy asset: %w", err)
	}

	return dstKey, nil
}
