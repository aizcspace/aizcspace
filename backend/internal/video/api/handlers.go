package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/video/editing"
	"gaas-platform/backend/internal/video/enhancement"
	"gaas-platform/backend/internal/video/generation"
	"gaas-platform/backend/internal/video/storage"
	"gaas-platform/backend/internal/video/subtitle"
	videotypes "gaas-platform/backend/internal/video/types"
	"gaas-platform/backend/internal/video/workflow"
)

// Handler API处理器
type Handler struct {
	GenerationService *generation.VideoGenerationService
	Editor            *editing.VideoEditor
	SubtitleEngine    *subtitle.SubtitleEngine
	EnhancementEngine *enhancement.EnhancementEngine
	StorageManager    *storage.StorageManager
	WorkflowEngine    *workflow.WorkflowEngine
}

// NewHandler 创建API处理器
func NewHandler(
	genService *generation.VideoGenerationService,
	editor *editing.VideoEditor,
	subEngine *subtitle.SubtitleEngine,
	enhEngine *enhancement.EnhancementEngine,
	storageManager *storage.StorageManager,
	workflowEngine *workflow.WorkflowEngine,
) *Handler {
	return &Handler{
		GenerationService: genService,
		Editor:            editor,
		SubtitleEngine:    subEngine,
		EnhancementEngine: enhEngine,
		StorageManager:    storageManager,
		WorkflowEngine:    workflowEngine,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	video := router.Group("/video")

	// 生成相关
	generation := video.Group("/generate")
	{
		generation.POST("/text-to-video", h.TextToVideo)
		generation.POST("/image-to-video", h.ImageToVideo)
		generation.POST("/animatediff", h.AnimateDiff)
		generation.POST("/composition", h.Composition)
		generation.GET("/:id/status", h.GetGenerationStatus)
		generation.GET("/:id/result", h.GetGenerationResult)
	}

	// 编辑相关
	editing := video.Group("/edit")
	{
		editing.POST("/smart-clip", h.SmartClip)
		editing.POST("/summary", h.VideoSummary)
		editing.POST("/scene-replace", h.SceneReplace)
		editing.POST("/inpaint", h.Inpaint)
		editing.POST("/face-swap", h.FaceSwap)
		editing.POST("/object-tracking", h.ObjectTracking)
		editing.POST("/broll", h.BRollGen)
		editing.POST("/merge", h.MergeVideos)
	}

	// 字幕相关
	subtitle := video.Group("/subtitle")
	{
		subtitle.POST("/generate", h.GenerateSubtitle)
		subtitle.POST("/translate", h.TranslateSubtitle)
		subtitle.POST("/lip-sync", h.LipSync)
		subtitle.GET("/:id/download", h.DownloadSubtitle)
		subtitle.PUT("/:id/style", h.UpdateSubtitleStyle)
	}

	// 增强相关
	enhancement := video.Group("/enhance")
	{
		enhancement.POST("/upscale", h.Upscale)
		enhancement.POST("/style-transfer", h.StyleTransfer)
		enhancement.POST("/color-grading", h.ColorGrading)
		enhancement.POST("/frame-interp", h.FrameInterpolation)
		enhancement.POST("/denoise", h.Denoise)
		enhancement.POST("/hdr", h.ConvertHDR)
		enhancement.POST("/stabilize", h.Stabilize)
		enhancement.POST("/face-enhance", h.FaceEnhance)
	}

	// 存储相关
	storage := video.Group("/storage")
	{
		storage.GET("/list", h.ListVideos)
		storage.POST("/upload", h.UploadVideo)
		storage.DELETE("/:id", h.DeleteVideo)
	}

	// 工作流相关
	workflow := video.Group("/workflow")
	{
		workflow.POST("/create", h.CreateWorkflow)
		workflow.GET("/:id", h.GetWorkflow)
		workflow.POST("/:id/run", h.RunWorkflow)
		workflow.GET("/:id/jobs", h.GetWorkflowJobs)
	}
}

// ===== 生成相关 API =====

// TextToVideoRequest 文本生成视频请求
type TextToVideoRequest struct {
	Prompt         string  `json:"prompt" binding:"required"`
	NegativePrompt string  `json:"negative_prompt"`
	Width          int     `json:"width"`
	Height         int     `json:"height"`
	Duration       int     `json:"duration"`
	FPS            int     `json:"fps"`
	Model          string  `json:"model"`
	Seed           int64   `json:"seed"`
	GuidanceScale  float32 `json:"guidance_scale"`
	Steps          int     `json:"steps"`
	Quality        string  `json:"quality"`
}

// TextToVideo 文本生成视频
func (h *Handler) TextToVideo(c *gin.Context) {
	var req TextToVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	task := &generation.GenerationTask{
		Task:           videotypes.NewTask(userID, "text_to_video"),
		GenerationType: generation.TypeTextToVideo,
		Config: generation.GenerationConfig{
			Prompt:         req.Prompt,
			NegativePrompt: req.NegativePrompt,
			Width:          req.Width,
			Height:         req.Height,
			Duration:       req.Duration,
			FPS:            req.FPS,
			Model:          req.Model,
			Seed:           req.Seed,
			GuidanceScale:  req.GuidanceScale,
			Steps:          req.Steps,
			Quality:        videotypes.Quality(req.Quality),
		},
	}

	if err := h.GenerationService.SubmitTask(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"task_id": task.ID,
		"status":  "pending",
		"message": "Text-to-video task queued",
	})
}

// ImageToVideoRequest 图像生成视频请求
type ImageToVideoRequest struct {
	ImageURL    string  `json:"image_url" binding:"required"`
	Prompt      string  `json:"prompt"`
	Duration    int     `json:"duration"`
	FPS         int     `json:"fps"`
	MotionScale float32 `json:"motion_scale"`
}

// ImageToVideo 图像生成视频
func (h *Handler) ImageToVideo(c *gin.Context) {
	var req ImageToVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	task := &generation.GenerationTask{
		Task:           videotypes.NewTask(userID, "image_to_video"),
		GenerationType: generation.TypeImageToVideo,
		Config: generation.GenerationConfig{
			Prompt:         req.Prompt,
			ReferenceImage: req.ImageURL,
			Duration:       req.Duration,
			FPS:            req.FPS,
			MotionScale:    req.MotionScale,
		},
	}

	if err := h.GenerationService.SubmitTask(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"task_id": task.ID,
		"status":  "pending",
		"message": "Image-to-video task queued",
	})
}

// AnimateDiffRequest AnimateDiff动画生成请求
type AnimateDiffRequest struct {
	Prompt         string  `json:"prompt" binding:"required"`
	NegativePrompt string  `json:"negative_prompt"`
	Width          int     `json:"width"`
	Height         int     `json:"height"`
	Duration       int     `json:"duration"`
	FPS            int     `json:"fps"`
	Model          string  `json:"model"`
	Seed           int64   `json:"seed"`
	GuidanceScale  float32 `json:"guidance_scale"`
	Steps          int     `json:"steps"`
}

// AnimateDiff AnimateDiff动画生成
func (h *Handler) AnimateDiff(c *gin.Context) {
	var req AnimateDiffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	task := &generation.GenerationTask{
		Task:           videotypes.NewTask(userID, "animatediff"),
		GenerationType: generation.TypeAnimateDiff,
		Config: generation.GenerationConfig{
			Prompt:         req.Prompt,
			NegativePrompt: req.NegativePrompt,
			Width:          req.Width,
			Height:         req.Height,
			Duration:       req.Duration,
			FPS:            req.FPS,
			Model:          req.Model,
			Seed:           req.Seed,
			GuidanceScale:  req.GuidanceScale,
			Steps:          req.Steps,
		},
	}

	if err := h.GenerationService.SubmitTask(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"task_id": task.ID,
		"status":  "pending",
		"message": "AnimateDiff task queued",
	})
}

// CompositionRequest 视频合成请求
type CompositionRequest struct {
	Clips       []CompositionClip `json:"clips" binding:"required"`
	AudioTrack  string            `json:"audio_track"`
	Width       int               `json:"width"`
	Height      int               `json:"height"`
	Duration    int               `json:"duration"`
	FPS         int               `json:"fps"`
	OutputFormat string           `json:"output_format"`
}

// CompositionClip 合成片段
type CompositionClip struct {
	URL        string  `json:"url" binding:"required"`
	StartTime  float64 `json:"start_time"`
	EndTime    float64 `json:"end_time"`
	Transition string  `json:"transition"`
}

// Composition 视频合成
func (h *Handler) Composition(c *gin.Context) {
	var req CompositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	inputData, _ := json.Marshal(map[string]interface{}{
		"clips":       req.Clips,
		"audio_track": req.AudioTrack,
	})

	task := &generation.GenerationTask{
		Task:           videotypes.NewTask(userID, "composition"),
		GenerationType: generation.TypeComposition,
		Config: generation.GenerationConfig{
			Width:          req.Width,
			Height:         req.Height,
			Duration:       req.Duration,
			FPS:            req.FPS,
			OutputFormat:   req.OutputFormat,
			AudioTrack:     req.AudioTrack,
		},
	}
	task.Input = string(inputData)

	if err := h.GenerationService.SubmitTask(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"task_id": task.ID,
		"status":  "pending",
		"message": "Composition task queued",
	})
}

// GetGenerationStatus 获取生成状态
func (h *Handler) GetGenerationStatus(c *gin.Context) {
	taskID := c.Param("id")
	task, err := h.GenerationService.GetTaskStatus(taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id":  taskID,
		"status":   task.Status,
		"progress": task.Progress,
		"type":     task.GenerationType,
	})
}

// GetGenerationResult 获取生成结果
func (h *Handler) GetGenerationResult(c *gin.Context) {
	taskID := c.Param("id")
	task, err := h.GenerationService.GetTaskStatus(taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": taskID,
		"status":  task.Status,
		"result":  task.Result,
		"error":   task.Error,
	})
}

// ===== 编辑相关 API =====

// SmartClipRequest 智能剪辑请求
type SmartClipRequest struct {
	VideoURL   string `json:"video_url" binding:"required"`
	Duration   int    `json:"duration"`
	Resolution string `json:"resolution"`
	Quality    string `json:"quality"`
}

// SmartClip 智能剪辑
func (h *Handler) SmartClip(c *gin.Context) {
	var req SmartClipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.Editor == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "video editor not available"})
		return
	}

	task := &editing.EditTask{
		Task: videotypes.NewTask(userID, "smart_clip"),
		Config: editing.EditConfig{
			SourceVideo:  req.VideoURL,
			OutputFormat: "mp4",
			Resolution:   req.Resolution,
			Quality:      videotypes.Quality(req.Quality),
		},
	}

	result, err := h.Editor.SmartClip(c.Request.Context(), task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id":    task.ID,
		"status":     "completed",
		"result":     result,
		"message":    "Smart clip completed",
	})
}

// VideoSummaryRequest 视频摘要请求
type VideoSummaryRequest struct {
	VideoURL   string  `json:"video_url" binding:"required"`
	Ratio      float64 `json:"ratio"`
	Resolution string  `json:"resolution"`
	Quality    string  `json:"quality"`
}

// VideoSummary 视频摘要
func (h *Handler) VideoSummary(c *gin.Context) {
	var req VideoSummaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.Editor == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "video editor not available"})
		return
	}

	ratio := req.Ratio
	if ratio <= 0 || ratio > 1 {
		ratio = 0.3
	}

	task := &editing.EditTask{
		Task: videotypes.NewTask(userID, "video_summary"),
		Config: editing.EditConfig{
			SourceVideo:  req.VideoURL,
			OutputFormat: "mp4",
			Resolution:   req.Resolution,
			Quality:      videotypes.Quality(req.Quality),
		},
	}

	result, err := h.Editor.VideoSummary(c.Request.Context(), task, ratio)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  "completed",
		"result":  result,
		"message": "Video summary completed",
	})
}

// SceneReplaceRequest 场景替换请求
type SceneReplaceRequest struct {
	VideoURL      string `json:"video_url" binding:"required"`
	SceneImageURL string `json:"scene_image_url" binding:"required"`
	StartTime     float64 `json:"start_time"`
	EndTime       float64 `json:"end_time"`
}

// SceneReplace 场景替换
func (h *Handler) SceneReplace(c *gin.Context) {
	var req SceneReplaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.Editor == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "video editor not available"})
		return
	}

	task := &editing.EditTask{
		Task: videotypes.NewTask(userID, "scene_replace"),
		Config: editing.EditConfig{
			SourceVideo:  req.VideoURL,
			OutputFormat: "mp4",
			Operations: []editing.EditOperation{
				{
					Type:      editing.OpSceneReplace,
					StartTime: req.StartTime,
					EndTime:   req.EndTime,
					Params: map[string]interface{}{
						"scene_image_url": req.SceneImageURL,
					},
				},
			},
		},
	}

	result, err := h.Editor.ExecuteOperations(c.Request.Context(), task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  "completed",
		"result":  result,
		"message": "Scene replace completed",
	})
}

// InpaintRequest 视频修复请求
type InpaintRequest struct {
	VideoURL string `json:"video_url" binding:"required"`
	MaskURL  string `json:"mask_url"`
}

// Inpaint 视频修复
func (h *Handler) Inpaint(c *gin.Context) {
	var req InpaintRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.Editor == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "video editor not available"})
		return
	}

	task := &editing.EditTask{
		Task: videotypes.NewTask(userID, "inpaint"),
		Config: editing.EditConfig{
			SourceVideo:  req.VideoURL,
			OutputFormat: "mp4",
			Operations: []editing.EditOperation{
				{
					Type: editing.OpInpaint,
					Params: map[string]interface{}{
						"mask_url": req.MaskURL,
					},
				},
			},
		},
	}

	result, err := h.Editor.ExecuteOperations(c.Request.Context(), task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  "completed",
		"result":  result,
		"message": "Inpaint completed",
	})
}

// FaceSwapRequest 人脸替换请求
type FaceSwapRequest struct {
	VideoURL     string `json:"video_url" binding:"required"`
	FaceImageURL string `json:"face_image_url" binding:"required"`
}

// FaceSwap 人脸替换
func (h *Handler) FaceSwap(c *gin.Context) {
	var req FaceSwapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.Editor == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "video editor not available"})
		return
	}

	task := &editing.EditTask{
		Task: videotypes.NewTask(userID, "face_swap"),
		Config: editing.EditConfig{
			SourceVideo:  req.VideoURL,
			OutputFormat: "mp4",
			Operations: []editing.EditOperation{
				{
					Type: editing.OpFaceSwap,
					Params: map[string]interface{}{
						"face_image_url": req.FaceImageURL,
					},
				},
			},
		},
	}

	result, err := h.Editor.ExecuteOperations(c.Request.Context(), task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  "completed",
		"result":  result,
		"message": "Face swap completed",
	})
}

// ObjectTrackingRequest 物体追踪请求
type ObjectTrackingRequest struct {
	VideoURL    string `json:"video_url" binding:"required"`
	ObjectLabel string `json:"object_label"`
}

// ObjectTracking 物体追踪
func (h *Handler) ObjectTracking(c *gin.Context) {
	var req ObjectTrackingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.Editor == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "video editor not available"})
		return
	}

	task := &editing.EditTask{
		Task: videotypes.NewTask(userID, "object_tracking"),
		Config: editing.EditConfig{
			SourceVideo:  req.VideoURL,
			OutputFormat: "mp4",
			Operations: []editing.EditOperation{
				{
					Type: editing.OpTracking,
					Params: map[string]interface{}{
						"object_label": req.ObjectLabel,
					},
				},
			},
		},
	}

	result, err := h.Editor.ExecuteOperations(c.Request.Context(), task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  "completed",
		"result":  result,
		"message": "Object tracking completed",
	})
}

// BRollGenRequest B卷生成请求
type BRollGenRequest struct {
	VideoURL string `json:"video_url" binding:"required"`
	Keywords string `json:"keywords"`
}

// BRollGen B卷生成
func (h *Handler) BRollGen(c *gin.Context) {
	var req BRollGenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.Editor == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "video editor not available"})
		return
	}

	task := &editing.EditTask{
		Task: videotypes.NewTask(userID, "broll_gen"),
		Config: editing.EditConfig{
			SourceVideo:  req.VideoURL,
			OutputFormat: "mp4",
			Operations: []editing.EditOperation{
				{
					Type: editing.OpBrollGen,
					Params: map[string]interface{}{
						"keywords": req.Keywords,
					},
				},
			},
		},
	}

	result, err := h.Editor.ExecuteOperations(c.Request.Context(), task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  "completed",
		"result":  result,
		"message": "B-roll generation completed",
	})
}

// MergeVideosRequest 视频合并请求
type MergeVideosRequest struct {
	VideoURLs  []string `json:"video_urls" binding:"required"`
	Transition string   `json:"transition"`
}

// MergeVideos 视频合并
func (h *Handler) MergeVideos(c *gin.Context) {
	var req MergeVideosRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.Editor == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "video editor not available"})
		return
	}

	if len(req.VideoURLs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least one video URL is required"})
		return
	}

	operations := []editing.EditOperation{}
	for i, url := range req.VideoURLs {
		operations = append(operations, editing.EditOperation{
			Type:      editing.OpMerge,
			Params:    map[string]interface{}{"video_url": url},
		})
		if i < len(req.VideoURLs)-1 && req.Transition != "" {
			operations = append(operations, editing.EditOperation{
				Type: editing.OpTransition,
				Params: map[string]interface{}{
					"type": req.Transition,
				},
			})
		}
	}

	task := &editing.EditTask{
		Task: videotypes.NewTask(userID, "merge_videos"),
		Config: editing.EditConfig{
			SourceVideo:  req.VideoURLs[0],
			OutputFormat: "mp4",
			Operations:   operations,
		},
	}

	result, err := h.Editor.ExecuteOperations(c.Request.Context(), task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  "completed",
		"result":  result,
		"message": "Video merge completed",
	})
}

// ===== 字幕相关 API =====

// GenerateSubtitleRequest 生成字幕请求
type GenerateSubtitleRequest struct {
	VideoURL        string `json:"video_url" binding:"required"`
	Language        string `json:"language"`
	Diarization     bool   `json:"diarization"`
	Punctuation     bool   `json:"punctuation"`
	Translate       bool   `json:"translate"`
	TargetLanguages []string `json:"target_languages"`
}

// GenerateSubtitle 生成字幕
func (h *Handler) GenerateSubtitle(c *gin.Context) {
	var req GenerateSubtitleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.SubtitleEngine == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "subtitle engine not available"})
		return
	}

	task := &subtitle.SubtitleTask{
		Task:            videotypes.NewTask(userID, "generate_subtitle"),
		VideoURL:        req.VideoURL,
		AudioURL:        req.VideoURL, // Use video URL as audio source for now
		SourceLanguage:  req.Language,
		TargetLanguages: req.TargetLanguages,
		Config: subtitle.SubtitleConfig{
			Diarization: req.Diarization,
			Punctuation: req.Punctuation,
			Translate:   req.Translate,
		},
	}

	result, err := h.SubtitleEngine.GenerateSubtitle(c.Request.Context(), task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id":        task.ID,
		"status":         "completed",
		"result":         result,
		"message":        "Subtitle generation completed",
	})
}

// TranslateSubtitleRequest 翻译字幕请求
type TranslateSubtitleRequest struct {
	VideoURL        string   `json:"video_url" binding:"required"`
	SourceLanguage  string   `json:"source_language"`
	TargetLanguages []string `json:"target_languages" binding:"required"`
}

// TranslateSubtitle 翻译字幕
func (h *Handler) TranslateSubtitle(c *gin.Context) {
	var req TranslateSubtitleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.SubtitleEngine == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "subtitle engine not available"})
		return
	}

	task := &subtitle.SubtitleTask{
		Task:            videotypes.NewTask(userID, "translate_subtitle"),
		VideoURL:        req.VideoURL,
		AudioURL:        req.VideoURL,
		SourceLanguage:  req.SourceLanguage,
		TargetLanguages: req.TargetLanguages,
		Config: subtitle.SubtitleConfig{
			Translate:   true,
			Punctuation: true,
		},
	}

	result, err := h.SubtitleEngine.GenerateSubtitle(c.Request.Context(), task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  "completed",
		"result":  result,
		"message": "Subtitle translation completed",
	})
}

// LipSyncRequest 唇语同步请求
type LipSyncRequest struct {
	VideoURL      string `json:"video_url" binding:"required"`
	AudioURL      string `json:"audio_url"`
	Language      string `json:"language"`
	SyncPrecision float64 `json:"sync_precision"`
}

// LipSync 唇语同步
func (h *Handler) LipSync(c *gin.Context) {
	var req LipSyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.SubtitleEngine == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "subtitle engine not available"})
		return
	}

	audioURL := req.AudioURL
	if audioURL == "" {
		audioURL = req.VideoURL
	}

	task := &subtitle.SubtitleTask{
		Task:           videotypes.NewTask(userID, "lip_sync"),
		VideoURL:       req.VideoURL,
		AudioURL:       audioURL,
		SourceLanguage: req.Language,
		Config: subtitle.SubtitleConfig{
			LipSync:       true,
			SyncPrecision: req.SyncPrecision,
			Punctuation:   true,
		},
	}

	result, err := h.SubtitleEngine.GenerateSubtitle(c.Request.Context(), task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  "completed",
		"result":  result,
		"message": "Lip sync completed",
	})
}

// DownloadSubtitle 下载字幕
func (h *Handler) DownloadSubtitle(c *gin.Context) {
	subtitleID := c.Param("id")
	downloadURL := ""
	if h.StorageManager != nil {
		url, err := h.StorageManager.GetVideoURL(c, fmt.Sprintf("subtitles/%s.srt", subtitleID), time.Hour)
		if err == nil {
			downloadURL = url
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"subtitle_id":  subtitleID,
		"download_url": downloadURL,
	})
}

// UpdateSubtitleStyleRequest 更新字幕样式请求
type UpdateSubtitleStyleRequest struct {
	Font            string  `json:"font"`
	FontSize        int     `json:"font_size"`
	FontColor       string  `json:"font_color"`
	BackgroundColor string  `json:"background_color"`
	Position        string  `json:"position"`
}

// UpdateSubtitleStyle 更新字幕样式
func (h *Handler) UpdateSubtitleStyle(c *gin.Context) {
	subtitleID := c.Param("id")
	var req UpdateSubtitleStyleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"subtitle_id": subtitleID,
		"style":       req,
		"message":     "Subtitle style updated",
	})
}

// ===== 增强相关 API =====

// UpscaleRequest 超分辨率请求
type UpscaleRequest struct {
	VideoURL      string `json:"video_url" binding:"required"`
	UpscaleFactor int    `json:"upscale_factor"`
	UpscaleModel  string `json:"upscale_model"`
}

// Upscale 超分辨率
func (h *Handler) Upscale(c *gin.Context) {
	h.runEnhancement(c, enhancement.EnhanceUpscale, "upscale")
}

// StyleTransferRequest 风格迁移请求
type StyleTransferRequest struct {
	VideoURL      string  `json:"video_url" binding:"required"`
	StyleImage    string  `json:"style_image"`
	StyleStrength float64 `json:"style_strength"`
}

// StyleTransfer 风格迁移
func (h *Handler) StyleTransfer(c *gin.Context) {
	h.runEnhancement(c, enhancement.EnhanceStyleTransfer, "style_transfer")
}

// ColorGradingRequest 色彩校正请求
type ColorGradingRequest struct {
	VideoURL         string `json:"video_url" binding:"required"`
	ColorProfile     string `json:"color_profile"`
	AutoWhiteBalance bool   `json:"auto_white_balance"`
}

// ColorGrading 色彩校正
func (h *Handler) ColorGrading(c *gin.Context) {
	h.runEnhancement(c, enhancement.EnhanceColorGrading, "color_grading")
}

// FrameInterpolationRequest 帧率插值请求
type FrameInterpolationRequest struct {
	VideoURL    string `json:"video_url" binding:"required"`
	TargetFPS   int    `json:"target_fps"`
	InterpModel string `json:"interp_model"`
}

// FrameInterpolation 帧率插值
func (h *Handler) FrameInterpolation(c *gin.Context) {
	h.runEnhancement(c, enhancement.EnhanceFrameInterp, "frame_interpolation")
}

// DenoiseRequest 降噪请求
type DenoiseRequest struct {
	VideoURL        string  `json:"video_url" binding:"required"`
	DenoiseStrength float64 `json:"denoise_strength"`
	DenoiseModel    string  `json:"denoise_model"`
}

// Denoise 降噪
func (h *Handler) Denoise(c *gin.Context) {
	h.runEnhancement(c, enhancement.EnhanceDenoise, "denoise")
}

// ConvertHDRRequest HDR转换请求
type ConvertHDRRequest struct {
	VideoURL    string `json:"video_url" binding:"required"`
	TargetHDR   string `json:"target_hdr"`
	ToneMapping string `json:"tone_mapping"`
}

// ConvertHDR HDR转换
func (h *Handler) ConvertHDR(c *gin.Context) {
	h.runEnhancement(c, enhancement.EnhanceHDR, "hdr")
}

// StabilizeRequest 防抖请求
type StabilizeRequest struct {
	VideoURL        string  `json:"video_url" binding:"required"`
	StabilizeSmooth float64 `json:"stabilize_smooth"`
	CropFill        bool    `json:"crop_fill"`
}

// Stabilize 防抖
func (h *Handler) Stabilize(c *gin.Context) {
	h.runEnhancement(c, enhancement.EnhanceStabilization, "stabilization")
}

// FaceEnhanceRequest 人脸增强请求
type FaceEnhanceRequest struct {
	VideoURL            string  `json:"video_url" binding:"required"`
	FaceEnhanceModel    string  `json:"face_enhance_model"`
	FaceEnhanceStrength float64 `json:"face_enhance_strength"`
}

// FaceEnhance 人脸增强
func (h *Handler) FaceEnhance(c *gin.Context) {
	h.runEnhancement(c, enhancement.EnhanceFace, "face_enhance")
}

// runEnhancement 执行增强任务
func (h *Handler) runEnhancement(c *gin.Context, enhType enhancement.EnhancementType, taskType string) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.EnhancementEngine == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "enhancement engine not available"})
		return
	}

	var videoURL string
	switch enhType {
	case enhancement.EnhanceUpscale:
		var req UpscaleRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		videoURL = req.VideoURL
	case enhancement.EnhanceStyleTransfer:
		var req StyleTransferRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		videoURL = req.VideoURL
	case enhancement.EnhanceColorGrading:
		var req ColorGradingRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		videoURL = req.VideoURL
	case enhancement.EnhanceFrameInterp:
		var req FrameInterpolationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		videoURL = req.VideoURL
	case enhancement.EnhanceDenoise:
		var req DenoiseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		videoURL = req.VideoURL
	case enhancement.EnhanceHDR:
		var req ConvertHDRRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		videoURL = req.VideoURL
	case enhancement.EnhanceStabilization:
		var req StabilizeRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		videoURL = req.VideoURL
	case enhancement.EnhanceFace:
		var req FaceEnhanceRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		videoURL = req.VideoURL
	}

	task := &enhancement.EnhancementTask{
		Task:     videotypes.NewTask(userID, taskType),
		VideoURL: videoURL,
		Operations: []enhancement.EnhancementOp{
			{
				Type:    enhType,
				Enabled: true,
			},
		},
	}

	result, err := h.EnhancementEngine.Process(c.Request.Context(), task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  "completed",
		"result":  result,
		"message": fmt.Sprintf("%s completed", taskType),
	})
}

// ===== 存储相关 API =====

// ListVideos 列出视频
func (h *Handler) ListVideos(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	c.JSON(http.StatusOK, gin.H{
		"videos": []interface{}{},
		"total":  0,
	})
}

// UploadVideo 上传视频
func (h *Handler) UploadVideo(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	if h.StorageManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "storage manager not available"})
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	result, err := h.StorageManager.StoreVideo(c, data, header.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"video_id":   generateTaskID(),
		"url":        result.RemoteURL,
		"cdn_url":    result.CDNURL,
		"size":       result.Size,
		"message":    "Video uploaded successfully",
	})
}

// DeleteVideo 删除视频
func (h *Handler) DeleteVideo(c *gin.Context) {
	videoID := c.Param("id")

	if h.StorageManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "storage manager not available"})
		return
	}

	if err := h.StorageManager.DeleteVideo(c, videoID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"video_id": videoID,
		"message":  "Video deleted successfully",
	})
}

// ===== 工作流相关 API =====

// CreateWorkflowRequest 创建工作流请求
type CreateWorkflowRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Steps       []workflow.Step        `json:"steps"`
	Config      workflow.PipelineConfig `json:"config"`
}

// CreateWorkflow 创建工作流
func (h *Handler) CreateWorkflow(c *gin.Context) {
	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if h.WorkflowEngine == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "workflow engine not available"})
		return
	}

	pipeline := &workflow.Pipeline{
		ID:          generateTaskID(),
		Name:        req.Name,
		Description: req.Description,
		Steps:       req.Steps,
		Config:      req.Config,
	}

	h.WorkflowEngine.RegisterPipeline(pipeline)

	c.JSON(http.StatusCreated, gin.H{
		"workflow_id": pipeline.ID,
		"message":     "Workflow created successfully",
	})
}

// GetWorkflow 获取工作流
func (h *Handler) GetWorkflow(c *gin.Context) {
	workflowID := c.Param("id")

	if h.WorkflowEngine == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "workflow engine not available"})
		return
	}

	pipeline, ok := h.WorkflowEngine.GetPipeline(workflowID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"workflow_id": workflowID,
		"name":        pipeline.Name,
		"description": pipeline.Description,
		"steps":       pipeline.Steps,
		"status":      "active",
	})
}

// RunWorkflowRequest 执行工作流请求
type RunWorkflowRequest struct {
	Inputs map[string]interface{} `json:"inputs"`
}

// RunWorkflow 执行工作流
func (h *Handler) RunWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	var req RunWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if h.WorkflowEngine == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "workflow engine not available"})
		return
	}

	userID := c.GetString("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	job, err := h.WorkflowEngine.SubmitJob(workflowID, userID, req.Inputs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"workflow_id": workflowID,
		"job_id":      job.ID,
		"status":      job.Status,
		"message":     "Workflow started",
	})
}

// GetWorkflowJobs 获取工作流任务
func (h *Handler) GetWorkflowJobs(c *gin.Context) {
	workflowID := c.Param("id")

	if h.WorkflowEngine == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "workflow engine not available"})
		return
	}

	_, ok := h.WorkflowEngine.GetPipeline(workflowID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow not found"})
		return
	}

	// List jobs for this workflow
	jobs := []*workflow.Job{}
	for _, job := range h.WorkflowEngine.ListJobs() {
		if job.PipelineID == workflowID {
			jobs = append(jobs, job)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"workflow_id": workflowID,
		"jobs":        jobs,
	})
}

// generateTaskID generates a unique task ID
func generateTaskID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}
