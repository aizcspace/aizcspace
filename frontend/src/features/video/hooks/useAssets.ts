/**
 * Assets Hook
 * @module features/video/hooks/useAssets
 * @description 素材库管理Hook
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useState, useCallback } from 'react';
import { videoApi } from '../services/videoApi';
import type { VideoAsset, AssetType, AssetFilters } from '../types';

const ASSETS_KEY = 'video-assets';
const ASSET_STATS_KEY = 'asset-stats';

// ============================================
// 素材列表 Hook
// ============================================

interface UseAssetsOptions {
  filters?: AssetFilters;
  page?: number;
  pageSize?: number;
}

export function useAssets(options: UseAssetsOptions = {}) {
  const { filters = {}, page = 1, pageSize = 20 } = options;

  const query = useQuery({
    queryKey: [ASSETS_KEY, filters, page, pageSize],
    queryFn: () => videoApi.getAssets(filters, page, pageSize),
    staleTime: 60 * 1000, // 1 minute
  });

  return {
    ...query,
    assets: query.data?.items ?? [],
    total: query.data?.total ?? 0,
    totalPages: query.data?.totalPages ?? 0,
  };
}

// ============================================
// 按类型获取素材 Hook
// ============================================

export function useAssetsByType(type: AssetType, page: number = 1, pageSize: number = 20) {
  return useQuery({
    queryKey: [ASSETS_KEY, 'by-type', type, page, pageSize],
    queryFn: () => videoApi.getAssetsByType(type, page, pageSize),
    staleTime: 60 * 1000,
    enabled: !!type,
  });
}

// ============================================
// 素材统计 Hook
// ============================================

export function useAssetStats() {
  return useQuery({
    queryKey: [ASSET_STATS_KEY],
    queryFn: () => videoApi.getAssetStats(),
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
}

// ============================================
// 上传素材 Hook
// ============================================

interface UploadOptions {
  onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void;
}

export function useUploadAsset(options: UploadOptions = {}) {
  const queryClient = useQueryClient();
  const [progress, setProgress] = useState(0);

  return useMutation({
    mutationFn: async ({ file, name, tags }: { file: File; name?: string; tags?: string[] }) => {
      // 模拟进度更新
      setProgress(0);
      const result = await videoApi.uploadAsset(file, name, tags, (p) => {
        setProgress(p.percentage);
        options.onProgress?.(p);
      });
      setProgress(100);
      return result;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [ASSETS_KEY] });
      queryClient.invalidateQueries({ queryKey: [ASSET_STATS_KEY] });
      setProgress(0);
    },
  });
}

// ============================================
// 删除素材 Hook
// ============================================

export function useDeleteAsset() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => videoApi.deleteAsset(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [ASSETS_KEY] });
      queryClient.invalidateQueries({ queryKey: [ASSET_STATS_KEY] });
    },
  });
}

// ============================================
// 更新素材 Hook
// ============================================

export function useUpdateAsset() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: { name?: string; tags?: string[] } }) =>
      videoApi.updateAsset(id, data),
    onSuccess: (data) => {
      queryClient.setQueryData([ASSETS_KEY, data.id], data);
      queryClient.invalidateQueries({ queryKey: [ASSETS_KEY] });
    },
  });
}

// ============================================
// 素材筛选状态 Hook
// ============================================

export function useAssetFilters() {
  const [filters, setFilters] = useState<AssetFilters>({});
  const [searchQuery, setSearchQuery] = useState('');
  const [typeFilter, setTypeFilter] = useState<AssetType | null>(null);

  const updateFilters = useCallback(() => {
    setFilters({
      search: searchQuery || undefined,
      type: typeFilter || undefined,
    });
  }, [searchQuery, typeFilter]);

  const resetFilters = useCallback(() => {
    setSearchQuery('');
    setTypeFilter(null);
    setFilters({});
  }, []);

  return {
    filters,
    searchQuery,
    setSearchQuery,
    typeFilter,
    setTypeFilter,
    updateFilters,
    resetFilters,
  };
}

// ============================================
// 素材类型配置
// ============================================

export const assetTypeConfig: Record<AssetType, { label: string; color: string; accept: string }> = {
  video: { label: '视频', color: 'bg-blue-500', accept: 'video/*' },
  image: { label: '图片', color: 'bg-green-500', accept: 'image/*' },
  audio: { label: '音频', color: 'bg-purple-500', accept: 'audio/*' },
  font: { label: '字体', color: 'bg-orange-500', accept: '.ttf,.otf,.woff,.woff2' },
  effect: { label: '特效', color: 'bg-pink-500', accept: '*' },
};

export default useAssets;
