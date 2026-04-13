/**
 * 视频工作台 - 类型定义
 */

// 视频项目
export interface VideoProject {
  id: string;
  name: string;
  description?: string;
  status: VideoStatus;
  createdAt: string;
  updatedAt: string;
  duration: number;
  thumbnail?: string;
  views?: number;
  likes?: number;
  tags?: string[];
  category?: VideoCategory;
}

export type VideoStatus = 'editing' | 'processing' | 'completed' | 'published' | 'error';

export type VideoCategory =
  | 'product'
  | 'tutorial'
  | 'marketing'
  | 'social'
  | 'entertainment'
  | 'education'
  | 'other';

// 视频文件
export interface VideoFile {
  id: string;
  name: string;
  url: string;
  thumbnail?: string;
  duration: number;
  size: number;
  format: VideoFormat;
  resolution: VideoResolution;
  fps: number;
  bitrate: number;
  createdAt: string;
  status: FileStatus;
  uploadProgress?: number;
  metadata?: VideoMetadata;
}

export type VideoFormat = 'mp4' | 'mov' | 'avi' | 'mkv' | 'webm' | 'flv' | 'wmv';

export type FileStatus = 'uploading' | 'processing' | 'ready' | 'error';

export interface VideoResolution {
  width: number;
  height: number;
  label: string;
}

export interface VideoMetadata {
  codec?: string;
  audioCodec?: string;
  sampleRate?: number;
  channels?: number;
  rotation?: number;
  hasAudio: boolean;
}

// 上传任务
export interface UploadTask {
  id: string;
  file: File;
  progress: number;
  status: UploadStatus;
  chunkSize: number;
  totalChunks: number;
  uploadedChunks: number[];
  error?: string;
  retryCount: number;
  videoId?: string;
}

export type UploadStatus = 'pending' | 'uploading' | 'paused' | 'completed' | 'error';

// 转码配置
export interface TranscodeConfig {
  resolution: VideoResolution;
  fps: number;
  bitrate: number;
  codec: string;
  format: VideoFormat;
  quality: TranscodeQuality;
}

export type TranscodeQuality = 'low' | 'medium' | 'high' | 'ultra' | 'original';

export interface TranscodeJob {
  id: string;
  videoId: string;
  config: TranscodeConfig;
  status: JobStatus;
  progress: number;
  outputUrl?: string;
  createdAt: string;
  completedAt?: string;
  error?: string;
}

export type JobStatus = 'queued' | 'processing' | 'completed' | 'failed';

// 水印配置
export interface WatermarkConfig {
  enabled: boolean;
  text?: string;
  imageUrl?: string;
  position: WatermarkPosition;
  opacity: number;
  scale: number;
  animation?: WatermarkAnimation;
}

export type WatermarkPosition =
  | 'top-left'
  | 'top-right'
  | 'bottom-left'
  | 'bottom-right'
  | 'center'
  | 'top-center'
  | 'bottom-center';

export type WatermarkAnimation = 'none' | 'fade' | 'slide' | 'bounce';

// AI视频生成
export interface AIVideoGenerationRequest {
  prompt: string;
  negativePrompt?: string;
  style: VideoStyle;
  duration: number;
  resolution: VideoResolution;
  fps: number;
  seed?: number;
}

export interface ImageToVideoRequest extends AIVideoGenerationRequest {
  imageUrl: string;
  motionStrength?: number;
}

export type VideoStyle =
  | 'realistic'
  | 'anime'
  | 'cinematic'
  | 'cartoon'
  | '3d'
  | 'cyberpunk'
  | 'vintage'
  | 'minimalist';

export interface AIVideoJob {
  id: string;
  type: 'text-to-video' | 'image-to-video' | 'style-transfer';
  status: JobStatus;
  progress: number;
  prompt: string;
  outputUrl?: string;
  thumbnailUrl?: string;
  duration?: number;
  createdAt: string;
  completedAt?: string;
  credits: number;
  error?: string;
}

// 视频编辑
export interface VideoEditProject {
  id: string;
  name: string;
  tracks: VideoTrack[];
  duration: number;
  resolution: VideoResolution;
  fps: number;
}

export interface VideoTrack {
  id: string;
  type: TrackType;
  name: string;
  clips: VideoClip[];
  isMuted: boolean;
  isVisible: boolean;
  volume: number;
}

export type TrackType = 'video' | 'audio' | 'text' | 'effect';

export interface VideoClip {
  id: string;
  sourceId: string;
  sourceUrl: string;
  name: string;
  startTime: number;
  endTime: number;
  duration: number;
  trimStart: number;
  trimEnd: number;
  position: { x: number; y: number };
  scale: number;
  rotation: number;
  opacity: number;
  effects: VideoEffect[];
}

export interface VideoEffect {
  id: string;
  type: EffectType;
  name: string;
  params: Record<string, any>;
  startTime: number;
  endTime: number;
}

export type EffectType =
  | 'filter'
  | 'transition'
  | 'animation'
  | 'color-grade'
  | 'blur'
  | 'sharpen'
  | 'stabilize'
  | 'speed';

// 视频分析
export interface VideoAnalysisResult {
  id: string;
  videoId: string;
  status: JobStatus;
  scenes: SceneDetection[];
  objects: ObjectDetection[];
  faces: FaceDetection[];
  labels: string[];
  transcript?: TranscriptSegment[];
  sentiment?: SentimentAnalysis;
  createdAt: string;
}

export interface SceneDetection {
  startTime: number;
  endTime: number;
  thumbnail: string;
  confidence: number;
}

export interface ObjectDetection {
  label: string;
  confidence: number;
  boundingBox: {
    x: number;
    y: number;
    width: number;
    height: number;
  };
  timestamp: number;
}

export interface FaceDetection {
  faceId: string;
  boundingBox: {
    x: number;
    y: number;
    width: number;
    height: number;
  };
  timestamp: number;
  attributes?: {
    age?: number;
    gender?: string;
    emotion?: string;
  };
}

export interface TranscriptSegment {
  startTime: number;
  endTime: number;
  text: string;
  confidence: number;
  speaker?: string;
}

export interface SentimentAnalysis {
  overall: 'positive' | 'neutral' | 'negative';
  score: number;
  timeline: {
    timestamp: number;
    sentiment: 'positive' | 'neutral' | 'negative';
    score: number;
  }[];
}

// 发布配置
export interface PublishConfig {
  title: string;
  description: string;
  tags: string[];
  visibility: VisibilityType;
  platforms: PublishPlatform[];
  schedule?: string;
  thumbnail?: string;
}

export type VisibilityType = 'public' | 'unlisted' | 'private';

export interface PublishPlatform {
  id: string;
  name: string;
  enabled: boolean;
  status?: PublishStatus;
  url?: string;
  error?: string;
}

export type PublishStatus = 'pending' | 'uploading' | 'processing' | 'published' | 'failed';

// AI Agent
export interface VideoAIAgent {
  id: string;
  name: string;
  role: string;
  description: string;
  avatar: string;
  color: string;
  status: 'online' | 'busy' | 'offline';
  capabilities: string[];
}

// 消息
export interface VideoMessage {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  timestamp: string;
  agentName?: string;
  agentAvatar?: string;
  attachments?: VideoAttachment[];
}

export interface VideoAttachment {
  type: 'video' | 'script' | 'image' | 'audio';
  title: string;
  data?: any;
}

// 工作流
export interface VideoWorkflow {
  id: string;
  name: string;
  status: 'running' | 'completed' | 'paused' | 'failed';
  executions: number;
  lastRun: string;
  description: string;
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
}

export interface WorkflowNode {
  id: string;
  type: string;
  position: { x: number; y: number };
  data: Record<string, any>;
}

export interface WorkflowEdge {
  id: string;
  source: string;
  target: string;
}

// 知识库
export interface VideoKnowledgeFile {
  id: string;
  name: string;
  size: string;
  uploadTime: string;
  type: string;
  status: 'processing' | 'processed';
}

// 素材
export interface VideoAsset {
  id: string;
  name: string;
  duration: string;
  thumbnail: string;
  type: 'ai-generated' | 'uploaded' | 'stock';
  category?: string;
}
