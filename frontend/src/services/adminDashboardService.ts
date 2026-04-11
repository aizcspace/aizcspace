/**
 * 管理员仪表板服务
 * 已合并到 adminApi，此处保留为兼容层
 */

import { adminApi } from './adminApi';

export const adminDashboardService = {
  getOverview: async () => adminApi.dashboard.getOverview(),
  getRecentActivity: async (params?: any) => adminApi.dashboard.getRecentActivity(),
  getSystemHealth: async () => adminApi.dashboard.getHealth(),
  // 以下接口后端尚未实现，调用时会收到 501/404
  getKPIs: async () => adminApi.dashboard.getOverview(), // fallback
  getTrends: async (params: any) => adminApi.monitoring.getMetrics(params),
  getUserGrowth: async (params?: any) => adminApi.users.list(params),
  getRevenueData: async (params?: any) => adminApi.billing.getStatistics(params),
  getAlerts: async (params?: any) => adminApi.monitoring.getAlerts(params),
  getServiceDependencies: async () => adminApi.monitoring.getDependencies(),
  getPerformanceMetrics: async () => adminApi.monitoring.getMetrics({}),
  getSecuritySummary: async () => adminApi.security.getKPIs(),
};
