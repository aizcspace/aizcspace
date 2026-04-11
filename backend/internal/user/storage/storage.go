// Package storage provides user module storage operations (avatars, profiles)
package storage

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/pkg/storage"
)

// UserStorage handles user-related storage (avatars, profile images)
type UserStorage struct {
	client *storage.Client
	bucket string
}

// NewUserStorage creates a new user storage instance
func NewUserStorage(client *storage.Client) *UserStorage {
	return &UserStorage{
		client: client,
		bucket: storage.BucketAvatars,
	}
}

// UploadAvatar uploads a user avatar
func (s *UserStorage) UploadAvatar(ctx context.Context, userID string, data []byte, format string) (string, error) {
	filename := fmt.Sprintf("avatar.%s", format)
	key := storage.GenerateKey(userID, "profile", filename)

	contentType := fmt.Sprintf("image/%s", format)
	if format == "jpg" || format == "jpeg" {
		contentType = "image/jpeg"
	} else if format == "png" {
		contentType = "image/png"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload avatar: %w", err)
	}

	return key, nil
}

// UploadProfileCover uploads a profile cover image
func (s *UserStorage) UploadProfileCover(ctx context.Context, userID string, data []byte, format string) (string, error) {
	filename := fmt.Sprintf("cover.%s", format)
	key := storage.GenerateKey(userID, "profile", filename)

	contentType := fmt.Sprintf("image/%s", format)
	if format == "jpg" || format == "jpeg" {
		contentType = "image/jpeg"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload cover: %w", err)
	}

	return key, nil
}

// UploadProfileImage uploads a profile gallery image
func (s *UserStorage) UploadProfileImage(ctx context.Context, userID, imageID string, data []byte, format string) (string, error) {
	filename := fmt.Sprintf("%s.%s", imageID, format)
	key := storage.GenerateKey(userID, "gallery", filename)

	contentType := fmt.Sprintf("image/%s", format)
	if format == "jpg" || format == "jpeg" {
		contentType = "image/jpeg"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload profile image: %w", err)
	}

	return key, nil
}

// DownloadAvatar downloads a user avatar
func (s *UserStorage) DownloadAvatar(ctx context.Context, userID string) ([]byte, error) {
	// Try different formats
	formats := []string{"jpg", "png", "jpeg"}
	for _, format := range formats {
		key := storage.GenerateKey(userID, "profile", fmt.Sprintf("avatar.%s", format))
		data, err := s.client.DownloadBytes(ctx, s.bucket, key)
		if err == nil {
			return data, nil
		}
	}

	return nil, fmt.Errorf("avatar not found for user %s", userID)
}

// DeleteAvatar deletes a user avatar
func (s *UserStorage) DeleteAvatar(ctx context.Context, userID string) error {
	formats := []string{"jpg", "png", "jpeg"}
	for _, format := range formats {
		key := storage.GenerateKey(userID, "profile", fmt.Sprintf("avatar.%s", format))
		s.client.Delete(ctx, s.bucket, key) // Ignore errors
	}

	return nil
}

// DeleteProfileImage deletes a profile gallery image
func (s *UserStorage) DeleteProfileImage(ctx context.Context, userID, imageID string) error {
	formats := []string{"jpg", "png", "jpeg"}
	for _, format := range formats {
		key := storage.GenerateKey(userID, "gallery", fmt.Sprintf("%s.%s", imageID, format))
		s.client.Delete(ctx, s.bucket, key) // Ignore errors
	}

	return nil
}

// GetAvatarURL generates a presigned URL for avatar
func (s *UserStorage) GetAvatarURL(ctx context.Context, userID string, expiry time.Duration) (string, error) {
	// Try different formats
	formats := []string{"jpg", "png", "jpeg"}
	for _, format := range formats {
		key := storage.GenerateKey(userID, "profile", fmt.Sprintf("avatar.%s", format))
		url, err := s.client.GetURL(ctx, s.bucket, key, expiry)
		if err == nil {
			return url, nil
		}
	}

	return "", fmt.Errorf("avatar not found for user %s", userID)
}

// GetProfileImageURL generates a presigned URL for profile image
func (s *UserStorage) GetProfileImageURL(ctx context.Context, userID, imageID string, expiry time.Duration) (string, error) {
	formats := []string{"jpg", "png", "jpeg"}
	for _, format := range formats {
		key := storage.GenerateKey(userID, "gallery", fmt.Sprintf("%s.%s", imageID, format))
		url, err := s.client.GetURL(ctx, s.bucket, key, expiry)
		if err == nil {
			return url, nil
		}
	}

	return "", fmt.Errorf("profile image not found")
}

// ListUserGallery lists all gallery images for a user
func (s *UserStorage) ListUserGallery(ctx context.Context, userID string) ([]string, error) {
	prefix := fmt.Sprintf("%s/gallery/", userID)
	objects, err := s.client.List(ctx, s.bucket, prefix)
	if err != nil {
		return nil, err
	}

	var keys []string
	for _, obj := range objects {
		keys = append(keys, obj.Key)
	}

	return keys, nil
}

// AvatarInfo holds avatar metadata
type AvatarInfo struct {
	Key          string
	Size         int64
	ContentType  string
	LastModified time.Time
	Format       string
}

// GetAvatarInfo gets avatar metadata
func (s *UserStorage) GetAvatarInfo(ctx context.Context, userID string) (*AvatarInfo, error) {
	formats := []string{"jpg", "png", "jpeg"}
	for _, format := range formats {
		key := storage.GenerateKey(userID, "profile", fmt.Sprintf("avatar.%s", format))
		info, err := s.client.Stat(ctx, s.bucket, key)
		if err == nil {
			return &AvatarInfo{
				Key:          info.Key,
				Size:         info.Size,
				ContentType:  info.ContentType,
				LastModified: info.LastModified,
				Format:       format,
			}, nil
		}
	}

	return nil, fmt.Errorf("avatar not found for user %s", userID)
}
