package service

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"math"
	"testing"
	"time"
)

func TestDistributorService_RegisterClient(t *testing.T) {
	modelStore := NewMemoryModelStore()
	distStore := NewMemoryDistributionStore()
	config := DefaultDistributionConfig()

	svc := NewDistributorService(modelStore, distStore, config)

	ctx := context.Background()

	// 注册客户端
	clientInfo := &ClientInfo{
		UserID:         "user_001",
		DeviceID:       "device_001",
		CurrentVersion: "v0.0.0",
		CurrentRound:   0,
		Capabilities: ClientCapabilities{
			SupportsCompression: true,
			SupportsDelta:       true,
			MaxModelSize:        100 * 1024 * 1024,
			PreferredFormat:     "json",
		},
		NetworkType: "wifi",
		Bandwidth:   10000,
	}

	err := svc.RegisterClient(ctx, clientInfo)
	if err != nil {
		t.Fatalf("failed to register client: %v", err)
	}

	// 验证客户端已注册
	retrieved, err := distStore.GetClientInfo("user_001")
	if err != nil {
		t.Fatalf("failed to get client info: %v", err)
	}

	if retrieved.UserID != "user_001" {
		t.Errorf("expected user ID user_001, got %s", retrieved.UserID)
	}
}

func TestDistributorService_DistributeModel(t *testing.T) {
	modelStore := NewMemoryModelStore()
	distStore := NewMemoryDistributionStore()
	config := DefaultDistributionConfig()

	svc := NewDistributorService(modelStore, distStore, config)

	ctx := context.Background()

	// 创建模型
	model := &GlobalModel{
		ID:         "model_001",
		TaskID:     "task_001",
		Version:    "v1.0.0",
		Round:      1,
		Parameters: []float64{0.1, 0.2, 0.3, 0.4, 0.5},
		Status:     "active",
		CreatedAt:  time.Now(),
		Checksum:   "abc123",
		Metadata: ModelMetadata{
			TotalSamples: 1000,
			Loss:         0.5,
			Accuracy:     0.85,
		},
	}
	modelStore.SaveModel(model)

	// 注册客户端
	clientInfo := &ClientInfo{
		UserID:         "user_001",
		CurrentVersion: "v0.0.0",
		CurrentRound:   0,
		Capabilities: ClientCapabilities{
			SupportsCompression: true,
			SupportsDelta:       true,
		},
	}
	svc.RegisterClient(ctx, clientInfo)

	// 分发模型
	dist, err := svc.DistributeModel(ctx, "user_001", "task_001")
	if err != nil {
		t.Fatalf("failed to distribute model: %v", err)
	}

	if dist.ModelID != "model_001" {
		t.Errorf("expected model ID model_001, got %s", dist.ModelID)
	}

	if dist.ToVersion != "v1.0.0" {
		t.Errorf("expected version v1.0.0, got %s", dist.ToVersion)
	}

	if dist.Status != ClientStatusSynced {
		t.Errorf("expected status synced, got %s", dist.Status)
	}

	if dist.Checksum == "" {
		t.Error("checksum should not be empty")
	}
}

func TestDistributorService_DistributeModel_AlreadyLatest(t *testing.T) {
	modelStore := NewMemoryModelStore()
	distStore := NewMemoryDistributionStore()
	config := DefaultDistributionConfig()

	svc := NewDistributorService(modelStore, distStore, config)

	ctx := context.Background()

	// 创建模型
	model := &GlobalModel{
		ID:         "model_001",
		TaskID:     "task_001",
		Version:    "v1.0.0",
		Round:      1,
		Parameters: []float64{0.1, 0.2, 0.3},
		Status:     "active",
		CreatedAt:  time.Now(),
	}
	modelStore.SaveModel(model)

	// 注册已经是最新版本的客户端
	clientInfo := &ClientInfo{
		UserID:         "user_001",
		CurrentVersion: "v1.0.0",
		CurrentRound:   1,
	}
	svc.RegisterClient(ctx, clientInfo)

	// 尝试分发模型
	_, err := svc.DistributeModel(ctx, "user_001", "task_001")
	if err == nil {
		t.Error("should return error when client already has latest version")
	}
}

func TestDistributorService_RollbackClient(t *testing.T) {
	modelStore := NewMemoryModelStore()
	distStore := NewMemoryDistributionStore()
	config := DefaultDistributionConfig()

	svc := NewDistributorService(modelStore, distStore, config)

	ctx := context.Background()

	// 创建两个版本的模型
	model1 := &GlobalModel{
		ID:         "model_001",
		TaskID:     "task_001",
		Version:    "v1.0.0",
		Round:      1,
		Parameters: []float64{0.1, 0.2, 0.3},
		Status:     "active",
		CreatedAt:  time.Now(),
	}
	modelStore.SaveModel(model1)

	model2 := &GlobalModel{
		ID:         "model_002",
		TaskID:     "task_001",
		Version:    "v2.0.0",
		Round:      2,
		Parameters: []float64{0.2, 0.3, 0.4},
		Status:     "active",
		CreatedAt:  time.Now(),
	}
	modelStore.SaveModel(model2)

	// 注册客户端
	clientInfo := &ClientInfo{
		UserID:         "user_001",
		CurrentVersion: "v2.0.0",
		CurrentRound:   2,
	}
	svc.RegisterClient(ctx, clientInfo)

	// 回滚到v1.0.0
	dist, err := svc.RollbackClient(ctx, "user_001", "task_001", "v1.0.0")
	if err != nil {
		t.Fatalf("failed to rollback client: %v", err)
	}

	if dist.FromVersion != "v2.0.0" {
		t.Errorf("expected from version v2.0.0, got %s", dist.FromVersion)
	}

	if dist.ToVersion != "v1.0.0" {
		t.Errorf("expected to version v1.0.0, got %s", dist.ToVersion)
	}

	// 验证客户端版本已更新
	updatedClient, _ := distStore.GetClientInfo("user_001")
	if updatedClient.CurrentVersion != "v1.0.0" {
		t.Errorf("expected client version v1.0.0, got %s", updatedClient.CurrentVersion)
	}
}

func TestDistributorService_GetClientSyncStatus(t *testing.T) {
	modelStore := NewMemoryModelStore()
	distStore := NewMemoryDistributionStore()
	config := DefaultDistributionConfig()

	svc := NewDistributorService(modelStore, distStore, config)

	ctx := context.Background()

	// 创建模型
	model := &GlobalModel{
		ID:         "model_001",
		TaskID:     "task_001",
		Version:    "v1.0.0",
		Round:      1,
		Parameters: []float64{0.1, 0.2, 0.3},
		Status:     "active",
		CreatedAt:  time.Now(),
	}
	modelStore.SaveModel(model)

	// 测试同步状态
	clientInfo := &ClientInfo{
		UserID:         "user_001",
		CurrentVersion: "v0.0.0",
		CurrentRound:   0,
	}
	svc.RegisterClient(ctx, clientInfo)

	status, err := svc.GetClientSyncStatus(ctx, "user_001", "task_001")
	if err != nil {
		t.Fatalf("failed to get sync status: %v", err)
	}

	if *status != ClientStatusOutdated {
		t.Errorf("expected status outdated, got %s", *status)
	}

	// 更新到最新版本
	clientInfo.CurrentVersion = "v1.0.0"
	clientInfo.CurrentRound = 1
	svc.RegisterClient(ctx, clientInfo)

	status, err = svc.GetClientSyncStatus(ctx, "user_001", "task_001")
	if err != nil {
		t.Fatalf("failed to get sync status: %v", err)
	}

	if *status != ClientStatusSynced {
		t.Errorf("expected status synced, got %s", *status)
	}
}

func TestDistributorService_ListDistributions(t *testing.T) {
	modelStore := NewMemoryModelStore()
	distStore := NewMemoryDistributionStore()
	config := DefaultDistributionConfig()

	svc := NewDistributorService(modelStore, distStore, config)

	ctx := context.Background()

	// 创建模型
	model := &GlobalModel{
		ID:         "model_001",
		TaskID:     "task_001",
		Version:    "v1.0.0",
		Round:      1,
		Parameters: []float64{0.1, 0.2, 0.3},
		Status:     "active",
		CreatedAt:  time.Now(),
	}
	modelStore.SaveModel(model)

	// 注册并分发
	clientInfo := &ClientInfo{
		UserID:         "user_001",
		CurrentVersion: "v0.0.0",
		CurrentRound:   0,
	}
	svc.RegisterClient(ctx, clientInfo)
	svc.DistributeModel(ctx, "user_001", "task_001")

	// 列出分发记录
	distributions, err := svc.ListDistributions(ctx, "user_001", 10)
	if err != nil {
		t.Fatalf("failed to list distributions: %v", err)
	}

	if len(distributions) != 1 {
		t.Errorf("expected 1 distribution, got %d", len(distributions))
	}
}

func TestDistributorService_GetDistributionStats(t *testing.T) {
	modelStore := NewMemoryModelStore()
	distStore := NewMemoryDistributionStore()
	config := DefaultDistributionConfig()

	svc := NewDistributorService(modelStore, distStore, config)

	ctx := context.Background()

	// 创建模型
	model := &GlobalModel{
		ID:         "model_001",
		TaskID:     "task_001",
		Version:    "v1.0.0",
		Round:      1,
		Parameters: []float64{0.1, 0.2, 0.3},
		Status:     "active",
		CreatedAt:  time.Now(),
	}
	modelStore.SaveModel(model)

	// 分发给多个客户端
	for i := 0; i < 3; i++ {
		userID := "user_00" + string(rune('1'+i))
		clientInfo := &ClientInfo{
			UserID:         userID,
			CurrentVersion: "v0.0.0",
			CurrentRound:   0,
		}
		svc.RegisterClient(ctx, clientInfo)
		svc.DistributeModel(ctx, userID, "task_001")
	}

	// 获取统计
	stats, err := svc.GetDistributionStats(ctx, "task_001")
	if err != nil {
		t.Fatalf("failed to get distribution stats: %v", err)
	}

	if stats["total_distributions"] != 3 {
		t.Errorf("expected 3 distributions, got %d", stats["total_distributions"])
	}

	if stats["synced_count"] != 3 {
		t.Errorf("expected 3 synced, got %d", stats["synced_count"])
	}

	if stats["failed_count"] != 0 {
		t.Errorf("expected 0 failed, got %d", stats["failed_count"])
	}
}

func TestDistributorService_BroadcastModel(t *testing.T) {
	modelStore := NewMemoryModelStore()
	distStore := NewMemoryDistributionStore()
	config := DefaultDistributionConfig()

	svc := NewDistributorService(modelStore, distStore, config)

	ctx := context.Background()

	// 创建模型
	model := &GlobalModel{
		ID:         "model_001",
		TaskID:     "task_001",
		Version:    "v1.0.0",
		Round:      1,
		Parameters: []float64{0.1, 0.2, 0.3},
		Status:     "active",
		CreatedAt:  time.Now(),
	}
	modelStore.SaveModel(model)

	// 注册客户端
	clientIDs := []string{"user_001", "user_002", "user_003"}
	for _, userID := range clientIDs {
		clientInfo := &ClientInfo{
			UserID:         userID,
			CurrentVersion: "v0.0.0",
			CurrentRound:   0,
		}
		svc.RegisterClient(ctx, clientInfo)
	}

	// 广播模型
	distributions, err := svc.BroadcastModel(ctx, "task_001", clientIDs)
	if err != nil {
		t.Fatalf("failed to broadcast model: %v", err)
	}

	if len(distributions) != 3 {
		t.Errorf("expected 3 distributions, got %d", len(distributions))
	}
}

func TestCompressAndDecompressPackage(t *testing.T) {
	pkg := &ModelPackage{
		ModelID:         "model_001",
		Version:         "v1.0.0",
		Round:           1,
		Parameters:      []float64{0.1, 0.2, 0.3, 0.4, 0.5},
		CompressionType: "gzip",
		IsDelta:         false,
	}

	// 序列化
	data, err := json.Marshal(pkg)
	if err != nil {
		t.Fatalf("failed to marshal package: %v", err)
	}

	// 压缩
	var buf bytes.Buffer
	writer, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	writer.Write(data)
	writer.Close()

	compressed := buf.Bytes()

	// 验证压缩有效
	if len(compressed) >= len(data) {
		t.Log("compressed size is not smaller than original")
	}

	// 解压
	decompressed, err := DecompressPackage(compressed)
	if err != nil {
		t.Fatalf("failed to decompress package: %v", err)
	}

	if decompressed.ModelID != pkg.ModelID {
		t.Errorf("expected model ID %s, got %s", pkg.ModelID, decompressed.ModelID)
	}

	if len(decompressed.Parameters) != len(pkg.Parameters) {
		t.Errorf("expected %d parameters, got %d", len(pkg.Parameters), len(decompressed.Parameters))
	}

	for i := range pkg.Parameters {
		if math.Abs(decompressed.Parameters[i]-pkg.Parameters[i]) > 1e-6 {
			t.Errorf("parameter %d: expected %f, got %f", i, pkg.Parameters[i], decompressed.Parameters[i])
		}
	}
}

func TestApplyDelta(t *testing.T) {
	baseParams := []float64{0.1, 0.2, 0.3, 0.4, 0.5}
	deltaParams := []float64{0.01, 0.02, 0.03, 0.04, 0.05}

	result, err := ApplyDelta(baseParams, deltaParams)
	if err != nil {
		t.Fatalf("failed to apply delta: %v", err)
	}

	if len(result) != len(baseParams) {
		t.Errorf("expected %d parameters, got %d", len(baseParams), len(result))
	}

	for i := range baseParams {
		expected := baseParams[i] + deltaParams[i]
		if math.Abs(result[i]-expected) > 1e-6 {
			t.Errorf("parameter %d: expected %f, got %f", i, expected, result[i])
		}
	}
}

func TestApplyDelta_DimensionMismatch(t *testing.T) {
	baseParams := []float64{0.1, 0.2, 0.3}
	deltaParams := []float64{0.01, 0.02}

	_, err := ApplyDelta(baseParams, deltaParams)
	if err == nil {
		t.Error("should return error for dimension mismatch")
	}
}

func TestMemoryDistributionStore(t *testing.T) {
	store := NewMemoryDistributionStore()

	// 测试保存和获取
	dist := &ModelDistribution{
		ID:          "dist_001",
		ModelID:     "model_001",
		TaskID:      "task_001",
		UserID:      "user_001",
		Strategy:    FullDistribution,
		Status:      ClientStatusSynced,
		FromVersion: "v0.0.0",
		ToVersion:   "v1.0.0",
		CreatedAt:   time.Now(),
	}

	if err := store.SaveDistribution(dist); err != nil {
		t.Fatalf("failed to save distribution: %v", err)
	}

	retrieved, err := store.GetDistribution("dist_001")
	if err != nil {
		t.Fatalf("failed to get distribution: %v", err)
	}

	if retrieved.ID != dist.ID {
		t.Errorf("expected ID %s, got %s", dist.ID, retrieved.ID)
	}

	// 测试按用户获取
	distributions, err := store.GetDistributionsByUser("user_001")
	if err != nil {
		t.Fatalf("failed to get distributions by user: %v", err)
	}

	if len(distributions) != 1 {
		t.Errorf("expected 1 distribution, got %d", len(distributions))
	}

	// 测试按模型获取
	distributions, err = store.GetDistributionsByModel("model_001")
	if err != nil {
		t.Fatalf("failed to get distributions by model: %v", err)
	}

	if len(distributions) != 1 {
		t.Errorf("expected 1 distribution, got %d", len(distributions))
	}

	// 测试更新
	dist.Status = ClientStatusFailed
	if err := store.UpdateDistribution(dist); err != nil {
		t.Fatalf("failed to update distribution: %v", err)
	}

	updated, _ := store.GetDistribution("dist_001")
	if updated.Status != ClientStatusFailed {
		t.Errorf("expected status failed, got %s", updated.Status)
	}

	// 测试客户端信息
	clientInfo := &ClientInfo{
		UserID:         "user_001",
		CurrentVersion: "v1.0.0",
		CurrentRound:   1,
	}

	if err := store.SaveClientInfo(clientInfo); err != nil {
		t.Fatalf("failed to save client info: %v", err)
	}

	retrievedClient, err := store.GetClientInfo("user_001")
	if err != nil {
		t.Fatalf("failed to get client info: %v", err)
	}

	if retrievedClient.UserID != "user_001" {
		t.Errorf("expected user ID user_001, got %s", retrievedClient.UserID)
	}
}

func TestDetermineDistributionStrategy(t *testing.T) {
	modelStore := NewMemoryModelStore()
	distStore := NewMemoryDistributionStore()
	config := DefaultDistributionConfig()

	svc := NewDistributorService(modelStore, distStore, config)

	model := &GlobalModel{
		ID:         "model_001",
		TaskID:     "task_001",
		Version:    "v5.0.0",
		Round:      5,
		Parameters: []float64{0.1, 0.2, 0.3},
		Status:     "active",
		CreatedAt:  time.Now(),
	}

	// 测试不支持delta的客户端
	client1 := &ClientInfo{
		UserID:         "user_001",
		CurrentVersion: "v1.0.0",
		CurrentRound:   1,
		Capabilities: ClientCapabilities{
			SupportsDelta: false,
		},
	}
	strategy := svc.determineDistributionStrategy(client1, model)
	if strategy != FullDistribution {
		t.Errorf("expected full distribution for non-delta client, got %s", strategy)
	}

	// 测试第一轮
	client2 := &ClientInfo{
		UserID:         "user_002",
		CurrentVersion: "v0.0.0",
		CurrentRound:   0,
		Capabilities: ClientCapabilities{
			SupportsDelta: true,
		},
	}
	strategy = svc.determineDistributionStrategy(client2, model)
	if strategy != FullDistribution {
		t.Errorf("expected full distribution for first round, got %s", strategy)
	}

	// 测试差异过大的版本
	client3 := &ClientInfo{
		UserID:         "user_003",
		CurrentVersion: "v0.0.0",
		CurrentRound:   0,
		Capabilities: ClientCapabilities{
			SupportsDelta: true,
		},
	}
	strategy = svc.determineDistributionStrategy(client3, model)
	if strategy != FullDistribution {
		t.Errorf("expected full distribution for large version gap, got %s", strategy)
	}

	// 测试正常增量更新
	client4 := &ClientInfo{
		UserID:         "user_004",
		CurrentVersion: "v4.0.0",
		CurrentRound:   4,
		Capabilities: ClientCapabilities{
			SupportsDelta: true,
		},
	}
	strategy = svc.determineDistributionStrategy(client4, model)
	if strategy != IncrementalDistribution {
		t.Errorf("expected incremental distribution, got %s", strategy)
	}
}