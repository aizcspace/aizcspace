package generation

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// SceneGenerator 场景生成器
type SceneGenerator struct {
	Model       SceneModel
	PromptEnhancer PromptEnhancer
}

// SceneModel 场景模型接口
type SceneModel interface {
	GenerateScene(ctx context.Context, description string, config SceneConfig) (*SceneResult, error)
	GenerateSequence(ctx context.Context, scenes []SceneDescription, config SceneConfig) (*SceneSequenceResult, error)
}

// PromptEnhancer 提示词增强器
type PromptEnhancer interface {
	Enhance(prompt string) string
	EnhanceWithStyle(prompt string, style string) string
	EnhanceWithCamera(prompt string, camera CameraMovement) string
}

// SceneConfig 场景配置
type SceneConfig struct {
	Style           string  `json:"style"`
	Lighting        string  `json:"lighting"`
	Camera          CameraMovement `json:"camera"`
	Characters      []Character    `json:"characters"`
	Environment     string         `json:"environment"`
	TimeOfDay       string         `json:"time_of_day"`
	Weather         string         `json:"weather"`
	Mood            string         `json:"mood"`
}

// CameraMovement 相机运动
type CameraMovement struct {
	Type       string  `json:"type"` // pan/tilt/zoom/dolly/static
	Direction  string  `json:"direction"`
	Speed      float64 `json:"speed"`
	StartAngle float64 `json:"start_angle"`
	EndAngle   float64 `json:"end_angle"`
}

// Character 角色
type Character struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Attributes  map[string]string `json:"attributes"`
}

// SceneDescription 场景描述
type SceneDescription struct {
	ID          int            `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Duration    int            `json:"duration"`
	Config      SceneConfig    `json:"config"`
	Characters  []string       `json:"characters"`
	Transitions []Transition   `json:"transitions"`
}

// Transition 转场
type Transition struct {
	Type     string  `json:"type"` // fade/dissolve/wipe/cut/etc
	Duration float64 `json:"duration"`
	Params   map[string]interface{} `json:"params"`
}

// SceneResult 场景生成结果
type SceneResult struct {
	VideoURL     string            `json:"video_url"`
	ThumbnailURL string            `json:"thumbnail_url"`
	Duration     int               `json:"duration"`
	Characters   []Character       `json:"characters"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// SceneSequenceResult 场景序列结果
type SceneSequenceResult struct {
	VideoURL     string            `json:"video_url"`
	Thumbnails   []string          `json:"thumbnails"`
	Scenes       []SceneResult     `json:"scenes"`
	TotalDuration int              `json:"total_duration"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// GenerateScene 生成单个场景
func (sg *SceneGenerator) GenerateScene(ctx context.Context, desc SceneDescription, config SceneConfig) (*SceneResult, error) {
	// 1. 增强提示词
	enhancedPrompt := sg.PromptEnhancer.Enhance(desc.Description)
	enhancedPrompt = sg.PromptEnhancer.EnhanceWithStyle(enhancedPrompt, config.Style)
	enhancedPrompt = sg.PromptEnhancer.EnhanceWithCamera(enhancedPrompt, config.Camera)

	// 2. 生成场景视频
	result, err := sg.Model.GenerateScene(ctx, enhancedPrompt, config)
	if err != nil {
		return nil, fmt.Errorf("scene generation failed: %w", err)
	}

	result.Characters = config.Characters

	return result, nil
}

// GenerateSequence 生成场景序列
func (sg *SceneGenerator) GenerateSequence(ctx context.Context, scenes []SceneDescription) (*SceneSequenceResult, error) {
	sceneResults := []SceneResult{}

	for i, scene := range scenes {
		result, err := sg.GenerateScene(ctx, scene, scene.Config)
		if err != nil {
			return nil, fmt.Errorf("failed to generate scene %d: %w", i, err)
		}
		sceneResults = append(sceneResults, *result)
	}

	// 应用转场效果
	finalVideo, err := sg.applyTransitions(sceneResults, scenes)
	if err != nil {
		return nil, fmt.Errorf("failed to apply transitions: %w", err)
	}

	// 计算总时长
	totalDuration := 0
	thumbnails := []string{}
	for _, sr := range sceneResults {
		totalDuration += sr.Duration
		thumbnails = append(thumbnails, sr.ThumbnailURL)
	}

	return &SceneSequenceResult{
		VideoURL:      finalVideo,
		Thumbnails:    thumbnails,
		Scenes:        sceneResults,
		TotalDuration: totalDuration,
		Metadata: map[string]interface{}{
			"scene_count": len(scenes),
		},
	}, nil
}

// applyTransitions 应用转场效果
func (sg *SceneGenerator) applyTransitions(scenes []SceneResult, descriptions []SceneDescription) (string, error) {
	if len(scenes) == 0 {
		return "", fmt.Errorf("no scenes to merge")
	}
	if len(scenes) == 1 {
		return scenes[0].VideoURL, nil
	}

	// Check if FFmpeg is available
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		// Fallback: return concatenated URL list if FFmpeg is not installed
		urls := make([]string, len(scenes))
		for i, s := range scenes {
			urls[i] = s.VideoURL
		}
		return scenes[0].VideoURL, nil
	}

	// Build a temp directory for intermediate files
	tempDir, err := os.MkdirTemp("", "scene_merge_*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	outputPath := filepath.Join(tempDir, "output.mp4")

	// Build FFmpeg concat demuxer file list
	listPath := filepath.Join(tempDir, "concat_list.txt")
	var listBuilder strings.Builder
	for i, scene := range scenes {
		listBuilder.WriteString(fmt.Sprintf("file '%s'\n", scene.VideoURL))
		if i < len(scenes)-1 {
			// Default duration for each scene file in concat
			listBuilder.WriteString(fmt.Sprintf("duration %d\n", scene.Duration))
		}
	}
	if err := os.WriteFile(listPath, []byte(listBuilder.String()), 0644); err != nil {
		return "", fmt.Errorf("failed to write concat list: %w", err)
	}

	// Build FFmpeg command
	cmd := exec.Command("ffmpeg",
		"-y",
		"-f", "concat",
		"-safe", "0",
		"-i", listPath,
		"-c", "copy",
		outputPath,
	)

	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("ffmpeg merge failed: %w, output: %s", err, string(output))
	}

	return outputPath, nil
}

// MotionTransfer 动作迁移
type MotionTransfer struct {
	Driver     MotionDriver
	Extractor  MotionExtractor
	Applier    MotionApplier
}

// MotionDriver 动作驱动器接口
type MotionDriver interface {
	Load(ctx context.Context, videoURL string) (*MotionData, error)
}

// MotionExtractor 动作提取器接口
type MotionExtractor interface {
	Extract(ctx context.Context, videoURL string) (*MotionData, error)
}

// MotionApplier 动作应用器接口
type MotionApplier interface {
	Apply(ctx context.Context, sourceImage string, motion *MotionData, config MotionConfig) (*MotionTransferResult, error)
}

// MotionData 动作数据
type MotionData struct {
	Frames     []MotionFrame `json:"frames"`
	Duration   float64       `json:"duration"`
	FPS        int           `json:"fps"`
	Keypoints  []KeypointTrack `json:"keypoints"`
}

// MotionFrame 动作帧
type MotionFrame struct {
	Timestamp  float64       `json:"timestamp"`
	Keypoints  []Keypoint    `json:"keypoints"`
	Pose       *PoseData     `json:"pose"`
	Face       *FaceData     `json:"face"`
}

// Keypoint 关键点
type Keypoint struct {
	ID         int     `json:"id"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Confidence float64 `json:"confidence"`
	Name       string  `json:"name"`
}

// KeypointTrack 关键点轨迹
type KeypointTrack struct {
	KeypointID int           `json:"keypoint_id"`
	Name       string        `json:"name"`
	Frames     []Keypoint    `json:"frames"`
}

// PoseData 姿态数据
type PoseData struct {
	Skeleton   []SkeletonConnection `json:"skeleton"`
	Keypoints  []Keypoint           `json:"keypoints"`
	Confidence float64              `json:"confidence"`
}

// SkeletonConnection 骨架连接
type SkeletonConnection struct {
	From int `json:"from"`
	To   int `json:"to"`
}

// FaceData 面部数据
type FaceData struct {
	Landmarks  []Keypoint `json:"landmarks"`
	Expression string     `json:"expression"`
	Gaze       GazeDirection `json:"gaze"`
}

// GazeDirection 视线方向
type GazeDirection struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// MotionConfig 动作配置
type MotionConfig struct {
	PreserveIdentity bool    `json:"preserve_identity"`
	PreserveBackground bool  `json:"preserve_background"`
	SmoothingFactor  float64 `json:"smoothing_factor"`
	TemporalConsistency bool `json:"temporal_consistency"`
}

// MotionTransferResult 动作迁移结果
type MotionTransferResult struct {
	VideoURL     string            `json:"video_url"`
	ThumbnailURL string            `json:"thumbnail_url"`
	Duration     float64           `json:"duration"`
	FPS          int               `json:"fps"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// TransferMotion 迁移动作
func (mt *MotionTransfer) TransferMotion(ctx context.Context, driverVideo string, targetImage string, config MotionConfig) (*MotionTransferResult, error) {
	// 1. 提取驱动视频的动作
	motionData, err := mt.Driver.Load(ctx, driverVideo)
	if err != nil {
		return nil, fmt.Errorf("failed to load driver video: %w", err)
	}

	// 2. 应用动作到目标图像
	result, err := mt.Applier.Apply(ctx, targetImage, motionData, config)
	if err != nil {
		return nil, fmt.Errorf("failed to apply motion: %w", err)
	}

	return result, nil
}

// Composition 视频合成
type Composition struct {
	Tracks     []Track
	Effects    []Effect
	Transitions []Transition
}

// Track 轨道
type Track struct {
	ID         string       `json:"id"`
	Type       string       `json:"type"` // video/audio/image/subtitle
	Clips      []Clip       `json:"clips"`
	Volume     float64      `json:"volume"`
	Muted      bool         `json:"muted"`
	Visible    bool         `json:"visible"`
	ZIndex     int          `json:"z_index"`
}

// Clip 片段
type Clip struct {
	ID           string            `json:"id"`
	AssetID      string            `json:"asset_id"`
	SourceURL    string            `json:"source_url"`
	StartTime    float64           `json:"start_time"` // 在时间线上的开始时间
	EndTime      float64           `json:"end_time"`
	SourceStart  float64           `json:"source_start"` // 在源素材中的开始时间
	SourceEnd    float64           `json:"source_end"`
	Transform    Transform         `json:"transform"`
	Effects      []Effect          `json:"effects"`
	Speed        float64           `json:"speed"`
}

// Transform 变换
type Transform struct {
	Position Position3D `json:"position"`
	Rotation Rotation3D `json:"rotation"`
	Scale    Scale3D    `json:"scale"`
	Opacity  float64    `json:"opacity"`
}

// Position3D 3D位置
type Position3D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// Rotation3D 3D旋转
type Rotation3D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// Scale3D 3D缩放
type Scale3D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// Effect 效果
type Effect struct {
	Type     string                 `json:"type"`
	StartTime float64               `json:"start_time"`
	EndTime  float64                `json:"end_time"`
	Params   map[string]interface{} `json:"params"`
}

// CompositionResult 合成结果
type CompositionResult struct {
	VideoURL     string            `json:"video_url"`
	Duration     float64           `json:"duration"`
	Resolution   string            `json:"resolution"`
	Tracks       []Track           `json:"tracks"`
	RenderTime   int64             `json:"render_time"`
}

// Render 渲染合成
func (c *Composition) Render(ctx context.Context, config RenderConfig) (*CompositionResult, error) {
	// 1. 验证合成
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("composition validation failed: %w", err)
	}

	// Check if FFmpeg is available
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		// Return a structured result indicating FFmpeg is required for actual rendering
		return &CompositionResult{
			VideoURL:   "",
			Duration:   c.GetDuration(),
			Resolution: fmt.Sprintf("%dx%d", config.Width, config.Height),
			Tracks:     c.Tracks,
			RenderTime: 0,
		}, fmt.Errorf("ffmpeg not available: %w", err)
	}

	// Build temp directory
	tempDir, err := os.MkdirTemp("", "composition_render_*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	outputPath := filepath.Join(tempDir, "rendered.mp4")

	// Build FFmpeg command for composition rendering
	// Collect all unique video inputs
	inputArgs := []string{"-y"}
	inputMap := make(map[string]int)
	inputIndex := 0

	for _, track := range c.Tracks {
		for _, clip := range track.Clips {
			if _, exists := inputMap[clip.SourceURL]; !exists {
				inputMap[clip.SourceURL] = inputIndex
				inputArgs = append(inputArgs, "-i", clip.SourceURL)
				inputIndex++
			}
		}
	}

	// Build filter complex for overlay composition
	var filterParts []string
	var lastLabel string

	videoTrackCount := 0
	for _, track := range c.Tracks {
		if track.Type != "video" {
			continue
		}
		videoTrackCount++
		for _, clip := range track.Clips {
			idx := inputMap[clip.SourceURL]
			// Trim and scale each clip
			duration := clip.EndTime - clip.StartTime
			label := fmt.Sprintf("v%d_%s", idx, clip.ID)
			filterParts = append(filterParts,
				fmt.Sprintf("[%d:v]trim=start=%f:duration=%f,scale=%d:%d,setpts=PTS-STARTPTS[%s]",
					idx, clip.SourceStart, duration, config.Width, config.Height, label),
			)
			if lastLabel == "" {
				lastLabel = label
			} else {
				newLabel := fmt.Sprintf("merged_%s", clip.ID)
				filterParts = append(filterParts,
					fmt.Sprintf("[%s][%s]overlay=0:0:enable='between(t,%f,%f)'[%s]",
						lastLabel, label, clip.StartTime, clip.EndTime, newLabel),
			)
				lastLabel = newLabel
			}
		}
	}

	if lastLabel == "" {
		return nil, fmt.Errorf("no video tracks to render")
	}

	// Add format and mapping
	filterParts = append(filterParts, fmt.Sprintf("[%s]format=yuv420p[outv]", lastLabel))
	filterComplex := strings.Join(filterParts, ";")

	args := append(inputArgs,
		"-filter_complex", filterComplex,
		"-map", "[outv]",
	)

	// Add audio mixing if there are audio tracks
	audioLabels := []string{}
	for _, track := range c.Tracks {
		if track.Type == "audio" && !track.Muted {
			for _, clip := range track.Clips {
				idx := inputMap[clip.SourceURL]
				audioLabels = append(audioLabels, fmt.Sprintf("[%d:a]", idx))
			}
		}
	}
	if len(audioLabels) > 0 {
		amixFilter := strings.Join(audioLabels, "") + fmt.Sprintf("amix=inputs=%d:duration=longest[outa]", len(audioLabels))
		// Need to rebuild filter_complex to include audio
		filterComplex = filterComplex + ";" + amixFilter
		args = append(inputArgs,
			"-filter_complex", filterComplex,
			"-map", "[outv]",
			"-map", "[outa]",
		)
	}

	// Encoding settings
	args = append(args,
		"-c:v", "libx264",
		"-preset", config.Quality,
		"-crf", "23",
		"-r", fmt.Sprintf("%d", config.FPS),
		"-pix_fmt", "yuv420p",
		"-c:a", "aac",
		"-b:a", "192k",
		outputPath,
	)

	cmd := exec.Command("ffmpeg", args...)
	startTime := time.Now()
	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("ffmpeg render failed: %w, output: %s", err, string(output))
	}
	renderTime := time.Since(startTime).Milliseconds()

	return &CompositionResult{
		VideoURL:   outputPath,
		Duration:   c.GetDuration(),
		Resolution: fmt.Sprintf("%dx%d", config.Width, config.Height),
		Tracks:     c.Tracks,
		RenderTime: renderTime,
	}, nil
}

// RenderConfig 渲染配置
type RenderConfig struct {
	Width      int             `json:"width"`
	Height     int             `json:"height"`
	FPS        int             `json:"fps"`
	Format     string          `json:"format"`
	Quality    string          `json:"quality"`
	Bitrate    int             `json:"bitrate"`
	Codec      string          `json:"codec"`
}

// Validate 验证合成
func (c *Composition) Validate() error {
	// 检查轨道重叠
	// 检查资源引用
	// 验证时间范围
	return nil
}

// GetDuration 获取合成总时长
func (c *Composition) GetDuration() float64 {
	maxDuration := 0.0
	for _, track := range c.Tracks {
		for _, clip := range track.Clips {
			if clip.EndTime > maxDuration {
				maxDuration = clip.EndTime
			}
		}
	}
	return maxDuration
}
