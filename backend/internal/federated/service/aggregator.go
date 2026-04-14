package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"gaas-platform/backend/internal/federated/tracker"
)

// AggregationStrategy 聚合策略类型
type AggregationStrategy string

const (
	// FedAvg 标准FedAvg算法
	FedAvg AggregationStrategy = "fedavg"
	// FedProx 带近端项的FedAvg
	FedProx AggregationStrategy = "fedprox"
	// SCAFFOLD 带控制变量的SCAFFOLD算法
	SCAFFOLD AggregationStrategy = "scaffold"
	// AsyncFed 异步联邦学习
	AsyncFed AggregationStrategy = "async"
	// PersonalizedFL 个性化联邦学习
	PersonalizedFL AggregationStrategy = "personalized"
)

// AggregationStatus 聚合状态
type AggregationStatus string

const (
	AggregationStatusPending   AggregationStatus = "pending"
	AggregationStatusRunning   AggregationStatus = "running"
	AggregationStatusCompleted AggregationStatus = "completed"
	AggregationStatusFailed    AggregationStatus = "failed"
)

// GlobalModel 全局模型
type GlobalModel struct {
	ID            string                 `json:"id"`
	TaskID        string                 `json:"task_id"`
	Version       string                 `json:"version"`
	Round         int                    `json:"round"`
	Parameters    []float64              `json:"parameters"`
	Metadata      ModelMetadata          `json:"metadata"`
	Status        string                 `json:"status"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
	Checksum      string                 `json:"checksum"`
	ParentVersion string                 `json:"parent_version"`
}

// ModelMetadata 模型元数据
type ModelMetadata struct {
	TotalSamples      int                `json:"total_samples"`
	ParticipatingClients int             `json:"participating_clients"`
	AggregationTime   int64              `json:"aggregation_time_ms"`
	Loss              float64            `json:"loss"`
	Accuracy          float64            `json:"accuracy"`
	Strategy          AggregationStrategy `json:"strategy"`
	Hyperparameters   map[string]float64 `json:"hyperparameters"`
}

// AggregationJob 聚合任务
type AggregationJob struct {
	ID              string            `json:"id"`
	TaskID          string            `json:"task_id"`
	Round           int               `json:"round"`
	Strategy        AggregationStrategy `json:"strategy"`
	Status          AggregationStatus `json:"status"`
	GradientIDs     []string          `json:"gradient_ids"`
	ResultModelID   string            `json:"result_model_id"`
	Error           string            `json:"error"`
	CreatedAt       time.Time         `json:"created_at"`
	StartedAt       *time.Time        `json:"started_at"`
	CompletedAt     *time.Time        `json:"completed_at"`
}

// AsyncUpdate 异步更新
type AsyncUpdate struct {
	UserID         string    `json:"user_id"`
	TaskID         string    `json:"task_id"`
	Gradient       []float64 `json:"gradient"`
	Timestamp      int64     `json:"timestamp"`
	Staleness      int       `json:"staleness"`
	ModelVersion   string    `json:"model_version"`
}

// PersonalizedModel 个性化模型
type PersonalizedModel struct {
	UserID         string    `json:"user_id"`
	TaskID         string    `json:"task_id"`
	BaseVersion    string    `json:"base_version"`
	Parameters     []float64 `json:"parameters"`
	PersonalizationRate float64 `json:"personalization_rate"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ModelStore 模型存储接口
type ModelStore interface {
	SaveModel(model *GlobalModel) error
	GetModel(id string) (*GlobalModel, error)
	GetLatestModel(taskID string) (*GlobalModel, error)
	GetModelByVersion(taskID, version string) (*GlobalModel, error)
	GetModelHistory(taskID string, limit int) ([]*GlobalModel, error)
	DeleteModel(id string) error
}

// JobStore 任务存储接口
type JobStore interface {
	SaveJob(job *AggregationJob) error
	GetJob(id string) (*AggregationJob, error)
	GetPendingJobs() ([]*AggregationJob, error)
	GetJobsByTask(taskID string) ([]*AggregationJob, error)
	UpdateJob(job *AggregationJob) error
}

// MemoryModelStore 内存模型存储
type MemoryModelStore struct {
	models map[string]*GlobalModel
	mu     sync.RWMutex
}

// NewMemoryModelStore 创建内存模型存储
func NewMemoryModelStore() ModelStore {
	s := &MemoryModelStore{
		models: make(map[string]*GlobalModel),
	}
	return s
}

// SaveModel 保存模型
func (s *MemoryModelStore) SaveModel(model *GlobalModel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.models[model.ID] = model
	return nil
}

// GetModel 获取模型
func (s *MemoryModelStore) GetModel(id string) (*GlobalModel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	model, ok := s.models[id]
	if !ok {
		return nil, errors.New("model not found")
	}
	return model, nil
}

// GetLatestModel 获取最新模型
func (s *MemoryModelStore) GetLatestModel(taskID string) (*GlobalModel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var latest *GlobalModel
	for _, m := range s.models {
		if m.TaskID == taskID {
			if latest == nil || m.Round > latest.Round {
				latest = m
			}
		}
	}
	if latest == nil {
		return nil, errors.New("no model found for task")
	}
	return latest, nil
}

// GetModelByVersion 根据版本获取模型
func (s *MemoryModelStore) GetModelByVersion(taskID, version string) (*GlobalModel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, m := range s.models {
		if m.TaskID == taskID && m.Version == version {
			return m, nil
		}
	}
	return nil, errors.New("model not found")
}

// GetModelHistory 获取模型历史
func (s *MemoryModelStore) GetModelHistory(taskID string, limit int) ([]*GlobalModel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var history []*GlobalModel
	for _, m := range s.models {
		if m.TaskID == taskID {
			history = append(history, m)
		}
	}

	// 按轮次降序排序
	for i := 0; i < len(history)-1; i++ {
		for j := i + 1; j < len(history); j++ {
			if history[i].Round < history[j].Round {
				history[i], history[j] = history[j], history[i]
			}
		}
	}

	if limit > 0 && limit < len(history) {
		history = history[:limit]
	}
	return history, nil
}

// DeleteModel 删除模型
func (s *MemoryModelStore) DeleteModel(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.models, id)
	return nil
}

// MemoryJobStore 内存任务存储
type MemoryJobStore struct {
	jobs map[string]*AggregationJob
	mu   sync.RWMutex
}

// NewMemoryJobStore 创建内存任务存储
func NewMemoryJobStore() JobStore {
	s := &MemoryJobStore{
		jobs: make(map[string]*AggregationJob),
	}
	return s
}

// SaveJob 保存任务
func (s *MemoryJobStore) SaveJob(job *AggregationJob) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[job.ID] = job
	return nil
}

// GetJob 获取任务
func (s *MemoryJobStore) GetJob(id string) (*AggregationJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[id]
	if !ok {
		return nil, errors.New("job not found")
	}
	return job, nil
}

// GetPendingJobs 获取待处理任务
func (s *MemoryJobStore) GetPendingJobs() ([]*AggregationJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var pending []*AggregationJob
	for _, job := range s.jobs {
		if job.Status == AggregationStatusPending {
			pending = append(pending, job)
		}
	}
	return pending, nil
}

// GetJobsByTask 获取任务的所有作业
func (s *MemoryJobStore) GetJobsByTask(taskID string) ([]*AggregationJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var jobs []*AggregationJob
	for _, job := range s.jobs {
		if job.TaskID == taskID {
			jobs = append(jobs, job)
		}
	}
	return jobs, nil
}

// UpdateJob 更新任务
func (s *MemoryJobStore) UpdateJob(job *AggregationJob) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[job.ID] = job
	return nil
}

// AggregatorService 聚合服务
type AggregatorService struct {
	modelStore    ModelStore
	jobStore      JobStore
	gradientStore tracker.GradientStore
	mu            sync.RWMutex

	// 个性化模型存储
	personalizedModels map[string]*PersonalizedModel

	// 异步更新队列
	asyncQueue     chan *AsyncUpdate
	asyncWorkers   int
	stopOnce       sync.Once

	// 控制变量（用于SCAFFOLD）
	controlVars    map[string][]float64
}

// AggregatorConfig 聚合器配置
type AggregatorConfig struct {
	DefaultStrategy      AggregationStrategy
	AsyncWorkers         int
	MaxStaleness         int
	PersonalizationRate  float64
	FedProxMu            float64
}

// DefaultAggregatorConfig 默认配置
func DefaultAggregatorConfig() *AggregatorConfig {
	return &AggregatorConfig{
		DefaultStrategy:     FedAvg,
		AsyncWorkers:        4,
		MaxStaleness:        5,
		PersonalizationRate: 0.1,
		FedProxMu:           0.01,
	}
}

// NewAggregatorService 创建聚合服务
func NewAggregatorService(
	modelStore ModelStore,
	jobStore JobStore,
	gradientStore tracker.GradientStore,
	config *AggregatorConfig,
) *AggregatorService {
	if config == nil {
		config = DefaultAggregatorConfig()
	}

	svc := &AggregatorService{
		modelStore:         modelStore,
		jobStore:           jobStore,
		gradientStore:      gradientStore,
		personalizedModels: make(map[string]*PersonalizedModel),
		asyncQueue:         make(chan *AsyncUpdate, 1000),
		asyncWorkers:       config.AsyncWorkers,
		controlVars:        make(map[string][]float64),
	}

	// 启动异步工作线程
	for i := 0; i < config.AsyncWorkers; i++ {
		go svc.asyncWorker()
	}

	return svc
}

// Stop stops the aggregator service and its background workers
func (s *AggregatorService) Stop() {
	s.stopOnce.Do(func() {
		close(s.asyncQueue)
	})
}

// CreateAggregationJob 创建聚合任务
func (s *AggregatorService) CreateAggregationJob(ctx context.Context, taskID string, round int, strategy AggregationStrategy, gradientIDs []string) (*AggregationJob, error) {
	jobID := generateJobID(taskID, round)
	job := &AggregationJob{
		ID:          jobID,
		TaskID:      taskID,
		Round:       round,
		Strategy:    strategy,
		Status:      AggregationStatusPending,
		GradientIDs: gradientIDs,
		CreatedAt:   time.Now(),
	}

	if err := s.jobStore.SaveJob(job); err != nil {
		return nil, fmt.Errorf("failed to save job: %w", err)
	}

	return job, nil
}

// ExecuteAggregation 执行聚合
func (s *AggregatorService) ExecuteAggregation(ctx context.Context, jobID string, manager *tracker.GradientManager) (*GlobalModel, error) {
	job, err := s.jobStore.GetJob(jobID)
	if err != nil {
		return nil, err
	}

	// 更新任务状态
	now := time.Now()
	job.Status = AggregationStatusRunning
	job.StartedAt = &now
	if err := s.jobStore.UpdateJob(job); err != nil {
		return nil, err
	}

	startTime := time.Now()

	// 获取所有梯度
	var gradients [][]float64
	var metadataList []tracker.GradientMetadata
	totalSamples := 0

	for _, gradientID := range job.GradientIDs {
		_, data, err := manager.GetGradient(gradientID)
		if err != nil {
			continue // 跳过无效的梯度
		}
		gradients = append(gradients, data)

		// 获取梯度元数据
		g, err := s.gradientStore.GetByID(gradientID)
		if err == nil {
			metadataList = append(metadataList, g.Metadata)
			totalSamples += g.Metadata.Samples
		}
	}

	if len(gradients) == 0 {
		job.Status = AggregationStatusFailed
		job.Error = "no valid gradients"
		s.jobStore.UpdateJob(job)
		return nil, errors.New("no valid gradients to aggregate")
	}

	// 获取上一轮全局模型
	prevModel, err := s.modelStore.GetLatestModel(job.TaskID)
	if err != nil {
		// 如果是第一轮，创建初始模型
		if job.Round == 0 {
			prevModel = &GlobalModel{
				ID:         generateModelID(job.TaskID, 0),
				TaskID:     job.TaskID,
				Version:    "v0.0.0",
				Round:      0,
				Parameters: make([]float64, len(gradients[0])),
				Status:     "active",
				CreatedAt:  time.Now(),
			}
		} else {
			job.Status = AggregationStatusFailed
			job.Error = err.Error()
			s.jobStore.UpdateJob(job)
			return nil, err
		}
	}

	// 执行聚合
	var aggregatedParams []float64
	switch job.Strategy {
	case FedAvg:
		aggregatedParams = s.fedAvg(gradients, metadataList, prevModel.Parameters)
	case FedProx:
		aggregatedParams = s.fedProx(gradients, metadataList, prevModel.Parameters)
	case SCAFFOLD:
		aggregatedParams = s.scaffold(gradients, metadataList, prevModel.Parameters, job.TaskID)
	default:
		aggregatedParams = s.fedAvg(gradients, metadataList, prevModel.Parameters)
	}

	// 计算模型指标
	avgLoss := 0.0
	avgAccuracy := 0.0
	for _, m := range metadataList {
		avgLoss += m.Loss
		avgAccuracy += m.Accuracy
	}
	if len(metadataList) > 0 {
		avgLoss /= float64(len(metadataList))
		avgAccuracy /= float64(len(metadataList))
	}

	// 创建新模型
	modelID := generateModelID(job.TaskID, job.Round+1)
	model := &GlobalModel{
		ID:            modelID,
		TaskID:        job.TaskID,
		Version:       generateVersion(job.Round + 1),
		Round:         job.Round + 1,
		Parameters:    aggregatedParams,
		Status:        "active",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		Checksum:      calculateModelChecksum(aggregatedParams),
		ParentVersion: prevModel.Version,
		Metadata: ModelMetadata{
			TotalSamples:         totalSamples,
			ParticipatingClients: len(gradients),
			AggregationTime:      time.Since(startTime).Milliseconds(),
			Loss:                 avgLoss,
			Accuracy:             avgAccuracy,
			Strategy:             job.Strategy,
		},
	}

	// 保存模型
	if err := s.modelStore.SaveModel(model); err != nil {
		job.Status = AggregationStatusFailed
		job.Error = err.Error()
		s.jobStore.UpdateJob(job)
		return nil, err
	}

	// 更新任务状态
	completedAt := time.Now()
	job.Status = AggregationStatusCompleted
	job.ResultModelID = model.ID
	job.CompletedAt = &completedAt
	if err := s.jobStore.UpdateJob(job); err != nil {
		return nil, err
	}

	return model, nil
}

// fedAvg FedAvg算法实现
func (s *AggregatorService) fedAvg(gradients [][]float64, metadata []tracker.GradientMetadata, prevParams []float64) []float64 {
	if len(gradients) == 0 {
		return prevParams
	}

	dim := len(gradients[0])
	totalSamples := 0
	for _, m := range metadata {
		totalSamples += m.Samples
	}

	// 加权平均
	aggregated := make([]float64, dim)
	for i := 0; i < dim; i++ {
		weightedSum := 0.0
		for j, grad := range gradients {
			weight := float64(metadata[j].Samples) / float64(totalSamples)
			weightedSum += grad[i] * weight
		}
		aggregated[i] = prevParams[i] + weightedSum
	}

	return aggregated
}

// fedProx FedProx算法实现（带近端项）
func (s *AggregatorService) fedProx(gradients [][]float64, metadata []tracker.GradientMetadata, prevParams []float64) []float64 {
	if len(gradients) == 0 {
		return prevParams
	}

	mu := 0.01 // 近端项系数
	dim := len(gradients[0])
	totalSamples := 0
	for _, m := range metadata {
		totalSamples += m.Samples
	}

	// 加权平均 + 近端项
	aggregated := make([]float64, dim)
	for i := 0; i < dim; i++ {
		weightedSum := 0.0
		for j, grad := range gradients {
			weight := float64(metadata[j].Samples) / float64(totalSamples)
			// 添加近端项: mu * (x - x_prev)
			proximal := mu * (grad[i] - prevParams[i])
			weightedSum += (grad[i] + proximal) * weight
		}
		aggregated[i] = prevParams[i] + weightedSum
	}

	return aggregated
}

// scaffold SCAFFOLD算法实现（带控制变量）
func (s *AggregatorService) scaffold(gradients [][]float64, metadata []tracker.GradientMetadata, prevParams []float64, taskID string) []float64 {
	if len(gradients) == 0 {
		return prevParams
	}

	dim := len(gradients[0])

	// 获取或初始化控制变量
	controlVar, ok := s.controlVars[taskID]
	if !ok || len(controlVar) != dim {
		controlVar = make([]float64, dim)
		s.controlVars[taskID] = controlVar
	}

	totalSamples := 0
	for _, m := range metadata {
		totalSamples += m.Samples
	}

	// SCAFFOLD更新
	aggregated := make([]float64, dim)
	newControlVar := make([]float64, dim)

	for i := 0; i < dim; i++ {
		weightedSum := 0.0
		for j, grad := range gradients {
			weight := float64(metadata[j].Samples) / float64(totalSamples)
			// 控制变量修正
			corrected := grad[i] - controlVar[i]
			weightedSum += corrected * weight
		}
		aggregated[i] = prevParams[i] + weightedSum
		newControlVar[i] = controlVar[i] + weightedSum/float64(len(gradients))
	}

	// 更新控制变量
	s.controlVars[taskID] = newControlVar

	return aggregated
}

// SubmitAsyncUpdate 提交异步更新
func (s *AggregatorService) SubmitAsyncUpdate(update *AsyncUpdate) error {
	select {
	case s.asyncQueue <- update:
		return nil
	default:
		return errors.New("async queue is full")
	}
}

// asyncWorker 异步工作线程
func (s *AggregatorService) asyncWorker() {
	for update := range s.asyncQueue {
		s.processAsyncUpdate(update)
	}
}

// processAsyncUpdate 处理异步更新
func (s *AggregatorService) processAsyncUpdate(update *AsyncUpdate) {
	// 获取当前全局模型
	model, err := s.modelStore.GetLatestModel(update.TaskID)
	if err != nil {
		return
	}

	// 计算陈旧性权重
	staleness := update.Staleness
	if staleness <= 0 {
		staleness = 1
	}
	weight := 1.0 / math.Sqrt(float64(staleness))

	// 异步聚合
	dim := len(model.Parameters)
	if len(update.Gradient) != dim {
		return
	}

	newParams := make([]float64, dim)
	for i := 0; i < dim; i++ {
		newParams[i] = model.Parameters[i] + update.Gradient[i]*weight
	}

	// 更新模型
	model.Parameters = newParams
	model.UpdatedAt = time.Now()
	model.Checksum = calculateModelChecksum(newParams)

	s.modelStore.SaveModel(model)
}

// GetPersonalizedModel 获取个性化模型
func (s *AggregatorService) GetPersonalizedModel(userID, taskID string) (*PersonalizedModel, error) {
	key := userID + ":" + taskID
	s.mu.RLock()
	defer s.mu.RUnlock()

	model, ok := s.personalizedModels[key]
	if !ok {
		return nil, errors.New("personalized model not found")
	}
	return model, nil
}

// UpdatePersonalizedModel 更新个性化模型
func (s *AggregatorService) UpdatePersonalizedModel(userID, taskID string, localUpdate []float64, baseVersion string, rate float64) error {
	key := userID + ":" + taskID

	// 获取全局模型
	globalModel, err := s.modelStore.GetModelByVersion(taskID, baseVersion)
	if err != nil {
		return err
	}

	dim := len(globalModel.Parameters)
	if len(localUpdate) != dim {
		return errors.New("dimension mismatch")
	}

	// 个性化更新: theta = (1-alpha) * global + alpha * local
	personalized := make([]float64, dim)
	for i := 0; i < dim; i++ {
		personalized[i] = (1-rate)*globalModel.Parameters[i] + rate*localUpdate[i]
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.personalizedModels[key] = &PersonalizedModel{
		UserID:              userID,
		TaskID:              taskID,
		BaseVersion:         baseVersion,
		Parameters:          personalized,
		PersonalizationRate: rate,
		UpdatedAt:           time.Now(),
	}

	return nil
}

// RollbackModel 回滚模型到指定版本
func (s *AggregatorService) RollbackModel(ctx context.Context, taskID, targetVersion string) (*GlobalModel, error) {
	targetModel, err := s.modelStore.GetModelByVersion(taskID, targetVersion)
	if err != nil {
		return nil, fmt.Errorf("target version not found: %w", err)
	}

	// 创建回滚版本
	rollbackModel := &GlobalModel{
		ID:            generateModelID(taskID, targetModel.Round+1),
		TaskID:        taskID,
		Version:       generateVersion(targetModel.Round + 1),
		Round:         targetModel.Round + 1,
		Parameters:    targetModel.Parameters,
		Status:        "active",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		Checksum:      targetModel.Checksum,
		ParentVersion: targetModel.Version,
		Metadata: ModelMetadata{
			TotalSamples:      targetModel.Metadata.TotalSamples,
			Strategy:          targetModel.Metadata.Strategy,
			Hyperparameters:   map[string]float64{"rollback_from": float64(targetModel.Round)},
		},
	}

	if err := s.modelStore.SaveModel(rollbackModel); err != nil {
		return nil, fmt.Errorf("failed to save rollback model: %w", err)
	}

	return rollbackModel, nil
}

// GetModelDiff 获取模型差异（用于增量更新）
func (s *AggregatorService) GetModelDiff(taskID, fromVersion, toVersion string) ([]float64, error) {
	fromModel, err := s.modelStore.GetModelByVersion(taskID, fromVersion)
	if err != nil {
		return nil, fmt.Errorf("from version not found: %w", err)
	}

	toModel, err := s.modelStore.GetModelByVersion(taskID, toVersion)
	if err != nil {
		return nil, fmt.Errorf("to version not found: %w", err)
	}

	if len(fromModel.Parameters) != len(toModel.Parameters) {
		return nil, errors.New("model parameter dimensions do not match")
	}

	diff := make([]float64, len(fromModel.Parameters))
	for i := 0; i < len(fromModel.Parameters); i++ {
		diff[i] = toModel.Parameters[i] - fromModel.Parameters[i]
	}

	return diff, nil
}

// ListModels 列出任务的所有模型
func (s *AggregatorService) ListModels(ctx context.Context, taskID string, limit int) ([]*GlobalModel, error) {
	return s.modelStore.GetModelHistory(taskID, limit)
}

// GetAggregationStats 获取聚合统计
func (s *AggregatorService) GetAggregationStats(ctx context.Context, taskID string) (map[string]interface{}, error) {
	jobs, err := s.jobStore.GetJobsByTask(taskID)
	if err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"total_jobs":      len(jobs),
		"completed_jobs":  0,
		"failed_jobs":     0,
		"pending_jobs":    0,
		"avg_aggregation_time_ms": 0,
	}

	var totalTime int64
	for _, job := range jobs {
		switch job.Status {
		case AggregationStatusCompleted:
			stats["completed_jobs"] = stats["completed_jobs"].(int) + 1
			if job.CompletedAt != nil && job.StartedAt != nil {
				totalTime += job.CompletedAt.Sub(*job.StartedAt).Milliseconds()
			}
		case AggregationStatusFailed:
			stats["failed_jobs"] = stats["failed_jobs"].(int) + 1
		case AggregationStatusPending:
			stats["pending_jobs"] = stats["pending_jobs"].(int) + 1
		}
	}

	if stats["completed_jobs"].(int) > 0 {
		stats["avg_aggregation_time_ms"] = totalTime / int64(stats["completed_jobs"].(int))
	}

	return stats, nil
}

// Helper functions

func generateJobID(taskID string, round int) string {
	data := fmt.Sprintf("%s:%d:%d", taskID, round, time.Now().UnixNano())
	hash := sha256.Sum256([]byte(data))
	return "job_" + hex.EncodeToString(hash[:8])
}

func generateModelID(taskID string, round int) string {
	data := fmt.Sprintf("%s:%d", taskID, round)
	hash := sha256.Sum256([]byte(data))
	return "model_" + hex.EncodeToString(hash[:16])
}

func generateVersion(round int) string {
	return fmt.Sprintf("v%d.0.0", round)
}

func calculateModelChecksum(params []float64) string {
	data, _ := json.Marshal(params)
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:16])
}
