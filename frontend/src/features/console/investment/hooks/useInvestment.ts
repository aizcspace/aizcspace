import { useState, useEffect, useCallback } from 'react';
import { fetchProjects, fetchProjectDetails, fetchInvestmentStats, fetchUserInvestments } from '../api';
import type { InvestProject, InvestmentFilters, InvestmentStats, UserInvestment, ProjectDetails } from '../types';

export function useInvestment() {
  const [projects, setProjects] = useState<InvestProject[]>([]);
  const [userInvestments, setUserInvestments] = useState<UserInvestment[]>([]);
  const [stats, setStats] = useState<InvestmentStats | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [filters, setFilters] = useState<InvestmentFilters>({
    search: '',
    status: 'all',
    category: 'all',
    kyc: 'all',
    chain: 'all',
    issuanceMethod: 'all',
    minAmount: 0,
    maxAmount: 100000,
    sortBy: 'newest',
    viewMode: 'cards'
  });

  // 加载项目列表
  const loadProjects = useCallback(async (newFilters?: Partial<InvestmentFilters>) => {
    try {
      setLoading(true);
      setError(null);
      
      const currentFilters = { ...filters, ...newFilters };
      const result = await fetchProjects(currentFilters);
      
      setProjects(result.items);
      setFilters(currentFilters);
    } catch (err) {
      setError('Failed to load projects');
      console.error('Error loading projects:', err);
    } finally {
      setLoading(false);
    }
  }, [filters]);

  // 加载项目详情
  const loadProjectDetails = useCallback(async (projectId: string): Promise<ProjectDetails | null> => {
    try {
      setLoading(true);
      setError(null);
      
      const details = await fetchProjectDetails(projectId);
      return details;
    } catch (err) {
      setError('Failed to load project details');
      console.error('Error loading project details:', err);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  // 加载投资统计
  const loadStats = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      
      const statsData = await fetchInvestmentStats();
      setStats(statsData);
    } catch (err) {
      setError('Failed to load investment stats');
      console.error('Error loading investment stats:', err);
    } finally {
      setLoading(false);
    }
  }, []);

  // 加载用户投资记录
  const loadUserInvestments = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      
      const investments = await fetchUserInvestments();
      setUserInvestments(investments);
    } catch (err) {
      setError('Failed to load user investments');
      console.error('Error loading user investments:', err);
    } finally {
      setLoading(false);
    }
  }, []);

  // 更新筛选条件
  const updateFilters = useCallback((newFilters: Partial<InvestmentFilters>) => {
    setFilters(prev => ({ ...prev, ...newFilters }));
  }, []);

  // 重置筛选条件
  const resetFilters = useCallback(() => {
    const defaultFilters: InvestmentFilters = {
      search: '',
      status: 'all',
      category: 'all',
      kyc: 'all',
      chain: 'all',
      issuanceMethod: 'all',
      minAmount: 0,
      maxAmount: 100000,
      sortBy: 'newest',
      viewMode: 'cards'
    };
    setFilters(defaultFilters);
  }, []);

  // 搜索项目
  const searchProjects = useCallback((query: string) => {
    updateFilters({ search: query });
  }, [updateFilters]);

  // 按状态筛选
  const filterByStatus = useCallback((status: string) => {
    updateFilters({ status });
  }, [updateFilters]);

  // 按分类筛选
  const filterByCategory = useCallback((category: string) => {
    updateFilters({ category });
  }, [updateFilters]);

  // 排序项目
  const sortProjects = useCallback((sortBy: InvestmentFilters['sortBy']) => {
    updateFilters({ sortBy });
  }, [updateFilters]);

  // 切换视图模式
  const toggleViewMode = useCallback(() => {
    updateFilters({ 
      viewMode: filters.viewMode === 'cards' ? 'table' : 'cards' 
    });
  }, [filters.viewMode, updateFilters]);

  // 初始化加载
  useEffect(() => {
    const loadInitialData = async () => {
      await Promise.all([
        loadProjects(),
        loadStats(),
        loadUserInvestments()
      ]);
    };
    
    loadInitialData();
  }, []);

  // 当筛选条件变化时重新加载项目
  useEffect(() => {
    if (filters.search !== '' || filters.status !== 'all' || filters.category !== 'all') {
      loadProjects();
    }
  }, [filters.search, filters.status, filters.category, loadProjects]);

  return {
    // 数据
    projects,
    userInvestments,
    stats,
    filters,
    
    // 状态
    loading,
    error,
    
    // 方法
    loadProjects,
    loadProjectDetails,
    loadStats,
    loadUserInvestments,
    updateFilters,
    resetFilters,
    searchProjects,
    filterByStatus,
    filterByCategory,
    sortProjects,
    toggleViewMode,
  };
}



