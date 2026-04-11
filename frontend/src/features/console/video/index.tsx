/**
 * 视频工作台 - 模块导出
 */

// 页面
export { VideoWorkbenchPage } from './VideoWorkbenchPage';
export { default as VideoPage } from './VideoPage';

// 新页面
export {
  VideoProjectList,
  VideoProjectCreate,
  VideoProjectDetail,
  TextToVideo,
  ImageToVideo,
  VideoStyleTransfer,
  AssetLibrary,
  RenderQueue,
} from './pages';

// 组件
export {
  VideoUploader,
  VideoProcessor,
  AIVideoGenerator,
  VideoEditor,
  VideoAnalyzer,
  VideoPublisher,
} from './components';

// 编辑器组件
export { default as VideoTimeline } from './components/VideoTimeline';

// Hooks
export {
  useVideoProjects,
  useVideoUpload,
  useVideoProcess,
  useAIVideoGeneration,
  useVideoAnalysis,
  useVideoPublish,
  useVideoPlayer,
} from './hooks';

// Store
export { useVideoStore } from './store/videoStore';

// 类型
export type {
  VideoProject,
  VideoFile,
  VideoFormat,
  VideoResolution,
  VideoStatus,
  FileStatus,
  UploadTask,
  UploadStatus,
  TranscodeConfig,
  TranscodeJob,
  TranscodeQuality,
  WatermarkConfig,
  WatermarkPosition,
  AIVideoGenerationRequest,
  ImageToVideoRequest,
  AIVideoJob,
  VideoStyle,
  VideoEditProject,
  VideoTrack,
  VideoClip,
  VideoEffect,
  EffectType,
  TrackType,
  VideoAnalysisResult,
  SceneDetection,
  ObjectDetection,
  FaceDetection,
  TranscriptSegment,
  SentimentAnalysis,
  PublishConfig,
  PublishPlatform,
  PublishStatus,
  VisibilityType,
  VideoAIAgent,
  VideoMessage,
  VideoAttachment,
  VideoWorkflow,
  VideoKnowledgeFile,
} from './types';

// 工具函数
export {
  formatFileSize,
  formatDuration,
  formatTimestamp,
  getVideoFormatLabel,
  getResolutionLabel,
  validateVideoFile,
  generateVideoThumbnail,
  calculateBitrate,
  estimateFileSize,
  generateId,
  debounce,
  throttle,
  downloadFile,
  copyToClipboard,
  parseVideoUrl,
  hexToRgba,
  getContrastColor,
  sortVideoFiles,
  filterVideoFiles,
} from './utils';
