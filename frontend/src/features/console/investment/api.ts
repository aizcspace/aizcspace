import type { InvestProject, InvestmentFilters, InvestmentStats, UserInvestment, ProjectDetails } from './types';

// 保持向后兼容的类型别名
export type { InvestProject };

import { apiClient } from '../../../services/api-simple';

// 获取投资项目列表（从Launchpad API获取）
export async function fetchProjects(filters: InvestmentFilters = {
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
}) {
  try {
    // 从Launchpad API获取项目列表
    const res = await apiClient.get<any>('/v2/admin/launchpad/projects', {
      params: {
        page: 1,
        limit: 100,
        ...(filters.search && { search: filters.search }),
        ...(filters.status !== 'all' && { status: filters.status }),
      },
    });

    const projects = res.data?.projects?.items || [];
    
    // 转换API数据为InvestProject格式
    let filtered = projects.map((p: any) => ({
      id: p.id || p.projectId,
      name: p.name || p.title || '-',
      symbol: p.symbol || p.tokenSymbol || '-',
      description: p.description || p.brief || '',
      logo: p.logo || p.image || '/logos/default.png',
      category: p.category || 'Other',
      status: p.status === 'live' ? 'in-progress' : 
              p.status === 'pending' ? 'upcoming' : 
              p.status === 'ended' ? 'ended' : 'in-progress',
      startDate: p.startDate || p.start_at || new Date().toISOString(),
      endDate: p.endDate || p.end_at || new Date().toISOString(),
      targetAmount: p.targetAmount || p.hardCap || p.cap || 0,
      raisedAmount: p.raisedAmount || p.raised || 0,
      minInvestment: p.minInvestment || p.minAmount || 0,
      maxInvestment: p.maxInvestment || p.maxAmount || 100000,
      price: p.price || p.tokenPrice || 0,
      totalSupply: p.totalSupply || p.total_supply || 0,
      kycRequired: p.kycRequired || p.kyc_required || false,
      chain: p.chain || p.network || 'Arbitrum',
      issuanceMethod: p.issuanceMethod || p.issuance_method || 'public',
      progress: p.progress || (p.raisedAmount && p.targetAmount ? Math.round((p.raisedAmount / p.targetAmount) * 100) : 0),
      investors: p.investors || p.participants || 0,
      rating: p.rating || 4.0,
      tags: p.tags || [],
      socialLinks: p.socialLinks || {},
      documents: p.documents || [],
      team: p.team || [],
      milestones: p.milestones || [],
      risks: p.risks || [],
      benefits: p.benefits || [],
      createdAt: p.createdAt || p.created_at || new Date().toISOString(),
      updatedAt: p.updatedAt || p.updated_at || new Date().toISOString(),
    }));
  
    // 搜索过滤
    if (filters.search) {
      const search = filters.search.toLowerCase();
      filtered = filtered.filter((project: any) => 
        project.name.toLowerCase().includes(search) || 
        project.symbol.toLowerCase().includes(search) ||
        project.description.toLowerCase().includes(search)
      );
    }
    
    // 状态过滤
    if (filters.status && filters.status !== 'all') {
      filtered = filtered.filter((project: any) => project.status === filters.status);
    }
    
    // 分类过滤
    if (filters.category && filters.category !== 'all') {
      filtered = filtered.filter((project: any) => project.category === filters.category);
    }
    
    // KYC过滤
    if (filters.kyc && filters.kyc !== 'all') {
      const kycRequired = filters.kyc === 'required';
      filtered = filtered.filter((project: any) => project.kycRequired === kycRequired);
    }
    
    // 链过滤
    if (filters.chain && filters.chain !== 'all') {
      filtered = filtered.filter((project: any) => project.chain === filters.chain);
    }
    
    // 发行方式过滤
    if (filters.issuanceMethod && filters.issuanceMethod !== 'all') {
      filtered = filtered.filter((project: any) => project.issuanceMethod === filters.issuanceMethod);
    }
    
    // 金额范围过滤
    if (filters.minAmount !== undefined) {
      filtered = filtered.filter((project: any) => project.minInvestment >= filters.minAmount!);
    }
    if (filters.maxAmount !== undefined) {
      filtered = filtered.filter((project: any) => project.maxInvestment <= filters.maxAmount!);
    }
    
    // 排序
    if (filters.sortBy) {
      switch (filters.sortBy) {
        case 'newest':
          filtered.sort((a: any, b: any) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime());
          break;
        case 'oldest':
          filtered.sort((a: any, b: any) => new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime());
          break;
        case 'popular':
          filtered.sort((a: any, b: any) => b.investors - a.investors);
          break;
        case 'progress':
          filtered.sort((a: any, b: any) => b.progress - a.progress);
          break;
        case 'rating':
          filtered.sort((a: any, b: any) => b.rating - a.rating);
          break;
      }
    }
    
    // 为每个项目添加组件期望的字段
    const itemsWithCompatibleFields = filtered.map((project: any) => ({
      ...project,
      // 添加组件期望的字段
      raised: project.raisedAmount,
      hardCap: project.targetAmount,
      saleType: project.issuanceMethod,
      chainId: project.chain,
      participants: project.investors,
      startAt: project.startDate,
      endAt: project.endDate,
      // 添加ProjectCard需要的字段
      brief: project.description,
      paymentToken: 'USDT', // 默认支付代币
      projectId: project.id,
    }));

    return {
      items: itemsWithCompatibleFields,
      total: filtered.length,
      stats: {
        all: filtered.length,
        live: filtered.filter((p: any) => p.status === 'in-progress').length,
        upcoming: filtered.filter((p: any) => p.status === 'upcoming').length,
        ended: filtered.filter((p: any) => p.status === 'ended').length,
      }
    };
  } catch (error) {
    console.error('Failed to fetch projects:', error);
    // 返回空数据而不是抛出错误
    return {
      items: [],
      total: 0,
      stats: {
        all: 0,
        live: 0,
        upcoming: 0,
        ended: 0,
      }
    };
  }
}

// 获取项目详情
export async function fetchProjectDetails(projectId: string): Promise<ProjectDetails | null> {
  try {
    // 从Launchpad API获取项目详情
    const res = await apiClient.get<any>(`/v2/admin/launchpad/projects/${projectId}`);
    const p = res.data?.project || res.data;
    
    if (!p) return null;
    
    // 转换API数据为ProjectDetails格式
    return {
      id: p.id || p.projectId,
      name: p.name || p.title || '-',
      symbol: p.symbol || p.tokenSymbol || '-',
      description: p.description || p.brief || '',
      detailedDescription: p.detailedDescription || p.fullDescription || `${p.description || ''} This is a detailed description of the project.`,
      logo: p.logo || p.image || '/logos/default.png',
      category: p.category || 'Other',
      status: p.status === 'live' ? 'in-progress' : 
              p.status === 'pending' ? 'upcoming' : 
              p.status === 'ended' ? 'ended' : 'in-progress',
      startDate: p.startDate || p.start_at || new Date().toISOString(),
      endDate: p.endDate || p.end_at || new Date().toISOString(),
      targetAmount: p.targetAmount || p.hardCap || p.cap || 0,
      raisedAmount: p.raisedAmount || p.raised || 0,
      minInvestment: p.minInvestment || p.minAmount || 0,
      maxInvestment: p.maxInvestment || p.maxAmount || 100000,
      price: p.price || p.tokenPrice || 0,
      totalSupply: p.totalSupply || p.total_supply || 0,
      kycRequired: p.kycRequired || p.kyc_required || false,
      chain: p.chain || p.network || 'Arbitrum',
      issuanceMethod: p.issuanceMethod || p.issuance_method || 'public',
      progress: p.progress || (p.raisedAmount && p.targetAmount ? Math.round((p.raisedAmount / p.targetAmount) * 100) : 0),
      investors: p.investors || p.participants || 0,
      rating: p.rating || 4.0,
      tags: p.tags || [],
      socialLinks: p.socialLinks || {},
      documents: p.documents || [],
      team: p.team || [],
      milestones: p.milestones || [],
      risks: p.risks || [],
      benefits: p.benefits || [],
      createdAt: p.createdAt || p.created_at || new Date().toISOString(),
      updatedAt: p.updatedAt || p.updated_at || new Date().toISOString(),
      technicalSpecs: p.technicalSpecs || {
        tokenStandard: 'ERC-20',
        contractAddress: p.contractAddress || p.contract_address || '',
        decimals: p.decimals || 18,
        totalSupply: p.totalSupply || p.total_supply || 0,
        circulatingSupply: p.circulatingSupply || p.circulating_supply || 0,
      },
      roadmap: p.roadmap || [],
      partnerships: p.partnerships || [],
      news: p.news || [],
    };
  } catch (error) {
    console.error('Failed to fetch project details:', error);
    return null;
  }
}

// 获取投资统计
export async function fetchInvestmentStats(): Promise<InvestmentStats> {
  try {
    // 从Launchpad API获取统计信息
    const res = await apiClient.get<any>('/v2/admin/launchpad/projects', {
      params: { page: 1, limit: 1000 },
    });

    const projects = res.data?.projects?.items || [];
    const totalRaised = projects.reduce((sum: number, p: any) => sum + (p.raisedAmount || p.raised || 0), 0);
    const totalInvestors = projects.reduce((sum: number, p: any) => sum + (p.investors || p.participants || 0), 0);
    const ratings = projects.filter((p: any) => p.rating).map((p: any) => p.rating);
    const averageRating = ratings.length > 0 ? ratings.reduce((sum: number, r: number) => sum + r, 0) / ratings.length : 4.0;
    
    // 按分类统计
    const categoryCounts: Record<string, number> = {};
    projects.forEach((p: any) => {
      const cat = p.category || 'Other';
      categoryCounts[cat] = (categoryCounts[cat] || 0) + 1;
    });
    const totalCategories = Object.values(categoryCounts).reduce((sum, count) => sum + count, 0);
    const topCategories = Object.entries(categoryCounts)
      .map(([name, count]) => ({
        name,
        count,
        percentage: totalCategories > 0 ? (count / totalCategories) * 100 : 0,
      }))
      .sort((a, b) => b.count - a.count)
      .slice(0, 5);
    
    return {
      totalProjects: projects.length,
      activeProjects: projects.filter((p: any) => p.status === 'live' || p.status === 'in-progress').length,
      totalRaised,
      totalInvestors,
      averageRating,
      successRate: 85.5, // 可以从后端获取
      topCategories,
      monthlyStats: [], // 可以从后端获取
    };
  } catch (error) {
    console.error('Failed to fetch investment stats:', error);
    return {
      totalProjects: 0,
      activeProjects: 0,
      totalRaised: 0,
      totalInvestors: 0,
      averageRating: 0,
      successRate: 0,
      topCategories: [],
      monthlyStats: [],
    };
  }
}

// 获取用户投资记录
export async function fetchUserInvestments(): Promise<UserInvestment[]> {
  try {
    // 从Launchpad API获取用户订单
    const res = await apiClient.get<any>('/v2/admin/launchpad/orders', {
      params: { page: 1, limit: 100 },
    });

    const orders = res.data?.orders?.items || [];
    
    // 转换订单数据为用户投资记录
    return orders.map((order: any) => ({
      id: order.id || order.orderId,
      projectId: order.projectId || order.project_id,
      project: null as any, // 需要单独获取项目详情
      amount: order.amount || order.investmentAmount || 0,
      tokens: order.tokens || order.tokenAmount || 0,
      status: order.status === 'confirmed' ? 'confirmed' : 
              order.status === 'pending' ? 'pending' : 
              order.status === 'failed' ? 'failed' : 'confirmed',
      investedAt: order.investedAt || order.created_at || new Date().toISOString(),
      confirmedAt: order.confirmedAt || order.confirmed_at,
      transactionHash: order.transactionHash || order.tx_hash || '',
      notes: order.notes || '',
    }));
  } catch (error) {
    console.error('Failed to fetch user investments:', error);
    return [];
  }
}


