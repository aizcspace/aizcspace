/**
 * AI Generation Hook
 * @module features/video/hooks/useAIGeneration
 * @description AI视频生成Hook，管理文生视频、图生视频、风格迁移等功能
 * @author GAAS Platform Team
 * @version 1.0.0
 */

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useState, useCallback, useEffect } from 'react';
import { videoApi } from '../services/videoApi';
import type {
  AIGenerationRequest,
  AIGenerationType,
  TextToVideoRequest,
  ImageToVideoRequest,
  StyleTransferRequest,
  AICostEstimateRequest,
  AICostEstimateResponse,
  AIModel,
} from '../types';

// Query keys
const AI_GENERATIONS_KEY = 'ai-generations';
const AI_GENERATION_KEY = 'ai-generation';
const AI_MODELS_KEY = 'ai-models';

// ============================================
// AI生成列表 Hook
// ============================================

interface UseAIGenerationsOptions {
  page?: number;
  pageSize?: number;
}

/**
 * 获取AI生成列表
 */
export function useAIGenerations(options: UseAIGenerationsOptions = {}) {
  const { page = 1, pageSize = 20 } = options;

  const query = useQuery({
    queryKey: [AI_GENERATIONS_KEY, page, pageSize],
    queryFn: () => videoApi.getAIGenerations(page, pageSize),
    staleTime: 30 * 1000, // 30 seconds
    refetchInterval: 5000, // 每5秒刷新一次进度
  });

  return {
    ...query,
    generations: query.data?.items ?? [],
    total: query.data?.total ?? 0,
    totalPages: query.data?.totalPages ?? 0,
  };
}

// ============================================
// 单个AI生成 Hook
// ============================================

/**
 * 获取单个AI生成
 */
export function useAIGeneration(id: string | null) {
  return useQuery({
    queryKey: [AI_GENERATION_KEY, id],
    queryFn: () => {
      if (!id) throw new Error('Generation ID is required');
      return videoApi.getAIGeneration(id);
    },
    enabled: !!id,
    staleTime: 10 * 1000,
    refetchInterval: (query) => {
      // 如果还在处理中，每3秒刷新一次
      if (query.state.data?.status === 'pending' || query.state.data?.status === 'processing') {
        return 3000;
      }
      return false;
    },
  });
}

// ============================================
// AI模型 Hook
// ============================================

/**
 * 获取可用AI模型
 */
export function useAIModels() {
  return useQuery({
    queryKey: [AI_MODELS_KEY],
    queryFn: () => videoApi.getAIModels(),
    staleTime: 60 * 60 * 1000, // 1 hour
  });
}

// ============================================
// 文生视频 Hook
// ============================================

/**
 * 文生视频
 */
export function useTextToVideo() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: TextToVideoRequest) => videoApi.textToVideo(data),
    onSuccess: () => {
      // 重新获取生成列表
      queryClient.invalidateQueries({ queryKey: [AI_GENERATIONS_KEY] });
    },
  });
}

// ============================================
// 图生视频 Hook
// ============================================

/**
 * 图生视频
 */
export function useImageToVideo() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: ImageToVideoRequest) => videoApi.imageToVideo(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [AI_GENERATIONS_KEY] });
    },
  });
}

// ============================================
// 风格迁移 Hook
// ============================================

/**
 * 风格迁移
 */
export function useStyleTransfer() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: StyleTransferRequest) => videoApi.styleTransfer(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [AI_GENERATIONS_KEY] });
    },
  });
}

// ============================================
// 成本估算 Hook
// ============================================

/**
 * 估算AI生成成本
 */
export function useEstimateAICost() {
  return useMutation({
    mutationFn: (data: AICostEstimateRequest) => videoApi.estimateAICost(data),
  });
}

// ============================================
// 从生成创建项目 Hook
// ============================================

/**
 * 从AI生成创建项目
 */
export function useCreateProjectFromGeneration() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ generationId, name }: { generationId: string; name: string }) =>
      videoApi.createProjectFromGeneration(generationId, name),
    onSuccess: () => {
      // 重新获取项目列表
      queryClient.invalidateQueries({ queryKey: ['video-projects'] });
    },
  });
}

// ============================================
// AI生成状态管理 Hook
// ============================================

interface AIGenerationState {
  type: AIGenerationType;
  prompt: string;
  negativePrompt: string;
  imageUrl: string;
  sourceVideoUrl: string;
  styleImageUrl: string;
  duration: number;
  resolution: string;
  style: string;
  motionStrength: number;
  styleStrength: number;
  zoomEffect: boolean;
  seed: number | undefined;
}

const initialState: AIGenerationState = {
  type: 'text_to_video',
  prompt: '',
  negativePrompt: '',
  imageUrl: '',
  sourceVideoUrl: '',
  styleImageUrl: '',
  duration: 5,
  resolution: '1080p',
  style: 'cinematic',
  motionStrength: 0.5,
  styleStrength: 0.7,
  zoomEffect: false,
  seed: undefined,
};

/**
 * 管理AI生成表单状态
 */
export function useAIGenerationForm() {
  const [state, setState] = useState<AIGenerationState>(initialState);
  const [costEstimate, setCostEstimate] = useState<AICostEstimateResponse | null>(null);
  const [isEstimating, setIsEstimating] = useState(false);

  const estimateCostMutation = useEstimateAICost();

  const updateField = useCallback(
    <K extends keyof AIGenerationState>(field: K, value: AIGenerationState[K]) => {
      setState((prev) => ({ ...prev, [field]: value }));
    },
    []
  );

  const setType = useCallback((type: AIGenerationType) => {
    setState((prev) => ({ ...prev, type }));
  }, []);

  const resetForm = useCallback(() => {
    setState(initialState);
    setCostEstimate(null);
  }, []);

  const estimateCost = useCallback(async () => {
    setIsEstimating(true);
    try {
      const params: AICostEstimateRequest = {
        type: state.type,
        params: {
          textPrompt: state.prompt,
          duration: state.duration,
          resolution: state.resolution,
          style: state.style,
          imageUrl: state.imageUrl,
          motionStrength: state.motionStrength,
          zoomEffect: state.zoomEffect,
          sourceVideoUrl: state.sourceVideoUrl,
          styleImageUrl: state.styleImageUrl,
          styleStrength: state.styleStrength,
          seed: state.seed,
        },
      };

      const result = await estimateCostMutation.mutateAsync(params);
      setCostEstimate(result);
      return result;
    } finally {
      setIsEstimating(false);
    }
  }, [state, estimateCostMutation]);

  const getGenerationRequest = useCallback(() => {
    switch (state.type) {
      case 'text_to_video':
        return {
          prompt: state.prompt,
          negativePrompt: state.negativePrompt || undefined,
          duration: state.duration,
          resolution: state.resolution,
          style: state.style,
          seed: state.seed,
        } as TextToVideoRequest;

      case 'image_to_video':
        return {
          imageUrl: state.imageUrl,
          prompt: state.prompt || undefined,
          motionStrength: state.motionStrength,
          duration: state.duration,
          zoomEffect: state.zoomEffect,
        } as ImageToVideoRequest;

      case 'style_transfer':
        return {
          sourceVideoUrl: state.sourceVideoUrl,
          styleImageUrl: state.styleImageUrl,
          styleStrength: state.styleStrength,
        } as StyleTransferRequest;

      default:
        throw new Error('Unknown generation type');
    }
  }, [state]);

  const isValid = useCallback(() => {
    switch (state.type) {
      case 'text_to_video':
        return state.prompt.trim().length > 0;
      case 'image_to_video':
        return state.imageUrl.trim().length > 0;
      case 'style_transfer':
        return state.sourceVideoUrl.trim().length > 0 && state.styleImageUrl.trim().length > 0;
      default:
        return false;
    }
  }, [state]);

  return {
    state,
    updateField,
    setType,
    resetForm,
    estimateCost,
    costEstimate,
    isEstimating,
    getGenerationRequest,
    isValid: isValid(),
  };
}

// ============================================
// AI生成状态颜色映射
// ============================================

export const generationStatusColors: Record<string, string> = {
  pending: 'bg-yellow-500',
  processing: 'bg-blue-500',
  completed: 'bg-green-500',
  failed: 'bg-red-500',
};

export const generationStatusLabels: Record<string, string> = {
  pending: '等待中',
  processing: '处理中',
  completed: '已完成',
  failed: '失败',
};

export const generationTypeLabels: Record<string, string> = {
  text_to_video: '文生视频',
  image_to_video: '图生视频',
  style_transfer: '风格迁移',
};

// ============================================
// 预设提示词
// ============================================

export const presetPrompts = {
  textToVideo: [
    {
      label: '科幻城市',
      prompt:
        'A futuristic cyberpunk city at night, neon lights reflecting on wet streets, flying cars, holographic advertisements, cinematic lighting, 8k quality',
    },
    {
      label: '自然风光',
      prompt:
        'A serene mountain landscape at sunrise, misty valleys, pine forests, a crystal clear lake, golden hour lighting, nature documentary style',
    },
    {
      label: '产品展示',
      prompt:
        'A sleek modern smartphone rotating on a clean white background, studio lighting, professional product photography, smooth camera movement',
    },
    {
      label: '抽象艺术',
      prompt:
        'Abstract flowing liquid metal in vibrant colors, morphing shapes, particle effects, dark background, high contrast, artistic motion graphics',
    },
  ],
  styles: [
    { value: 'cinematic', label: '电影感', description: '专业电影级视觉效果' },
    { value: 'anime', label: '动漫', description: '日式动漫风格' },
    { value: 'realistic', label: '写实', description: '逼真的真实世界风格' },
    { value: 'artistic', label: '艺术', description: '创意艺术风格' },
    { value: 'minimalist', label: '极简', description: '简洁现代风格' },
  ],
  resolutions: [
    { value: '720p', label: '720p', width: 1280, height: 720 },
    { value: '1080p', label: '1080p HD', width: 1920, height: 1080 },
    { value: '2k', label: '2K', width: 2560, height: 1440 },
    { value: '4k', label: '4K UHD', width: 3840, height: 2160 },
  ],
  durations: [
    { value: 3, label: '3秒' },
    { value: 5, label: '5秒' },
    { value: 10, label: '10秒' },
    { value: 15, label: '15秒' },
    { value: 30, label: '30秒' },
  ],
};

// ============================================
// 导出所有hooks
// ============================================
export const useAIGenerationHooks = {
  useAIGenerations,
  useAIGeneration,
  useAIModels,
  useTextToVideo,
  useImageToVideo,
  useStyleTransfer,
  useEstimateAICost,
  useCreateProjectFromGeneration,
  useAIGenerationForm,
};

export default useAIGenerationHooks;
