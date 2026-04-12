// 管理员API服务
import { apiClient } from './api';

// ==================== 用户管理 ====================
export interface AdminUser {
  id: string;
  username?: string;
  email: string;
  firstName?: string;
  lastName?: string;
  enabled: boolean;
  emailVerified?: boolean;
  createdTimestamp?: number;
  roles?: string[];
  attributes?: Record<string, any>;
  projects?: number;
  lastActive?: string;
}

export interface AdminUserListParams {
  page?: number;
  limit?: number;
  search?: string;
  status?: 'all' | 'active' | 'inactive';
  role?: string;
}

export interface AdminUserListResponse {
  users: AdminUser[];
  total: number;
  page: number;
  limit: number;
}

export const adminApi = {
  // 用户管理
  users: {
    list: async (params?: AdminUserListParams) => {
      const { data } = await apiClient.get<AdminUserListResponse>('/v2/admin/users', params);
      return data;
    },
    getById: async (id: string) => {
      const { data } = await apiClient.get<AdminUser>(`/v2/admin/users/${id}`);
      return data;
    },
    update: async (id: string, updates: Partial<AdminUser>) => {
      const { data } = await apiClient.put<AdminUser>(`/v2/admin/users/${id}`, updates);
      return data;
    },
    setRoles: async (id: string, roles: string[]) => {
      const { data } = await apiClient.post(`/v2/admin/users/${id}/roles`, { roles });
      return data;
    },
    delete: async (id: string) => {
      const { data } = await apiClient.delete(`/v2/admin/users/${id}`);
      return data;
    },
    enable: async (id: string) => {
      const { data } = await apiClient.post(`/v2/admin/users/${id}/enable`);
      return data;
    },
    disable: async (id: string) => {
      const { data } = await apiClient.post(`/v2/admin/users/${id}/disable`);
      return data;
    },
    resetPassword: async (id: string) => {
      const { data } = await apiClient.post(`/v2/admin/users/${id}/reset-password`);
      return data;
    },
    getAllRoles: async () => {
      const { data } = await apiClient.get<string[]>(`/v2/admin/users/roles/all`);
      return data;
    },
  },

  // 监控管理
  monitoring: {
    getServices: async () => {
      const { data } = await apiClient.get('/v2/admin/monitoring/services');
      return data;
    },
    getServiceList: async () => {
      const { data } = await apiClient.get('/v2/admin/monitoring/services/list');
      return data;
    },
    getMetrics: async (params?: { query?: string; start?: string; end?: string; step?: string }) => {
      const { data } = await apiClient.get('/v2/admin/monitoring/metrics', params);
      return data;
    },
    getMetricsBatch: async (queries: string[]) => {
      const { data } = await apiClient.post('/v2/admin/monitoring/metrics/batch', { queries });
      return data;
    },
    getMetricsList: async () => {
      const { data } = await apiClient.get('/v2/admin/monitoring/metrics/list');
      return data;
    },
    getLogs: async (params?: { service?: string; level?: string; start?: string; end?: string; limit?: number }) => {
      const { data } = await apiClient.get('/v2/admin/monitoring/logs', params);
      return data;
    },
    getTraces: async (params?: { service?: string; operation?: string; start?: string; end?: string; limit?: number }) => {
      const { data } = await apiClient.get('/v2/admin/monitoring/traces', params);
      return data;
    },
    getAlerts: async (params?: { severity?: string; status?: string; start?: string; end?: string }) => {
      const { data } = await apiClient.get('/v2/admin/monitoring/alerts', params);
      return data;
    },
    getDependencies: async () => {
      const { data } = await apiClient.get('/v2/admin/monitoring/dependencies');
      return data;
    },
    getKPIs: async () => {
      const { data } = await apiClient.get('/v2/admin/monitoring/kpis');
      return data;
    },
  },

  // 审计管理
  audit: {
    getEvents: async (params?: { 
      user?: string; 
      entity?: string; 
      action?: string; 
      start?: string; 
      end?: string; 
      page?: number; 
      limit?: number 
    }) => {
      const { data } = await apiClient.get('/v2/admin/audit/events', params);
      return data;
    },
    getEntities: async (params?: { type?: string; start?: string; end?: string }) => {
      const { data } = await apiClient.get('/v2/admin/audit/entities', params);
      return data;
    },
    getUsers: async (params?: { start?: string; end?: string }) => {
      const { data } = await apiClient.get('/v2/admin/audit/users', params);
      return data;
    },
    getSessions: async (params?: { user?: string; start?: string; end?: string }) => {
      const { data } = await apiClient.get('/v2/admin/audit/sessions', params);
      return data;
    },
  },

  // 安全管理
  security: {
    getWafRules: async () => {
      const { data } = await apiClient.get('/v2/admin/security/waf-rules');
      return data;
    },
    createWafRule: async (rule: any) => {
      const { data } = await apiClient.post('/v2/admin/security/waf-rules', rule);
      return data;
    },
    updateWafRule: async (id: string, rule: any) => {
      const { data } = await apiClient.put(`/v2/admin/security/waf-rules/${id}`, rule);
      return data;
    },
    deleteWafRule: async (id: string) => {
      const { data } = await apiClient.delete(`/v2/admin/security/waf-rules/${id}`);
      return data;
    },
    getSecrets: async () => {
      const { data } = await apiClient.get('/v2/admin/security/secrets');
      return data;
    },
    createSecret: async (secret: any) => {
      const { data } = await apiClient.post('/v2/admin/security/secrets', secret);
      return data;
    },
    getSecret: async (id: string) => {
      const { data } = await apiClient.get(`/v2/admin/security/secrets/${id}`);
      return data;
    },
    updateSecret: async (id: string, secret: any) => {
      const { data } = await apiClient.put(`/v2/admin/security/secrets/${id}`, secret);
      return data;
    },
    deleteSecret: async (id: string) => {
      const { data } = await apiClient.delete(`/v2/admin/security/secrets/${id}`);
      return data;
    },
    rotateSecret: async (id: string) => {
      const { data } = await apiClient.post(`/v2/admin/security/secrets/${id}/rotate`);
      return data;
    },
    checkExpiredSecrets: async () => {
      const { data } = await apiClient.post('/v2/admin/security/secrets/check-expired');
      return data;
    },
    getKPIs: async () => {
      const { data } = await apiClient.get('/v2/admin/security/kpis');
      return data;
    },
    getRisks: async () => {
      const { data } = await apiClient.get('/v2/admin/security/risks');
      return data;
    },
    getRuleTypes: async () => {
      const { data } = await apiClient.get('/v2/admin/security/rule-types');
      return data;
    },
    getSecretTypes: async () => {
      const { data } = await apiClient.get('/v2/admin/security/secret-types');
      return data;
    },
  },

  // 计费管理
  billing: {
    getPricing: async () => {
      const { data } = await apiClient.get('/v2/admin/billing/pricing');
      return data;
    },
    createPricing: async (pricing: any) => {
      const { data } = await apiClient.post('/v2/admin/billing/pricing', pricing);
      return data;
    },
    updatePricing: async (id: string, pricing: any) => {
      const { data } = await apiClient.put(`/v2/admin/billing/pricing/${id}`, pricing);
      return data;
    },
    getPricingVersions: async (id: string) => {
      const { data } = await apiClient.get(`/v2/admin/billing/pricing/${id}/versions`);
      return data;
    },
    createPricingVersion: async (id: string, version: any) => {
      const { data } = await apiClient.post(`/v2/admin/billing/pricing/${id}/versions`, version);
      return data;
    },
    getTransactions: async (params?: { user?: string; start?: string; end?: string; page?: number; limit?: number }) => {
      const { data } = await apiClient.get('/v2/admin/billing/transactions', params);
      return data;
    },
    getWallets: async () => {
      const { data } = await apiClient.get('/v2/admin/billing/wallets');
      return data;
    },
    getWalletBalance: async (address: string) => {
      const { data } = await apiClient.get(`/v2/admin/billing/wallets/balance`, { address });
      return data;
    },
    getStatistics: async (params?: { start?: string; end?: string }) => {
      const { data } = await apiClient.get('/v2/admin/billing/statistics', params);
      return data;
    },
    getReports: async (params?: { start?: string; end?: string; format?: string }) => {
      const { data } = await apiClient.get('/v2/admin/billing/reports', params);
      return data;
    },
    getUsage: async (params?: { category?: string; start?: string; end?: string }) => {
      const { data } = await apiClient.get('/v2/admin/billing/usage', params);
      return data;
    },
    getKPIs: async () => {
      const { data } = await apiClient.get('/v2/admin/billing/kpis');
      return data;
    },
  },

  // 组织管理
  organizations: {
    list: async (params?: { status?: string; page?: number; limit?: number }) => {
      const { data } = await apiClient.get('/v2/admin/organizations', params);
      return data;
    },
    getById: async (id: string) => {
      const { data } = await apiClient.get(`/v2/admin/organizations/${id}`);
      return data;
    },
    updateStatus: async (id: string, status: string) => {
      const { data } = await apiClient.put(`/v2/admin/organizations/${id}/status`, { status });
      return data;
    },
  },

  // 仪表板
  dashboard: {
    getOverview: async () => {
      const { data } = await apiClient.get('/v2/admin/dashboard/overview');
      return data;
    },
    getRecentActivity: async () => {
      const { data } = await apiClient.get('/v2/admin/dashboard/recent-activity');
      return data;
    },
    getHealth: async () => {
      const { data } = await apiClient.get('/v2/admin/dashboard/health');
      return data;
    },
  },

  // 模型管理
  models: {
    getProviders: async () => {
      const { data } = await apiClient.get('/v2/admin/models/providers');
      return data;
    },
    getModels: async () => {
      const { data } = await apiClient.get('/v2/admin/models/models');
      return data;
    },
    getRoutes: async () => {
      const { data } = await apiClient.get('/v2/admin/models/routes');
      return data;
    },
    createRoute: async (route: any) => {
      const { data } = await apiClient.post('/v2/admin/models/routes', route);
      return data;
    },
    getKeys: async () => {
      const { data } = await apiClient.get('/v2/admin/models/keys');
      return data;
    },
    getLogs: async (params?: { model?: string; start?: string; end?: string; limit?: number }) => {
      const { data } = await apiClient.get('/v2/admin/models/logs', params);
      return data;
    },
    testCall: async (request: any) => {
      const { data } = await apiClient.post('/v2/admin/models/test', request);
      return data;
    },
  },

  // 工作流管理
  workflows: {
    getTemplates: async () => {
      const { data } = await apiClient.get('/v2/admin/workflows/templates');
      return data;
    },
    getVersions: async (params?: { template?: string }) => {
      const { data } = await apiClient.get('/v2/admin/workflows/versions', params);
      return data;
    },
    getReleases: async () => {
      const { data } = await apiClient.get('/v2/admin/workflows/releases');
      return data;
    },
    releaseWorkflow: async (release: any) => {
      const { data } = await apiClient.post('/v2/admin/workflows/releases', release);
      return data;
    },
    getRuns: async (params?: { workflow?: string; status?: string; page?: number; limit?: number }) => {
      const { data } = await apiClient.get('/v2/admin/workflows/runs', params);
      return data;
    },
    startRun: async (run: any) => {
      const { data } = await apiClient.post('/v2/admin/workflows/runs', run);
      return data;
    },
    cancelRun: async (id: string) => {
      const { data } = await apiClient.post(`/v2/admin/workflows/runs/${id}/cancel`);
      return data;
    },
    getRunLogs: async (id: string) => {
      const { data } = await apiClient.get(`/v2/admin/workflows/runs/${id}/logs`);
      return data;
    },
  },

  // 启动台管理
  launchpad: {
    getProjects: async () => {
      const { data } = await apiClient.get('/v2/admin/launchpad/projects');
      return data;
    },
    getOrders: async () => {
      const { data } = await apiClient.get('/v2/admin/launchpad/orders');
      return data;
    },
    approveProject: async (projectId: string) => {
      const { data } = await apiClient.post(`/v2/admin/launchpad/reviews/${projectId}/approve`);
      return data;
    },
    rejectProject: async (projectId: string, reason?: string) => {
      const { data } = await apiClient.post(`/v2/admin/launchpad/reviews/${projectId}/reject`, { reason });
      return data;
    },
    launchProject: async (projectId: string) => {
      const { data } = await apiClient.post(`/v2/admin/launchpad/projects/${projectId}/launch`);
      return data;
    },
  },

  // 项目管理（用于租户页面等）
  projects: {
    list: async (params?: { status?: 'pending' | 'approved' | 'rejected'; domain?: string; page?: number; limit?: number }) => {
      const { data } = await apiClient.get('/v2/admin/projects', params);
      return data;
    },
    listPending: async (params?: { tenantId?: string; domain?: string; page?: number; limit?: number }) => {
      const { data } = await apiClient.get('/v2/admin/projects/pending', params);
      return data;
    },
    approve: async (id: string) => {
      const { data } = await apiClient.post(`/v2/admin/projects/${id}/approve`);
      return data;
    },
    forceApprove: async (id: string) => {
      const { data } = await apiClient.post(`/v2/admin/projects/${id}/force-approve`);
      return data;
    },
    reject: async (id: string, reason?: string) => {
      const { data } = await apiClient.post(`/v2/admin/projects/${id}/reject`, { reason });
      return data;
    },
    debugMe: async () => {
      const { data } = await apiClient.get('/v2/admin/debug');
      return data;
    },
    getUserStaking: async (userId: string) => {
      const { data } = await apiClient.get(`/v2/admin/users/${encodeURIComponent(userId)}/staking`);
      return data;
    },
  },

  // AI代理管理
  aiAgents: {
    list: async () => {
      const { data } = await apiClient.get('/v2/admin/ai-agents');
      return data;
    },
    getById: async (id: string) => {
      const { data } = await apiClient.get(`/v2/admin/ai-agents/${id}`);
      return data;
    },
    updateStatus: async (id: string, status: string) => {
      const { data } = await apiClient.put(`/v2/admin/ai-agents/${id}/status`, { status });
      return data;
    },
    getStatistics: async () => {
      const { data } = await apiClient.get('/v2/admin/ai-agents/statistics');
      return data;
    },
  },

  // OpenHands管理
  openhands: {
    getSessions: async (params?: { search?: string }) => {
      const { data } = await apiClient.get('/v2/admin/openhands/sessions', params);
      return data;
    },
    getStatistics: async () => {
      const { data } = await apiClient.get('/v2/admin/openhands/statistics');
      return data;
    },
    getStats: async () => {
      const { data } = await apiClient.get('/v2/admin/openhands/statistics');
      return data;
    },
    forceStop: async (id: string) => {
      const { data } = await apiClient.post(`/v2/admin/openhands/sessions/${id}/force-stop`);
      return data;
    },
    stopSession: async (id: string) => {
      const { data } = await apiClient.post(`/v2/admin/openhands/sessions/${id}/force-stop`);
      return data;
    },
    getResources: async () => {
      const { data } = await apiClient.get('/v2/admin/openhands/resources');
      return data;
    },
  },

  // 社区管理
  community: {
    getPosts: async (params?: { status?: string; page?: number; limit?: number }) => {
      const { data } = await apiClient.get('/v2/admin/community/posts', params);
      return data;
    },
    reviewPost: async (id: string, action: 'approve' | 'reject', reason?: string) => {
      const { data } = await apiClient.post(`/v2/admin/community/posts/${id}/review`, { action, reason });
      return data;
    },
    getStatistics: async () => {
      const { data } = await apiClient.get('/v2/admin/community/statistics');
      return data;
    },
  },

  // 系统设置
  settings: {
    get: async () => {
      const { data } = await apiClient.get('/v2/admin/settings');
      return data;
    },
    update: async (settings: any) => {
      const { data } = await apiClient.put('/v2/admin/settings', settings);
      return data;
    },
    getInfo: async () => {
      const { data } = await apiClient.get('/v2/admin/settings/info');
      return data;
    },
    testConnections: async () => {
      const { data } = await apiClient.post('/v2/admin/settings/test-connections');
      return data;
    },
  },

  // 网关管理
  gateway: {
    getStatus: async () => {
      const { data } = await apiClient.get('/v2/admin/gateway/status');
      return data;
    },
    getConfig: async () => {
      const { data } = await apiClient.get('/v2/admin/gateway/config');
      return data;
    },
    testConnection: async (target: string) => {
      const { data } = await apiClient.post('/v2/admin/gateway/test', { target });
      return data;
    },
    getMetrics: async () => {
      const { data } = await apiClient.get('/v2/admin/gateway/metrics');
      return data;
    },
  },

  // 人才市场管理
  talent: {
    getCandidates: async (params?: { search?: string; status?: string }) => {
      const { data } = await apiClient.get('/v2/admin/talent/candidates', params);
      return data;
    },
    getJobs: async (params?: { search?: string; status?: string }) => {
      const { data } = await apiClient.get('/v2/admin/talent/jobs', params);
      return data;
    },
    getApplications: async (params?: { search?: string }) => {
      const { data } = await apiClient.get('/v2/admin/talent/applications', params);
      return data;
    },
  },

  // AIZC管理
  aizc: {
    getDatasets: async () => {
      const { data } = await apiClient.get('/v2/admin/aizc/datasets');
      return data;
    },
    createDataset: async (dataset: any) => {
      const { data } = await apiClient.post('/v2/admin/aizc/datasets', dataset);
      return data;
    },
    getIndexes: async () => {
      const { data } = await apiClient.get('/v2/admin/aizc/indexes');
      return data;
    },
    rebuildIndex: async (indexId: string) => {
      const { data } = await apiClient.post(`/v2/admin/aizc/indexes/rebuild`, { indexId });
      return data;
    },
    getJobs: async () => {
      const { data } = await apiClient.get('/v2/admin/aizc/jobs');
      return data;
    },
    startJob: async (job: any) => {
      const { data } = await apiClient.post('/v2/admin/aizc/jobs', job);
      return data;
    },
  },

  // 外部API管理
  externalApi: {
    getConnectors: async () => {
      const { data } = await apiClient.get('/v2/admin/external-api/connectors');
      return data;
    },
    createConnector: async (connector: any) => {
      const { data } = await apiClient.post('/v2/admin/external-api/connectors', connector);
      return data;
    },
    getSecrets: async () => {
      const { data } = await apiClient.get('/v2/admin/external-api/secrets');
      return data;
    },
    getRoutes: async () => {
      const { data } = await apiClient.get('/v2/admin/external-api/routes');
      return data;
    },
    getLogs: async (params?: { connector?: string; start?: string; end?: string; limit?: number }) => {
      const { data } = await apiClient.get('/v2/admin/external-api/logs', params);
      return data;
    },
    getHealth: async () => {
      const { data } = await apiClient.get('/v2/admin/external-api/health');
      return data;
    },
  },

  // MCP市场管理
  mcpMarket: {
    getServers: async (params?: { search?: string; status?: string }) => {
      const { data } = await apiClient.get('/v2/admin/mcp-market/servers', params);
      return data;
    },
    getReviewQueue: async () => {
      const { data } = await apiClient.get('/v2/admin/mcp-market/review-queue');
      return data;
    },
    reviewServer: async (id: string, action: 'approve' | 'reject', reason?: string) => {
      const { data } = await apiClient.post(`/v2/admin/mcp-market/servers/${id}/review`, { action, reason });
      return data;
    },
    publishServer: async (server: any) => {
      const { data } = await apiClient.post('/v2/admin/mcp-market/servers/publish', server);
      return data;
    },
    publishMcp: async (mcpData: any) => {
      const { data } = await apiClient.post('/v2/admin/mcp-market/servers/publish', mcpData);
      return data;
    },
    createServer: async (server: any) => {
      const { data } = await apiClient.post('/v2/admin/mcp-market/servers', server);
      return data;
    },
    getStatistics: async () => {
      const { data } = await apiClient.get('/v2/admin/mcp-market/statistics');
      return data;
    },
    getKPIs: async () => {
      const { data } = await apiClient.get('/v2/admin/mcp-market/kpis');
      return data;
    },
  },

  // 数据导出
  export: {
    exportAudit: async (params: { format: 'csv' | 'json'; start?: string; end?: string }) => {
      const { data } = await apiClient.post('/v2/admin/export/audit', params);
      return data;
    },
    exportUsers: async (params: { format: 'csv' | 'json' }) => {
      const { data } = await apiClient.post('/v2/admin/export/users', params);
      return data;
    },
    exportBilling: async (params: { format: 'csv' | 'json'; start?: string; end?: string }) => {
      const { data } = await apiClient.post('/v2/admin/export/billing', params);
      return data;
    },
  },

  // 批量操作
  batch: {
    updateUserStatus: async (userIds: string[], status: string) => {
      const { data } = await apiClient.post('/v2/admin/batch/users/update-status', { userIds, status });
      return data;
    },
    setUserRoles: async (userIds: string[], roles: string[]) => {
      const { data } = await apiClient.post('/v2/admin/batch/users/set-roles', { userIds, roles });
      return data;
    },
    updateProjectStatus: async (projectIds: string[], status: string) => {
      const { data } = await apiClient.post('/v2/admin/batch/projects/update-status', { projectIds, status });
      return data;
    },
    deleteResources: async (resources: Array<{ type: string; id: string }>) => {
      const { data } = await apiClient.post('/v2/admin/batch/delete', { resources });
      return data;
    },
  },

  // 系统工具
  utils: {
    generateToken: async (params: { type: string; expiresIn?: number }) => {
      const { data } = await apiClient.post('/v2/admin/utils/generate-token', params);
      return data;
    },
    validate: async (data: any) => {
      const { data: result } = await apiClient.post('/v2/admin/utils/validate', data);
      return result;
    },
    hash: async (text: string, algorithm?: string) => {
      const { data } = await apiClient.post('/v2/admin/utils/hash', { text, algorithm });
      return data;
    },
    formatJson: async (json: any) => {
      const { data } = await apiClient.post('/v2/admin/utils/format-json', { json });
      return data;
    },
    getTime: async () => {
      const { data } = await apiClient.get('/v2/admin/utils/time');
      return data;
    },
  },

  // 全局搜索
  search: {
    search: async (query: string, types?: string[]) => {
      const { data } = await apiClient.post('/v2/admin/search', { query, types });
      return data;
    },
  },

  // 通知管理
  notifications: {
    list: async (params?: { unreadOnly?: boolean; page?: number; limit?: number }) => {
      const { data } = await apiClient.get('/v2/admin/notifications', params);
      return data;
    },
    create: async (notification: any) => {
      const { data } = await apiClient.post('/v2/admin/notifications', notification);
      return data;
    },
    markRead: async (id: string) => {
      const { data } = await apiClient.post(`/v2/admin/notifications/${id}/read`);
      return data;
    },
    markReadBatch: async (ids: string[]) => {
      const { data } = await apiClient.post('/v2/admin/notifications/mark-read', { ids });
      return data;
    },
    delete: async (id: string) => {
      const { data } = await apiClient.delete(`/v2/admin/notifications/${id}`);
      return data;
    },
  },

  // 数据备份
  backup: {
    create: async (params?: { description?: string }) => {
      const { data } = await apiClient.post('/v2/admin/backup/create', params);
      return data;
    },
    list: async () => {
      const { data } = await apiClient.get('/v2/admin/backup');
      return data;
    },
    download: async (id: string) => {
      const { data } = await apiClient.get(`/v2/admin/backup/${id}/download`);
      return data;
    },
    restore: async (id: string) => {
      const { data } = await apiClient.post(`/v2/admin/backup/${id}/restore`);
      return data;
    },
    delete: async (id: string) => {
      const { data } = await apiClient.delete(`/v2/admin/backup/${id}`);
      return data;
    },
  },

  // 缓存管理
  cache: {
    getStats: async () => {
      const { data } = await apiClient.get('/v2/admin/cache/stats');
      return data;
    },
    clear: async (pattern?: string) => {
      const { data } = await apiClient.post('/v2/admin/cache/clear', { pattern });
      return data;
    },
  },

  // AI Gateway 管理 (匹配后端 /api/v1/admin/ai-gateway/*)
  aiGateway: {
    // Dashboard
    getDashboard: async () => {
      const { data } = await apiClient.get('/v1/admin/ai-gateway/dashboard');
      return data;
    },

    // Statistics
    getStats: async (period?: string) => {
      const { data } = await apiClient.get('/v1/admin/ai-gateway/stats', { period });
      return data;
    },
    getModelUsage: async (start?: string, end?: string) => {
      const { data } = await apiClient.get('/v1/admin/ai-gateway/model-usage', { start, end });
      return data;
    },
    getTopUsers: async (limit?: number) => {
      const { data } = await apiClient.get('/v1/admin/ai-gateway/top-users', { limit });
      return data;
    },

    // API Keys
    listAPIKeys: async (params?: { user_id?: string; status?: string; page?: number; limit?: number }) => {
      const { data } = await apiClient.get('/v1/admin/ai-gateway/api-keys', params);
      return data;
    },
    getAPIKey: async (id: string) => {
      const { data } = await apiClient.get(`/v1/admin/ai-gateway/api-keys/${id}`);
      return data;
    },
    updateAPIKey: async (id: string, updates: any) => {
      const { data } = await apiClient.put(`/v1/admin/ai-gateway/api-keys/${id}`, updates);
      return data;
    },
    revokeAPIKey: async (id: string) => {
      const { data } = await apiClient.post(`/v1/admin/ai-gateway/api-keys/${id}/revoke`);
      return data;
    },
    activateAPIKey: async (id: string) => {
      const { data } = await apiClient.post(`/v1/admin/ai-gateway/api-keys/${id}/activate`);
      return data;
    },

    // Logs
    listLogs: async (params?: { api_key_id?: string; model?: string; status?: string; start?: string; end?: string; page?: number; limit?: number }) => {
      const { data } = await apiClient.get('/v1/admin/ai-gateway/logs', params);
      return data;
    },
    getLog: async (id: string) => {
      const { data } = await apiClient.get(`/v1/admin/ai-gateway/logs/${id}`);
      return data;
    },

    // Providers
    listProviders: async () => {
      const { data } = await apiClient.get('/v1/admin/ai-gateway/providers');
      return data;
    },
    getProvider: async (id: string) => {
      const { data } = await apiClient.get(`/v1/admin/ai-gateway/providers/${id}`);
      return data;
    },
    enableProvider: async (id: string) => {
      const { data } = await apiClient.post(`/v1/admin/ai-gateway/providers/${id}/enable`);
      return data;
    },
    disableProvider: async (id: string) => {
      const { data } = await apiClient.post(`/v1/admin/ai-gateway/providers/${id}/disable`);
      return data;
    },
  },
};

