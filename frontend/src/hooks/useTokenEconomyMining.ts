import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';

// 默认数据
const DEFAULT_USER_STATS = {
  totalEarned: 0,
  totalStaked: 0,
  activeRewards: 0,
  completedTasks: 0,
  currentRank: 0,
  totalUsers: 0,
  dailyEarnings: 0,
  weeklyEarnings: 0,
  monthlyEarnings: 0,
  earningsByMechanism: {}
};

export function useTokenEconomyMining() {
  // 获取奖励机制
  const {
    data: mechanisms,
    isLoading: mechanismsLoading,
    error: mechanismsError
  } = useQuery({
    queryKey: ['token-economy-mining-mechanisms'],
    queryFn: async () => {
      try {
        const response = await apiClient.get('/v2/token-economy-mining/mechanisms');
        return response.data?.mechanisms || response.data?.data?.mechanisms || [];
      } catch (error: any) {
        console.error('[useTokenEconomyMining] 获取奖励机制失败:', error);
        // 如果API未实现,返回空数组而不是抛出错误
        if (error?.response?.status === 404) {
          return [];
        }
        throw error;
      }
    },
    retry: 1,
    staleTime: 5 * 60 * 1000 // 5分钟
  });

  // 获取用户统计
  const {
    data: userStats,
    isLoading: statsLoading,
    error: statsError
  } = useQuery({
    queryKey: ['token-economy-mining-user-stats'],
    queryFn: async () => {
      try {
        const response = await apiClient.get('/v2/token-economy-mining/user/stats');
        return response.data?.data || response.data || DEFAULT_USER_STATS;
      } catch (error: any) {
        console.error('[useTokenEconomyMining] 获取用户统计失败:', error);
        if (error?.response?.status === 404) {
          return DEFAULT_USER_STATS;
        }
        throw error;
      }
    },
    retry: 1,
    staleTime: 1 * 60 * 1000 // 1分钟
  });

  // 获取任务列表
  const {
    data: tasks,
    isLoading: tasksLoading,
    error: tasksError
  } = useQuery({
    queryKey: ['token-economy-mining-tasks'],
    queryFn: async () => {
      try {
        const response = await apiClient.get('/v2/token-economy-mining/tasks');
        return response.data?.tasks || response.data?.data?.tasks || [];
      } catch (error: any) {
        console.error('[useTokenEconomyMining] 获取任务列表失败:', error);
        if (error?.response?.status === 404) {
          return [];
        }
        throw error;
      }
    },
    retry: 1,
    staleTime: 2 * 60 * 1000 // 2分钟
  });

  // 获取排行榜
  const {
    data: leaderboardData,
    isLoading: leaderboardLoading,
    error: leaderboardError
  } = useQuery<{ leaderboard: any[]; currentUser: any }>({
    queryKey: ['token-economy-mining-leaderboard'],
    queryFn: async () => {
      try {
        const response = await apiClient.get('/v2/token-economy-mining/leaderboard');
        return response.data?.data || response.data || { leaderboard: [], currentUser: null };
      } catch (error: any) {
        console.error('[useTokenEconomyMining] 获取排行榜失败:', error);
        if (error?.response?.status === 404) {
          return { leaderboard: [], currentUser: null };
        }
        throw error;
      }
    },
    retry: 1,
    staleTime: 3 * 60 * 1000 // 3分钟
  });

  return {
    mechanisms: mechanisms || [],
    userStats: userStats || DEFAULT_USER_STATS,
    tasks: tasks || [],
    leaderboard: leaderboardData?.leaderboard || [],
    currentUser: leaderboardData?.currentUser,
    isLoading: mechanismsLoading || statsLoading || tasksLoading || leaderboardLoading,
    errors: {
      mechanisms: mechanismsError,
      stats: statsError,
      tasks: tasksError,
      leaderboard: leaderboardError
    }
  };
}
