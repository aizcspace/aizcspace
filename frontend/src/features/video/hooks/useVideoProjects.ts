/**
 * Video Projects Hook
 * @module features/video/hooks/useVideoProjects
 * @description 视频项目管理Hook，使用TanStack Query进行服务端状态管理
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useState, useCallback } from 'react';
import { videoApi } from '../services/videoApi';
import type {
  VideoProject,
  VideoProjectFilters,
  CreateVideoProjectRequest,
  UpdateVideoProjectRequest,
} from '../types';

// Query keys
const PROJECTS_KEY = 'video-projects';
const PROJECT_KEY = 'video-project';
const PROJECT_ASSETS_KEY = 'video-project-assets';

// ============================================
// 项目列表 Hook
// ============================================

interface UseVideoProjectsOptions {
  filters?: VideoProjectFilters;
  page?: number;
  pageSize?: number;
}

/**
 * 获取视频项目列表
 */
export function useVideoProjects(options: UseVideoProjectsOptions = {}) {
  const { filters = {}, page = 1, pageSize = 20 } = options;

  const query = useQuery({
    queryKey: [PROJECTS_KEY, filters, page, pageSize],
    queryFn: () => videoApi.getVideoProjects(filters, page, pageSize),
    staleTime: 5 * 60 * 1000, // 5 minutes
    refetchOnWindowFocus: false,
  });

  return {
    ...query,
    projects: query.data?.items ?? [],
    total: query.data?.total ?? 0,
    totalPages: query.data?.totalPages ?? 0,
  };
}

// ============================================
// 单个项目 Hook
// ============================================

/**
 * 获取单个视频项目
 */
export function useVideoProject(id: string | null) {
  return useQuery({
    queryKey: [PROJECT_KEY, id],
    queryFn: () => {
      if (!id) throw new Error('Project ID is required');
      return videoApi.getVideoProject(id);
    },
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
}

/**
 * 获取项目及其素材
 */
export function useVideoProjectWithAssets(id: string | null) {
  return useQuery({
    queryKey: [PROJECT_KEY, id, 'with-assets'],
    queryFn: () => {
      if (!id) throw new Error('Project ID is required');
      return videoApi.getVideoProjectWithAssets(id);
    },
    enabled: !!id,
    staleTime: 5 * 60 * 1000,
  });
}

// ============================================
// 项目创建 Hook
// ============================================

/**
 * 创建视频项目
 */
export function useCreateVideoProject() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: CreateVideoProjectRequest) =>
      videoApi.createVideoProject(data),
    onSuccess: () => {
      // 成功后重新获取项目列表
      queryClient.invalidateQueries({ queryKey: [PROJECTS_KEY] });
    },
  });
}

// ============================================
// 项目更新 Hook
// ============================================

/**
 * 更新视频项目
 */
export function useUpdateVideoProject() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateVideoProjectRequest }) =>
      videoApi.updateVideoProject(id, data),
    onSuccess: (data) => {
      // 更新缓存中的项目
      queryClient.setQueryData([PROJECT_KEY, data.id], data);
      // 重新获取项目列表
      queryClient.invalidateQueries({ queryKey: [PROJECTS_KEY] });
    },
  });
}

// ============================================
// 项目删除 Hook
// ============================================

/**
 * 删除视频项目
 */
export function useDeleteVideoProject() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => videoApi.deleteVideoProject(id),
    onSuccess: () => {
      // 重新获取项目列表
      queryClient.invalidateQueries({ queryKey: [PROJECTS_KEY] });
    },
  });
}

// ============================================
// 项目复制 Hook
// ============================================

/**
 * 复制视频项目
 */
export function useDuplicateVideoProject() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => videoApi.duplicateVideoProject(id),
    onSuccess: () => {
      // 重新获取项目列表
      queryClient.invalidateQueries({ queryKey: [PROJECTS_KEY] });
    },
  });
}

// ============================================
// 项目渲染 Hook
// ============================================

/**
 * 开始渲染项目
 */
export function useStartRender() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => videoApi.startRender(id),
    onSuccess: () => {
      // 重新获取项目列表和渲染任务
      queryClient.invalidateQueries({ queryKey: [PROJECTS_KEY] });
      queryClient.invalidateQueries({ queryKey: ['render-tasks'] });
    },
  });
}

/**
 * 取消渲染项目
 */
export function useCancelRender() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => videoApi.cancelRender(id),
    onSuccess: () => {
      // 重新获取项目列表
      queryClient.invalidateQueries({ queryKey: [PROJECTS_KEY] });
    },
  });
}

// ============================================
// 项目筛选状态 Hook
// ============================================

/**
 * 管理项目筛选状态
 */
export function useVideoProjectFilters() {
  const [filters, setFilters] = useState<VideoProjectFilters>({});
  const [searchQuery, setSearchQuery] = useState('');
  const [statusFilter, setStatusFilter] = useState<VideoProjectFilters['status']>();
  const [typeFilter, setTypeFilter] = useState<VideoProjectFilters['type']>();

  const updateFilters = useCallback(() => {
    setFilters({
      search: searchQuery || undefined,
      status: statusFilter,
      type: typeFilter,
    });
  }, [searchQuery, statusFilter, typeFilter]);

  const resetFilters = useCallback(() => {
    setSearchQuery('');
    setStatusFilter(undefined);
    setTypeFilter(undefined);
    setFilters({});
  }, []);

  return {
    filters,
    searchQuery,
    setSearchQuery,
    statusFilter,
    setStatusFilter,
    typeFilter,
    setTypeFilter,
    updateFilters,
    resetFilters,
  };
}

// ============================================
// 项目状态颜色映射
// ============================================

export const projectStatusColors: Record<string, string> = {
  draft: 'bg-gray-500',
  queued: 'bg-yellow-500',
  rendering: 'bg-blue-500',
  completed: 'bg-green-500',
  failed: 'bg-red-500',
  cancelled: 'bg-gray-400',
};

export const projectStatusLabels: Record<string, string> = {
  draft: '草稿',
  queued: '排队中',
  rendering: '渲染中',
  completed: '已完成',
  failed: '失败',
  cancelled: '已取消',
};

export const projectTypeLabels: Record<string, string> = {
  text_to_video: '文生视频',
  image_to_video: '图生视频',
  video_to_video: '视频转换',
  style_transfer: '风格迁移',
};

// ============================================
// 格式化工具
// ============================================

/**
 * 格式化时长
 */
export function formatDuration(seconds: number): string {
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const secs = Math.floor(seconds % 60);

  if (hours > 0) {
    return `${hours}:${minutes.toString().padStart(2, '0')}:${secs
      .toString()
      .padStart(2, '0')}`;
  }
  return `${minutes}:${secs.toString().padStart(2, '0')}`;
}

/**
 * 格式化文件大小
 */
export function formatFileSize(bytes: number): string {
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let size = bytes;
  let unitIndex = 0;

  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024;
    unitIndex++;
  }

  return `${size.toFixed(2)} ${units[unitIndex]}`;
}

// ============================================
// 导出所有hooks
// ============================================
export const useVideoProjectsHooks = {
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
};

export default useVideoProjectsHooks;
