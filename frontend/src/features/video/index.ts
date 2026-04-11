/**
 * Video Workbench Module
 * @module features/video
 * @description GAAS Platform 视频工作台模块
 * @author GAAS Platform Team
 * @version 1.0.0
 */

// ============================================
// 页面导出
// ============================================
export { default as VideoWorkbenchPage } from './VideoWorkbenchPage';
export { default as VideoPage } from './VideoPage';
export { default as VideoDetail } from './VideoDetail';
export { default as VideoUpload } from './VideoUpload';

// ============================================
// 组件导出
// ============================================
export { ProjectCard } from './components/ProjectCard';
export { AssetLibrary } from './components/AssetLibrary';
export { AIGenerationPanel } from './components/AIGenerationPanel';
export { RenderQueue } from './components/RenderQueue';
export { SceneEditor } from './components/SceneEditor';

// ============================================
// Hooks导出
// ============================================
export {
  // 项目管理
  useVideoProjects,
  useVideoProject,
  useVideoProjectWithAssets,
  useCreateVideoProject,
  useUpdateVideoProject,
  useDeleteVideoProject,
  useDuplicateVideoProject,
  useStartRender,
  useCancelRender,
  useVideoProjectFilters,
  projectStatusColors,
  projectStatusLabels,
  projectTypeLabels,
  formatDuration,
  formatFileSize,
} from './hooks/useVideoProjects';

export {
  // AI生成
  useAIGenerations,
  useAIGeneration,
  useAIModels,
  useTextToVideo,
  useImageToVideo,
  useStyleTransfer,
  useEstimateAICost,
  useCreateProjectFromGeneration,
  useAIGenerationForm,
  generationStatusColors,
  generationStatusLabels,
  generationTypeLabels,
  presetPrompts,
} from './hooks/useAIGeneration';

export {
  // 素材库
  useAssets,
  useAssetsByType,
  useAssetStats,
  useUploadAsset,
  useDeleteAsset,
  useUpdateAsset,
  useAssetFilters,
  assetTypeConfig,
} from './hooks/useAssets';

export {
  // 场景管理
  useScenes,
  useScene,
  useCreateScene,
  useUpdateScene,
  useDeleteScene,
  useDuplicateScene,
  useAddAssetToScene,
  useRemoveAssetFromScene,
  useReorderScenes,
  useSceneEditor,
  transitionConfig,
  defaultSceneConfig,
} from './hooks/useScenes';

export {
  // 渲染任务
  useRenderTasks,
  useRenderTask,
  useRenderQueueStats,
  useCancelRenderTask,
  useRenderProgress,
  useRenderQueue,
  renderTaskStatusConfig,
  formatEstimatedTime,
  calculateQueuePosition,
} from './hooks/useRenderTasks';

// ============================================
// 服务导出
// ============================================
export { videoApi, default as videoApiDefault } from './services/videoApi';

// ============================================
// 类型导出
// ============================================
export type {
  // 项目类型
  VideoProject,
  VideoProjectStatus,
  VideoProjectType,
  VideoProjectConfig,
  CreateVideoProjectRequest,
  UpdateVideoProjectRequest,
  VideoProjectFilters,

  // 素材类型
  VideoAsset,
  AssetType,
  AssetMetadata,
  AssetStats,
  AssetFilters,

  // AI生成类型
  AIGenerationRequest,
  AIGenerationType,
  AIGenerationStatus,
  AIGenerationParams,
  TextToVideoRequest,
  ImageToVideoRequest,
  StyleTransferRequest,
  AICostEstimateRequest,
  AICostEstimateResponse,
  AIModel,

  // 渲染任务类型
  RenderTask,
  RenderTaskStatus,
  RenderQueueStats,

  // 场景类型
  VideoScene,
  SceneConfig,
  CreateSceneRequest,
  UpdateSceneRequest,

  // 通用类型
  UploadProgress,
  PaginatedResponse,
  VideoProjectListResponse,
  AssetListResponse,
  RenderTaskListResponse,
  AIGenerationListResponse,
  VideoSceneListResponse,
  RenderProgressMessage,
  AIGenerationProgressMessage,
} from './types';

// ============================================
// 模块元数据
// ============================================
export const VIDEO_MODULE_METADATA = {
  name: 'video',
  version: '1.0.0',
  description: 'GAAS Platform 视频工作台模块',
  features: [
    '视频项目管理',
    'AI视频生成（文生视频、图生视频、风格迁移）',
    '素材库管理',
    '渲染队列管理',
    '场景编辑器',
  ],
} as const;
