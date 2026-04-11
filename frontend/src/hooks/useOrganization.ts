import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';

const DEFAULT_STATS = {
  totalAiAgents: 0,
  totalDevelopers: 0,
  totalProjects: 0,
  collaborationEfficiency: 0
};

export function useOrganization() {
  // 获取组织统计
  const {
    data: stats,
    isLoading: statsLoading,
    error: statsError
  } = useQuery({
    queryKey: ['organization-stats'],
    queryFn: async () => {
      try {
        const response = await apiClient.get('/v2/organization/stats');
        return response.data?.data || response.data || DEFAULT_STATS;
      } catch (error: any) {
        console.error('[useOrganization] 获取统计失败:', error);
        if (error?.response?.status === 404) {
          return DEFAULT_STATS;
        }
        throw error;
      }
    },
    retry: 1,
    staleTime: 2 * 60 * 1000
  });

  // 获取项目团队
  const {
    data: teams,
    isLoading: teamsLoading,
    error: teamsError
  } = useQuery({
    queryKey: ['organization-teams'],
    queryFn: async () => {
      try {
        const response = await apiClient.get('/v2/organization/teams');
        return response.data?.teams || response.data?.data?.teams || [];
      } catch (error: any) {
        console.error('[useOrganization] 获取团队失败:', error);
        if (error?.response?.status === 404) {
          return [];
        }
        throw error;
      }
    },
    retry: 1,
    staleTime: 3 * 60 * 1000
  });

  // 获取协作活动
  const {
    data: activities,
    isLoading: activitiesLoading,
    error: activitiesError
  } = useQuery({
    queryKey: ['organization-activities'],
    queryFn: async () => {
      try {
        const response = await apiClient.get('/v2/organization/activities');
        return response.data?.activities || response.data?.data?.activities || [];
      } catch (error: any) {
        console.error('[useOrganization] 获取活动失败:', error);
        if (error?.response?.status === 404) {
          return [];
        }
        throw error;
      }
    },
    retry: 1,
    staleTime: 1 * 60 * 1000
  });

  return {
    stats: stats || DEFAULT_STATS,
    teams: teams || [],
    activities: activities || [],
    isLoading: statsLoading || teamsLoading || activitiesLoading,
    errors: {
      stats: statsError,
      teams: teamsError,
      activities: activitiesError
    }
  };
}
