package tracker

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"time"
)

// Gradient 梯度记录
type Gradient struct {
	ID            string           `json:"id"`
	UserID        string           `json:"user_id"`
	TaskID        string           `json:"task_id"`
	ModelVersion  string           `json:"model_version"`
	Round         int              `json:"round"`
	Data          []byte           `json:"data"` // 加密梯度数据
	Metadata      GradientMetadata `json:"metadata"`
	Timestamp     int64            `json:"timestamp"`
	Verified      bool             `json:"verified"`
	Checksum      string           `json:"checksum"`
}

// GradientMetadata 梯度元数据
type GradientMetadata struct {
	Samples       int     `json:"samples"`
	Epochs        int     `json:"epochs"`
	Quality       float64 `json:"quality"`
	LearningRate  float64 `json:"learning_rate"`
	BatchSize     int     `json:"batch_size"`
	Loss          float64 `json:"loss"`
	Accuracy      float64 `json:"accuracy"`
	CompressionRatio float64 `json:"compression_ratio"`
	Round            int     `json:"round"`
}

// GradientUploadRequest 梯度上传请求
type GradientUploadRequest struct {
	UserID       string           `json:"user_id" binding:"required"`
	TaskID       string           `json:"task_id" binding:"required"`
	ModelVersion string           `json:"model_version" binding:"required"`
	Round        int              `json:"round" binding:"required"`
	Data         []float64        `json:"data" binding:"required"`
	Metadata     GradientMetadata `json:"metadata"`
}

// GradientUploadResponse 梯度上传响应
type GradientUploadResponse struct {
	GradientID string `json:"gradient_id"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}

// GradientStore 梯度存储接口
type GradientStore interface {
	Save(gradient *Gradient) error
	GetByID(id string) (*Gradient, error)
	GetByUserAndTask(userID, taskID string) ([]*Gradient, error)
	GetByRound(taskID string, round int) ([]*Gradient, error)
	GetLatestByUser(userID, taskID string) (*Gradient, error)
	Delete(id string) error
}

// MemoryGradientStore 内存梯度存储（用于测试和开发）
type MemoryGradientStore struct {
	gradients map[string]*Gradient
}

// NewMemoryGradientStore 创建内存梯度存储
func NewMemoryGradientStore() *MemoryGradientStore {
	return &MemoryGradientStore{
		gradients: make(map[string]*Gradient),
	}
}

// Save 保存梯度
func (s *MemoryGradientStore) Save(gradient *Gradient) error {
	s.gradients[gradient.ID] = gradient
	return nil
}

// GetByID 根据ID获取梯度
func (s *MemoryGradientStore) GetByID(id string) (*Gradient, error) {
	g, ok := s.gradients[id]
	if !ok {
		return nil, errors.New("gradient not found")
	}
	return g, nil
}

// GetByUserAndTask 获取用户的任务梯度
func (s *MemoryGradientStore) GetByUserAndTask(userID, taskID string) ([]*Gradient, error) {
	var result []*Gradient
	for _, g := range s.gradients {
		if g.UserID == userID && g.TaskID == taskID {
			result = append(result, g)
		}
	}
	return result, nil
}

// GetByRound 获取某轮次的所有梯度
func (s *MemoryGradientStore) GetByRound(taskID string, round int) ([]*Gradient, error) {
	var result []*Gradient
	for _, g := range s.gradients {
		if g.TaskID == taskID && g.Round == round {
			result = append(result, g)
		}
	}
	return result, nil
}

// GetLatestByUser 获取用户最新的梯度
func (s *MemoryGradientStore) GetLatestByUser(userID, taskID string) (*Gradient, error) {
	var latest *Gradient
	for _, g := range s.gradients {
		if g.UserID == userID && g.TaskID == taskID {
			if latest == nil || g.Round > latest.Round {
				latest = g
			}
		}
	}
	if latest == nil {
		return nil, errors.New("no gradient found")
	}
	return latest, nil
}

// Delete 删除梯度
func (s *MemoryGradientStore) Delete(id string) error {
	delete(s.gradients, id)
	return nil
}

// GradientManager 梯度管理器
type GradientManager struct {
	store      GradientStore
	encryptKey []byte
}

// NewGradientManager 创建梯度管理器
func NewGradientManager(store GradientStore, encryptKey string) *GradientManager {
	key := sha256.Sum256([]byte(encryptKey))
	return &GradientManager{
		store:      store,
		encryptKey: key[:],
	}
}

// UploadGradient 上传梯度
func (m *GradientManager) UploadGradient(req *GradientUploadRequest) (*GradientUploadResponse, error) {
	// 1. 压缩梯度数据
	compressed, ratio, err := m.compressGradients(req.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to compress gradients: %w", err)
	}

	// 2. 加密梯度数据
	encrypted, err := m.encryptData(compressed)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt gradients: %w", err)
	}

	// 3. 计算校验和
	checksum := m.calculateChecksum(encrypted)

	// 4. 生成梯度ID
	gradientID := generateGradientID(req.UserID, req.TaskID, req.Round)

	// 5. 创建梯度记录
	gradient := &Gradient{
		ID:           gradientID,
		UserID:       req.UserID,
		TaskID:       req.TaskID,
		ModelVersion: req.ModelVersion,
		Round:        req.Round,
		Data:         encrypted,
		Metadata:     req.Metadata,
		Timestamp:    time.Now().Unix(),
		Verified:     false,
		Checksum:     checksum,
	}
	gradient.Metadata.CompressionRatio = ratio

	// 6. 验证梯度
	if err := m.verifyGradient(gradient); err != nil {
		return nil, fmt.Errorf("gradient verification failed: %w", err)
	}
	gradient.Verified = true

	// 7. 保存梯度
	if err := m.store.Save(gradient); err != nil {
		return nil, fmt.Errorf("failed to save gradient: %w", err)
	}

	return &GradientUploadResponse{
		GradientID: gradientID,
		Status:     "success",
		Message:    "gradient uploaded successfully",
	}, nil
}

// GetGradient 获取并解密梯度
func (m *GradientManager) GetGradient(gradientID string) (*Gradient, []float64, error) {
	gradient, err := m.store.GetByID(gradientID)
	if err != nil {
		return nil, nil, err
	}

	// 验证校验和
	if !m.verifyChecksum(gradient.Data, gradient.Checksum) {
		return nil, nil, errors.New("gradient checksum mismatch")
	}

	// 解密数据
	decrypted, err := m.decryptData(gradient.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to decrypt gradient: %w", err)
	}

	// 解压数据
	data, err := m.decompressGradients(decrypted)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to decompress gradient: %w", err)
	}

	return gradient, data, nil
}

// compressGradients 压缩梯度数据（使用量化）
func (m *GradientManager) compressGradients(data []float64) ([]byte, float64, error) {
	if len(data) == 0 {
		return nil, 0, errors.New("empty gradient data")
	}

	// 使用8位量化压缩
	quantized := make([]int8, len(data))
	minVal, maxVal := data[0], data[0]

	// 找到最小值和最大值
	for _, v := range data {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}

	// 量化范围
	range_ := maxVal - minVal
	if range_ == 0 {
		range_ = 1
	}

	// 量化到[-128, 127]
	for i, v := range data {
		normalized := (v - minVal) / range_
		quantized[i] = int8(normalized*255 - 128)
	}

	// 构建压缩数据
	result := make([]byte, 16+len(quantized))
	binary.LittleEndian.PutUint64(result[0:8], math.Float64bits(minVal))
	binary.LittleEndian.PutUint64(result[8:16], math.Float64bits(maxVal))
	for i, v := range quantized {
		result[16+i] = byte(v)
	}

	// 计算压缩率
	originalSize := len(data) * 8 // float64 = 8 bytes
	compressedSize := len(result)
	ratio := float64(compressedSize) / float64(originalSize)

	return result, ratio, nil
}

// decompressGradients 解压梯度数据
func (m *GradientManager) decompressGradients(data []byte) ([]float64, error) {
	if len(data) < 16 {
		return nil, errors.New("invalid compressed data")
	}

	minVal := math.Float64frombits(binary.LittleEndian.Uint64(data[0:8]))
	maxVal := math.Float64frombits(binary.LittleEndian.Uint64(data[8:16]))
	range_ := maxVal - minVal

	quantized := data[16:]
	result := make([]float64, len(quantized))

	for i, v := range quantized {
		normalized := (float64(int8(v)) + 128) / 255
		result[i] = minVal + normalized*range_
	}

	return result, nil
}

// encryptData 加密数据（使用AES-GCM）
func (m *GradientManager) encryptData(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(m.encryptKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// decryptData 解密数据
func (m *GradientManager) decryptData(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(m.encryptKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

// calculateChecksum 计算校验和
func (m *GradientManager) calculateChecksum(data []byte) string {
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}

// verifyChecksum 验证校验和
func (m *GradientManager) verifyChecksum(data []byte, checksum string) bool {
	return m.calculateChecksum(data) == checksum
}

// verifyGradient 验证梯度
func (m *GradientManager) verifyGradient(gradient *Gradient) error {
	// 检查基本字段
	if gradient.UserID == "" {
		return errors.New("user_id is required")
	}
	if gradient.TaskID == "" {
		return errors.New("task_id is required")
	}
	if gradient.Round < 0 {
		return errors.New("round must be non-negative")
	}
	if len(gradient.Data) == 0 {
		return errors.New("gradient data is empty")
	}

	// 验证元数据
	if gradient.Metadata.Samples <= 0 {
		return errors.New("invalid sample count")
	}
	if gradient.Metadata.Quality < 0 || gradient.Metadata.Quality > 100 {
		return errors.New("quality score must be between 0 and 100")
	}

	// 验证校验和
	if !m.verifyChecksum(gradient.Data, gradient.Checksum) {
		return errors.New("checksum verification failed")
	}

	return nil
}

// generateGradientID 生成梯度ID
func generateGradientID(userID, taskID string, round int) string {
	data := fmt.Sprintf("%s:%s:%d:%d", userID, taskID, round, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("grad_%x", hash[:16])
}

// RecordGradient 记录梯度（兼容旧接口）
func RecordGradient(userID, taskID string, data []byte, metadata GradientMetadata) (*Gradient, error) {
	gradientID := generateGradientID(userID, taskID, metadata.Round)
	return &Gradient{
		ID:        gradientID,
		UserID:    userID,
		TaskID:    taskID,
		Data:      data,
		Metadata:  metadata,
		Timestamp: time.Now().Unix(),
	}, nil
}

// Serialize 序列化梯度
func (g *Gradient) Serialize() ([]byte, error) {
	return json.Marshal(g)
}

// Deserialize 反序列化梯度
func Deserialize(data []byte) (*Gradient, error) {
	var g Gradient
	err := json.Unmarshal(data, &g)
	return &g, err
}

// GradientAggregator 梯度聚合器
type GradientAggregator struct {
	store GradientStore
}

// NewGradientAggregator 创建梯度聚合器
func NewGradientAggregator(store GradientStore) *GradientAggregator {
	return &GradientAggregator{store: store}
}

// AggregateGradients 聚合梯度（FedAvg）
func (a *GradientAggregator) AggregateGradients(taskID string, round int, manager *GradientManager) ([]float64, error) {
	gradients, err := a.store.GetByRound(taskID, round)
	if err != nil {
		return nil, err
	}

	if len(gradients) == 0 {
		return nil, errors.New("no gradients to aggregate")
	}

	// 解密并解压所有梯度
	var allGradients [][]float64
	totalSamples := 0

	for _, g := range gradients {
		_, data, err := manager.GetGradient(g.ID)
		if err != nil {
			continue // 跳过无法解密的梯度
		}
		allGradients = append(allGradients, data)
		totalSamples += g.Metadata.Samples
	}

	if len(allGradients) == 0 {
		return nil, errors.New("no valid gradients to aggregate")
	}

	// 检查所有梯度维度是否一致
	dim := len(allGradients[0])
	for _, g := range allGradients {
		if len(g) != dim {
			return nil, errors.New("gradient dimensions mismatch")
		}
	}

	// FedAvg: 加权平均
	result := make([]float64, dim)
	for i := 0; i < dim; i++ {
		weightedSum := 0.0
		for j, g := range allGradients {
			weight := float64(gradients[j].Metadata.Samples) / float64(totalSamples)
			weightedSum += g[i] * weight
		}
		result[i] = weightedSum
	}

	return result, nil
}

// SparsifyGradients 梯度稀疏化（Top-k）
func SparsifyGradients(gradients []float64, sparsity float64) ([]float64, []int) {
	if sparsity <= 0 || sparsity >= 1 {
		return gradients, nil
	}

	k := int(float64(len(gradients)) * (1 - sparsity))
	if k <= 0 {
		return gradients, nil
	}

	// 找到绝对值最大的k个索引
	type indexedValue struct {
		index int
		value float64
		abs   float64
	}

	indexed := make([]indexedValue, len(gradients))
	for i, v := range gradients {
		indexed[i] = indexedValue{i, v, math.Abs(v)}
	}

	// 按绝对值排序（简单的选择算法）
	for i := 0; i < k; i++ {
		maxIdx := i
		for j := i + 1; j < len(indexed); j++ {
			if indexed[j].abs > indexed[maxIdx].abs {
				maxIdx = j
			}
		}
		indexed[i], indexed[maxIdx] = indexed[maxIdx], indexed[i]
	}

	// 构建稀疏梯度
	sparse := make([]float64, len(gradients))
	indices := make([]int, k)
	for i := 0; i < k; i++ {
		idx := indexed[i].index
		sparse[idx] = indexed[i].value
		indices[i] = idx
	}

	return sparse, indices
}

// ClipGradients 梯度裁剪
func ClipGradients(gradients []float64, maxNorm float64) []float64 {
	if maxNorm <= 0 {
		return gradients
	}

	// 计算L2范数
	norm := 0.0
	for _, g := range gradients {
		norm += g * g
	}
	norm = math.Sqrt(norm)

	if norm > maxNorm {
		scale := maxNorm / norm
		clipped := make([]float64, len(gradients))
		for i, g := range gradients {
			clipped[i] = g * scale
		}
		return clipped
	}

	return gradients
}
