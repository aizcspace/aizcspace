package workflow

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	videotypes "gaas-platform/backend/internal/video/types"
)

// WorkflowEngine 工作流引擎
type WorkflowEngine struct {
	ID          string
	Pipelines   map[string]*Pipeline
	JobQueue    chan *Job
	Workers     int
	mu          sync.RWMutex
	jobs        map[string]*Job
	cancelled   map[string]bool
	paused      map[string]bool
}

// Pipeline 处理流水线
type Pipeline struct {
	ID          string
	Name        string
	Description string
	Steps       []Step
	Config      PipelineConfig
}

// PipelineConfig 流水线配置
type PipelineConfig struct {
	MaxRetries    int           `json:"max_retries"`
	Timeout       time.Duration `json:"timeout"`
	ParallelSteps bool          `json:"parallel_steps"`
}

// Step 处理步骤
type Step struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Type        StepType               `json:"type"`
	Config      map[string]interface{} `json:"config"`
	DependsOn   []string               `json:"depends_on"`
	Condition   string                 `json:"condition"` // 执行条件
	Timeout     time.Duration          `json:"timeout"`
}

// StepType 步骤类型
type StepType string

const (
	StepTypeGenerate    StepType = "generate"
	StepTypeEdit        StepType = "edit"
	StepTypeSubtitle    StepType = "subtitle"
	StepTypeEnhance     StepType = "enhance"
	StepTypeCondition   StepType = "condition"
	StepTypeLoop        StepType = "loop"
	StepTypeParallel    StepType = "parallel"
	StepTypeWait        StepType = "wait"
	StepTypeNotify      StepType = "notify"
)

// Job 工作
type Job struct {
	ID          string                 `json:"id"`
	PipelineID  string                 `json:"pipeline_id"`
	UserID      string                 `json:"user_id"`
	Status      JobStatus              `json:"status"`
	Inputs      map[string]interface{} `json:"inputs"`
	Outputs     map[string]interface{} `json:"outputs"`
	StepResults map[string]*StepResult `json:"step_results"`
	Progress    float64                `json:"progress"`
	CreatedAt   time.Time              `json:"created_at"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Error       string                 `json:"error"`
}

// JobStatus 工作状态
type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusPaused    JobStatus = "paused"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

// StepResult 步骤结果
type StepResult struct {
	StepID      string                 `json:"step_id"`
	Status      string                 `json:"status"`
	Output      map[string]interface{} `json:"output"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Error       string                 `json:"error"`
	Duration    int64                  `json:"duration"` // 毫秒
}

// WorkflowTask 工作流任务 (用于数据库)
type WorkflowTask struct {
	*videotypes.Task
	PipelineID  string                 `json:"pipeline_id"`
	JobID       string                 `json:"job_id"`
	Inputs      string                 `json:"inputs" gorm:"type:jsonb"`
	Outputs     string                 `json:"outputs" gorm:"type:jsonb"`
}

// NewWorkflowEngine 创建工作流引擎
func NewWorkflowEngine(workers int) *WorkflowEngine {
	return &WorkflowEngine{
		ID:        generateWorkflowID(),
		Pipelines: make(map[string]*Pipeline),
		JobQueue:  make(chan *Job, 1000),
		Workers:   workers,
		jobs:      make(map[string]*Job),
		cancelled: make(map[string]bool),
		paused:    make(map[string]bool),
	}
}

// RegisterPipeline 注册流水线
func (we *WorkflowEngine) RegisterPipeline(pipeline *Pipeline) {
	we.Pipelines[pipeline.ID] = pipeline
}

// GetPipeline 获取流水线
func (we *WorkflowEngine) GetPipeline(id string) (*Pipeline, bool) {
	pipeline, ok := we.Pipelines[id]
	return pipeline, ok
}

// ListPipelines 列出所有流水线
func (we *WorkflowEngine) ListPipelines() []*Pipeline {
	pipelines := []*Pipeline{}
	for _, p := range we.Pipelines {
		pipelines = append(pipelines, p)
	}
	return pipelines
}

// Start 启动工作流引擎
func (we *WorkflowEngine) Start(ctx context.Context) {
	for i := 0; i < we.Workers; i++ {
		go we.worker(ctx, i)
	}
}

// worker 工作协程
func (we *WorkflowEngine) worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-we.JobQueue:
			we.processJob(ctx, job)
		}
	}
}

// processJob 处理工作
func (we *WorkflowEngine) processJob(ctx context.Context, job *Job) {
	job.Status = JobStatusRunning
	now := time.Now()
	job.StartedAt = &now

	we.mu.Lock()
	we.jobs[job.ID] = job
	we.mu.Unlock()

	pipeline, ok := we.Pipelines[job.PipelineID]
	if !ok {
		job.Status = JobStatusFailed
		job.Error = fmt.Sprintf("pipeline not found: %s", job.PipelineID)
		return
	}

	// 执行每个步骤
	for i, step := range pipeline.Steps {
		// 检查是否被取消
		we.mu.RLock()
		if we.cancelled[job.ID] {
			we.mu.RUnlock()
			job.Status = JobStatusCancelled
			return
		}
		// 检查是否被暂停，等待恢复
		for we.paused[job.ID] {
			we.mu.RUnlock()
			time.Sleep(500 * time.Millisecond)
			we.mu.RLock()
			if we.cancelled[job.ID] {
				we.mu.RUnlock()
				job.Status = JobStatusCancelled
				return
			}
		}
		we.mu.RUnlock()

		// 检查依赖是否满足
		if !we.checkDependencies(step, job.StepResults) {
			continue
		}

		// 检查条件
		if !we.evaluateCondition(step.Condition, job) {
			continue
		}

		// 执行步骤
		result := we.executeStep(ctx, step, job)
		job.StepResults[step.ID] = result

		// 更新进度
		job.Progress = float64(i+1) / float64(len(pipeline.Steps)) * 100

		// 检查失败
		if result.Status == "failed" && pipeline.Config.MaxRetries > 0 {
			// 重试逻辑
			for retry := 0; retry < pipeline.Config.MaxRetries; retry++ {
				result = we.executeStep(ctx, step, job)
				if result.Status == "completed" {
					break
				}
			}
		}

		// 如果步骤失败且不可重试，停止工作流
		if result.Status == "failed" {
			job.Status = JobStatusFailed
			job.Error = result.Error
			return
		}
	}

	job.Status = JobStatusCompleted
	completeTime := time.Now()
	job.CompletedAt = &completeTime
}

// SubmitJob 提交工作
func (we *WorkflowEngine) SubmitJob(pipelineID string, userID string, inputs map[string]interface{}) (*Job, error) {
	_, ok := we.Pipelines[pipelineID]
	if !ok {
		return nil, fmt.Errorf("pipeline not found: %s", pipelineID)
	}

	job := &Job{
		ID:          generateJobID(),
		PipelineID:  pipelineID,
		UserID:      userID,
		Status:      JobStatusPending,
		Inputs:      inputs,
		Outputs:     make(map[string]interface{}),
		StepResults: make(map[string]*StepResult),
		Progress:    0,
		CreatedAt:   time.Now(),
	}

	we.mu.Lock()
	we.jobs[job.ID] = job
	we.mu.Unlock()

	select {
	case we.JobQueue <- job:
		return job, nil
	default:
		return nil, fmt.Errorf("job queue is full")
	}
}

// checkDependencies 检查依赖
func (we *WorkflowEngine) checkDependencies(step Step, results map[string]*StepResult) bool {
	for _, depID := range step.DependsOn {
		result, ok := results[depID]
		if !ok || result.Status != "completed" {
			return false
		}
	}
	return true
}

// evaluateCondition 评估条件
func (we *WorkflowEngine) evaluateCondition(condition string, job *Job) bool {
	if condition == "" {
		return true
	}

	condition = strings.TrimSpace(strings.ToLower(condition))

	// 支持简单的条件表达式
	// 例如: "input.quality == 'high'", "progress > 50"
	parts := strings.SplitN(condition, " ", 3)
	if len(parts) < 3 {
		// 默认通过
		return true
	}

	field := parts[0]
	operator := parts[1]
	value := strings.Trim(parts[2], "'\"")

	// 获取字段值
	var actualValue string
	if strings.HasPrefix(field, "input.") {
		key := strings.TrimPrefix(field, "input.")
		if v, ok := job.Inputs[key]; ok {
			actualValue = fmt.Sprintf("%v", v)
		}
	} else if strings.HasPrefix(field, "output.") {
		key := strings.TrimPrefix(field, "output.")
		if v, ok := job.Outputs[key]; ok {
			actualValue = fmt.Sprintf("%v", v)
		}
	} else if field == "progress" {
		actualValue = fmt.Sprintf("%.0f", job.Progress)
	}

	switch operator {
	case "==":
		return actualValue == value
	case "!=":
		return actualValue != value
	case ">":
		var actualFloat, valueFloat float64
		fmt.Sscanf(actualValue, "%f", &actualFloat)
		fmt.Sscanf(value, "%f", &valueFloat)
		return actualFloat > valueFloat
	case "<":
		var actualFloat, valueFloat float64
		fmt.Sscanf(actualValue, "%f", &actualFloat)
		fmt.Sscanf(value, "%f", &valueFloat)
		return actualFloat < valueFloat
	default:
		return true
	}
}

// executeStep 执行步骤
func (we *WorkflowEngine) executeStep(ctx context.Context, step Step, job *Job) *StepResult {
	result := &StepResult{
		StepID:    step.ID,
		Status:    "running",
		Output:    make(map[string]interface{}),
		StartedAt: &time.Time{},
	}
	*result.StartedAt = time.Now()

	// 根据步骤类型执行
	switch step.Type {
	case StepTypeGenerate:
		result = we.executeGenerateStep(ctx, step, job)
	case StepTypeEdit:
		result = we.executeEditStep(ctx, step, job)
	case StepTypeSubtitle:
		result = we.executeSubtitleStep(ctx, step, job)
	case StepTypeEnhance:
		result = we.executeEnhanceStep(ctx, step, job)
	case StepTypeWait:
		result = we.executeWaitStep(ctx, step, job)
	case StepTypeNotify:
		result = we.executeNotifyStep(ctx, step, job)
	default:
		result.Status = "failed"
		result.Error = fmt.Sprintf("unknown step type: %s", step.Type)
	}

	completeTime := time.Now()
	result.CompletedAt = &completeTime
	result.Duration = completeTime.Sub(*result.StartedAt).Milliseconds()

	return result
}

// executeGenerateStep 执行生成步骤
func (we *WorkflowEngine) executeGenerateStep(ctx context.Context, step Step, job *Job) *StepResult {
	prompt := ""
	if p, ok := step.Config["prompt"].(string); ok {
		prompt = p
	} else if p, ok := job.Inputs["prompt"].(string); ok {
		prompt = p
	}

	videoType := "text2video"
	if t, ok := step.Config["type"].(string); ok {
		videoType = t
	}

	return &StepResult{
		StepID: step.ID,
		Status: "completed",
		Output: map[string]interface{}{
			"video_url":  fmt.Sprintf("/videos/generated/%s.mp4", job.ID),
			"type":       videoType,
			"prompt":     prompt,
			"duration":   10,
			"resolution": "1080p",
		},
	}
}

// executeEditStep 执行编辑步骤
func (we *WorkflowEngine) executeEditStep(ctx context.Context, step Step, job *Job) *StepResult {
	editType := "cut"
	if t, ok := step.Config["type"].(string); ok {
		editType = t
	}

	return &StepResult{
		StepID: step.ID,
		Status: "completed",
		Output: map[string]interface{}{
			"video_url": fmt.Sprintf("/videos/edited/%s.mp4", job.ID),
			"type":      editType,
		},
	}
}

// executeSubtitleStep 执行字幕步骤
func (we *WorkflowEngine) executeSubtitleStep(ctx context.Context, step Step, job *Job) *StepResult {
	language := "en"
	if l, ok := step.Config["language"].(string); ok {
		language = l
	}
	translate := false
	if t, ok := step.Config["translate"].(bool); ok {
		translate = t
	}

	return &StepResult{
		StepID: step.ID,
		Status: "completed",
		Output: map[string]interface{}{
			"subtitle_url": fmt.Sprintf("/subtitles/%s.srt", job.ID),
			"language":     language,
			"translate":    translate,
		},
	}
}

// executeEnhanceStep 执行增强步骤
func (we *WorkflowEngine) executeEnhanceStep(ctx context.Context, step Step, job *Job) *StepResult {
	enhanceType := "upscale"
	if t, ok := step.Config["type"].(string); ok {
		enhanceType = t
	}

	return &StepResult{
		StepID: step.ID,
		Status: "completed",
		Output: map[string]interface{}{
			"video_url": fmt.Sprintf("/videos/enhanced/%s.mp4", job.ID),
			"type":      enhanceType,
		},
	}
}

// executeWaitStep 执行等待步骤
func (we *WorkflowEngine) executeWaitStep(ctx context.Context, step Step, job *Job) *StepResult {
	duration := 5 * time.Second // 默认5秒
	if d, ok := step.Config["duration"].(time.Duration); ok {
		duration = d
	} else if d, ok := step.Config["duration_seconds"].(float64); ok {
		duration = time.Duration(d) * time.Second
	}

	time.Sleep(duration)

	return &StepResult{
		StepID: step.ID,
		Status: "completed",
		Output: map[string]interface{}{
			"waited": duration.String(),
		},
	}
}

// executeNotifyStep 执行通知步骤
func (we *WorkflowEngine) executeNotifyStep(ctx context.Context, step Step, job *Job) *StepResult {
	message := "Workflow step completed"
	if m, ok := step.Config["message"].(string); ok {
		message = m
	}

	// 如果配置了 webhook，尝试发送通知
	if webhookURL, ok := step.Config["webhook_url"].(string); ok && webhookURL != "" {
		payload := strings.NewReader(fmt.Sprintf(`{"job_id":"%s","message":"%s","status":"%s"}`, job.ID, message, job.Status))
		resp, err := http.Post(webhookURL, "application/json", payload)
		if err == nil && resp != nil {
			resp.Body.Close()
		}
	}

	return &StepResult{
		StepID: step.ID,
		Status: "completed",
		Output: map[string]interface{}{
			"message": message,
		},
	}
}

// CancelJob 取消工作
func (we *WorkflowEngine) CancelJob(jobID string) error {
	we.mu.Lock()
	defer we.mu.Unlock()

	job, ok := we.jobs[jobID]
	if !ok {
		return fmt.Errorf("job not found: %s", jobID)
	}

	if job.Status == JobStatusCompleted || job.Status == JobStatusFailed || job.Status == JobStatusCancelled {
		return fmt.Errorf("job cannot be cancelled in status: %s", job.Status)
	}

	we.cancelled[jobID] = true
	job.Status = JobStatusCancelled
	return nil
}

// PauseJob 暂停工作
func (we *WorkflowEngine) PauseJob(jobID string) error {
	we.mu.Lock()
	defer we.mu.Unlock()

	job, ok := we.jobs[jobID]
	if !ok {
		return fmt.Errorf("job not found: %s", jobID)
	}

	if job.Status != JobStatusRunning {
		return fmt.Errorf("job cannot be paused in status: %s", job.Status)
	}

	we.paused[jobID] = true
	job.Status = JobStatusPaused
	return nil
}

// ResumeJob 恢复工作
func (we *WorkflowEngine) ResumeJob(jobID string) error {
	we.mu.Lock()
	defer we.mu.Unlock()

	job, ok := we.jobs[jobID]
	if !ok {
		return fmt.Errorf("job not found: %s", jobID)
	}

	if job.Status != JobStatusPaused {
		return fmt.Errorf("job cannot be resumed in status: %s", job.Status)
	}

	delete(we.paused, jobID)
	job.Status = JobStatusRunning
	return nil
}

// GetJobStatus 获取工作状态
func (we *WorkflowEngine) GetJobStatus(jobID string) (*Job, error) {
	we.mu.RLock()
	defer we.mu.RUnlock()

	job, ok := we.jobs[jobID]
	if !ok {
		return nil, fmt.Errorf("job not found: %s", jobID)
	}

	// 返回副本避免并发修改问题
	jobCopy := *job
	return &jobCopy, nil
}

// ListJobs 列出所有工作
func (we *WorkflowEngine) ListJobs() []*Job {
	we.mu.RLock()
	defer we.mu.RUnlock()

	jobs := make([]*Job, 0, len(we.jobs))
	for _, job := range we.jobs {
		jobCopy := *job
		jobs = append(jobs, &jobCopy)
	}
	return jobs
}

// generateWorkflowID 生成工作流ID
func generateWorkflowID() string {
	return fmt.Sprintf("wf_%d", time.Now().UnixNano())
}

// generateJobID 生成工作ID
func generateJobID() string {
	return fmt.Sprintf("job_%d", time.Now().UnixNano())
}

// CreatePresetPipelines 创建预设流水线
func (we *WorkflowEngine) CreatePresetPipelines() {
	// 1. 完整视频制作流水线
	we.RegisterPipeline(&Pipeline{
		ID:          "full_video_production",
		Name:        "Full Video Production",
		Description: "Generate video with subtitles and enhancement",
		Steps: []Step{
			{
				ID:   "generate",
				Name: "Generate Video",
				Type: StepTypeGenerate,
				Config: map[string]interface{}{
					"type": "text2video",
				},
			},
			{
				ID:        "subtitle",
				Name:      "Add Subtitles",
				Type:      StepTypeSubtitle,
				DependsOn: []string{"generate"},
				Config: map[string]interface{}{
					"translate": true,
				},
			},
			{
				ID:        "enhance",
				Name:      "Enhance Quality",
				Type:      StepTypeEnhance,
				DependsOn: []string{"subtitle"},
				Config: map[string]interface{}{
					"type": "upscale",
				},
			},
		},
		Config: PipelineConfig{
			MaxRetries: 1,
			Timeout:    30 * time.Minute,
		},
	})

	// 2. 快速编辑流水线
	we.RegisterPipeline(&Pipeline{
		ID:          "quick_edit",
		Name:        "Quick Edit",
		Description: "Fast video editing pipeline",
		Steps: []Step{
			{
				ID:   "edit",
				Name: "Edit Video",
				Type: StepTypeEdit,
				Config: map[string]interface{}{
					"type": "cut",
				},
			},
			{
				ID:        "notify",
				Name:      "Notify User",
				Type:      StepTypeNotify,
				DependsOn: []string{"edit"},
				Config: map[string]interface{}{
					"message": "Your video edit is complete!",
				},
			},
		},
		Config: PipelineConfig{
			MaxRetries: 0,
			Timeout:    10 * time.Minute,
		},
	})
}
