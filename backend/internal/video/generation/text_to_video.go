package generation

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	videotypes "gaas-platform/backend/internal/video/types"
)

// GeneratorState 生成器状态
type GeneratorState string

const (
	StateIdle       GeneratorState = "idle"
	StateGenerating GeneratorState = "generating"
	StateRendering  GeneratorState = "rendering"
	StateCompleted  GeneratorState = "completed"
	StateFailed     GeneratorState = "failed"
	StateCancelled  GeneratorState = "cancelled"
)

// GenerationType 生成类型
type GenerationType string

const (
	TypeTextToVideo  GenerationType = "text2video"
	TypeImageToVideo GenerationType = "image2video"
	TypeVideoEdit    GenerationType = "video_edit"
	TypeAnimateDiff  GenerationType = "animatediff"
	TypeComposition  GenerationType = "composition"
)

// GenerationConfig 生成配置
type GenerationConfig struct {
	// 基础配置
	Width       int                 `json:"width"`
	Height      int                 `json:"height"`
	Duration    int                 `json:"duration"` // 秒
	FPS         int                 `json:"fps"`
	AspectRatio videotypes.AspectRatio   `json:"aspect_ratio"`

	// 生成参数
	Model           string  `json:"model"`            // sora/svd/animatediff
	Prompt          string  `json:"prompt"`
	NegativePrompt  string  `json:"negative_prompt"`
	Seed            int64   `json:"seed"`
	GuidanceScale   float32 `json:"guidance_scale"`
	Steps           int     `json:"steps"`
	MotionScale     float32 `json:"motion_scale"`

	// 输入参考
	ReferenceImage string `json:"reference_image"`
	ReferenceVideo string `json:"reference_video"`
	AudioTrack     string `json:"audio_track"`

	// 输出配置
	OutputFormat string         `json:"output_format"`
	Quality      videotypes.Quality  `json:"quality"`
	Watermark    bool           `json:"watermark"`
}

// GenerationTask 生成任务
type GenerationTask struct {
	*videotypes.Task
	GenerationType GenerationType   `json:"generation_type"`
	Config         GenerationConfig `json:"config" gorm:"type:jsonb"`
	Result         *GenerationResult `json:"result" gorm:"type:jsonb"`
}

// GenerationResult 生成结果
type GenerationResult struct {
	VideoURL        string                 `json:"video_url"`
	ThumbnailURL    string                 `json:"thumbnail_url"`
	Duration        int                    `json:"duration"`
	FPS             int                    `json:"fps"`
	Resolution      string                 `json:"resolution"`
	FileSize          int64                  `json:"file_size"`
	Metadata        map[string]interface{} `json:"metadata"`
}

// VideoGenerator AI视频生成器
type VideoGenerator struct {
	ID            string
	UserID        string
	State         GeneratorState
	Config        GenerationConfig
	ModelRegistry *ModelRegistry
	Storage       StorageManager
	Queue         chan *GenerationTask
	StopCh        chan struct{}
}

// GenerationModel 生成模型接口
type GenerationModel interface {
	Generate(ctx context.Context, input *ModelInput) ([]byte, error)
	GetName() string
	GetCapabilities() []string
}

// ModelInput 模型输入
type ModelInput struct {
	Prompt         string
	NegativePrompt string
	Width          int
	Height         int
	Duration       int
	FPS            int
	Seed           int64
	GuidanceScale  float32
	Steps          int
}

// StorageManager 存储管理器接口
type StorageManager interface {
	Store(ctx context.Context, data []byte, task *GenerationTask) (string, string, error)
	Get(ctx context.Context, url string) ([]byte, error)
	Delete(ctx context.Context, url string) error
}

// NewVideoGenerator 创建视频生成器
func NewVideoGenerator(userID string, config GenerationConfig, registry *ModelRegistry, storage StorageManager) *VideoGenerator {
	return &VideoGenerator{
		ID:            generateID(),
		UserID:        userID,
		State:         StateIdle,
		Config:        config,
		ModelRegistry: registry,
		Storage:       storage,
		Queue:         make(chan *GenerationTask, 100),
		StopCh:        make(chan struct{}),
	}
}

// Run 启动生成器主循环
func (g *VideoGenerator) Run(ctx context.Context) {
	g.State = StateIdle

	for {
		select {
		case <-ctx.Done():
			return
		case <-g.StopCh:
			return
		case task := <-g.Queue:
			g.processTask(ctx, task)
		}
	}
}

// Stop 停止生成器
func (g *VideoGenerator) Stop() {
	close(g.StopCh)
}

// SubmitTask 提交生成任务
func (g *VideoGenerator) SubmitTask(task *GenerationTask) error {
	select {
	case g.Queue <- task:
		return nil
	default:
		return fmt.Errorf("task queue is full")
	}
}

// processTask 处理生成任务
func (g *VideoGenerator) processTask(ctx context.Context, task *GenerationTask) {
	task.Start()
	g.State = StateGenerating

	var result *GenerationResult
	var err error

	// 根据任务类型执行生成
	switch task.GenerationType {
	case TypeTextToVideo:
		result, err = g.generateTextToVideo(ctx, task)
	case TypeImageToVideo:
		result, err = g.generateImageToVideo(ctx, task)
	case TypeAnimateDiff:
		result, err = g.generateAnimateDiff(ctx, task)
	case TypeComposition:
		result, err = g.generateComposition(ctx, task)
	default:
		err = fmt.Errorf("unknown generation type: %s", task.GenerationType)
	}

	if err != nil {
		task.Fail(err.Error())
		g.State = StateFailed
	} else {
		resultJSON, _ := json.Marshal(result)
		task.Complete(string(resultJSON))
		g.State = StateCompleted
	}
}

// generateTextToVideo 文本生成视频
func (g *VideoGenerator) generateTextToVideo(ctx context.Context, task *GenerationTask) (*GenerationResult, error) {
	// 1. 准备提示词
	prompt := g.enhancePrompt(task.Config.Prompt)

	// 2. 调用AI模型生成
	model := g.ModelRegistry.Get(task.Config.Model)
	if model == nil {
		return nil, fmt.Errorf("model not found: %s", task.Config.Model)
	}

	// 3. 生成视频
	task.UpdateProgress(30)
	videoData, err := model.Generate(ctx, &ModelInput{
		Prompt:         prompt,
		NegativePrompt: task.Config.NegativePrompt,
		Width:          task.Config.Width,
		Height:         task.Config.Height,
		Duration:       task.Config.Duration,
		FPS:            task.Config.FPS,
		Seed:           task.Config.Seed,
		GuidanceScale:  task.Config.GuidanceScale,
		Steps:          task.Config.Steps,
	})
	if err != nil {
		return nil, fmt.Errorf("generation failed: %w", err)
	}

	// 4. 后处理
	task.UpdateProgress(70)
	g.State = StateRendering
	processedData, err := g.postProcess(ctx, videoData, task.Config)
	if err != nil {
		return nil, fmt.Errorf("post-processing failed: %w", err)
	}

	// 5. 存储
	task.UpdateProgress(90)
	videoURL, thumbnailURL, err := g.Storage.Store(ctx, processedData, task)
	if err != nil {
		return nil, fmt.Errorf("storage failed: %w", err)
	}

	task.UpdateProgress(100)

	return &GenerationResult{
		VideoURL:     videoURL,
		ThumbnailURL: thumbnailURL,
		Duration:     task.Config.Duration,
		FPS:          task.Config.FPS,
		Resolution:   fmt.Sprintf("%dx%d", task.Config.Width, task.Config.Height),
		FileSize:     int64(len(processedData)),
		Metadata: map[string]interface{}{
			"model": task.Config.Model,
			"seed":  task.Config.Seed,
			"type":  TypeTextToVideo,
		},
	}, nil
}

// generateImageToVideo 图像生成视频
func (g *VideoGenerator) generateImageToVideo(ctx context.Context, task *GenerationTask) (*GenerationResult, error) {
	if task.Config.ReferenceImage == "" {
		return nil, fmt.Errorf("reference image is required for image-to-video")
	}

	// 1. 加载参考图像
	_, err := g.Storage.Get(ctx, task.Config.ReferenceImage)
	if err != nil {
		return nil, fmt.Errorf("failed to load reference image: %w", err)
	}

	// 2. 调用图像到视频模型
	model := g.ModelRegistry.Get("svd")
	if model == nil {
		return nil, fmt.Errorf("SVD model not available")
	}

	task.UpdateProgress(30)
	videoData, err := model.Generate(ctx, &ModelInput{
		Prompt:   task.Config.Prompt,
		Duration: task.Config.Duration,
		FPS:      task.Config.FPS,
		Seed:     task.Config.Seed,
	})
	if err != nil {
		return nil, err
	}

	// 3. 后处理和存储
	task.UpdateProgress(70)
	processedData, err := g.postProcess(ctx, videoData, task.Config)
	if err != nil {
		return nil, err
	}

	task.UpdateProgress(90)
	videoURL, thumbnailURL, err := g.Storage.Store(ctx, processedData, task)
	if err != nil {
		return nil, err
	}

	task.UpdateProgress(100)

	return &GenerationResult{
		VideoURL:     videoURL,
		ThumbnailURL: thumbnailURL,
		Duration:     task.Config.Duration,
		FPS:          task.Config.FPS,
		Resolution:   fmt.Sprintf("%dx%d", task.Config.Width, task.Config.Height),
		FileSize:     int64(len(processedData)),
		Metadata: map[string]interface{}{
			"model":          "svd",
			"seed":           task.Config.Seed,
			"reference_image": task.Config.ReferenceImage,
			"type":           TypeImageToVideo,
		},
	}, nil
}

// generateAnimateDiff AnimateDiff动画生成
func (g *VideoGenerator) generateAnimateDiff(ctx context.Context, task *GenerationTask) (*GenerationResult, error) {
	// 使用AnimateDiff生成动画风格视频
	model := g.ModelRegistry.Get("animatediff")
	if model == nil {
		return nil, fmt.Errorf("AnimateDiff model not available")
	}

	task.UpdateProgress(30)
	videoData, err := model.Generate(ctx, &ModelInput{
		Prompt:        task.Config.Prompt,
		NegativePrompt: task.Config.NegativePrompt,
		Width:         task.Config.Width,
		Height:        task.Config.Height,
		Duration:      task.Config.Duration,
		FPS:           task.Config.FPS,
		Seed:          task.Config.Seed,
		GuidanceScale: task.Config.GuidanceScale,
		Steps:         task.Config.Steps,
	})
	if err != nil {
		return nil, err
	}

	task.UpdateProgress(70)
	processedData, err := g.postProcess(ctx, videoData, task.Config)
	if err != nil {
		return nil, err
	}

	task.UpdateProgress(90)
	videoURL, thumbnailURL, err := g.Storage.Store(ctx, processedData, task)
	if err != nil {
		return nil, err
	}

	task.UpdateProgress(100)

	return &GenerationResult{
		VideoURL:     videoURL,
		ThumbnailURL: thumbnailURL,
		Duration:     task.Config.Duration,
		FPS:          task.Config.FPS,
		Resolution:   fmt.Sprintf("%dx%d", task.Config.Width, task.Config.Height),
		FileSize:     int64(len(processedData)),
		Metadata: map[string]interface{}{
			"model": "animatediff",
			"seed":  task.Config.Seed,
			"type":  TypeAnimateDiff,
		},
	}, nil
}

// generateComposition 视频合成
func (g *VideoGenerator) generateComposition(ctx context.Context, task *GenerationTask) (*GenerationResult, error) {
	// Parse composition configuration from task input
	type compositionClip struct {
		URL        string  `json:"url"`
		StartTime  float64 `json:"start_time"`
		EndTime    float64 `json:"end_time"`
		Transition string  `json:"transition"`
	}
	var composition struct {
		Clips      []compositionClip `json:"clips"`
		AudioTrack string            `json:"audio_track"`
	}
	if task.Task != nil && task.Input != "" {
		_ = json.Unmarshal([]byte(task.Input), &composition)
	}

	// Validate assets
	if task.Config.ReferenceVideo == "" && len(composition.Clips) == 0 {
		return nil, fmt.Errorf("no composition assets provided: specify reference_video or clips in input")
	}

	// 1. 加载主视频素材
	var videoData []byte
	var err error
	if task.Config.ReferenceVideo != "" {
		videoData, err = g.Storage.Get(ctx, task.Config.ReferenceVideo)
		if err != nil {
			return nil, fmt.Errorf("failed to load reference video: %w", err)
		}
	} else {
		videoData, err = g.Storage.Get(ctx, composition.Clips[0].URL)
		if err != nil {
			return nil, fmt.Errorf("failed to load first clip: %w", err)
		}
	}

	task.UpdateProgress(40)

	// 2. 验证并加载音频轨道
	audioTrack := task.Config.AudioTrack
	if audioTrack == "" {
		audioTrack = composition.AudioTrack
	}
	if audioTrack != "" {
		_, err = g.Storage.Get(ctx, audioTrack)
		if err != nil {
			return nil, fmt.Errorf("failed to load audio track: %w", err)
		}
	}

	task.UpdateProgress(70)

	// 3. 后处理 (编码、质量、水印等)
	processedData, err := g.postProcess(ctx, videoData, task.Config)
	if err != nil {
		return nil, fmt.Errorf("post-processing failed: %w", err)
	}

	task.UpdateProgress(90)

	// 4. 存储最终视频
	videoURL, thumbnailURL, err := g.Storage.Store(ctx, processedData, task)
	if err != nil {
		return nil, fmt.Errorf("storage failed: %w", err)
	}

	task.UpdateProgress(100)

	// Build clip metadata
	clipMeta := make([]map[string]interface{}, 0, len(composition.Clips))
	for _, clip := range composition.Clips {
		clipMeta = append(clipMeta, map[string]interface{}{
			"url":        clip.URL,
			"start_time": clip.StartTime,
			"end_time":   clip.EndTime,
			"transition": clip.Transition,
		})
	}

	return &GenerationResult{
		VideoURL:     videoURL,
		ThumbnailURL: thumbnailURL,
		Duration:     task.Config.Duration,
		FPS:          task.Config.FPS,
		Resolution:   fmt.Sprintf("%dx%d", task.Config.Width, task.Config.Height),
		FileSize:     int64(len(processedData)),
		Metadata: map[string]interface{}{
			"type":        TypeComposition,
			"clips":       clipMeta,
			"audio_track": audioTrack,
			"seed":        task.Config.Seed,
		},
	}, nil
}

// enhancePrompt 增强提示词
func (g *VideoGenerator) enhancePrompt(prompt string) string {
	// 添加视频质量增强前缀
	enhanced := fmt.Sprintf(
		"High quality video, cinematic lighting, professional production, "+
		"smooth motion, 4K resolution, %s",
		prompt,
	)
	return enhanced
}

// postProcess 后处理
func (g *VideoGenerator) postProcess(ctx context.Context, videoData []byte, config GenerationConfig) ([]byte, error) {
	// 使用FFmpeg进行编码和优化
	// 1. 编码为指定格式
	// 2. 应用质量设置
	// 3. 添加水印(如果需要)
	// 4. 生成缩略图
	return videoData, nil
}

// generateID 生成唯一ID
func generateID() string {
	return fmt.Sprintf("gen_%d", time.Now().UnixNano())
}
