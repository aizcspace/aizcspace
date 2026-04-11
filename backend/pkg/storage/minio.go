// Package storage provides multi-bucket MinIO storage operations
package storage

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Bucket names
const (
	BucketDocuments     = "gaas-documents"
	BucketVideos        = "gaas-videos"
	BucketCommunity     = "gaas-community"
	BucketAds           = "gaas-ads"
	BucketAvatars       = "gaas-avatars"
	BucketSystem        = "gaas-system"
	BucketWorkflows     = "gaas-workflows"
	BucketAgentData     = "gaas-agent-data"
	BucketAgentConv     = "gaas-agent-conversations"
	BucketChatLogs      = "gaas-chat-logs"
	BucketEcommerce     = "gaas-ecommerce"
	BucketTrainingData  = "gaas-training-data"
	BucketFinancial     = "gaas-financial"
	BucketMarketing     = "gaas-marketing"
)

// CategoryToBucket maps category to bucket name
var CategoryToBucket = map[string]string{
	"documents":      BucketDocuments,
	"videos":         BucketVideos,
	"community":      BucketCommunity,
	"ads":            BucketAds,
	"avatars":        BucketAvatars,
	"system":         BucketSystem,
	"workflows":      BucketWorkflows,
	"agent-data":     BucketAgentData,
	"agent-conv":     BucketAgentConv,
	"chat-logs":      BucketChatLogs,
	"ecommerce":      BucketEcommerce,
	"training-data":  BucketTrainingData,
	"financial":      BucketFinancial,
	"marketing":      BucketMarketing,
}

// Client wraps MinIO operations with multi-bucket support
type Client struct {
	client   *minio.Client
	endpoint string
	useSSL   bool
}

// Config holds MinIO configuration
type Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	UseSSL    bool
}

// NewClient creates a new MinIO storage client
func NewClient(cfg *Config) (*Client, error) {
	minioClient, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	// Ensure all buckets exist
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	buckets := []string{
		BucketDocuments,
		BucketVideos,
		BucketCommunity,
		BucketAds,
		BucketAvatars,
		BucketSystem,
		BucketWorkflows,
		BucketAgentData,
		BucketAgentConv,
		BucketChatLogs,
		BucketEcommerce,
		BucketTrainingData,
		BucketFinancial,
		BucketMarketing,
	}

	for _, bucket := range buckets {
		exists, err := minioClient.BucketExists(ctx, bucket)
		if err != nil {
			return nil, fmt.Errorf("failed to check bucket %s: %w", bucket, err)
		}

		if !exists {
			if err := minioClient.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
				return nil, fmt.Errorf("failed to create bucket %s: %w", bucket, err)
			}
		}
	}

	return &Client{
		client:   minioClient,
		endpoint: cfg.Endpoint,
		useSSL:   cfg.UseSSL,
	}, nil
}

// GenerateKey generates a user-isolated storage key
// Format: {userID}/{subPath}/{filename}
func GenerateKey(userID, subPath, filename string) string {
	safeFilename := sanitizeFilename(filename)

	if subPath != "" {
		return fmt.Sprintf("%s/%s/%s", userID, subPath, safeFilename)
	}
	return fmt.Sprintf("%s/%s", userID, safeFilename)
}

// ValidateKey checks if storage key belongs to user
func ValidateKey(key, userID string) bool {
	parts := strings.Split(key, "/")
	if len(parts) < 1 {
		return false
	}
	return parts[0] == userID
}

// Upload uploads data to specified bucket
func (c *Client) Upload(ctx context.Context, bucket, key string, reader io.Reader, size int64, contentType string) error {
	_, err := c.client.PutObject(ctx, bucket, key, reader, size,
		minio.PutObjectOptions{ContentType: contentType})
	return err
}

// UploadBytes uploads byte slice
func (c *Client) UploadBytes(ctx context.Context, bucket, key string, data []byte, contentType string) error {
	return c.Upload(ctx, bucket, key, strings.NewReader(string(data)), int64(len(data)), contentType)
}

// UploadByCategory uploads to bucket determined by category
func (c *Client) UploadByCategory(ctx context.Context, category, userID, subPath, filename string, reader io.Reader, size int64, contentType string) (string, error) {
	bucket, ok := CategoryToBucket[category]
	if !ok {
		bucket = BucketSystem
	}

	key := GenerateKey(userID, subPath, filename)
	if err := c.Upload(ctx, bucket, key, reader, size, contentType); err != nil {
		return "", err
	}

	return key, nil
}

// Download downloads from specified bucket
func (c *Client) Download(ctx context.Context, bucket, key string) (io.ReadCloser, error) {
	obj, err := c.client.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	return obj, nil
}

// DownloadBytes downloads as bytes
func (c *Client) DownloadBytes(ctx context.Context, bucket, key string) ([]byte, error) {
	obj, err := c.Download(ctx, bucket, key)
	if err != nil {
		return nil, err
	}
	defer obj.Close()

	// Use StatObject to get size before reading
	info, err := c.client.StatObject(ctx, bucket, key, minio.StatObjectOptions{})
	if err != nil {
		return nil, err
	}

	data := make([]byte, info.Size)
	_, err = obj.Read(data)
	if err != nil && err != io.EOF {
		return nil, err
	}

	return data, nil
}

// Delete deletes an object
func (c *Client) Delete(ctx context.Context, bucket, key string) error {
	return c.client.RemoveObject(ctx, bucket, key, minio.RemoveObjectOptions{})
}

// DeleteByCategory deletes from category bucket
func (c *Client) DeleteByCategory(ctx context.Context, category, userID, key string) error {
	// Validate ownership
	if !ValidateKey(key, userID) {
		return fmt.Errorf("unauthorized: cannot delete other user's file")
	}

	bucket, ok := CategoryToBucket[category]
	if !ok {
		bucket = BucketSystem
	}

	return c.Delete(ctx, bucket, key)
}

// List lists objects in bucket with prefix
func (c *Client) List(ctx context.Context, bucket, prefix string) ([]minio.ObjectInfo, error) {
	var objects []minio.ObjectInfo
	objectCh := c.client.ListObjects(ctx, bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	})

	for object := range objectCh {
		if object.Err != nil {
			return nil, object.Err
		}
		objects = append(objects, object)
	}
	return objects, nil
}

// ListUserObjects lists all objects for a user in a category
func (c *Client) ListUserObjects(ctx context.Context, category, userID string) ([]minio.ObjectInfo, error) {
	bucket, ok := CategoryToBucket[category]
	if !ok {
		bucket = BucketSystem
	}

	prefix := fmt.Sprintf("%s/", userID)
	return c.List(ctx, bucket, prefix)
}

// GetURL generates presigned URL
func (c *Client) GetURL(ctx context.Context, bucket, key string, expiry time.Duration) (string, error) {
	url, err := c.client.PresignedGetObject(ctx, bucket, key, expiry, nil)
	if err != nil {
		return "", err
	}
	return url.String(), nil
}

// Copy copies an object within same bucket or cross-bucket
func (c *Client) Copy(ctx context.Context, srcBucket, srcKey, dstBucket, dstKey string) error {
	srcOpts := minio.CopySrcOptions{
		Bucket: srcBucket,
		Object: srcKey,
	}
	dstOpts := minio.CopyDestOptions{
		Bucket: dstBucket,
		Object: dstKey,
	}
	_, err := c.client.CopyObject(ctx, dstOpts, srcOpts)
	return err
}

// Stat gets object info
func (c *Client) Stat(ctx context.Context, bucket, key string) (minio.ObjectInfo, error) {
	return c.client.StatObject(ctx, bucket, key, minio.StatObjectOptions{})
}

// GetBucketForCategory returns bucket name for category
func GetBucketForCategory(category string) string {
	if bucket, ok := CategoryToBucket[category]; ok {
		return bucket
	}
	return BucketSystem
}

// sanitizeFilename removes dangerous characters
func sanitizeFilename(filename string) string {
	filename = filepath.Base(filename)
	filename = strings.ReplaceAll(filename, "..", "_")
	filename = strings.ReplaceAll(filename, "/", "_")
	filename = strings.ReplaceAll(filename, "\\", "_")
	return filename
}
