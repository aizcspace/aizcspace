/**
 * Scenes Hook
 * @module features/video/hooks/useScenes
 * @description 场景管理Hook
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useState, useCallback } from 'react';
import { videoApi } from '../services/videoApi';
import type { VideoScene, CreateSceneRequest, UpdateSceneRequest, SceneConfig } from '../types';

const SCENES_KEY = 'video-scenes';
const SCENE_KEY = 'video-scene';

// ============================================
// 场景列表 Hook
// ============================================

export function useScenes(projectId: string | null) {
  return useQuery({
    queryKey: [SCENES_KEY, projectId],
    queryFn: () => {
      if (!projectId) throw new Error('Project ID is required');
      return videoApi.getScenes(projectId);
    },
    enabled: !!projectId,
    staleTime: 60 * 1000,
  });
}

// ============================================
// 单个场景 Hook
// ============================================

export function useScene(sceneId: string | null) {
  return useQuery({
    queryKey: [SCENE_KEY, sceneId],
    queryFn: () => {
      if (!sceneId) throw new Error('Scene ID is required');
      return videoApi.getScene(sceneId);
    },
    enabled: !!sceneId,
    staleTime: 60 * 1000,
  });
}

// ============================================
// 创建场景 Hook
// ============================================

export function useCreateScene() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ projectId, data }: { projectId: string; data: CreateSceneRequest }) =>
      videoApi.createScene(projectId, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: [SCENES_KEY, variables.projectId] });
    },
  });
}

// ============================================
// 更新场景 Hook
// ============================================

export function useUpdateScene() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ sceneId, data }: { sceneId: string; data: UpdateSceneRequest }) =>
      videoApi.updateScene(sceneId, data),
    onSuccess: (data) => {
      queryClient.setQueryData([SCENE_KEY, data.id], data);
      queryClient.invalidateQueries({ queryKey: [SCENES_KEY] });
    },
  });
}

// ============================================
// 删除场景 Hook
// ============================================

export function useDeleteScene() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (sceneId: string) => videoApi.deleteScene(sceneId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [SCENES_KEY] });
    },
  });
}

// ============================================
// 复制场景 Hook
// ============================================

export function useDuplicateScene() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (sceneId: string) => videoApi.duplicateScene(sceneId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [SCENES_KEY] });
    },
  });
}

// ============================================
// 场景素材管理 Hook
// ============================================

export function useAddAssetToScene() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ sceneId, assetId }: { sceneId: string; assetId: string }) =>
      videoApi.addAssetToScene(sceneId, assetId),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: [SCENE_KEY, variables.sceneId] });
      queryClient.invalidateQueries({ queryKey: [SCENES_KEY] });
    },
  });
}

export function useRemoveAssetFromScene() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ sceneId, assetId }: { sceneId: string; assetId: string }) =>
      videoApi.removeAssetFromScene(sceneId, assetId),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: [SCENE_KEY, variables.sceneId] });
      queryClient.invalidateQueries({ queryKey: [SCENES_KEY] });
    },
  });
}

// ============================================
// 场景排序管理 Hook
// ============================================

export function useReorderScenes() {
  const queryClient = useQueryClient();
  const updateScene = useUpdateScene();

  return useMutation({
    mutationFn: async ({
      projectId,
      scenes,
    }: {
      projectId: string;
      scenes: VideoScene[];
    }) => {
      // 批量更新场景顺序
      const updates = scenes.map((scene, index) =>
        updateScene.mutateAsync({
          sceneId: scene.id,
          data: { orderIndex: index },
        })
      );
      await Promise.all(updates);
      return scenes;
    },
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: [SCENES_KEY, variables.projectId] });
    },
  });
}

// ============================================
// 场景编辑器状态 Hook
// ============================================

export function useSceneEditor(projectId: string | null) {
  const { data: scenesData } = useScenes(projectId);
  const [selectedSceneId, setSelectedSceneId] = useState<string | null>(null);
  const [isEditing, setIsEditing] = useState(false);

  const scenes = scenesData?.items ?? [];
  const selectedScene = scenes.find((s) => s.id === selectedSceneId) || null;

  const sortedScenes = [...scenes].sort((a, b) => a.orderIndex - b.orderIndex);

  const totalDuration = sortedScenes.reduce(
    (sum, scene) => sum + (scene.duration || 0),
    0
  );

  return {
    scenes: sortedScenes,
    selectedScene,
    selectedSceneId,
    setSelectedSceneId,
    isEditing,
    setIsEditing,
    totalDuration,
  };
}

// ============================================
// 转场效果配置
// ============================================

export const transitionConfig = {
  none: { label: '无', duration: 0 },
  fade: { label: '淡入淡出', duration: 1 },
  slide: { label: '滑动', duration: 0.8 },
  zoom: { label: '缩放', duration: 0.6 },
  wipe: { label: '擦除', duration: 0.8 },
  dissolve: { label: '溶解', duration: 1 },
} as const;

export type TransitionType = keyof typeof transitionConfig;

// ============================================
// 默认场景配置
// ============================================

export const defaultSceneConfig: SceneConfig = {
  transition: 'fade',
  transitionDuration: 1,
  effects: [],
};

export default useScenes;
