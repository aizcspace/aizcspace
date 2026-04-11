// Package storage provides ad system storage operations
package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"gaas-platform/backend/pkg/storage"
)

// AdStorage handles advertisement creative storage
type AdStorage struct {
	client *storage.Client
	bucket string
}

// NewAdStorage creates a new ad storage instance
func NewAdStorage(client *storage.Client) *AdStorage {
	return &AdStorage{
		client: client,
		bucket: storage.BucketAds,
	}
}

// CreativeUploadRequest represents a creative upload request
type CreativeUploadRequest struct {
	AdvertiserID string
	CampaignID   string
	AdID         string
	Filename     string
	Reader       io.Reader
	Size         int64
	ContentType  string
	CreativeType string // image, video, html
}

// UploadCreative uploads an ad creative
func (s *AdStorage) UploadCreative(ctx context.Context, req *CreativeUploadRequest) (string, error) {
	// Path: {advertiserID}/campaigns/{campaignID}/{adID}/{filename}
	subPath := fmt.Sprintf("campaigns/%s/%s", req.CampaignID, req.AdID)
	key := storage.GenerateKey(req.AdvertiserID, subPath, req.Filename)

	if err := s.client.Upload(ctx, s.bucket, key, req.Reader, req.Size, req.ContentType); err != nil {
		return "", fmt.Errorf("failed to upload creative: %w", err)
	}

	return key, nil
}

// UploadImageCreative uploads an image ad creative
func (s *AdStorage) UploadImageCreative(ctx context.Context, advertiserID, campaignID, adID string, data []byte, ext string) (string, error) {
	filename := fmt.Sprintf("creative.%s", ext)
	subPath := fmt.Sprintf("campaigns/%s/%s", campaignID, adID)
	key := storage.GenerateKey(advertiserID, subPath, filename)

	contentType := fmt.Sprintf("image/%s", ext)
	if ext == "jpg" {
		contentType = "image/jpeg"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload image creative: %w", err)
	}

	return key, nil
}

// UploadVideoCreative uploads a video ad creative
func (s *AdStorage) UploadVideoCreative(ctx context.Context, advertiserID, campaignID, adID string, reader io.Reader, size int64, format string) (string, error) {
	filename := fmt.Sprintf("creative.%s", format)
	subPath := fmt.Sprintf("campaigns/%s/%s", campaignID, adID)
	key := storage.GenerateKey(advertiserID, subPath, filename)

	contentType := fmt.Sprintf("video/%s", format)

	if err := s.client.Upload(ctx, s.bucket, key, reader, size, contentType); err != nil {
		return "", fmt.Errorf("failed to upload video creative: %w", err)
	}

	return key, nil
}

// UploadHTMLCreative uploads an HTML5 ad creative
func (s *AdStorage) UploadHTMLCreative(ctx context.Context, advertiserID, campaignID, adID string, data []byte) (string, error) {
	filename := "creative.html"
	subPath := fmt.Sprintf("campaigns/%s/%s", campaignID, adID)
	key := storage.GenerateKey(advertiserID, subPath, filename)

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, "text/html"); err != nil {
		return "", fmt.Errorf("failed to upload HTML creative: %w", err)
	}

	return key, nil
}

// DownloadCreative downloads a creative
func (s *AdStorage) DownloadCreative(ctx context.Context, advertiserID, key string) (io.ReadCloser, error) {
	if !storage.ValidateKey(key, advertiserID) {
		return nil, fmt.Errorf("unauthorized access to creative")
	}

	return s.client.Download(ctx, s.bucket, key)
}

// DeleteCreative deletes a creative
func (s *AdStorage) DeleteCreative(ctx context.Context, advertiserID, key string) error {
	if !storage.ValidateKey(key, advertiserID) {
		return fmt.Errorf("unauthorized: cannot delete other advertiser's creative")
	}

	return s.client.Delete(ctx, s.bucket, key)
}

// ListCampaignCreatives lists all creatives for a campaign
func (s *AdStorage) ListCampaignCreatives(ctx context.Context, advertiserID, campaignID string) ([]minio.ObjectInfo, error) {
	prefix := fmt.Sprintf("%s/campaigns/%s/", advertiserID, campaignID)
	return s.client.List(ctx, s.bucket, prefix)
}

// ListAdvertiserCreatives lists all creatives for an advertiser
func (s *AdStorage) ListAdvertiserCreatives(ctx context.Context, advertiserID string) ([]minio.ObjectInfo, error) {
	return s.client.ListUserObjects(ctx, "ads", advertiserID)
}

// GetCreativeURL generates a presigned URL for creative access
func (s *AdStorage) GetCreativeURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	return s.client.GetURL(ctx, s.bucket, key, expiry)
}

// CreativeInfo holds creative metadata
type CreativeInfo struct {
	Key          string
	Size         int64
	ContentType  string
	LastModified time.Time
	ETag         string
}

// GetCreativeInfo gets creative metadata
func (s *AdStorage) GetCreativeInfo(ctx context.Context, key string) (*CreativeInfo, error) {
	info, err := s.client.Stat(ctx, s.bucket, key)
	if err != nil {
		return nil, err
	}

	return &CreativeInfo{
		Key:          info.Key,
		Size:         info.Size,
		ContentType:  info.ContentType,
		LastModified: info.LastModified,
		ETag:         info.ETag,
	}, nil
}

// ArchiveCampaign moves campaign creatives to archive
func (s *AdStorage) ArchiveCampaign(ctx context.Context, advertiserID, campaignID string) error {
	// List all creatives in campaign
	creatives, err := s.ListCampaignCreatives(ctx, advertiserID, campaignID)
	if err != nil {
		return err
	}

	// Copy to archive and delete original
	for _, creative := range creatives {
		archiveKey := fmt.Sprintf("%s/archive/%s", advertiserID, creative.Key)
		if err := s.client.Copy(ctx, s.bucket, creative.Key, s.bucket, archiveKey); err != nil {
			return fmt.Errorf("failed to archive creative %s: %w", creative.Key, err)
		}
		if err := s.client.Delete(ctx, s.bucket, creative.Key); err != nil {
			return fmt.Errorf("failed to delete original creative %s: %w", creative.Key, err)
		}
	}

	return nil
}
