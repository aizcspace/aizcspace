package service

import (
	"context"
	"math"
	"testing"
	"time"

	"gaas-platform/backend/internal/federated/tracker"
)

func TestAggregatorService_CreateAndExecuteJob(t *testing.T) {
	modelStore := NewMemoryModelStore()
	jobStore := NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()
	config := DefaultAggregatorConfig()

	svc := NewAggregatorService(modelStore, jobStore, gradientStore, config)
	defer svc.Stop()
	defer svc.Stop()

	// 创建聚合任务
	ctx := context.Background()
	job, err := svc.CreateAggregationJob(ctx, "task_001", 0, FedAvg, []string{})
	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	if job.TaskID != "task_001" {
		t.Errorf("expected task ID task_001, got %s", job.TaskID)
	}

	if job.Round != 0 {
		t.Errorf("expected round 0, got %d", job.Round)
	}

	if job.Status != AggregationStatusPending {
		t.Errorf("expected status pending, got %s", job.Status)
	}
}

func TestAggregatorService_FedAvg(t *testing.T) {
	modelStore := NewMemoryModelStore()
	jobStore := NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()
	config := DefaultAggregatorConfig()

	svc := NewAggregatorService(modelStore, jobStore, gradientStore, config)
	defer svc.Stop()
	manager := tracker.NewGradientManager(gradientStore, "test-key")

	ctx := context.Background()

	// 创建初始模型
	initialModel := &GlobalModel{
		ID:         "model_000",
		TaskID:     "task_001",
		Version:    "v0.0.0",
		Round:      0,
		Parameters: []float64{0.0, 0.0, 0.0},
		Status:     "active",
		CreatedAt:  time.Now(),
	}
	modelStore.SaveModel(initialModel)

	// 上传梯度
	gradientIDs := []string{}
	for i := 0; i < 3; i++ {
		req := &tracker.GradientUploadRequest{
			UserID:       "user_00" + string(rune('1'+i)),
			TaskID:       "task_001",
			ModelVersion: "v0.0.0",
			Round:        0,
			Data:         []float64{float64(i) * 0.1, float64(i) * 0.2, float64(i) * 0.3},
			Metadata: tracker.GradientMetadata{
				Samples:  100,
				Epochs:   5,
				Quality:  85.0,
				Round:    0,
				Loss:     0.5,
				Accuracy: 0.8,
			},
		}
		resp, err := manager.UploadGradient(req)
		if err != nil {
			t.Fatalf("failed to upload gradient: %v", err)
		}
		gradientIDs = append(gradientIDs, resp.GradientID)
	}

	// 创建并执行聚合任务
	job, err := svc.CreateAggregationJob(ctx, "task_001", 0, FedAvg, gradientIDs)
	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	model, err := svc.ExecuteAggregation(ctx, job.ID, manager)
	if err != nil {
		t.Fatalf("failed to execute aggregation: %v", err)
	}

	// 验证模型
	if model.Round != 1 {
		t.Errorf("expected round 1, got %d", model.Round)
	}

	if model.Version != "v1.0.0" {
		t.Errorf("expected version v1.0.0, got %s", model.Version)
	}

	if len(model.Parameters) != 3 {
		t.Errorf("expected 3 parameters, got %d", len(model.Parameters))
	}

	// 验证参数已更新（FedAvg应该产生非零参数）
	allZero := true
	for _, p := range model.Parameters {
		if p != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		t.Error("parameters should not all be zero after aggregation")
	}
}

func TestAggregatorService_PersonalizedModel(t *testing.T) {
	modelStore := NewMemoryModelStore()
	jobStore := NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()
	config := DefaultAggregatorConfig()

	svc := NewAggregatorService(modelStore, jobStore, gradientStore, config)
	defer svc.Stop()

	// 创建全局模型
	globalModel := &GlobalModel{
		ID:         "model_001",
		TaskID:     "task_001",
		Version:    "v1.0.0",
		Round:      1,
		Parameters: []float64{0.5, 0.5, 0.5},
		Status:     "active",
		CreatedAt:  time.Now(),
	}
	modelStore.SaveModel(globalModel)

	// 更新个性化模型
	localUpdate := []float64{0.6, 0.6, 0.6}
	err := svc.UpdatePersonalizedModel("user_001", "task_001", localUpdate, "v1.0.0", 0.2)
	if err != nil {
		t.Fatalf("failed to update personalized model: %v", err)
	}

	// 获取个性化模型
	personalized, err := svc.GetPersonalizedModel("user_001", "task_001")
	if err != nil {
		t.Fatalf("failed to get personalized model: %v", err)
	}

	if len(personalized.Parameters) != 3 {
		t.Errorf("expected 3 parameters, got %d", len(personalized.Parameters))
	}

	// 验证个性化率
	if personalized.PersonalizationRate != 0.2 {
		t.Errorf("expected personalization rate 0.2, got %f", personalized.PersonalizationRate)
	}

	// 验证参数是全局和局部的混合
	for i := 0; i < 3; i++ {
		expected := 0.8*0.5 + 0.2*0.6 // (1-rate)*global + rate*local
		diff := math.Abs(personalized.Parameters[i] - expected)
		if diff > 1e-6 {
			t.Errorf("parameter %d: expected %f, got %f", i, expected, personalized.Parameters[i])
		}
	}
}

func TestAggregatorService_RollbackModel(t *testing.T) {
	modelStore := NewMemoryModelStore()
	jobStore := NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()
	config := DefaultAggregatorConfig()

	svc := NewAggregatorService(modelStore, jobStore, gradientStore, config)
	defer svc.Stop()

	ctx := context.Background()

	// 创建多个版本的模型
	for i := 0; i < 3; i++ {
		model := &GlobalModel{
			ID:         "model_00" + string(rune('0'+i)),
			TaskID:     "task_001",
			Version:    "v" + string(rune('0'+i)) + ".0.0",
			Round:      i,
			Parameters: []float64{float64(i) * 0.1, float64(i) * 0.1, float64(i) * 0.1},
			Status:     "active",
			CreatedAt:  time.Now(),
		}
		modelStore.SaveModel(model)
	}

	// 回滚到v1.0.0
	rollbackModel, err := svc.RollbackModel(ctx, "task_001", "v1.0.0")
	if err != nil {
		t.Fatalf("failed to rollback model: %v", err)
	}

	if rollbackModel.Round != 2 {
		t.Errorf("expected round 2, got %d", rollbackModel.Round)
	}

	if rollbackModel.ParentVersion != "v1.0.0" {
		t.Errorf("expected parent version v1.0.0, got %s", rollbackModel.ParentVersion)
	}

	// 验证参数与v1.0.0相同
	for i := 0; i < 3; i++ {
		expected := 0.1 // v1.0.0的参数值
		diff := math.Abs(rollbackModel.Parameters[i] - expected)
		if diff > 1e-6 {
			t.Errorf("parameter %d: expected %f, got %f", i, expected, rollbackModel.Parameters[i])
		}
	}
}

func TestAggregatorService_ListModels(t *testing.T) {
	modelStore := NewMemoryModelStore()
	jobStore := NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()
	config := DefaultAggregatorConfig()

	svc := NewAggregatorService(modelStore, jobStore, gradientStore, config)
	defer svc.Stop()

	ctx := context.Background()

	// 创建多个模型
	for i := 0; i < 5; i++ {
		model := &GlobalModel{
			ID:         "model_00" + string(rune('0'+i)),
			TaskID:     "task_001",
			Version:    "v" + string(rune('0'+i)) + ".0.0",
			Round:      i,
			Parameters: []float64{float64(i) * 0.1},
			Status:     "active",
			CreatedAt:  time.Now(),
		}
		modelStore.SaveModel(model)
	}

	// 列出模型
	models, err := svc.ListModels(ctx, "task_001", 3)
	if err != nil {
		t.Fatalf("failed to list models: %v", err)
	}

	if len(models) != 3 {
		t.Errorf("expected 3 models, got %d", len(models))
	}

	// 验证按轮次降序排序
	for i := 0; i < len(models)-1; i++ {
		if models[i].Round < models[i+1].Round {
			t.Error("models should be sorted by round in descending order")
		}
	}
}

func TestAggregatorService_GetAggregationStats(t *testing.T) {
	modelStore := NewMemoryModelStore()
	jobStore := NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()
	config := DefaultAggregatorConfig()

	svc := NewAggregatorService(modelStore, jobStore, gradientStore, config)
	defer svc.Stop()

	ctx := context.Background()

	// 创建多个任务
	for i := 0; i < 5; i++ {
		job := &AggregationJob{
			ID:       "job_00" + string(rune('0'+i)),
			TaskID:   "task_001",
			Round:    i,
			Strategy: FedAvg,
			Status:   AggregationStatusCompleted,
			CreatedAt: time.Now(),
		}
		startedAt := time.Now()
		job.StartedAt = &startedAt
		completedAt := time.Now().Add(time.Second)
		job.CompletedAt = &completedAt
		jobStore.SaveJob(job)
	}

	// 获取统计
	stats, err := svc.GetAggregationStats(ctx, "task_001")
	if err != nil {
		t.Fatalf("failed to get stats: %v", err)
	}

	if stats["total_jobs"] != 5 {
		t.Errorf("expected 5 total jobs, got %d", stats["total_jobs"])
	}

	if stats["completed_jobs"] != 5 {
		t.Errorf("expected 5 completed jobs, got %d", stats["completed_jobs"])
	}

	if stats["failed_jobs"] != 0 {
		t.Errorf("expected 0 failed jobs, got %d", stats["failed_jobs"])
	}
}

func TestMemoryModelStore(t *testing.T) {
	store := NewMemoryModelStore()

	// 测试保存和获取
	model := &GlobalModel{
		ID:         "model_001",
		TaskID:     "task_001",
		Version:    "v1.0.0",
		Round:      1,
		Parameters: []float64{0.1, 0.2, 0.3},
		Status:     "active",
		CreatedAt:  time.Now(),
	}

	if err := store.SaveModel(model); err != nil {
		t.Fatalf("failed to save model: %v", err)
	}

	retrieved, err := store.GetModel("model_001")
	if err != nil {
		t.Fatalf("failed to get model: %v", err)
	}

	if retrieved.ID != model.ID {
		t.Errorf("expected ID %s, got %s", model.ID, retrieved.ID)
	}

	// 测试获取最新模型
	latest, err := store.GetLatestModel("task_001")
	if err != nil {
		t.Fatalf("failed to get latest model: %v", err)
	}

	if latest.ID != model.ID {
		t.Errorf("expected latest model ID %s, got %s", model.ID, latest.ID)
	}

	// 测试按版本获取
	byVersion, err := store.GetModelByVersion("task_001", "v1.0.0")
	if err != nil {
		t.Fatalf("failed to get model by version: %v", err)
	}

	if byVersion.ID != model.ID {
		t.Errorf("expected model ID %s, got %s", model.ID, byVersion.ID)
	}

	// 测试获取历史
	history, err := store.GetModelHistory("task_001", 10)
	if err != nil {
		t.Fatalf("failed to get model history: %v", err)
	}

	if len(history) != 1 {
		t.Errorf("expected 1 model in history, got %d", len(history))
	}
}

func TestMemoryJobStore(t *testing.T) {
	store := NewMemoryJobStore()

	// 测试保存和获取
	job := &AggregationJob{
		ID:        "job_001",
		TaskID:    "task_001",
		Round:     0,
		Strategy:  FedAvg,
		Status:    AggregationStatusPending,
		CreatedAt: time.Now(),
	}

	if err := store.SaveJob(job); err != nil {
		t.Fatalf("failed to save job: %v", err)
	}

	retrieved, err := store.GetJob("job_001")
	if err != nil {
		t.Fatalf("failed to get job: %v", err)
	}

	if retrieved.ID != job.ID {
		t.Errorf("expected ID %s, got %s", job.ID, retrieved.ID)
	}

	// 测试获取待处理任务
	pending, err := store.GetPendingJobs()
	if err != nil {
		t.Fatalf("failed to get pending jobs: %v", err)
	}

	if len(pending) != 1 {
		t.Errorf("expected 1 pending job, got %d", len(pending))
	}

	// 测试更新
	job.Status = AggregationStatusCompleted
	if err := store.UpdateJob(job); err != nil {
		t.Fatalf("failed to update job: %v", err)
	}

	updated, err := store.GetJob("job_001")
	if err != nil {
		t.Fatalf("failed to get updated job: %v", err)
	}

	if updated.Status != AggregationStatusCompleted {
		t.Errorf("expected status completed, got %s", updated.Status)
	}

	// 测试按任务获取
	jobs, err := store.GetJobsByTask("task_001")
	if err != nil {
		t.Fatalf("failed to get jobs by task: %v", err)
	}

	if len(jobs) != 1 {
		t.Errorf("expected 1 job, got %d", len(jobs))
	}
}