package service

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

// DistributionStrategy 分发策略类型
type DistributionStrategy string

const (
	// FullDistribution 全量分发
	FullDistribution DistributionStrategy = "full"
	// IncrementalDistribution 增量分发
	IncrementalDistribution DistributionStrategy = "incremental"
	// DeltaDistribution 差异分发
	DeltaDistribution DistributionStrategy = "delta"
	// AdaptiveDistribution 自适应分发
	AdaptiveDistribution DistributionStrategy = "adaptive"
)

// ClientSyncStatus 客户端同步状态
type ClientSyncStatus string

const (
	ClientStatusSynced      ClientSyncStatus = "synced"
	ClientStatusSyncing     ClientSyncStatus = "syncing"
	ClientStatusOutdated    ClientSyncStatus = "outdated"
	ClientStatusFailed      ClientSyncStatus = "failed"
	ClientStatusUnsupported ClientSyncStatus = "unsupported"
)

// ModelDistribution 模型分发记录
type ModelDistribution struct {
	ID              string                 `json:"id"`
	ModelID         string                 `json:"model_id"`
	TaskID          string                 `json:"task_id"`
	UserID          string                 `json:"user_id"`
	Strategy        DistributionStrategy   `json:"strategy"`
	Status          ClientSyncStatus       `json:"status"`
	FromVersion     string                 `json:"from_version"`
	ToVersion       string                 `json:"to_version"`
	DataSize        int64                  `json:"data_size"`
	CompressedSize  int64                  `json:"compressed_size"`
	DownloadURL     string                 `json:"download_url"`
	Checksum        string                 `json:"checksum"`
	CreatedAt       time.Time              `json:"created_at"`
	CompletedAt     *time.Time             `json:"completed_at"`
	RetryCount      int                    `json:"retry_count"`
	ErrorMessage    string                 `json:"error_message"`
}

// ModelPackage 模型包
type ModelPackage struct {
	ModelID         string          `json:"model_id"`
	Version         string          `json:"version"`
	Round           int             `json:"round"`
	Parameters      []float64       `json:"parameters"`
	Metadata        ModelMetadata   `json:"metadata"`
	Checksum        string          `json:"checksum"`
	CompressionType string          `json:"compression_type"`
	IsDelta         bool            `json:"is_delta"`
	BaseVersion     string          `json:"base_version,omitempty"`
}

// ClientInfo 客户端信息
type ClientInfo struct {
	UserID          string            `json:"user_id"`
	DeviceID        string            `json:"device_id"`
	CurrentVersion  string            `json:"current_version"`
	CurrentRound    int               `json:"current_round"`
	Capabilities    ClientCapabilities `json:"capabilities"`
	LastSyncTime    time.Time         `json:"last_sync_time"`
	NetworkType     string            `json:"network_type"`
	Bandwidth       int64             `json:"bandwidth_kbps"`
}

// ClientCapabilities 客户端能力
type ClientCapabilities struct {
	SupportsCompression bool   `json:"supports_compression"`
	SupportsDelta       bool   `json:"supports_delta"`
	MaxModelSize        int64  `json:"max_model_size"`
	PreferredFormat     string `json:"preferred_format"`
}

// DistributionConfig 分发配置
type DistributionConfig struct {
	DefaultStrategy      DistributionStrategy
	CompressionEnabled   bool
	CompressionLevel     int
	DeltaThreshold       float64 // 差异阈值，超过则使用全量
	MaxPackageSize       int64
	RetryAttempts        int
	RetryInterval        time.Duration
	Timeout              time.Duration
}

// DefaultDistributionConfig 默认分发配置
func DefaultDistributionConfig() *DistributionConfig {
	return &DistributionConfig{
		DefaultStrategy:    IncrementalDistribution,
		CompressionEnabled: true,
		CompressionLevel:   gzip.BestSpeed,
		DeltaThreshold:     0.3, // 30%差异阈值
		MaxPackageSize:     100 * 1024 * 1024, // 100MB
		RetryAttempts:      3,
		RetryInterval:      5 * time.Second,
		Timeout:            30 * time.Second,
	}
}

// DistributionStore 分发存储接口
type DistributionStore interface {
	SaveDistribution(dist *ModelDistribution) error
	GetDistribution(id string) (*ModelDistribution, error)
	GetDistributionsByUser(userID string) ([]*ModelDistribution, error)
	GetDistributionsByModel(modelID string) ([]*ModelDistribution, error)
	UpdateDistribution(dist *ModelDistribution) error
	GetClientInfo(userID string) (*ClientInfo, error)
	SaveClientInfo(info *ClientInfo) error
}

// MemoryDistributionStore 内存分发存储
type MemoryDistributionStore struct {
	distributions map[string]*ModelDistribution
	clients       map[string]*ClientInfo
	mu            sync.RWMutex
}

// NewMemoryDistributionStore 创建内存分发存储
func NewMemoryDistributionStore() *MemoryDistributionStore {
	return &MemoryDistributionStore{
		distributions: make(map[string]*ModelDistribution),
		clients:       make(map[string]*ClientInfo),
	}
}

// SaveDistribution 保存分发记录
func (s *MemoryDistributionStore) SaveDistribution(dist *ModelDistribution) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.distributions[dist.ID] = dist
	return nil
}

// GetDistribution 获取分发记录
func (s *MemoryDistributionStore) GetDistribution(id string) (*ModelDistribution, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	dist, ok := s.distributions[id]
	if !ok {
		return nil, errors.New("distribution not found")
	}
	return dist, nil
}

// GetDistributionsByUser 获取用户的分发记录
func (s *MemoryDistributionStore) GetDistributionsByUser(userID string) ([]*ModelDistribution, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*ModelDistribution
	for _, dist := range s.distributions {
		if dist.UserID == userID {
			result = append(result, dist)
		}
	}
	return result, nil
}

// GetDistributionsByModel 获取模型的分发记录
func (s *MemoryDistributionStore) GetDistributionsByModel(modelID string) ([]*ModelDistribution, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*ModelDistribution
	for _, dist := range s.distributions {
		if dist.ModelID == modelID {
			result = append(result, dist)
		}
	}
	return result, nil
}

// UpdateDistribution 更新分发记录
func (s *MemoryDistributionStore) UpdateDistribution(dist *ModelDistribution) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.distributions[dist.ID] = dist
	return nil
}

// GetClientInfo 获取客户端信息
func (s *MemoryDistributionStore) GetClientInfo(userID string) (*ClientInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	info, ok := s.clients[userID]
	if !ok {
		return nil, errors.New("client info not found")
	}
	return info, nil
}

// SaveClientInfo 保存客户端信息
func (s *MemoryDistributionStore) SaveClientInfo(info *ClientInfo) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clients[info.UserID] = info
	return nil
}

// DistributorService 模型分发服务
type DistributorService struct {
	modelStore  ModelStore
	distStore   DistributionStore
	config      *DistributionConfig
	mu          sync.RWMutex

	// 版本历史缓存
	versionCache map[string][]*GlobalModel // taskID -> models
}

// NewDistributorService 创建分发服务
func NewDistributorService(
	modelStore ModelStore,
	distStore DistributionStore,
	config *DistributionConfig,
) *DistributorService {
	if config == nil {
		config = DefaultDistributionConfig()
	}

	return &DistributorService{
		modelStore:   modelStore,
		distStore:    distStore,
		config:       config,
		versionCache: make(map[string][]*GlobalModel),
	}
}

// RegisterClient 注册客户端
func (s *DistributorService) RegisterClient(ctx context.Context, info *ClientInfo) error {
	info.LastSyncTime = time.Now()
	return s.distStore.SaveClientInfo(info)
}

// DistributeModel 分发模型给客户端
func (s *DistributorService) DistributeModel(ctx context.Context, userID, taskID string) (*ModelDistribution, error) {
	// 获取客户端信息
	clientInfo, err := s.distStore.GetClientInfo(userID)
	if err != nil {
		// 创建默认客户端信息
		clientInfo = &ClientInfo{
			UserID:         userID,
			CurrentVersion: "v0.0.0",
			CurrentRound:   0,
			Capabilities: ClientCapabilities{
				SupportsCompression: true,
				SupportsDelta:       true,
				MaxModelSize:        s.config.MaxPackageSize,
				PreferredFormat:     "json",
			},
		}
	}

	// 获取最新模型
	latestModel, err := s.modelStore.GetLatestModel(taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest model: %w", err)
	}

	// 检查是否需要更新
	if clientInfo.CurrentVersion == latestModel.Version {
		return nil, errors.New("client already has the latest version")
	}

	// 确定分发策略
	strategy := s.determineDistributionStrategy(clientInfo, latestModel)

	// 创建分发记录
	distID := generateDistributionID(userID, taskID, latestModel.Version)
	distribution := &ModelDistribution{
		ID:          distID,
		ModelID:     latestModel.ID,
		TaskID:      taskID,
		UserID:      userID,
		Strategy:    strategy,
		Status:      ClientStatusSyncing,
		FromVersion: clientInfo.CurrentVersion,
		ToVersion:   latestModel.Version,
		CreatedAt:   time.Now(),
	}

	if err := s.distStore.SaveDistribution(distribution); err != nil {
		return nil, err
	}

	// 准备模型包
	package_, err := s.prepareModelPackage(clientInfo, latestModel, strategy)
	if err != nil {
		distribution.Status = ClientStatusFailed
		distribution.ErrorMessage = err.Error()
		s.distStore.UpdateDistribution(distribution)
		return nil, err
	}

	// 压缩模型包
	compressedData, compressedSize, err := s.compressPackage(package_)
	if err != nil {
		distribution.Status = ClientStatusFailed
		distribution.ErrorMessage = err.Error()
		s.distStore.UpdateDistribution(distribution)
		return nil, err
	}

	// 计算校验和
	checksum := calculatePackageChecksum(compressedData)

	// 更新分发记录
	distribution.DataSize = int64(len(compressedData))
	distribution.CompressedSize = compressedSize
	distribution.Checksum = checksum
	distribution.Status = ClientStatusSynced
	now := time.Now()
	distribution.CompletedAt = &now

	if err := s.distStore.UpdateDistribution(distribution); err != nil {
		return nil, err
	}

	// 更新客户端信息
	clientInfo.CurrentVersion = latestModel.Version
	clientInfo.CurrentRound = latestModel.Round
	clientInfo.LastSyncTime = time.Now()
	s.distStore.SaveClientInfo(clientInfo)

	return distribution, nil
}

// determineDistributionStrategy 确定分发策略
func (s *DistributorService) determineDistributionStrategy(client *ClientInfo, model *GlobalModel) DistributionStrategy {
	// 如果客户端不支持差异更新，使用全量分发
	if !client.Capabilities.SupportsDelta {
		return FullDistribution
	}

	// 如果是第一轮，使用全量分发
	if client.CurrentRound == 0 {
		return FullDistribution
	}

	// 获取版本差异
	versionDiff := model.Round - client.CurrentRound

	// 如果差异太大，使用全量分发
	if versionDiff > 5 {
		return FullDistribution
	}

	// 默认使用增量分发
	return IncrementalDistribution
}

// prepareModelPackage 准备模型包
func (s *DistributorService) prepareModelPackage(
	client *ClientInfo,
	model *GlobalModel,
	strategy DistributionStrategy,
) (*ModelPackage, error) {

	switch strategy {
	case FullDistribution:
		return s.prepareFullPackage(model)

	case IncrementalDistribution, DeltaDistribution:
		return s.prepareDeltaPackage(client, model)

	case AdaptiveDistribution:
		// 根据网络状况自适应选择
		if client.Bandwidth < 1000 { // 低速网络
			return s.prepareDeltaPackage(client, model)
		}
		return s.prepareFullPackage(model)

	default:
		return s.prepareFullPackage(model)
	}
}

// prepareFullPackage 准备全量包
func (s *DistributorService) prepareFullPackage(model *GlobalModel) (*ModelPackage, error) {
	return &ModelPackage{
		ModelID:         model.ID,
		Version:         model.Version,
		Round:           model.Round,
		Parameters:      model.Parameters,
		Metadata:        model.Metadata,
		Checksum:        model.Checksum,
		CompressionType: "gzip",
		IsDelta:         false,
	}, nil
}

// prepareDeltaPackage 准备增量包
func (s *DistributorService) prepareDeltaPackage(client *ClientInfo, model *GlobalModel) (*ModelPackage, error) {
	// 获取客户端当前版本的模型
	clientModel, err := s.modelStore.GetModelByVersion(model.TaskID, client.CurrentVersion)
	if err != nil {
		// 如果找不到旧版本，回退到全量包
		return s.prepareFullPackage(model)
	}

	// 计算参数差异
	deltaParams, err := s.computeDelta(clientModel.Parameters, model.Parameters)
	if err != nil {
		return nil, err
	}

	return &ModelPackage{
		ModelID:         model.ID,
		Version:         model.Version,
		Round:           model.Round,
		Parameters:      deltaParams,
		Metadata:        model.Metadata,
		Checksum:        model.Checksum,
		CompressionType: "gzip",
		IsDelta:         true,
		BaseVersion:     client.CurrentVersion,
	}, nil
}

// computeDelta 计算模型差异
func (s *DistributorService) computeDelta(oldParams, newParams []float64) ([]float64, error) {
	if len(oldParams) != len(newParams) {
		return nil, errors.New("parameter dimensions mismatch")
	}

	delta := make([]float64, len(newParams))
	for i := range newParams {
		delta[i] = newParams[i] - oldParams[i]
	}

	return delta, nil
}

// compressPackage 压缩模型包
func (s *DistributorService) compressPackage(pkg *ModelPackage) ([]byte, int64, error) {
	// 序列化模型包
	data, err := json.Marshal(pkg)
	if err != nil {
		return nil, 0, err
	}

	if !s.config.CompressionEnabled {
		return data, int64(len(data)), nil
	}

	// 使用gzip压缩
	var buf bytes.Buffer
	writer, err := gzip.NewWriterLevel(&buf, s.config.CompressionLevel)
	if err != nil {
		return nil, 0, err
	}

	if _, err := writer.Write(data); err != nil {
		writer.Close()
		return nil, 0, err
	}
	writer.Close()

	compressed := buf.Bytes()
	return compressed, int64(len(compressed)), nil
}

// DecompressPackage 解压模型包
func DecompressPackage(data []byte) (*ModelPackage, error) {
	// 尝试解压
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		// 可能未压缩，直接解析
		var pkg ModelPackage
		if err := json.Unmarshal(data, &pkg); err != nil {
			return nil, err
		}
		return &pkg, nil
	}
	defer reader.Close()

	decompressed, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	var pkg ModelPackage
	if err := json.Unmarshal(decompressed, &pkg); err != nil {
		return nil, err
	}

	return &pkg, nil
}

// ApplyDelta 应用增量更新
func ApplyDelta(baseParams, deltaParams []float64) ([]float64, error) {
	if len(baseParams) != len(deltaParams) {
		return nil, errors.New("parameter dimensions mismatch")
	}

	result := make([]float64, len(baseParams))
	for i := range baseParams {
		result[i] = baseParams[i] + deltaParams[i]
	}

	return result, nil
}

// RollbackClient 回滚客户端模型
func (s *DistributorService) RollbackClient(ctx context.Context, userID, taskID, targetVersion string) (*ModelDistribution, error) {
	// 获取目标版本模型
	targetModel, err := s.modelStore.GetModelByVersion(taskID, targetVersion)
	if err != nil {
		return nil, fmt.Errorf("target version not found: %w", err)
	}

	// 获取客户端信息
	clientInfo, err := s.distStore.GetClientInfo(userID)
	if err != nil {
		return nil, err
	}

	// 创建回滚分发记录
	distID := generateDistributionID(userID, taskID, targetVersion)
	distribution := &ModelDistribution{
		ID:          distID,
		ModelID:     targetModel.ID,
		TaskID:      taskID,
		UserID:      userID,
		Strategy:    FullDistribution,
		Status:      ClientStatusSyncing,
		FromVersion: clientInfo.CurrentVersion,
		ToVersion:   targetVersion,
		CreatedAt:   time.Now(),
	}

	if err := s.distStore.SaveDistribution(distribution); err != nil {
		return nil, err
	}

	// 准备全量包
	package_, err := s.prepareFullPackage(targetModel)
	if err != nil {
		distribution.Status = ClientStatusFailed
		distribution.ErrorMessage = err.Error()
		s.distStore.UpdateDistribution(distribution)
		return nil, err
	}

	// 压缩
	compressedData, compressedSize, err := s.compressPackage(package_)
	if err != nil {
		distribution.Status = ClientStatusFailed
		distribution.ErrorMessage = err.Error()
		s.distStore.UpdateDistribution(distribution)
		return nil, err
	}

	// 更新记录
	distribution.DataSize = int64(len(compressedData))
	distribution.CompressedSize = compressedSize
	distribution.Checksum = calculatePackageChecksum(compressedData)
	distribution.Status = ClientStatusSynced
	now := time.Now()
	distribution.CompletedAt = &now

	if err := s.distStore.UpdateDistribution(distribution); err != nil {
		return nil, err
	}

	// 更新客户端信息
	clientInfo.CurrentVersion = targetVersion
	clientInfo.CurrentRound = targetModel.Round
	clientInfo.LastSyncTime = time.Now()
	s.distStore.SaveClientInfo(clientInfo)

	return distribution, nil
}

// GetClientSyncStatus 获取客户端同步状态
func (s *DistributorService) GetClientSyncStatus(ctx context.Context, userID, taskID string) (*ClientSyncStatus, error) {
	clientInfo, err := s.distStore.GetClientInfo(userID)
	if err != nil {
		return nil, err
	}

	latestModel, err := s.modelStore.GetLatestModel(taskID)
	if err != nil {
		return nil, err
	}

	var status ClientSyncStatus
	if clientInfo.CurrentVersion == latestModel.Version {
		status = ClientStatusSynced
	} else if clientInfo.CurrentRound < latestModel.Round {
		status = ClientStatusOutdated
	} else {
		status = ClientStatusFailed
	}

	return &status, nil
}

// ListDistributions 列出分发记录
func (s *DistributorService) ListDistributions(ctx context.Context, userID string, limit int) ([]*ModelDistribution, error) {
	return s.distStore.GetDistributionsByUser(userID)
}

// GetDistributionStats 获取分发统计
func (s *DistributorService) GetDistributionStats(ctx context.Context, taskID string) (map[string]interface{}, error) {
	// 获取模型的所有分发记录
	latestModel, err := s.modelStore.GetLatestModel(taskID)
	if err != nil {
		return nil, err
	}

	distributions, err := s.distStore.GetDistributionsByModel(latestModel.ID)
	if err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"total_distributions": len(distributions),
		"synced_count":        0,
		"failed_count":        0,
		"syncing_count":       0,
		"outdated_count":      0,
		"avg_sync_time_ms":    0,
		"total_data_size":     int64(0),
	}

	var totalSyncTime int64
	var syncedCount int

	for _, dist := range distributions {
		switch dist.Status {
		case ClientStatusSynced:
			stats["synced_count"] = stats["synced_count"].(int) + 1
			if dist.CompletedAt != nil {
				totalSyncTime += dist.CompletedAt.Sub(dist.CreatedAt).Milliseconds()
				syncedCount++
			}
		case ClientStatusFailed:
			stats["failed_count"] = stats["failed_count"].(int) + 1
		case ClientStatusSyncing:
			stats["syncing_count"] = stats["syncing_count"].(int) + 1
		case ClientStatusOutdated:
			stats["outdated_count"] = stats["outdated_count"].(int) + 1
		}
		stats["total_data_size"] = stats["total_data_size"].(int64) + dist.DataSize
	}

	if syncedCount > 0 {
		stats["avg_sync_time_ms"] = totalSyncTime / int64(syncedCount)
	}

	// 计算成功率
	if len(distributions) > 0 {
		successRate := float64(stats["synced_count"].(int)) / float64(len(distributions)) * 100
		stats["success_rate"] = fmt.Sprintf("%.2f%%", successRate)
	}

	return stats, nil
}

// BroadcastModel 广播模型给所有客户端
func (s *DistributorService) BroadcastModel(ctx context.Context, taskID string, clientIDs []string) ([]*ModelDistribution, error) {
	var distributions []*ModelDistribution

	for _, clientID := range clientIDs {
		dist, err := s.DistributeModel(ctx, clientID, taskID)
		if err != nil {
			// 记录错误但继续处理其他客户端
			continue
		}
		distributions = append(distributions, dist)
	}

	return distributions, nil
}

// RetryFailedDistribution 重试失败的分发
func (s *DistributorService) RetryFailedDistribution(ctx context.Context, distributionID string) (*ModelDistribution, error) {
	dist, err := s.distStore.GetDistribution(distributionID)
	if err != nil {
		return nil, err
	}

	if dist.Status != ClientStatusFailed {
		return nil, errors.New("distribution is not in failed status")
	}

	if dist.RetryCount >= s.config.RetryAttempts {
		return nil, errors.New("max retry attempts exceeded")
	}

	// 重试
	dist.Status = ClientStatusSyncing
	dist.RetryCount++
	dist.ErrorMessage = ""
	dist.CreatedAt = time.Now()

	if err := s.distStore.UpdateDistribution(dist); err != nil {
		return nil, err
	}

	// 重新分发
	newDist, err := s.DistributeModel(ctx, dist.UserID, dist.TaskID)
	if err != nil {
		dist.Status = ClientStatusFailed
		dist.ErrorMessage = err.Error()
		s.distStore.UpdateDistribution(dist)
		return nil, err
	}

	return newDist, nil
}

// Helper functions

func generateDistributionID(userID, taskID, version string) string {
	data := fmt.Sprintf("%s:%s:%s:%d", userID, taskID, version, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return "dist_" + hex.EncodeToString(hash[:8])
}

func calculatePackageChecksum(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:16])
}

// VersionManager 版本管理器
type VersionManager struct {
	modelStore ModelStore
}

// NewVersionManager 创建版本管理器
func NewVersionManager(modelStore ModelStore) *VersionManager {
	return &VersionManager{modelStore: modelStore}
}

// CompareVersions 比较版本号
func (vm *VersionManager) CompareVersions(v1, v2 string) int {
	// 简单实现：假设版本格式为 vX.Y.Z
	// 返回 -1 如果 v1 < v2, 0 如果相等, 1 如果 v1 > v2
	if v1 == v2 {
		return 0
	}

	// 获取模型来比较轮次
	// 这里简化处理，实际应该解析版本号
	return 0
}

// GetVersionDiff 获取两个版本之间的差异统计
func (vm *VersionManager) GetVersionDiff(ctx context.Context, taskID, fromVersion, toVersion string) (map[string]interface{}, error) {
	fromModel, err := vm.modelStore.GetModelByVersion(taskID, fromVersion)
	if err != nil {
		return nil, err
	}

	toModel, err := vm.modelStore.GetModelByVersion(taskID, toVersion)
	if err != nil {
		return nil, err
	}

	// 计算参数变化
	paramChange := 0.0
	maxChange := 0.0
	for i := range fromModel.Parameters {
		diff := toModel.Parameters[i] - fromModel.Parameters[i]
		paramChange += diff * diff
		if abs(diff) > maxChange {
			maxChange = abs(diff)
		}
	}
	paramChange = sqrt(paramChange / float64(len(fromModel.Parameters)))

	return map[string]interface{}{
		"from_version":     fromVersion,
		"to_version":       toVersion,
		"round_diff":       toModel.Round - fromModel.Round,
		"param_change_rms": paramChange,
		"param_change_max": maxChange,
		"accuracy_diff":    toModel.Metadata.Accuracy - fromModel.Metadata.Accuracy,
		"loss_diff":        toModel.Metadata.Loss - fromModel.Metadata.Loss,
	}, nil
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func sqrt(x float64) float64 {
	if x < 0 {
		return 0
	}
	// 简单的牛顿迭代法
	z := x
	for i := 0; i < 10; i++ {
		z = (z + x/z) / 2
	}
	return z
}
