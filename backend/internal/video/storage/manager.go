package storage

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// StorageManager 存储管理器
type StorageManager struct {
	LocalStorage  LocalStorage
	RemoteStorage RemoteStorage
	CDN           CDNProvider
	Cache         CacheManager
	Config        StorageConfig
}

// StorageConfig 存储配置
type StorageConfig struct {
	LocalPath      string
	BucketName     string
	Region         string
	CDNEnabled     bool
	CDNBaseURL     string
	CacheEnabled   bool
	CacheDuration  time.Duration
	MaxFileSize    int64
	AllowedFormats []string
}

// LocalStorage 本地存储接口
type LocalStorage interface {
	Save(ctx context.Context, data []byte, path string) error
	Load(ctx context.Context, path string) ([]byte, error)
	Delete(ctx context.Context, path string) error
	Exists(ctx context.Context, path string) bool
}

// RemoteStorage 远程存储接口 (S3/MinIO/等)
type RemoteStorage interface {
	Upload(ctx context.Context, data []byte, key string) (string, error)
	Download(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
	GetURL(ctx context.Context, key string, expiry time.Duration) (string, error)
}

// CDNProvider CDN提供商接口
type CDNProvider interface {
	Invalidate(ctx context.Context, keys []string) error
	Prefetch(ctx context.Context, urls []string) error
	GetEdgeURL(ctx context.Context, key string) string
}

// CacheManager 缓存管理器接口
type CacheManager interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, data []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

// StoreVideo 存储视频
func (sm *StorageManager) StoreVideo(ctx context.Context, data []byte, filename string) (*VideoStorageResult, error) {
	// 1. 验证文件
	if err := sm.validateFile(data, filename); err != nil {
		return nil, err
	}

	result := &VideoStorageResult{}

	// 2. 生成存储路径
	key := sm.generateKey(filename)

	// 3. 上传到远程存储
	remoteURL, err := sm.RemoteStorage.Upload(ctx, data, key)
	if err != nil {
		return nil, fmt.Errorf("upload failed: %w", err)
	}
	result.RemoteURL = remoteURL
	result.Key = key

	// 4. 获取CDN URL (如果启用)
	if sm.Config.CDNEnabled {
		result.CDNURL = sm.CDN.GetEdgeURL(ctx, key)
	}

	// 5. 缓存到本地 (如果启用)
	if sm.Config.CacheEnabled {
		cacheKey := sm.getCacheKey(key)
		sm.Cache.Set(ctx, cacheKey, data, sm.Config.CacheDuration)
	}

	result.Size = int64(len(data))
	result.StoredAt = time.Now()

	return result, nil
}

// GetVideo 获取视频
func (sm *StorageManager) GetVideo(ctx context.Context, key string) ([]byte, error) {
	// 1. 尝试从缓存获取
	if sm.Config.CacheEnabled {
		cacheKey := sm.getCacheKey(key)
		data, err := sm.Cache.Get(ctx, cacheKey)
		if err == nil && data != nil {
			return data, nil
		}
	}

	// 2. 从远程存储下载
	data, err := sm.RemoteStorage.Download(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("download failed: %w", err)
	}

	// 3. 缓存结果
	if sm.Config.CacheEnabled {
		cacheKey := sm.getCacheKey(key)
		sm.Cache.Set(ctx, cacheKey, data, sm.Config.CacheDuration)
	}

	return data, nil
}

// DeleteVideo 删除视频
func (sm *StorageManager) DeleteVideo(ctx context.Context, key string) error {
	// 1. 从远程存储删除
	if err := sm.RemoteStorage.Delete(ctx, key); err != nil {
		return fmt.Errorf("delete failed: %w", err)
	}

	// 2. 清除缓存
	if sm.Config.CacheEnabled {
		cacheKey := sm.getCacheKey(key)
		sm.Cache.Delete(ctx, cacheKey)
	}

	// 3. CDN失效 (如果启用)
	if sm.Config.CDNEnabled {
		sm.CDN.Invalidate(ctx, []string{key})
	}

	return nil
}

// GetVideoURL 获取视频URL
func (sm *StorageManager) GetVideoURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	if sm.Config.CDNEnabled {
		return sm.CDN.GetEdgeURL(ctx, key), nil
	}
	return sm.RemoteStorage.GetURL(ctx, key, expiry)
}

// validateFile 验证文件
func (sm *StorageManager) validateFile(data []byte, filename string) error {
	// 检查文件大小
	if int64(len(data)) > sm.Config.MaxFileSize {
		return fmt.Errorf("file too large: %d > %d", len(data), sm.Config.MaxFileSize)
	}

	// 检查文件格式
	if len(sm.Config.AllowedFormats) > 0 {
		ext := strings.ToLower(filepath.Ext(filename))
		if ext == "" {
			return fmt.Errorf("file extension required")
		}
		allowed := false
		for _, format := range sm.Config.AllowedFormats {
			if strings.EqualFold(ext, format) || strings.EqualFold(ext, "."+format) {
				allowed = true
				break
			}
		}
		if !allowed {
			return fmt.Errorf("file format not allowed: %s", ext)
		}
	}

	return nil
}

// generateKey 生成存储键
func (sm *StorageManager) generateKey(filename string) string {
	// 生成唯一键: timestamp/random/filename
	return fmt.Sprintf("%d/%s/%s", time.Now().Unix(), generateRandomString(8), filename)
}

// getCacheKey 获取缓存键
func (sm *StorageManager) getCacheKey(key string) string {
	return fmt.Sprintf("video:%s", key)
}

// generateRandomString 生成随机字符串
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based string on error
		return fmt.Sprintf("%d", time.Now().UnixNano())[:length]
	}
	for i := range b {
		b[i] = charset[b[i]%byte(len(charset))]
	}
	return string(b)
}

// VideoStorageResult 视频存储结果
type VideoStorageResult struct {
	Key       string    `json:"key"`
	RemoteURL string    `json:"remote_url"`
	CDNURL    string    `json:"cdn_url,omitempty"`
	Size      int64     `json:"size"`
	StoredAt  time.Time `json:"stored_at"`
}

// TempStorage 临时存储
type TempStorage struct {
	BasePath string
	TTL      time.Duration
}

// SaveTemp 保存临时文件
func (ts *TempStorage) SaveTemp(ctx context.Context, data []byte, ext string) (string, error) {
	filename := fmt.Sprintf("%d.%s", time.Now().UnixNano(), ext)
	path := filepath.Join(ts.BasePath, filename)

	// Ensure base path exists
	if err := os.MkdirAll(ts.BasePath, 0755); err != nil {
		return "", fmt.Errorf("create temp directory failed: %w", err)
	}

	// 保存到本地
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", fmt.Errorf("save temp file failed: %w", err)
	}

	// 设置自动清理
	time.AfterFunc(ts.TTL, func() {
		ts.DeleteTemp(ctx, path)
	})

	return path, nil
}

// DeleteTemp 删除临时文件
func (ts *TempStorage) DeleteTemp(ctx context.Context, path string) error {
	return os.Remove(path)
}

// ProgressTracker 进度跟踪器
type ProgressTracker struct {
	callbacks map[string]chan ProgressUpdate
}

// ProgressUpdate 进度更新
type ProgressUpdate struct {
	TaskID   string  `json:"task_id"`
	Progress float64 `json:"progress"`
	Status   string  `json:"status"`
	Message  string  `json:"message"`
}

// NewProgressTracker 创建进度跟踪器
func NewProgressTracker() *ProgressTracker {
	return &ProgressTracker{
		callbacks: make(map[string]chan ProgressUpdate),
	}
}

// Register 注册回调
func (pt *ProgressTracker) Register(taskID string) chan ProgressUpdate {
	ch := make(chan ProgressUpdate, 100)
	pt.callbacks[taskID] = ch
	return ch
}

// Unregister 注销回调
func (pt *ProgressTracker) Unregister(taskID string) {
	if ch, ok := pt.callbacks[taskID]; ok {
		close(ch)
		delete(pt.callbacks, taskID)
	}
}

// Update 更新进度
func (pt *ProgressTracker) Update(taskID string, update ProgressUpdate) {
	if ch, ok := pt.callbacks[taskID]; ok {
		ch <- update
	}
}
