// Package storage provides community module storage operations
package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"gaas-platform/backend/pkg/storage"
)

// CommunityStorage handles community file storage
type CommunityStorage struct {
	client *storage.Client
	bucket string
}

// NewCommunityStorage creates a new community storage instance
func NewCommunityStorage(client *storage.Client) *CommunityStorage {
	return &CommunityStorage{
		client: client,
		bucket: storage.BucketCommunity,
	}
}

// FileUploadRequest represents a file upload request
type FileUploadRequest struct {
	UserID      string
	TeamID      string
	ChannelID   string
	Filename    string
	Reader      io.Reader
	Size        int64
	ContentType string
}

// UploadFile uploads a community file
func (s *CommunityStorage) UploadFile(ctx context.Context, req *FileUploadRequest) (string, error) {
	// Path: {userID}/{teamID}/{channelID}/{filename}
	subPath := fmt.Sprintf("%s/%s", req.TeamID, req.ChannelID)
	key := storage.GenerateKey(req.UserID, subPath, req.Filename)

	if err := s.client.Upload(ctx, s.bucket, key, req.Reader, req.Size, req.ContentType); err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	return key, nil
}

// UploadAvatar uploads a user avatar
func (s *CommunityStorage) UploadAvatar(ctx context.Context, userID string, data []byte) (string, error) {
	key := storage.GenerateKey(userID, "avatar", "avatar.jpg")

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, "image/jpeg"); err != nil {
		return "", fmt.Errorf("failed to upload avatar: %w", err)
	}

	return key, nil
}

// UploadEmoji uploads a custom emoji
func (s *CommunityStorage) UploadEmoji(ctx context.Context, teamID, emojiName string, data []byte) (string, error) {
	// Emojis are team-scoped but uploaded by admin
	key := fmt.Sprintf("emojis/%s/%s.png", teamID, emojiName)

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, "image/png"); err != nil {
		return "", fmt.Errorf("failed to upload emoji: %w", err)
	}

	return key, nil
}

// DownloadFile downloads a file
func (s *CommunityStorage) DownloadFile(ctx context.Context, userID, key string) (io.ReadCloser, error) {
	// For community, we allow access if user is in the same team/channel
	// Validation should be done at service layer
	return s.client.Download(ctx, s.bucket, key)
}

// DeleteFile deletes a file
func (s *CommunityStorage) DeleteFile(ctx context.Context, userID, key string) error {
	if !storage.ValidateKey(key, userID) {
		return fmt.Errorf("unauthorized: cannot delete other user's file")
	}

	return s.client.Delete(ctx, s.bucket, key)
}

// ListUserFiles lists all files uploaded by a user
func (s *CommunityStorage) ListUserFiles(ctx context.Context, userID string) ([]minio.ObjectInfo, error) {
	return s.client.ListUserObjects(ctx, "community", userID)
}

// ListTeamFiles lists all files in a team
func (s *CommunityStorage) ListTeamFiles(ctx context.Context, teamID string) ([]minio.ObjectInfo, error) {
	prefix := fmt.Sprintf("%s/", teamID)
	return s.client.List(ctx, s.bucket, prefix)
}

// GetFileURL generates a presigned URL
func (s *CommunityStorage) GetFileURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	return s.client.GetURL(ctx, s.bucket, key, expiry)
}

// FileInfo holds file metadata
type FileInfo struct {
	Key          string
	Size         int64
	ContentType  string
	LastModified time.Time
}

// GetFileInfo gets file metadata
func (s *CommunityStorage) GetFileInfo(ctx context.Context, key string) (*FileInfo, error) {
	info, err := s.client.Stat(ctx, s.bucket, key)
	if err != nil {
		return nil, err
	}

	return &FileInfo{
		Key:          info.Key,
		Size:         info.Size,
		ContentType:  info.ContentType,
		LastModified: info.LastModified,
	}, nil
}
