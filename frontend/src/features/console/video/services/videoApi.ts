/**
 * 视频工作台 - API服务
 */

import { apiClient } from '@/services/api/client';
import type {
  VideoProject,
  VideoFile,
  UploadTask,
  TranscodeConfig,
  TranscodeJob,
  WatermarkConfig,
  AIVideoGenerationRequest,
  ImageToVideoRequest,
  AIVideoJob,
  VideoEditProject,
  VideoAnalysisResult,
  PublishConfig,
  VideoAIAgent,
  VideoMessage,
  VideoWorkflow,
  VideoKnowledgeFile,
} from '../types';

// 项目API
export const videoProjectApi = {
  // 获取项目列表
  list: async (): Promise<VideoProject[]> => {
    const response = await apiClient.get('/video/projects');
    return response.data;
  },

  // 获取单个项目
  get: async (id: string): Promise<VideoProject> => {
    const response = await apiClient.get(`/video/projects/${id}`);
    return response.data;
  },

  // 创建项目
  create: async (data: Partial<VideoProject>): Promise<VideoProject> => {
    const response = await apiClient.post('/video/projects', data);
    return response.data;
  },

  // 更新项目
  update: async (id: string, data: Partial<VideoProject>): Promise<VideoProject> => {
    const response = await apiClient.put(`/video/projects/${id}`, data);
    return response.data;
  },

  // 删除项目
  delete: async (id: string): Promise<void> => {
    await apiClient.delete(`/video/projects/${id}`);
  },

  // 获取项目统计
  getStats: async (id: string): Promise<{
    views: number;
    likes: number;
    comments: number;
    shares: number;
    watchTime: number;
  }> => {
    const response = await apiClient.get(`/video/projects/${id}/stats`);
    return response.data;
  },
};

// 文件上传API
export const videoUploadApi = {
  // 初始化分片上传
  initUpload: async (file: File, metadata?: any): Promise<{ uploadId: string; videoId: string }> => {
    const response = await apiClient.post('/video/upload/init', {
      filename: file.name,
      size: file.size,
      type: file.type,
      metadata,
    });
    return response.data;
  },

  // 上传分片
  uploadChunk: async (
    uploadId: string,
    chunkIndex: number,
    chunk: Blob,
    onProgress?: (progress: number) => void
  ): Promise<void> => {
    const formData = new FormData();
    formData.append('chunk', chunk);
    formData.append('index', chunkIndex.toString());
    formData.append('uploadId', uploadId);

    await apiClient.post('/video/upload/chunk', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
      onUploadProgress: (progressEvent) => {
        if (progressEvent.total && onProgress) {
          onProgress((progressEvent.loaded / progressEvent.total) * 100);
        }
      },
    });
  },

  // 完成上传
  completeUpload: async (uploadId: string): Promise<VideoFile> => {
    const response = await apiClient.post('/video/upload/complete', { uploadId });
    return response.data;
  },

  // 取消上传
  cancelUpload: async (uploadId: string): Promise<void> => {
    await apiClient.post('/video/upload/cancel', { uploadId });
  },

  // 获取上传任务列表
  getUploadTasks: async (): Promise<UploadTask[]> => {
    const response = await apiClient.get('/video/upload/tasks');
    return response.data;
  },

  // 恢复上传任务
  resumeUpload: async (uploadId: string): Promise<{ uploadedChunks: number[] }> => {
    const response = await apiClient.get(`/video/upload/${uploadId}/status`);
    return response.data;
  },
};

// 视频处理API
export const videoProcessApi = {
  // 创建转码任务
  createTranscode: async (videoId: string, config: TranscodeConfig): Promise<TranscodeJob> => {
    const response = await apiClient.post('/video/transcode', {
      videoId,
      config,
    });
    return response.data;
  },

  // 获取转码任务状态
  getTranscodeStatus: async (jobId: string): Promise<TranscodeJob> => {
    const response = await apiClient.get(`/video/transcode/${jobId}`);
    return response.data;
  },

  // 获取转码任务列表
  listTranscodes: async (videoId: string): Promise<TranscodeJob[]> => {
    const response = await apiClient.get(`/video/transcode?videoId=${videoId}`);
    return response.data;
  },

  // 生成缩略图
  generateThumbnail: async (
    videoId: string,
    timestamp: number,
    size: { width: number; height: number }
  ): Promise<{ url: string }> => {
    const response = await apiClient.post('/video/thumbnail', {
      videoId,
      timestamp,
      size,
    });
    return response.data;
  },

  // 添加水印
  addWatermark: async (
    videoId: string,
    config: WatermarkConfig
  ): Promise<{ jobId: string }> => {
    const response = await apiClient.post('/video/watermark', {
      videoId,
      config,
    });
    return response.data;
  },

  // 获取处理进度
  getProgress: async (jobId: string): Promise<{ progress: number; status: string }> => {
    const response = await apiClient.get(`/video/progress/${jobId}`);
    return response.data;
  },
};

// AI视频生成API
export const aiVideoApi = {
  // 文生视频
  textToVideo: async (request: AIVideoGenerationRequest): Promise<AIVideoJob> => {
    const response = await apiClient.post('/ai/video/text-to-video', request);
    return response.data;
  },

  // 图生视频
  imageToVideo: async (request: ImageToVideoRequest): Promise<AIVideoJob> => {
    const response = await apiClient.post('/ai/video/image-to-video', request);
    return response.data;
  },

  // 风格迁移
  styleTransfer: async (
    videoId: string,
    style: string,
    strength: number
  ): Promise<AIVideoJob> => {
    const response = await apiClient.post('/ai/video/style-transfer', {
      videoId,
      style,
      strength,
    });
    return response.data;
  },

  // 获取AI任务状态
  getJobStatus: async (jobId: string): Promise<AIVideoJob> => {
    const response = await apiClient.get(`/ai/video/jobs/${jobId}`);
    return response.data;
  },

  // 获取AI任务列表
  listJobs: async (): Promise<AIVideoJob[]> => {
    const response = await apiClient.get('/ai/video/jobs');
    return response.data;
  },

  // 取消AI任务
  cancelJob: async (jobId: string): Promise<void> => {
    await apiClient.post(`/ai/video/jobs/${jobId}/cancel`);
  },

  // 优化提示词
  optimizePrompt: async (prompt: string): Promise<{ optimized: string; suggestions: string[] }> => {
    const response = await apiClient.post('/ai/video/optimize-prompt', { prompt });
    return response.data;
  },
};

// 视频编辑API
export const videoEditApi = {
  // 获取编辑项目
  getProject: async (id: string): Promise<VideoEditProject> => {
    const response = await apiClient.get(`/video/edit/${id}`);
    return response.data;
  },

  // 保存编辑项目
  saveProject: async (project: VideoEditProject): Promise<void> => {
    await apiClient.post('/video/edit', project);
  },

  // 导出视频
  exportVideo: async (
    projectId: string,
    config: { format: string; quality: string; resolution: { width: number; height: number } }
  ): Promise<{ jobId: string }> => {
    const response = await apiClient.post(`/video/edit/${projectId}/export`, config);
    return response.data;
  },

  // 获取导出进度
  getExportProgress: async (jobId: string): Promise<{ progress: number; url?: string }> => {
    const response = await apiClient.get(`/video/edit/export/${jobId}`);
    return response.data;
  },

  // 剪辑视频
  trimVideo: async (
    videoId: string,
    startTime: number,
    endTime: number
  ): Promise<{ jobId: string; outputUrl: string }> => {
    const response = await apiClient.post('/video/trim', {
      videoId,
      startTime,
      endTime,
    });
    return response.data;
  },

  // 合并视频
  mergeVideos: async (videoIds: string[]): Promise<{ jobId: string }> => {
    const response = await apiClient.post('/video/merge', { videoIds });
    return response.data;
  },

  // 分割视频
  splitVideo: async (
    videoId: string,
    splitPoints: number[]
  ): Promise<{ jobId: string; outputs: string[] }> => {
    const response = await apiClient.post('/video/split', {
      videoId,
      splitPoints,
    });
    return response.data;
  },

  // 添加特效
  addEffect: async (
    videoId: string,
    effect: { type: string; params: Record<string, any>; startTime: number; endTime: number }
  ): Promise<{ jobId: string }> => {
    const response = await apiClient.post('/video/effect', {
      videoId,
      effect,
    });
    return response.data;
  },
};

// 视频分析API
export const videoAnalysisApi = {
  // 提交视频分析
  analyze: async (videoId: string, options: {
    scenes?: boolean;
    objects?: boolean;
    faces?: boolean;
    transcript?: boolean;
    sentiment?: boolean;
  }): Promise<VideoAnalysisResult> => {
    const response = await apiClient.post('/video/analyze', {
      videoId,
      options,
    });
    return response.data;
  },

  // 获取分析结果
  getResult: async (analysisId: string): Promise<VideoAnalysisResult> => {
    const response = await apiClient.get(`/video/analyze/${analysisId}`);
    return response.data;
  },

  // 获取分析进度
  getProgress: async (analysisId: string): Promise<{ progress: number; status: string }> => {
    const response = await apiClient.get(`/video/analyze/${analysisId}/progress`);
    return response.data;
  },

  // 生成自动标签
  generateTags: async (videoId: string): Promise<{ tags: string[] }> => {
    const response = await apiClient.post('/video/tags', { videoId });
    return response.data;
  },

  // 提取关键帧
  extractKeyframes: async (videoId: string, count: number = 10): Promise<{ keyframes: string[] }> => {
    const response = await apiClient.post('/video/keyframes', { videoId, count });
    return response.data;
  },
};

// 发布API
export const videoPublishApi = {
  // 发布视频
  publish: async (videoId: string, config: PublishConfig): Promise<{ publishId: string }> => {
    const response = await apiClient.post('/video/publish', {
      videoId,
      config,
    });
    return response.data;
  },

  // 获取发布状态
  getStatus: async (publishId: string): Promise<{
    status: string;
    platforms: { platform: string; status: string; url?: string }[];
  }> => {
    const response = await apiClient.get(`/video/publish/${publishId}`);
    return response.data;
  },

  // 获取分享链接
  getShareUrl: async (videoId: string): Promise<{ url: string; expiresAt: string }> => {
    const response = await apiClient.get(`/video/share/${videoId}`);
    return response.data;
  },

  // 更新权限
  updateVisibility: async (
    videoId: string,
    visibility: 'public' | 'unlisted' | 'private'
  ): Promise<void> => {
    await apiClient.patch(`/video/publish/${videoId}/visibility`, { visibility });
  },

  // 获取发布历史
  getHistory: async (videoId: string): Promise<{
    id: string;
    platform: string;
    publishedAt: string;
    status: string;
    url?: string;
  }[]> => {
    const response = await apiClient.get(`/video/publish/history?videoId=${videoId}`);
    return response.data;
  },
};

// AI Agent API
export const videoAgentApi = {
  // 获取AI Agent列表
  list: async (): Promise<VideoAIAgent[]> => {
    const response = await apiClient.get('/video/agents');
    return response.data;
  },

  // 发送消息
  sendMessage: async (agentId: string, message: string, projectId?: string): Promise<VideoMessage> => {
    const response = await apiClient.post('/video/agents/chat', {
      agentId,
      message,
      projectId,
    });
    return response.data;
  },

  // 获取聊天记录
  getChatHistory: async (agentId: string, projectId?: string): Promise<VideoMessage[]> => {
    const response = await apiClient.get('/video/agents/chat', {
      params: { agentId, projectId },
    });
    return response.data;
  },

  // 生成脚本
  generateScript: async (prompt: string, duration: number): Promise<{
    script: string;
    scenes: { time: string; content: string }[];
  }> => {
    const response = await apiClient.post('/video/agents/script', { prompt, duration });
    return response.data;
  },
};

// 工作流API
export const videoWorkflowApi = {
  // 获取工作流列表
  list: async (): Promise<VideoWorkflow[]> => {
    const response = await apiClient.get('/video/workflows');
    return response.data;
  },

  // 创建工作流
  create: async (name: string, description: string): Promise<VideoWorkflow> => {
    const response = await apiClient.post('/video/workflows', { name, description });
    return response.data;
  },

  // 更新工作流
  update: async (id: string, data: Partial<VideoWorkflow>): Promise<VideoWorkflow> => {
    const response = await apiClient.put(`/video/workflows/${id}`, data);
    return response.data;
  },

  // 删除工作流
  delete: async (id: string): Promise<void> => {
    await apiClient.delete(`/video/workflows/${id}`);
  },

  // 运行工作流
  run: async (id: string, params?: Record<string, any>): Promise<{ executionId: string }> => {
    const response = await apiClient.post(`/video/workflows/${id}/run`, params);
    return response.data;
  },

  // 获取执行状态
  getExecutionStatus: async (executionId: string): Promise<{
    status: string;
    progress: number;
    logs: string[];
  }> => {
    const response = await apiClient.get(`/video/workflows/executions/${executionId}`);
    return response.data;
  },
};

// 知识库API
export const videoKnowledgeApi = {
  // 上传文件
  upload: async (file: File): Promise<VideoKnowledgeFile> => {
    const formData = new FormData();
    formData.append('file', file);
    const response = await apiClient.post('/video/knowledge/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
    return response.data;
  },

  // 获取文件列表
  list: async (): Promise<VideoKnowledgeFile[]> => {
    const response = await apiClient.get('/video/knowledge/files');
    return response.data;
  },

  // 删除文件
  delete: async (id: string): Promise<void> => {
    await apiClient.delete(`/video/knowledge/files/${id}`);
  },

  // 搜索知识库
  search: async (query: string): Promise<{ results: { fileId: string; content: string; score: number }[] }> => {
    const response = await apiClient.get('/video/knowledge/search', {
      params: { q: query },
    });
    return response.data;
  },
};
