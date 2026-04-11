package subtitle

import (
	"context"
	"fmt"
)

// BoundingBox 边界框
type BoundingBox struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// FaceTrack 人脸轨迹
type FaceTrack struct {
	ID        int         `json:"id"`
	StartTime float64     `json:"start_time"`
	EndTime   float64     `json:"end_time"`
	Regions   []FaceRegion `json:"regions"`
}

// LipSyncEngine 唇语同步引擎
type LipSyncEngine struct {
	FaceDetector     FaceDetector
	AudioAnalyzer    AudioAnalyzer
	PhonemeExtractor PhonemeExtractor
	LipGenerator     LipGenerator
	SyncOptimizer    SyncOptimizer
}

// FaceDetector 人脸检测器接口
type FaceDetector interface {
	DetectFaces(ctx context.Context, frame []byte) ([]FaceRegion, error)
	DetectFacesInVideo(ctx context.Context, videoURL string) ([]FaceTrack, error)
}

// FaceRegion 人脸区域
type FaceRegion struct {
	ID          int       `json:"id"`
	BoundingBox BoundingBox `json:"bounding_box"`
	Confidence  float64   `json:"confidence"`
	Landmarks   []Point   `json:"landmarks"`
}

// Point 点
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// AudioAnalyzer 音频分析器接口
type AudioAnalyzer interface {
	Analyze(ctx context.Context, audioURL string) (*AudioFeatures, error)
	ExtractPhonemes(ctx context.Context, audioURL string) ([]Phoneme, error)
}

// AudioFeatures 音频特征
type AudioFeatures struct {
	SampleRate    int       `json:"sample_rate"`
	Duration      float64   `json:"duration"`
	MFCC          [][]float64 `json:"mfcc"`
	Pitch         []float64   `json:"pitch"`
	Energy        []float64   `json:"energy"`
}

// PhonemeExtractor 音素提取器接口
type PhonemeExtractor interface {
	Extract(ctx context.Context, text string, audioURL string) ([]Phoneme, error)
	Align(ctx context.Context, phonemes []Phoneme, audioFeatures *AudioFeatures) ([]TimedPhoneme, error)
}

// Phoneme 音素
type Phoneme struct {
	Text      string  `json:"text"`
	IPA       string  `json:"ipa"`
	Category  string  `json:"category"` // vowel/consonant/etc
	StartTime float64 `json:"start_time"`
	EndTime   float64 `json:"end_time"`
}

// TimedPhoneme 带时序的音素
type TimedPhoneme struct {
	Phoneme
	Confidence float64 `json:"confidence"`
}

// LipGenerator 唇形生成器接口
type LipGenerator interface {
	GenerateLipShape(ctx context.Context, phoneme Phoneme) (*LipShape, error)
	GenerateLipSequence(ctx context.Context, phonemes []Phoneme, fps int) ([]LipFrame, error)
	BlendLipShapes(shape1, shape2 *LipShape, ratio float64) *LipShape
}

// LipShape 唇形
type LipShape struct {
	Phoneme    string    `json:"phoneme"`
	JawOpen    float64   `json:"jaw_open"`
	LipRound   float64   `json:"lip_round"`
	LipWidth   float64   `json:"lip_width"`
	LipHeight  float64   `json:"lip_height"`
	LipCorners []Point   `json:"lip_corners"` // 嘴角位置
	ControlPoints []Point `json:"control_points"`
}

// LipFrame 唇形帧
type LipFrame struct {
	Timestamp   float64   `json:"timestamp"`
	FrameIndex  int       `json:"frame_index"`
	Shape       LipShape  `json:"shape"`
	Confidence  float64   `json:"confidence"`
}

// SyncOptimizer 同步优化器接口
type SyncOptimizer interface {
	Optimize(ctx context.Context, lipSequence []LipFrame, faceTracks []FaceTrack) ([]OptimizedLipFrame, error)
	SmoothTransitions(ctx context.Context, frames []OptimizedLipFrame) ([]OptimizedLipFrame, error)
}

// OptimizedLipFrame 优化的唇形帧
type OptimizedLipFrame struct {
	LipFrame
	FaceID      int       `json:"face_id"`
	BlendRatio  float64   `json:"blend_ratio"`
}

// LipSyncData 唇语同步数据
type LipSyncData struct {
	FaceTracks      []FaceTrack         `json:"face_tracks"`
	PhonemeTimeline []TimedPhoneme      `json:"phoneme_timeline"`
	LipMovements    []LipMovement       `json:"lip_movements"`
	SyncScore       float64             `json:"sync_score"`
}

// LipMovement 唇部动作
type LipMovement struct {
	Time        float64   `json:"time"`
	FaceID      int       `json:"face_id"`
	Phoneme     string    `json:"phoneme"`
	Openness    float64   `json:"openness"`
	Shape       LipShape  `json:"shape"`
	BlendWeight float64   `json:"blend_weight"`
}

// Sync 执行唇语同步
func (lse *LipSyncEngine) Sync(ctx context.Context, videoURL string, transcription *Transcription) (*LipSyncData, error) {
	// 1. 检测视频中的所有人脸
	faceTracks, err := lse.FaceDetector.DetectFacesInVideo(ctx, videoURL)
	if err != nil {
		return nil, fmt.Errorf("face detection failed: %w", err)
	}

	// 2. 从转录文本提取音素
	phonemes := []Phoneme{}
	for _, seg := range transcription.Segments {
		segPhonemes, err := lse.PhonemeExtractor.Extract(ctx, seg.Text, "")
		if err != nil {
			continue
		}
		// 调整时间戳
		for i := range segPhonemes {
			segPhonemes[i].StartTime += seg.StartTime
			segPhonemes[i].EndTime += seg.StartTime
		}
		phonemes = append(phonemes, segPhonemes...)
	}

	// 3. 生成唇形序列
	lipFrames, err := lse.LipGenerator.GenerateLipSequence(ctx, phonemes, 30) // 30fps
	if err != nil {
		return nil, fmt.Errorf("lip generation failed: %w", err)
	}

	// 4. 优化同步
	optimizedFrames, err := lse.SyncOptimizer.Optimize(ctx, lipFrames, faceTracks)
	if err != nil {
		return nil, fmt.Errorf("sync optimization failed: %w", err)
	}

	// 5. 平滑过渡
	optimizedFrames, err = lse.SyncOptimizer.SmoothTransitions(ctx, optimizedFrames)
	if err != nil {
		return nil, fmt.Errorf("smoothing failed: %w", err)
	}

	// 6. 构建唇语动作数据
	lipMovements := []LipMovement{}
	for _, frame := range optimizedFrames {
		lipMovements = append(lipMovements, LipMovement{
			Time:        frame.Timestamp,
			FaceID:      frame.FaceID,
			Phoneme:     frame.Shape.Phoneme,
			Openness:    frame.Shape.JawOpen,
			Shape:       frame.Shape,
			BlendWeight: frame.BlendRatio,
		})
	}

	// 7. 计算同步分数
	syncScore := lse.calculateSyncScore(optimizedFrames, phonemes)

	return &LipSyncData{
		FaceTracks:      faceTracks,
		PhonemeTimeline: convertToTimedPhonemes(phonemes),
		LipMovements:    lipMovements,
		SyncScore:       syncScore,
	}, nil
}

// calculateSyncScore 计算同步分数
func (lse *LipSyncEngine) calculateSyncScore(frames []OptimizedLipFrame, phonemes []Phoneme) float64 {
	// 基于帧和音素的对齐程度计算同步质量分数
	// 0-100分，越高越好
	return 85.0 // 占位
}

// convertToTimedPhonemes 转换为带时序的音素
func convertToTimedPhonemes(phonemes []Phoneme) []TimedPhoneme {
	timed := []TimedPhoneme{}
	for _, p := range phonemes {
		timed = append(timed, TimedPhoneme{
			Phoneme:    p,
			Confidence: 0.95,
		})
	}
	return timed
}

// StyleManager 样式管理器
type StyleManager struct {
	Presets map[string]SubtitleStyle
}

// NewStyleManager 创建样式管理器
func NewStyleManager() *StyleManager {
	sm := &StyleManager{
		Presets: make(map[string]SubtitleStyle),
	}

	// 注册预设样式
	sm.RegisterPreset("default", SubtitleStyle{
		Font:            "Arial",
		FontSize:        24,
		FontColor:       "#FFFFFF",
		BackgroundColor: "#00000000",
		OutlineColor:    "#000000",
		OutlineWidth:    2,
		Position:        "bottom",
		Alignment:       "center",
		MaxWidth:        80,
		MaxLines:        2,
		LineSpacing:     1.2,
	})

	sm.RegisterPreset("netflix", SubtitleStyle{
		Font:            "Netflix Sans",
		FontSize:        32,
		FontColor:       "#FFFFFF",
		BackgroundColor: "#00000000",
		OutlineColor:    "#000000",
		OutlineWidth:    3,
		Position:        "bottom",
		Alignment:       "center",
		MaxWidth:        90,
		MaxLines:        2,
		LineSpacing:     1.3,
	})

	sm.RegisterPreset("youtube", SubtitleStyle{
		Font:            "YouTube Sans",
		FontSize:        28,
		FontColor:       "#FFFFFF",
		BackgroundColor: "#00000080",
		OutlineColor:    "#000000",
		OutlineWidth:    0,
		Position:        "bottom",
		Alignment:       "center",
		MaxWidth:        85,
		MaxLines:        2,
		LineSpacing:     1.2,
	})

	sm.RegisterPreset("tiktok", SubtitleStyle{
		Font:            "TikTok Display",
		FontSize:        36,
		FontColor:       "#FFFFFF",
		BackgroundColor: "#00000000",
		OutlineColor:    "#000000",
		OutlineWidth:    4,
		Position:        "bottom",
		Alignment:       "center",
		MaxWidth:        90,
		MaxLines:        2,
		LineSpacing:     1.4,
	})

	return sm
}

// RegisterPreset 注册预设样式
func (sm *StyleManager) RegisterPreset(name string, style SubtitleStyle) {
	sm.Presets[name] = style
}

// GetPreset 获取预设样式
func (sm *StyleManager) GetPreset(name string) (SubtitleStyle, bool) {
	style, ok := sm.Presets[name]
	return style, ok
}

// ListPresets 列出所有预设
func (sm *StyleManager) ListPresets() []string {
	names := []string{}
	for name := range sm.Presets {
		names = append(names, name)
	}
	return names
}

// CustomizeStyle 自定义样式
func (sm *StyleManager) CustomizeStyle(base string, overrides map[string]interface{}) SubtitleStyle {
	style, ok := sm.Presets[base]
	if !ok {
		style = sm.Presets["default"]
	}

	// 应用覆盖
	if font, ok := overrides["font"].(string); ok {
		style.Font = font
	}
	if fontSize, ok := overrides["font_size"].(int); ok {
		style.FontSize = fontSize
	}
	if fontColor, ok := overrides["font_color"].(string); ok {
		style.FontColor = fontColor
	}
	if position, ok := overrides["position"].(string); ok {
		style.Position = position
	}

	return style
}

// SubtitleTimelineManager 字幕时间轴管理器
type SubtitleTimelineManager struct {
	Entries []SubtitleEntry
}

// NewSubtitleTimelineManager 创建时间轴管理器
func NewSubtitleTimelineManager() *SubtitleTimelineManager {
	return &SubtitleTimelineManager{
		Entries: []SubtitleEntry{},
	}
}

// AddEntry 添加条目
func (stm *SubtitleTimelineManager) AddEntry(entry SubtitleEntry) {
	stm.Entries = append(stm.Entries, entry)
}

// RemoveEntry 移除条目
func (stm *SubtitleTimelineManager) RemoveEntry(id int) {
	newEntries := []SubtitleEntry{}
	for _, e := range stm.Entries {
		if e.ID != id {
			newEntries = append(newEntries, e)
		}
	}
	stm.Entries = newEntries
}

// UpdateEntry 更新条目
func (stm *SubtitleTimelineManager) UpdateEntry(id int, entry SubtitleEntry) {
	for i, e := range stm.Entries {
		if e.ID == id {
			stm.Entries[i] = entry
			return
		}
	}
}

// ShiftTimings 调整时间
func (stm *SubtitleTimelineManager) ShiftTimings(offset float64) {
	for i := range stm.Entries {
		stm.Entries[i].StartTime += offset
		stm.Entries[i].EndTime += offset
	}
}

// ScaleTimings 缩放时间
func (stm *SubtitleTimelineManager) ScaleTimings(ratio float64) {
	for i := range stm.Entries {
		stm.Entries[i].StartTime *= ratio
		stm.Entries[i].EndTime *= ratio
	}
}

// DetectOverlaps 检测重叠
func (stm *SubtitleTimelineManager) DetectOverlaps() [][2]int {
	overlaps := [][2]int{}
	for i := 0; i < len(stm.Entries); i++ {
		for j := i + 1; j < len(stm.Entries); j++ {
			if stm.isOverlapping(stm.Entries[i], stm.Entries[j]) {
				overlaps = append(overlaps, [2]int{i, j})
			}
		}
	}
	return overlaps
}

// isOverlapping 检查是否重叠
func (stm *SubtitleTimelineManager) isOverlapping(e1, e2 SubtitleEntry) bool {
	return e1.StartTime < e2.EndTime && e2.StartTime < e1.EndTime
}

// FixOverlaps 修复重叠
func (stm *SubtitleTimelineManager) FixOverlaps() {
	overlaps := stm.DetectOverlaps()
	for _, pair := range overlaps {
		i, j := pair[0], pair[1]
		// 缩短第二个条目的开始时间
		if stm.Entries[j].StartTime < stm.Entries[i].EndTime {
			stm.Entries[j].StartTime = stm.Entries[i].EndTime + 0.1
		}
	}
}
