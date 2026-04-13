import { apiClient } from '@/services/api-simple';

export interface OverviewData {
  clusters: {
    total: number;
    running: number;
    stopped: number;
    error: number;
  };
  applications: {
    total: number;
    running: number;
    deploying: number;
    failed: number;
  };
  resources: {
    cpuUsage: number;
    memoryUsage: number;
    storageUsage: number;
  };
  costs: {
    daily: number;
    monthly: number;
    trend: 'up' | 'down' | 'stable';
  };
}

export interface Cluster {
  id: string;
  name: string;
  status: string;
  nodes: number;
  version: string;
  cpuUsage: number;
  memoryUsage: number;
  storageUsage: number;
  cost: number;
  health: number;
  lastUpdate: string;
}

export interface ClusterListResponse {
  items: Cluster[];
  pagination: {
    page: number;
    perPage: number;
    total: number;
    totalPages: number;
  };
}

export interface CreateClusterRequest {
  name: string;
  masterVMs: Array<{
    name: string;
    cpu: number;
    memory: number;
    disk: number;
    image: string;
    network: string;
    tokenCost?: number;
  }>;
  workerVMs: Array<{
    name: string;
    cpu: number;
    memory: number;
    disk: number;
    image: string;
    network: string;
    tokenCost?: number;
  }>;
  storage?: Array<{
    name: string;
    size: number;
    type: 'ssd' | 'hdd';
    tokenCost?: number;
  }>;
  networking?: {
    name: string;
    cni: string;
    serviceCIDR: string;
    podCIDR: string;
    tokenCost?: number;
  };
  addons?: string[];
  tokenCost?: number;
}

export interface Application {
  id: string;
  name: string;
  status: string;
  cpu: number;
  memory: number;
  disk: number;
  image: string;
  network: string;
  tokenCost: number;
  createdAt: string;
  lastModified: string;
}

export interface ApplicationListResponse {
  items: Application[];
  pagination: {
    page: number;
    perPage: number;
    total: number;
    totalPages: number;
  };
}

export interface CreateApplicationRequest {
  name: string;
  cpu: number;
  memory: number;
  disk: number;
  image: string;
  network?: string;
  tokenCost?: number;
}

export interface ResourceUsage {
  cpu: {
    total: number;
    used: number;
    usage: number;
  };
  memory: {
    total: number;
    used: number;
    usage: number;
  };
  storage: {
    total: number;
    used: number;
    usage: number;
  };
}

export interface CostTrend {
  date: string;
  cost: number;
}

export interface CostResponse {
  trends: CostTrend[];
  total: number;
  period: string;
}

// 获取部署概览
export async function getDeployOverview(): Promise<OverviewData> {
  const data = await apiClient.get<OverviewData>('/v2/deploy/overview');
  return data;
}

// 获取集群列表
export async function getClusters(params?: {
  page?: number;
  per_page?: number;
}): Promise<ClusterListResponse> {
  const data = await apiClient.get<ClusterListResponse>('/v2/deploy/clusters', params);
  return data;
}

// 创建集群
export async function createCluster(cluster: CreateClusterRequest): Promise<Cluster> {
  const data = await apiClient.post<Cluster>('/v2/deploy/clusters', cluster);
  return data;
}

// 更新集群
export async function updateCluster(id: string, updates: Partial<CreateClusterRequest>): Promise<Cluster> {
  const data = await apiClient.put<Cluster>(`/v2/deploy/clusters/${id}`, updates);
  return data;
}

// 删除集群
export async function deleteCluster(id: string): Promise<void> {
  await apiClient.delete(`/v2/deploy/clusters/${id}`);
}

// 获取应用列表
export async function getApplications(params?: {
  page?: number;
  per_page?: number;
}): Promise<ApplicationListResponse> {
  const data = await apiClient.get<ApplicationListResponse>('/v2/deploy/applications', params);
  return data;
}

// 部署应用
export async function deployApplication(app: CreateApplicationRequest): Promise<Application> {
  const data = await apiClient.post<Application>('/v2/deploy/applications', app);
  return data;
}

// 获取资源使用情况
export async function getResourceUsage(): Promise<ResourceUsage> {
  const data = await apiClient.get<ResourceUsage>('/v2/deploy/resources');
  return data;
}

// 获取成本统计
export async function getCostTrends(params?: {
  period?: string;
  from?: string;
  to?: string;
}): Promise<CostResponse> {
  const data = await apiClient.get<CostResponse>('/v2/deploy/costs', params);
  return data;
}

