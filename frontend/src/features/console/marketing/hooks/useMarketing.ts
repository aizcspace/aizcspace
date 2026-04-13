import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useToast } from '@/hooks/use-toast';
import {
  contentApi,
  socialApi,
  adsApi,
  analyticsApi,
  crmApi,
  type GenerateCopyRequest,
  type GeneratePosterRequest,
  type EnhanceContentRequest,
} from '../api/marketingApi';
import useMarketingStore from '../store/marketingStore';

// Query Keys 工厂模式
export const marketingKeys = {
  contents: (params?: { type?: string; limit?: number; offset?: number }) =>
    ['contents', params] as const,
  scheduledPosts: (params?: { status?: string }) =>
    ['scheduledPosts', params] as const,
  campaigns: (params?: { status?: string }) => ['campaigns', params] as const,
  dashboardStats: () => ['dashboardStats'] as const,
  contacts: (params?: { status?: string }) => ['contacts', params] as const,
};

// Content Hooks
export const useListContents = (params?: { type?: string; limit?: number; offset?: number }) => {
  return useQuery({
    queryKey: marketingKeys.contents(params),
    queryFn: () => contentApi.listContents(params),
  });
};

export const useGenerateCopy = () => {
  const { toast } = useToast();
  const setIsGenerating = useMarketingStore((state) => state.setIsGenerating);
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: GenerateCopyRequest) => {
      setIsGenerating(true);
      return contentApi.generateCopy(data);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: marketingKeys.contents() });
      toast({
        title: '文案生成成功',
        description: '新的营销文案已保存到草稿箱',
      });
    },
    onError: (error) => {
      toast({
        title: '生成失败',
        description: error.message,
        variant: 'destructive',
      });
    },
    onSettled: () => {
      setIsGenerating(false);
    },
  });
};

export const useGeneratePoster = () => {
  const { toast } = useToast();
  const setIsGenerating = useMarketingStore((state) => state.setIsGenerating);
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: GeneratePosterRequest) => {
      setIsGenerating(true);
      return contentApi.generatePoster(data);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: marketingKeys.contents() });
      toast({
        title: '海报生成成功',
        description: '新的营销海报已保存到素材库',
      });
    },
    onError: (error) => {
      toast({
        title: '生成失败',
        description: error.message,
        variant: 'destructive',
      });
    },
    onSettled: () => {
      setIsGenerating(false);
    },
  });
};

export const useEnhanceContent = () => {
  const { toast } = useToast();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: contentApi.enhanceContent,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: marketingKeys.contents() });
      toast({
        title: '优化成功',
        description: '内容已优化并更新',
      });
    },
    onError: (error) => {
      toast({
        title: '优化失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
};

export const useDeleteContent = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: contentApi.deleteContent,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: marketingKeys.contents() });
      toast({
        title: '删除成功',
        description: '内容已删除',
      });
    },
    onError: (error) => {
      toast({
        title: '删除失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
};

// Social Hooks
export const useListSocialAccounts = (params?: { platform?: string }) => {
  return useQuery({
    queryKey: ['socialAccounts', params],
    queryFn: () => socialApi.listAccounts(params),
  });
};

export const useSchedulePost = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: socialApi.schedulePost,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: marketingKeys.scheduledPosts() });
      toast({
        title: '排期成功',
        description: '内容已安排发布',
      });
    },
    onError: (error) => {
      toast({
        title: '排期失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
};

export const useListScheduledPosts = (params?: { status?: string }) => {
  return useQuery({
    queryKey: marketingKeys.scheduledPosts(params),
    queryFn: () => socialApi.listScheduledPosts(params),
  });
};

// Ads Hooks
export const useListCampaigns = (params?: { status?: string; limit?: number; offset?: number }) => {
  return useQuery({
    queryKey: marketingKeys.campaigns(params),
    queryFn: () => adsApi.listCampaigns(params),
  });
};

export const useCreateCampaign = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: adsApi.createCampaign,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: marketingKeys.campaigns() });
      toast({
        title: '创建成功',
        description: '广告活动已创建',
      });
    },
    onError: (error) => {
      toast({
        title: '创建失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
};

export const useLaunchCampaign = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: adsApi.launchCampaign,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: marketingKeys.campaigns() });
      toast({
        title: '启动成功',
        description: '广告活动已启动',
      });
    },
    onError: (error) => {
      toast({
        title: '启动失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
};

export const usePauseCampaign = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: adsApi.pauseCampaign,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: marketingKeys.campaigns() });
      toast({
        title: '已暂停',
        description: '广告活动已暂停',
      });
    },
    onError: (error) => {
      toast({
        title: '操作失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
};

// Analytics Hooks
export const useDashboardStats = () => {
  return useQuery({
    queryKey: marketingKeys.dashboardStats(),
    queryFn: () => analyticsApi.getDashboardStats(),
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
};

export const useFunnelAnalysis = (params?: { steps?: string[] }) => {
  return useQuery({
    queryKey: ['funnel', params],
    queryFn: () => analyticsApi.analyzeFunnel(params),
    enabled: !!params?.steps,
  });
};

export const useAttributionAnalysis = (params?: { model?: string }) => {
  return useQuery({
    queryKey: ['attribution', params],
    queryFn: () => analyticsApi.analyzeAttribution(params),
  });
};

// CRM Hooks
export const useListContacts = (params?: { status?: string }) => {
  return useQuery({
    queryKey: marketingKeys.contacts(params),
    queryFn: () => crmApi.listContacts(params),
  });
};

export const useCreateContact = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: crmApi.createContact,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: marketingKeys.contacts() });
      toast({
        title: '添加成功',
        description: '联系人已添加',
      });
    },
    onError: (error) => {
      toast({
        title: '添加失败',
        description: error.message,
        variant: 'destructive',
      });
    },
  });
};

export const useUpdateContactStatus = () => {
  const queryClient = useQueryClient();
  const { toast } = useToast();

  return useMutation({
    mutationFn: ({ id, status }: { id: string; status: string }) =>
      crmApi.updateContactStatus(id, status as any),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: marketingKeys.contacts() });
      toast({
        title: '状态更新成功',
      });
    },
  });
};
