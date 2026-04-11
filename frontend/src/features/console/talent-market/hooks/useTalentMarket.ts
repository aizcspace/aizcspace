import { useState, useEffect, useCallback } from 'react';
import * as talentMarketApi from '../api/talentMarketApi';
import type { Job, Talent, JobFilters, TalentFilters, JobApplication, TalentContact } from '../types';

export function useTalentMarket() {
  const [jobs, setJobs] = useState<Job[]>([]);
  const [talents, setTalents] = useState<Talent[]>([]);
  const [stats, setStats] = useState<talentMarketApi.TalentMarketStats | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 筛选状态
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [selectedType, setSelectedType] = useState('all');
  const [selectedLocation, setSelectedLocation] = useState('all');
  const [salaryRange, setSalaryRange] = useState('all');
  const [experience, setExperience] = useState('all');
  const [selectedSkills, setSelectedSkills] = useState<string[]>([]);

  // 加载统计数据
  const loadStats = useCallback(async () => {
    try {
      const data = await talentMarketApi.getMarketStats();
      setStats(data);
    } catch (err) {
      console.error('加载统计数据失败:', err);
    }
  }, []);

  // 加载职位列表
  const loadJobs = useCallback(async (filters?: JobFilters) => {
    setLoading(true);
    setError(null);
    try {
      const jobFilters: JobFilters = {
        search: searchQuery,
        category: selectedCategory,
        type: selectedType,
        location: selectedLocation,
        salaryRange,
        experience,
        skills: selectedSkills,
        ...filters
      };
      const data = await talentMarketApi.getJobs(jobFilters);
      setJobs(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载职位失败');
    } finally {
      setLoading(false);
    }
  }, [searchQuery, selectedCategory, selectedType, selectedLocation, salaryRange, experience, selectedSkills]);

  // 加载人才列表
  const loadTalents = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const talentFilters: TalentFilters = {
        search: searchQuery,
        skills: selectedSkills,
        location: selectedLocation,
        experience,
        hourlyRate: salaryRange,
        availability: 'all'
      };
      const data = await talentMarketApi.getTalents(talentFilters);
      setTalents(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载人才失败');
    } finally {
      setLoading(false);
    }
  }, [searchQuery, selectedSkills, selectedLocation, experience, salaryRange]);

  // 申请职位
  const applyToJob = useCallback(async (jobId: string, applicationData?: Partial<JobApplication>) => {
    try {
      const application = await talentMarketApi.applyToJob(jobId, applicationData || {});
      setJobs(prevJobs =>
        prevJobs.map(job =>
          job.id === jobId
            ? { ...job, applicants: job.applicants + 1 }
            : job
        )
      );
      return application;
    } catch (err) {
      setError(err instanceof Error ? err.message : '申请职位失败');
      throw err;
    }
  }, []);

  // 联系人才
  const contactTalent = useCallback(async (talentId: string, message: string) => {
    try {
      const contact = await talentMarketApi.contactTalent(talentId, message);
      return contact;
    } catch (err) {
      setError(err instanceof Error ? err.message : '联系人才失败');
      throw err;
    }
  }, []);

  // 收藏职位
  const saveJob = useCallback(async (jobId: string) => {
    try {
      await talentMarketApi.saveJob(jobId);
    } catch (err) {
      setError(err instanceof Error ? err.message : '收藏职位失败');
      throw err;
    }
  }, []);

  // 取消收藏职位
  const unsaveJob = useCallback(async (jobId: string) => {
    try {
      await talentMarketApi.unsaveJob(jobId);
    } catch (err) {
      setError(err instanceof Error ? err.message : '取消收藏失败');
      throw err;
    }
  }, []);

  // 获取我的申请
  const getMyApplications = useCallback(async (): Promise<JobApplication[]> => {
    try {
      return await talentMarketApi.getMyApplications();
    } catch (err) {
      setError(err instanceof Error ? err.message : '获取申请记录失败');
      return [];
    }
  }, []);

  // 获取我的联系记录
  const getMyContacts = useCallback(async (): Promise<TalentContact[]> => {
    try {
      return await talentMarketApi.getMyContacts();
    } catch (err) {
      setError(err instanceof Error ? err.message : '获取联系记录失败');
      return [];
    }
  }, []);

  // 获取收藏的职位
  const getSavedJobs = useCallback(async (): Promise<Job[]> => {
    try {
      return await talentMarketApi.getSavedJobs();
    } catch (err) {
      setError(err instanceof Error ? err.message : '获取收藏职位失败');
      return [];
    }
  }, []);

  // 创建职位
  const createJob = useCallback(async (jobData: Partial<Job>) => {
    try {
      await talentMarketApi.createJob(jobData);
      await loadJobs();
    } catch (err) {
      setError(err instanceof Error ? err.message : '创建职位失败');
      throw err;
    }
  }, [loadJobs]);

  // 更新职位
  const updateJob = useCallback(async (jobId: string, jobData: Partial<Job>) => {
    try {
      const updatedJob = await talentMarketApi.updateJob(jobId, jobData);
      setJobs(prevJobs =>
        prevJobs.map(job => job.id === jobId ? updatedJob : job)
      );
      return updatedJob;
    } catch (err) {
      setError(err instanceof Error ? err.message : '更新职位失败');
      throw err;
    }
  }, []);

  // 删除职位
  const deleteJob = useCallback(async (jobId: string) => {
    try {
      await talentMarketApi.deleteJob(jobId);
      setJobs(prevJobs => prevJobs.filter(job => job.id !== jobId));
    } catch (err) {
      setError(err instanceof Error ? err.message : '删除职位失败');
      throw err;
    }
  }, []);

  // 更新人才档案
  const updateTalentProfile = useCallback(async (talentId: string, profileData: Partial<Talent>) => {
    try {
      const updatedTalent = await talentMarketApi.updateTalentProfile(talentId, profileData);
      setTalents(prevTalents =>
        prevTalents.map(talent => talent.id === talentId ? updatedTalent : talent)
      );
      return updatedTalent;
    } catch (err) {
      setError(err instanceof Error ? err.message : '更新档案失败');
      throw err;
    }
  }, []);

  // 清除筛选条件
  const clearFilters = useCallback(() => {
    setSearchQuery('');
    setSelectedCategory('all');
    setSelectedType('all');
    setSelectedLocation('all');
    setSalaryRange('all');
    setExperience('all');
    setSelectedSkills([]);
  }, []);

  // 初始化加载
  useEffect(() => {
    loadStats();
    loadJobs();
    loadTalents();
  }, []);

  return {
    // 数据
    jobs,
    talents,
    stats,
    loading,
    error,

    // 筛选状态
    searchQuery,
    setSearchQuery,
    selectedCategory,
    setSelectedCategory,
    selectedType,
    setSelectedType,
    selectedLocation,
    setSelectedLocation,
    salaryRange,
    setSalaryRange,
    experience,
    setExperience,
    selectedSkills,
    setSelectedSkills,

    // 操作方法
    loadStats,
    loadJobs,
    loadTalents,
    applyToJob,
    contactTalent,
    saveJob,
    unsaveJob,
    getMyApplications,
    getMyContacts,
    getSavedJobs,
    createJob,
    updateJob,
    deleteJob,
    updateTalentProfile,
    clearFilters
  };
}
