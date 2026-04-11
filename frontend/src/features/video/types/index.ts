/**
 * Video Workbench - 类型定义
 * @module features/video/types
 * @description 视频工作台模块的完整类型定义
 * @author GAAS Platform Team
 * @version 1.0.0
 */

// ============================================
// 项目状态枚举
// ============================================
export type VideoProjectStatus =
  | 'draft'
  | 'queued'
  | 'rendering'
  | 'completed'
  | 'failed'
  | 'cancelled';

export type VideoProjectType =
  | 'text_to_video'
  | 'image_to_video'
  | 'video_to_video'
  | 'style_transfer';

// ============================================
// 资源类型枚举
// ============================================
export type AssetType = 'video' | 'image' | 'audio' | 'font' | 'effect';

export type RenderTaskStatus =
  | 'pending'
  | 'queued'
  | 'running'
  | 'completed'
  | 'failed'
  | 'cancelled';

// ============================================
// AI生成类型
// ============================================
export type AIGenerationType =
  | 'text_to_video'
  | 'image_to_video'
  | 'style_transfer';

export type AIGenerationStatus =
  | 'pending'
  | 'processing'
  | 'completed'
  | 'failed';

// ============================================
// 视频项目
// ============================================
export interface VideoProject {
  id: string;
  userId: string;
  name: string;
  description?: string;
  status: VideoProjectStatus;
  type: VideoProjectType;
  config?: VideoProjectConfig;
  outputUrl?: string;
  duration?: number;
  resolution?: string;
  fileSize?: number;
  thumbnailUrl?: string;
  tags?: string[];
  createdAt: string;
  updatedAt: string;
  completedAt?: string;
}

export interface VideoProjectConfig {
  resolution?: '1080p' | '2k' | '4k';
  fps?: number;
  quality?: 'low' | 'medium' | 'high';
  aspectRatio?: '16:9' | '9:16' | '1:1' | '4:3';
  audioEnabled?: boolean;
  watermark?: boolean;
  customSettings?: Record<string, any>;
}

// ============================================
// 创建/更新项目请求
// ============================================
export interface CreateVideoProjectRequest {
  name: string;
  description?: string;
  type: VideoProjectType;
  config?: VideoProjectConfig;
}

export interface UpdateVideoProjectRequest {
  name?: string;
  description?: string;
  config?: VideoProjectConfig;
}

// ============================================
// 素材资源
// ============================================
export interface VideoAsset {
  id: string;
  userId: string;
  projectId?: string;
  name: string;
  type: AssetType;
  url: string;
  thumbnailUrl?: string;
  duration?: number;
  fileSize: number;
  width?: number;
  height?: number;
  format?: string;
  tags?: string[];
  metadata?: AssetMetadata;
  createdAt: string;
  updatedAt: string;
}

export interface AssetMetadata {
  codec?: string;
  bitrate?: number;
  sampleRate?: number;
  channels?: number;
  frameRate?: number;
  [key: string]: any;
}

// ============================================
// 素材统计
// ============================================
export interface AssetStats {
  total: number;
  totalSize: number;
  byType: Record<AssetType, { count: number; size: number }>;
}

// ============================================
// AI生成请求
// ============================================
export interface AIGenerationRequest {
  id: string;
  userId: string;
  projectId?: string;
  type: AIGenerationType;
  prompt?: string;
  negativePrompt?: string;
  params: AIGenerationParams;
  status: AIGenerationStatus;
  resultUrl?: string;
  errorMessage?: string;
  cost?: number;
  estimatedCost?: number;
  createdAt: string;
  updatedAt: string;
  completedAt?: string;
}

export interface AIGenerationParams {
  // 文生视频参数
  textPrompt?: string;
  duration?: number;
  resolution?: string;
  style?: string;

  // 图生视频参数
  imageUrl?: string;
  motionStrength?: number;
  zoomEffect?: boolean;

  // 风格迁移参数
  sourceVideoUrl?: string;
  styleImageUrl?: string;
  styleStrength?: number;

  // 通用参数
  seed?: number;
  steps?: number;
  cfgScale?: number;
}

// ============================================
// AI生成请求体
// ============================================
export interface TextToVideoRequest {
  prompt: string;
  negativePrompt?: string;
  duration?: number;
  resolution?: string;
  style?: string;
  seed?: number;
}

export interface ImageToVideoRequest {
  imageUrl: string;
  prompt?: string;
  motionStrength?: number;
  duration?: number;
  zoomEffect?: boolean;
}

export interface StyleTransferRequest {
  sourceVideoUrl: string;
  styleImageUrl: string;
  styleStrength?: number;
  preserveContent?: boolean;
}

export interface AICostEstimateRequest {
  type: AIGenerationType;
  params: AIGenerationParams;
}

export interface AICostEstimateResponse {
  estimatedCost: number;
  estimatedTime: number;
  currency: string;
}

// ============================================
// 渲染任务
// ============================================
export interface RenderTask {
  id: string;
  projectId: string;
  userId: string;
  status: RenderTaskStatus;
  priority: number;
  type: string;
  config?: Record<string, any>;
  progress: number;
  vmId?: string;
  nodeName?: string;
  errorMessage?: string;
  startedAt?: string;
  completedAt?: string;
  createdAt: string;
  updatedAt: string;
}

// ============================================
// 渲染队列统计
// ============================================
export interface RenderQueueStats {
  pending: number;
  queued: number;
  running: number;
  completed: number;
  failed: number;
  cancelled: number;
  total: number;
  estimatedWaitTime: number;
}

// ============================================
// 视频场景
// ============================================
export interface VideoScene {
  id: string;
  projectId: string;
  name: string;
  orderIndex: number;
  duration?: number;
  config?: SceneConfig;
  assets: string[];
  createdAt: string;
  updatedAt: string;
}

export interface SceneConfig {
  transition?: 'fade' | 'slide' | 'zoom' | 'none';
  transitionDuration?: number;
  effects?: string[];
  filters?: Record<string, any>;
}

// ============================================
// 创建/更新场景请求
// ============================================
export interface CreateSceneRequest {
  name: string;
  duration?: number;
  config?: SceneConfig;
}

export interface UpdateSceneRequest {
  name?: string;
  orderIndex?: number;
  duration?: number;
  config?: SceneConfig;
}

// ============================================
// AI模型信息
// ============================================
export interface AIModel {
  id: string;
  name: string;
  description?: string;
  type: AIGenerationType;
  supportedResolutions: string[];
  maxDuration: number;
  costPerSecond: number;
  isAvailable: boolean;
}

// ============================================
// 搜索和过滤
// ============================================
export interface VideoProjectFilters {
  status?: VideoProjectStatus;
  type?: VideoProjectType;
  search?: string;
  fromDate?: string;
  toDate?: string;
}

export interface AssetFilters {
  type?: AssetType;
  search?: string;
  tags?: string[];
}

// ============================================
// 列表响应
// ============================================
export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  pageSize: number;
  totalPages: number;
}

export type VideoProjectListResponse = PaginatedResponse<VideoProject>;
export type AssetListResponse = PaginatedResponse<VideoAsset>;
export type RenderTaskListResponse = PaginatedResponse<RenderTask>;
export type AIGenerationListResponse = PaginatedResponse<AIGenerationRequest>;
export type VideoSceneListResponse = PaginatedResponse<VideoScene>;

// ============================================
// 上传进度
// ============================================
export interface UploadProgress {
  loaded: number;
  total: number;
  percentage: number;
}

// ============================================
// WebSocket消息
// ============================================
export interface RenderProgressMessage {
  taskId: string;
  projectId: string;
  progress: number;
  status: RenderTaskStatus;
  message?: string;
}

export interface AIGenerationProgressMessage {
  generationId: string;
  progress: number;
  status: AIGenerationStatus;
  previewUrl?: string;
}
