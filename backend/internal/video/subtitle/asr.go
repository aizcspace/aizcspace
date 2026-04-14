package subtitle

import (
	"context"
	"fmt"
	"strings"

	videotypes "gaas-platform/backend/internal/video/types"
)

// ASRProvider 语音识别提供商接口
type ASRProvider interface {
	Transcribe(ctx context.Context, audioData []byte, options TranscribeOptions) (*Transcription, error)
	TranscribeStream(ctx context.Context, audioStream chan []byte) (chan *TranscriptionChunk, error)
	GetSupportedLanguages() []string
}

// TranscribeOptions 转录选项
type TranscribeOptions struct {
	Language        string  `json:"language"`
	Diarization     bool    `json:"diarization"`
	Punctuation     bool    `json:"punctuation"`
	Timestamps      bool    `json:"timestamps"`
	WordTimestamps  bool    `json:"word_timestamps"`
	VAD             bool    `json:"vad"` // Voice Activity Detection
}

// Transcription 转录结果
type Transcription struct {
	Text       string    `json:"text"`
	Confidence float64   `json:"confidence"`
	Language   string    `json:"language"`
	Duration   float64   `json:"duration"`
	Words      []Word    `json:"words"`
	Segments   []Segment `json:"segments"`
}

// Word 单词
type Word struct {
	Text       string  `json:"text"`
	StartTime  float64 `json:"start_time"`
	EndTime    float64 `json:"end_time"`
	Confidence float64 `json:"confidence"`
	SpeakerID  string  `json:"speaker_id,omitempty"`
}

// Segment 片段
type Segment struct {
	ID        int      `json:"id"`
	Text      string   `json:"text"`
	StartTime float64  `json:"start_time"`
	EndTime   float64  `json:"end_time"`
	Words     []Word   `json:"words"`
	SpeakerID string   `json:"speaker_id,omitempty"`
}

// TranscriptionChunk 转录块
type TranscriptionChunk struct {
	Text      string    `json:"text"`
	IsFinal   bool      `json:"is_final"`
	Timestamp float64   `json:"timestamp"`
}

// SubtitleTask 字幕任务
type SubtitleTask struct {
	*videotypes.Task
	VideoURL        string           `json:"video_url"`
	AudioURL        string           `json:"audio_url"`
	SourceLanguage  string           `json:"source_language"`
	TargetLanguages []string         `json:"target_languages"`
	Config          SubtitleConfig   `json:"config" gorm:"type:jsonb"`
	Result          *SubtitleResult  `json:"result" gorm:"type:jsonb"`
}

// SubtitleConfig 字幕配置
type SubtitleConfig struct {
	// ASR配置
	ASRModel        string  `json:"asr_model"`
	LanguageHint    string  `json:"language_hint"`
	Diarization     bool    `json:"diarization"`
	Punctuation     bool    `json:"punctuation"`

	// 翻译配置
	Translate       bool    `json:"translate"`
	PreserveTone    bool    `json:"preserve_tone"`

	// 样式配置
	Style           SubtitleStyle `json:"style"`
	Animation       bool          `json:"animation"`

	// 同步配置
	LipSync         bool    `json:"lip_sync"`
	SyncPrecision   float64 `json:"sync_precision"`
}

// SubtitleStyle 字幕样式
type SubtitleStyle struct {
	Font            string  `json:"font"`
	FontSize        int     `json:"font_size"`
	FontColor       string  `json:"font_color"`
	BackgroundColor string  `json:"background_color"`
	OutlineColor    string  `json:"outline_color"`
	OutlineWidth    int     `json:"outline_width"`
	Position        string  `json:"position"` // bottom/middle/top
	Alignment       string  `json:"alignment"` // left/center/right
	MaxWidth        int     `json:"max_width"`
	MaxLines        int     `json:"max_lines"`
	LineSpacing     float64 `json:"line_spacing"`
}

// SubtitleResult 字幕结果
type SubtitleResult struct {
	Original        *Transcription                 `json:"original"`
	Translations    map[string]*Transcription      `json:"translations"`
	SubtitleFiles   map[string]string              `json:"subtitle_files"`
	Timeline        []SubtitleEntry                `json:"timeline"`
	SyncData        *LipSyncData                   `json:"sync_data,omitempty"`
}

// SubtitleEntry 字幕条目
type SubtitleEntry struct {
	ID          int                 `json:"id"`
	StartTime   float64             `json:"start_time"`
	EndTime     float64             `json:"end_time"`
	Text        string              `json:"text"`
	Translation map[string]string   `json:"translation"`
	Style       SubtitleStyle       `json:"style"`
	Position    Position            `json:"position"`
	SpeakerID   string              `json:"speaker_id,omitempty"`
}

// Position 位置
type Position struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// SubtitleEngine 字幕引擎
type SubtitleEngine struct {
	ID            string
	ASRProvider   ASRProvider
	NLPProcessor  NLPProcessor
	Translator    Translator
	SyncEngine    *LipSyncEngine
	StyleManager  *StyleManager
	Storage       SubtitleStorage
}

// NLPProcessor NLP处理器接口
type NLPProcessor interface {
	Process(transcription *Transcription) *Transcription
	SegmentSentences(text string) []string
	ExtractEntities(text string) []Entity
	Punctuate(text string) string
}

// Entity 实体
type Entity struct {
	Text       string `json:"text"`
	Type       string `json:"type"`
	StartIndex int    `json:"start_index"`
	EndIndex   int    `json:"end_index"`
}

// Translator 翻译器接口
type Translator interface {
	Translate(ctx context.Context, text string, sourceLang string, targetLang string, options TranslateOptions) (string, error)
	TranslateBatch(ctx context.Context, texts []string, sourceLang string, targetLang string) ([]string, error)
	GetSupportedLanguages() []string
}

// TranslateOptions 翻译选项
type TranslateOptions struct {
	PreserveFormatting bool    `json:"preserve_formatting"`
	Formality          string  `json:"formality"`
	GlossaryID         string  `json:"glossary_id"`
}

// SubtitleStorage 字幕存储接口
type SubtitleStorage interface {
	Store(ctx context.Context, content []byte, format string, taskID string) (string, error)
	Get(ctx context.Context, url string) ([]byte, error)
}

// GenerateSubtitle 生成字幕
func (s *SubtitleEngine) GenerateSubtitle(ctx context.Context, task *SubtitleTask) (*SubtitleResult, error) {
	task.Start()

	// 1. 语音识别 (ASR)
	task.UpdateProgress(20)
	audioData, err := s.downloadAudio(ctx, task.AudioURL)
	if err != nil {
		task.Fail(err.Error())
		return nil, fmt.Errorf("failed to download audio: %w", err)
	}

	transcription, err := s.ASRProvider.Transcribe(ctx, audioData, TranscribeOptions{
		Language:   task.SourceLanguage,
		Diarization: task.Config.Diarization,
		Punctuation: task.Config.Punctuation,
	})
	if err != nil {
		task.Fail(err.Error())
		return nil, fmt.Errorf("ASR failed: %w", err)
	}

	result := &SubtitleResult{
		Original:       transcription,
		Translations:   make(map[string]*Transcription),
		SubtitleFiles:  make(map[string]string),
	}

	// 2. NLP处理 (断句、标点)
	task.UpdateProgress(40)
	processedTranscription := s.NLPProcessor.Process(transcription)

	// 3. 翻译 (如果需要)
	task.UpdateProgress(60)
	if task.Config.Translate && len(task.TargetLanguages) > 0 {
		for _, lang := range task.TargetLanguages {
			translation, err := s.translateTranscription(ctx, processedTranscription, lang, task.Config.PreserveTone)
			if err != nil {
				task.Fail(err.Error())
				return nil, fmt.Errorf("translation failed for %s: %w", lang, err)
			}
			result.Translations[lang] = translation
		}
	}

	// 4. 唇语同步 (如果启用)
	task.UpdateProgress(80)
	if task.Config.LipSync {
		syncData, err := s.SyncEngine.Sync(ctx, task.VideoURL, processedTranscription)
		if err != nil {
			// 唇语同步失败不阻塞字幕生成
			result.SyncData = nil
		} else {
			result.SyncData = syncData
		}
	}

	// 5. 生成字幕文件
	task.UpdateProgress(90)
	srtContent := s.generateSRT(processedTranscription, task.Config.Style)
	srtURL, err := s.Storage.Store(ctx, []byte(srtContent), "srt", task.ID)
	if err != nil {
		task.Fail(err.Error())
		return nil, err
	}
	result.SubtitleFiles[task.SourceLanguage] = srtURL

	// 生成VTT文件
	vttContent := s.generateVTT(processedTranscription, task.Config.Style)
	vttURL, err := s.Storage.Store(ctx, []byte(vttContent), "vtt", task.ID)
	if err != nil {
		task.Fail(err.Error())
		return nil, err
	}
	result.SubtitleFiles[task.SourceLanguage+"_vtt"] = vttURL

	// 翻译字幕文件
	for lang, trans := range result.Translations {
		transSRT := s.generateSRT(trans, task.Config.Style)
		transURL, err := s.Storage.Store(ctx, []byte(transSRT), "srt", fmt.Sprintf("%s_%s", task.ID, lang))
		if err != nil {
			task.Fail(err.Error())
			return nil, err
		}
		result.SubtitleFiles[lang] = transURL
	}

	// 6. 构建时间轴
	result.Timeline = s.buildTimeline(processedTranscription, result.Translations)

	task.UpdateProgress(100)
	task.Complete("")

	return result, nil
}

// translateTranscription 翻译转录文本
func (s *SubtitleEngine) translateTranscription(ctx context.Context, transcription *Transcription, targetLang string, preserveTone bool) (*Transcription, error) {
	// 翻译每个segment
	translatedSegments := []Segment{}
	for _, seg := range transcription.Segments {
		translatedText, err := s.Translator.Translate(ctx, seg.Text, transcription.Language, targetLang, TranslateOptions{
			PreserveFormatting: true,
		})
		if err != nil {
			return nil, err
		}

		// 保持时间戳
		translatedSeg := Segment{
			ID:        seg.ID,
			Text:      translatedText,
			StartTime: seg.StartTime,
			EndTime:   seg.EndTime,
			SpeakerID: seg.SpeakerID,
		}
		translatedSegments = append(translatedSegments, translatedSeg)
	}

	return &Transcription{
		Language: targetLang,
		Segments: translatedSegments,
	}, nil
}

// generateSRT 生成SRT格式字幕
func (s *SubtitleEngine) generateSRT(transcription *Transcription, style SubtitleStyle) string {
	var builder strings.Builder

	for i, seg := range transcription.Segments {
		// SRT条目编号
		builder.WriteString(fmt.Sprintf("%d\n", i+1))

		// 时间码
		startTime := s.formatTimeSRT(seg.StartTime)
		endTime := s.formatTimeSRT(seg.EndTime)
		builder.WriteString(fmt.Sprintf("%s --> %s\n", startTime, endTime))

		// 字幕文本 (处理多行)
		text := s.breakLines(seg.Text, style.MaxWidth, style.MaxLines)
		builder.WriteString(text)
		builder.WriteString("\n\n")
	}

	return builder.String()
}

// generateVTT 生成WebVTT格式字幕
func (s *SubtitleEngine) generateVTT(transcription *Transcription, style SubtitleStyle) string {
	var builder strings.Builder

	// VTT头部
	builder.WriteString("WEBVTT\n\n")

	// 样式定义
	builder.WriteString("STYLE\n")
	builder.WriteString(fmt.Sprintf("::cue { font-family: %s; font-size: %dpx; color: %s; }\n\n",
		style.Font, style.FontSize, style.FontColor))

	for i, seg := range transcription.Segments {
		builder.WriteString(fmt.Sprintf("NOTE Segment %d\n", i+1))

		// 时间码 (VTT格式)
		startTime := s.formatTimeVTT(seg.StartTime)
		endTime := s.formatTimeVTT(seg.EndTime)
		builder.WriteString(fmt.Sprintf("%s --> %s\n", startTime, endTime))

		// 字幕文本 (支持VTT样式)
		if style.Position == "bottom" {
			builder.WriteString(fmt.Sprintf("<c.bottom>%s</c>\n\n", seg.Text))
		} else if style.Position == "top" {
			builder.WriteString(fmt.Sprintf("<c.top>%s</c>\n\n", seg.Text))
		} else {
			builder.WriteString(seg.Text)
			builder.WriteString("\n\n")
		}
	}

	return builder.String()
}

// formatTimeSRT 格式化SRT时间
func (s *SubtitleEngine) formatTimeSRT(seconds float64) string {
	hours := int(seconds) / 3600
	minutes := (int(seconds) % 3600) / 60
	secs := int(seconds) % 60
	millis := int((seconds - float64(int(seconds))) * 1000)

	return fmt.Sprintf("%02d:%02d:%02d,%03d", hours, minutes, secs, millis)
}

// formatTimeVTT 格式化VTT时间
func (s *SubtitleEngine) formatTimeVTT(seconds float64) string {
	hours := int(seconds) / 3600
	minutes := (int(seconds) % 3600) / 60
	secs := int(seconds) % 60
	millis := int((seconds - float64(int(seconds))) * 1000)

	return fmt.Sprintf("%02d:%02d:%02d.%03d", hours, minutes, secs, millis)
}

// breakLines 断行处理
func (s *SubtitleEngine) breakLines(text string, maxWidth int, maxLines int) string {
	if maxWidth <= 0 {
		return text
	}

	words := strings.Fields(text)
	if len(words) == 0 {
		return text
	}

	var lines []string
	var currentLine strings.Builder

	for _, word := range words {
		if currentLine.Len() == 0 {
			currentLine.WriteString(word)
			continue
		}

		// Check if adding this word exceeds maxWidth
		if currentLine.Len()+1+len(word) > maxWidth {
			lines = append(lines, currentLine.String())
			currentLine.Reset()
			currentLine.WriteString(word)
		} else {
			currentLine.WriteString(" ")
			currentLine.WriteString(word)
		}
	}

	if currentLine.Len() > 0 {
		lines = append(lines, currentLine.String())
	}

	// Respect maxLines limit
	if maxLines > 0 && len(lines) > maxLines {
		lines = lines[:maxLines]
		// Append ellipsis to the last line if it was truncated
		last := lines[maxLines-1]
		if len(last) > maxWidth-3 {
			last = last[:maxWidth-3]
		}
		lines[maxLines-1] = last + "..."
	}

	return strings.Join(lines, "\n")
}

// buildTimeline 构建时间轴
func (s *SubtitleEngine) buildTimeline(original *Transcription, translations map[string]*Transcription) []SubtitleEntry {
	entries := []SubtitleEntry{}

	for i, seg := range original.Segments {
		entry := SubtitleEntry{
			ID:        i + 1,
			StartTime: seg.StartTime,
			EndTime:   seg.EndTime,
			Text:      seg.Text,
			Translation: make(map[string]string),
			SpeakerID: seg.SpeakerID,
		}

		// 添加翻译
		for lang, trans := range translations {
			if i < len(trans.Segments) {
				entry.Translation[lang] = trans.Segments[i].Text
			}
		}

		entries = append(entries, entry)
	}

	return entries
}

// downloadAudio 下载音频
func (s *SubtitleEngine) downloadAudio(ctx context.Context, url string) ([]byte, error) {
	// 实现音频下载逻辑
	return nil, nil
}
