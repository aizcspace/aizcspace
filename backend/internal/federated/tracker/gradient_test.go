package tracker

import (
	"math"
	"testing"
)

func TestGradientManager_UploadAndGet(t *testing.T) {
	store := NewMemoryGradientStore()
	manager := NewGradientManager(store, "test-key-12345")

	// 测试上传梯度
	req := &GradientUploadRequest{
		UserID:       "user_001",
		TaskID:       "task_001",
		ModelVersion: "v1.0.0",
		Round:        1,
		Data:         []float64{0.1, 0.2, 0.3, 0.4, 0.5},
		Metadata: GradientMetadata{
			Samples:      100,
			Epochs:       5,
			Quality:      85.5,
			LearningRate: 0.01,
			BatchSize:    32,
			Loss:         0.5,
			Accuracy:     0.85,
		},
	}

	resp, err := manager.UploadGradient(req)
	if err != nil {
		t.Fatalf("failed to upload gradient: %v", err)
	}

	if resp.Status != "success" {
		t.Errorf("expected status 'success', got '%s'", resp.Status)
	}

	// 测试获取梯度
	_, data, err := manager.GetGradient(resp.GradientID)
	if err != nil {
		t.Fatalf("failed to get gradient: %v", err)
	}

	// 验证数据（由于量化和压缩，数据会有一定误差）
	if len(data) != len(req.Data) {
		t.Errorf("expected %d parameters, got %d", len(req.Data), len(data))
	}

	for i := 0; i < len(data); i++ {
		diff := math.Abs(data[i] - req.Data[i])
		if diff > 0.01 { // 允许1%的误差
			t.Errorf("parameter %d: expected %f, got %f, diff %f", i, req.Data[i], data[i], diff)
		}
	}
}

func TestGradientManager_Compression(t *testing.T) {
	manager := NewGradientManager(nil, "test-key")

	// 测试压缩解压
	original := []float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1.0}
	compressed, ratio, err := manager.compressGradients(original)
	if err != nil {
		t.Fatalf("failed to compress: %v", err)
	}

	// 验证压缩率
	if ratio == 0 {
		t.Error("compression ratio should not be zero")
	}

	// 验证解压
	decompressed, err := manager.decompressGradients(compressed)
	if err != nil {
		t.Fatalf("failed to decompress: %v", err)
	}

	if len(decompressed) != len(original) {
		t.Errorf("expected %d parameters, got %d", len(original), len(decompressed))
	}
}

func TestGradientManager_Encryption(t *testing.T) {
	manager := NewGradientManager(nil, "test-key-12345")

	// 测试加密解密
	plaintext := []byte("test gradient data for encryption")
	encrypted, err := manager.encryptData(plaintext)
	if err != nil {
		t.Fatalf("failed to encrypt: %v", err)
	}

	// 验证密文与明文不同
	if string(encrypted) == string(plaintext) {
		t.Error("encrypted data should be different from plaintext")
	}

	// 验证解密
	decrypted, err := manager.decryptData(encrypted)
	if err != nil {
		t.Fatalf("failed to decrypt: %v", err)
	}

	if string(decrypted) != string(plaintext) {
		t.Error("decrypted data should match plaintext")
	}
}

func TestGradientManager_Verification(t *testing.T) {
	manager := NewGradientManager(nil, "test-key")

	// 测试校验和计算
	data := []byte("test data")
	checksum1 := manager.calculateChecksum(data)
	checksum2 := manager.calculateChecksum(data)

	if checksum1 != checksum2 {
		t.Error("same data should produce same checksum")
	}

	// 验证不同数据产生不同校验和
	differentData := []byte("different data")
	checksum3 := manager.calculateChecksum(differentData)
	if checksum1 == checksum3 {
		t.Error("different data should produce different checksums")
	}

	// 验证校验和检查
	if !manager.verifyChecksum(data, checksum1) {
		t.Error("checksum verification should pass for correct data")
	}

	if manager.verifyChecksum(differentData, checksum1) {
		t.Error("checksum verification should fail for incorrect data")
	}
}

func TestSparsifyGradients(t *testing.T) {
	gradients := []float64{0.1, 0.5, 0.01, 0.8, 0.02, 0.3, 0.001, 0.6, 0.04, 0.9}

	sparse, indices := SparsifyGradients(gradients, 0.5)

	// 验证稀疏化保留了最重要的梯度
	if len(sparse) != len(gradients) {
		t.Errorf("expected %d parameters, got %d", len(gradients), len(sparse))
	}

	// 验证索引数量
	expectedIndices := int(float64(len(gradients)) * 0.5)
	if len(indices) != expectedIndices {
		t.Errorf("expected %d indices, got %d", expectedIndices, len(indices))
	}

	// 验证保留的是大值
	for _, idx := range indices {
		if math.Abs(gradients[idx]) < 0.1 {
			t.Errorf("small value %f at index %d should not be kept", gradients[idx], idx)
		}
	}
}

func TestClipGradients(t *testing.T) {
	gradients := []float64{10.0, 5.0, 1.0, 0.5, 0.1}
	maxNorm := 5.0

	clipped := ClipGradients(gradients, maxNorm)

	// 计算裁剪后的范数
	norm := 0.0
	for _, g := range clipped {
		norm += g * g
	}
	norm = math.Sqrt(norm)

	if norm > maxNorm*1.01 { // 允许1%的误差
		t.Errorf("clipped norm %f should not exceed maxNorm %f", norm, maxNorm)
	}
}

func TestGradientAggregator_Aggregate(t *testing.T) {
	store := NewMemoryGradientStore()
	manager := NewGradientManager(store, "test-key")
	aggregator := NewGradientAggregator(store)

	// 上传多个梯度
	userIDs := []string{"user_001", "user_002", "user_003"}
	for i, userID := range userIDs {
		req := &GradientUploadRequest{
			UserID:       userID,
			TaskID:       "task_001",
			ModelVersion: "v1.0.0",
			Round:        1,
			Data:         []float64{float64(i) * 0.1, float64(i) * 0.2, float64(i) * 0.3},
			Metadata: GradientMetadata{
				Samples: 100,
				Round:   1,
			},
		}
		manager.UploadGradient(req)
	}

	// 测试聚合
	result, err := aggregator.AggregateGradients("task_001", 1, manager)
	if err != nil {
		t.Fatalf("failed to aggregate: %v", err)
	}

	if len(result) != 3 {
		t.Errorf("expected 3 parameters, got %d", len(result))
	}
}

func TestMemoryGradientStore(t *testing.T) {
	store := NewMemoryGradientStore()

	// 测试保存和获取
	gradient := &Gradient{
		ID:     "grad_001",
		UserID: "user_001",
		TaskID: "task_001",
		Round:  1,
		Data:   []byte("test data"),
	}

	if err := store.Save(gradient); err != nil {
		t.Fatalf("failed to save: %v", err)
	}

	retrieved, err := store.GetByID("grad_001")
	if err != nil {
		t.Fatalf("failed to get: %v", err)
	}

	if retrieved.ID != gradient.ID {
		t.Errorf("expected ID %s, got %s", gradient.ID, retrieved.ID)
	}

	// 测试按用户和任务获取
	gradients, err := store.GetByUserAndTask("user_001", "task_001")
	if err != nil {
		t.Fatalf("failed to get by user and task: %v", err)
	}

	if len(gradients) != 1 {
		t.Errorf("expected 1 gradient, got %d", len(gradients))
	}

	// 测试按轮次获取
	gradients, err = store.GetByRound("task_001", 1)
	if err != nil {
		t.Fatalf("failed to get by round: %v", err)
	}

	if len(gradients) != 1 {
		t.Errorf("expected 1 gradient, got %d", len(gradients))
	}

	// 测试删除
	if err := store.Delete("grad_001"); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	_, err = store.GetByID("grad_001")
	if err == nil {
		t.Error("should return error after deletion")
	}
}