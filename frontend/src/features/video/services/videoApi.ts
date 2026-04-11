/**
 * Video Workbench API Service
 * @module features/video/services/videoApi
 * @description 视频工作台模块的API服务
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import { apiClient } from '../../../services/api';
import type {
  // Project types
  VideoProject,
  VideoProjectListResponse,
  CreateVideoProjectRequest,
  UpdateVideoProjectRequest,
  VideoProjectFilters,

  // Asset types
  VideoAsset,
  AssetListResponse,
  AssetStats,
  AssetFilters,

  // AI Generation types
  AIGenerationRequest,
  AIGenerationListResponse,
  TextToVideoRequest,
  ImageToVideoRequest,
  StyleTransferRequest,
  AICostEstimateRequest,
  AICostEstimateResponse,
  AIModel,

  // Render Task types
  RenderTask,
  RenderTaskListResponse,
  RenderQueueStats,

  // Scene types
  VideoScene,
  VideoSceneListResponse,
  CreateSceneRequest,
  UpdateSceneRequest,

  // Upload
  UploadProgress,
} from '../types';

const BASE_URL = '/api/v1/video';

// ============================================
// 项目管理 API
// ============================================

/**
 * 获取视频项目列表
 */
export async function getVideoProjects(
  filters?: VideoProjectFilters,
  page: number = 1,
  pageSize: number = 20
): Promise<VideoProjectListResponse> {
  const params = {
    ...filters,
    page,
    pageSize,
  };
  const response = await apiClient.get<VideoProjectListResponse>(
    `${BASE_URL}/projects`,
    params
  );
  return response.data;
}

/**
 * 获取单个视频项目
 */
export async function getVideoProject(id: string): Promise<VideoProject> {
  const response = await apiClient.get<VideoProject>(`${BASE_URL}/projects/${id}`);
  return response.data;
}

/**
 * 获取视频项目及其素材
 */
export async function getVideoProjectWithAssets(id: string): Promise<{
  project: VideoProject;
  assets: VideoAsset[];
}> {
  const response = await apiClient.get<{
    project: VideoProject;
    assets: VideoAsset[];
  }>(`${BASE_URL}/projects/${id}/with-assets`);
  return response.data;
}

/**
 * 创建视频项目
 */
export async function createVideoProject(
  data: CreateVideoProjectRequest
): Promise<VideoProject> {
  const response = await apiClient.post<VideoProject>(`${BASE_URL}/projects`, data);
  return response.data;
}

/**
 * 更新视频项目
 */
export async function updateVideoProject(
  id: string,
  data: UpdateVideoProjectRequest
): Promise<VideoProject> {
  const response = await apiClient.put<VideoProject>(
    `${BASE_URL}/projects/${id}`,
    data
  );
  return response.data;
}

/**
 * 删除视频项目
 */
export async function deleteVideoProject(id: string): Promise<void> {
  await apiClient.delete(`${BASE_URL}/projects/${id}`);
}

/**
 * 复制视频项目
 */
export async function duplicateVideoProject(id: string): Promise<VideoProject> {
  const response = await apiClient.post<VideoProject>(
    `${BASE_URL}/projects/${id}/duplicate`
  );
  return response.data;
}

/**
 * 开始渲染项目
 */
export async function startRender(id: string): Promise<RenderTask> {
  const response = await apiClient.post<RenderTask>(
    `${BASE_URL}/projects/${id}/render`
  );
  return response.data;
}

/**
 * 取消渲染项目
 */
export async function cancelRender(id: string): Promise<void> {
  await apiClient.post(`${BASE_URL}/projects/${id}/cancel`);
}

// ============================================
// 素材库 API
// ============================================

/**
 * 获取素材列表
 */
export async function getAssets(
  filters?: AssetFilters,
  page: number = 1,
  pageSize: number = 20
): Promise<AssetListResponse> {
  const params = {
    ...filters,
    page,
    pageSize,
  };
  const response = await apiClient.get<AssetListResponse>(
    `${BASE_URL}/assets`,
    params
  );
  return response.data;
}

/**
 * 按类型获取素材
 */
export async function getAssetsByType(
  type: string,
  page: number = 1,
  pageSize: number = 20
): Promise<AssetListResponse> {
  const response = await apiClient.get<AssetListResponse>(
    `${BASE_URL}/assets/by-type/${type}`,
    { page, pageSize }
  );
  return response.data;
}

/**
 * 获取单个素材
 */
export async function getAsset(id: string): Promise<VideoAsset> {
  const response = await apiClient.get<VideoAsset>(`${BASE_URL}/assets/${id}`);
  return response.data;
}

/**
 * 上传素材
 */
export async function uploadAsset(
  file: File,
  name?: string,
  tags?: string[],
  onProgress?: (progress: UploadProgress) => void
): Promise<VideoAsset> {
  const formData = new FormData();
  formData.append('file', file);
  if (name) formData.append('name', name);
  if (tags) formData.append('tags', JSON.stringify(tags));

  const response = await apiClient.post<VideoAsset>(
    `${BASE_URL}/assets`,
    formData,
    {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    }
  );

  // 注意：原生fetch不支持进度监控，需要使用XMLHttpRequest或axios
  // 这里简化处理，实际项目中可能需要使用专门的库

  return response.data;
}

/**
 * 更新素材
 */
export async function updateAsset(
  id: string,
  data: { name?: string; tags?: string[] }
): Promise<VideoAsset> {
  const response = await apiClient.put<VideoAsset>(
    `${BASE_URL}/assets/${id}`,
    data
  );
  return response.data;
}

/**
 * 删除素材
 */
export async function deleteAsset(id: string): Promise<void> {
  await apiClient.delete(`${BASE_URL}/assets/${id}`);
}

/**
 * 生成素材缩略图
 */
export async function generateAssetThumbnail(id: string): Promise<void> {
  await apiClient.post(`${BASE_URL}/assets/${id}/thumbnail`);
}

/**
 * 获取素材统计
 */
export async function getAssetStats(): Promise<AssetStats> {
  const response = await apiClient.get<AssetStats>(`${BASE_URL}/assets/stats`);
  return response.data;
}

// ============================================
// AI生成 API
// ============================================

/**
 * 文生视频
 */
export async function textToVideo(
  data: TextToVideoRequest
): Promise<AIGenerationRequest> {
  const response = await apiClient.post<AIGenerationRequest>(
    `${BASE_URL}/ai/text-to-video`,
    data
  );
  return response.data;
}

/**
 * 图生视频
 */
export async function imageToVideo(
  data: ImageToVideoRequest
): Promise<AIGenerationRequest> {
  const response = await apiClient.post<AIGenerationRequest>(
    `${BASE_URL}/ai/image-to-video`,
    data
  );
  return response.data;
}

/**
 * 风格迁移
 */
export async function styleTransfer(
  data: StyleTransferRequest
): Promise<AIGenerationRequest> {
  const response = await apiClient.post<AIGenerationRequest>(
    `${BASE_URL}/ai/style-transfer`,
    data
  );
  return response.data;
}

/**
 * 获取AI生成列表
 */
export async function getAIGenerations(
  page: number = 1,
  pageSize: number = 20
): Promise<AIGenerationListResponse> {
  const response = await apiClient.get<AIGenerationListResponse>(
    `${BASE_URL}/ai/generations`,
    { page, pageSize }
  );
  return response.data;
}

/**
 * 获取单个AI生成
 */
export async function getAIGeneration(id: string): Promise<AIGenerationRequest> {
  const response = await apiClient.get<AIGenerationRequest>(
    `${BASE_URL}/ai/generations/${id}`
  );
  return response.data;
}

/**
 * 获取可用AI模型
 */
export async function getAIModels(): Promise<AIModel[]> {
  const response = await apiClient.get<AIModel[]>(`${BASE_URL}/ai/models`);
  return response.data;
}

/**
 * 估算AI生成成本
 */
export async function estimateAICost(
  data: AICostEstimateRequest
): Promise<AICostEstimateResponse> {
  const response = await apiClient.post<AICostEstimateResponse>(
    `${BASE_URL}/ai/estimate-cost`,
    data
  );
  return response.data;
}

/**
 * 从AI生成创建项目
 */
export async function createProjectFromGeneration(
  generationId: string,
  name: string
): Promise<VideoProject> {
  const response = await apiClient.post<VideoProject>(
    `${BASE_URL}/ai/create-project`,
    {
      generationId,
      name,
    }
  );
  return response.data;
}

// ============================================
// 渲染任务 API
// ============================================

/**
 * 获取渲染任务列表
 */
export async function getRenderTasks(
  page: number = 1,
  pageSize: number = 20
): Promise<RenderTaskListResponse> {
  const response = await apiClient.get<RenderTaskListResponse>(
    `${BASE_URL}/tasks`,
    { page, pageSize }
  );
  return response.data;
}

/**
 * 获取单个渲染任务
 */
export async function getRenderTask(id: string): Promise<RenderTask> {
  const response = await apiClient.get<RenderTask>(`${BASE_URL}/tasks/${id}`);
  return response.data;
}

/**
 * 取消渲染任务
 */
export async function cancelRenderTask(id: string): Promise<void> {
  await apiClient.post(`${BASE_URL}/tasks/${id}/cancel`);
}

/**
 * 获取队列统计
 */
export async function getRenderQueueStats(): Promise<RenderQueueStats> {
  const response = await apiClient.get<RenderQueueStats>(
    `${BASE_URL}/tasks/queue/stats`
  );
  return response.data;
}

// ============================================
// 场景管理 API
// ============================================

/**
 * 获取项目的场景列表
 */
export async function getScenes(projectId: string): Promise<VideoSceneListResponse> {
  const response = await apiClient.get<VideoSceneListResponse>(
    `${BASE_URL}/scenes/project/${projectId}`
  );
  return response.data;
}

/**
 * 获取单个场景
 */
export async function getScene(id: string): Promise<VideoScene> {
  const response = await apiClient.get<VideoScene>(`${BASE_URL}/scenes/${id}`);
  return response.data;
}

/**
 * 创建场景
 */
export async function createScene(
  projectId: string,
  data: CreateSceneRequest
): Promise<VideoScene> {
  const response = await apiClient.post<VideoScene>(
    `${BASE_URL}/scenes`,
    {
      projectId,
      ...data,
    }
  );
  return response.data;
}

/**
 * 更新场景
 */
export async function updateScene(
  id: string,
  data: UpdateSceneRequest
): Promise<VideoScene> {
  const response = await apiClient.put<VideoScene>(
    `${BASE_URL}/scenes/${id}`,
    data
  );
  return response.data;
}

/**
 * 删除场景
 */
export async function deleteScene(id: string): Promise<void> {
  await apiClient.delete(`${BASE_URL}/scenes/${id}`);
}

/**
 * 复制场景
 */
export async function duplicateScene(id: string): Promise<VideoScene> {
  const response = await apiClient.post<VideoScene>(
    `${BASE_URL}/scenes/${id}/duplicate`
  );
  return response.data;
}

/**
 * 添加素材到场景
 */
export async function addAssetToScene(
  sceneId: string,
  assetId: string
): Promise<void> {
  await apiClient.post(`${BASE_URL}/scenes/${sceneId}/assets/${assetId}`);
}

/**
 * 从场景移除素材
 */
export async function removeAssetFromScene(
  sceneId: string,
  assetId: string
): Promise<void> {
  await apiClient.delete(`${BASE_URL}/scenes/${sceneId}/assets/${assetId}`);
}

// ============================================
// 导出所有API
// ============================================
export const videoApi = {
  // Projects
  getVideoProjects,
  getVideoProject,
  getVideoProjectWithAssets,
  createVideoProject,
  updateVideoProject,
  deleteVideoProject,
  duplicateVideoProject,
  startRender,
  cancelRender,

  // Assets
  getAssets,
  getAssetsByType,
  getAsset,
  uploadAsset,
  updateAsset,
  deleteAsset,
  generateAssetThumbnail,
  getAssetStats,

  // AI Generation
  textToVideo,
  imageToVideo,
  styleTransfer,
  getAIGenerations,
  getAIGeneration,
  getAIModels,
  estimateAICost,
  createProjectFromGeneration,

  // Render Tasks
  getRenderTasks,
  getRenderTask,
  cancelRenderTask,
  getRenderQueueStats,

  // Scenes
  getScenes,
  getScene,
  createScene,
  updateScene,
  deleteScene,
  duplicateScene,
  addAssetToScene,
  removeAssetFromScene,
};

export default videoApi;
