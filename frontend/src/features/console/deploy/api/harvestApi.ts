import { apiClient } from '@/services/api-simple';

// ==================== Harvest 系统对接接口 ====================

// 虚拟机状态类型
export type VMStatus = 'Running' | 'Stopped' | 'Paused' | 'Unknown' | 'Provisioning' | 'Starting' | 'Stopping';

// 虚拟机规格
export interface VMResource {
  cpu: number;
  memory: string;
  storage: string;
}

// Harvest 虚拟机
export interface HarvestVM {
  id: string;
  name: string;
  namespace: string;
  status: VMStatus;
  created: string;
  nodeName: string;
  ipAddress: string;
  resources: VMResource;
  image: string;
  // 扩展信息
  running?: boolean;
  paused?: boolean;
  ready: boolean;
  conditions?: VMCondition[];
}

// 虚拟机条件
export interface VMCondition {
  type: string;
  status: string;
  lastTransitionTime: string;
  reason?: string;
  message?: string;
}

// Harvest 卷 (Volume/PVC)
export interface HarvestVolume {
  id: string;
  name: string;
  namespace: string;
  status: string;
  storageClass: string;
  size: string;
  used?: string;
  available?: string;
  created: string;
  phase: 'Pending' | 'Bound' | 'Lost';
  accessModes: string[];
}

// Harvest 节点
export interface HarvestNode {
  id: string;
  name: string;
  status: 'Ready' | 'NotReady' | 'Unknown';
  role: string;
  cpu: {
    capacity: number;
    allocatable: number;
    usage?: number;
  };
  memory: {
    capacity: string;
    allocatable: string;
    usage?: string;
  };
  storage: {
    capacity: string;
    allocatable: string;
    usage?: string;
  };
  conditions: NodeCondition[];
  annotations: Record<string, string>;
}

export interface NodeCondition {
  type: string;
  status: string;
  lastHeartbeatTime: string;
  lastTransitionTime: string;
  reason?: string;
  message?: string;
}

// Harvest 镜像
export interface HarvestImage {
  id: string;
  name: string;
  namespace: string;
  displayName: string;
  description?: string;
  size: number;
  status: 'Initializing' | 'Pending' | 'Failed' | 'Active' | 'Unknown';
  url?: string;
  created: string;
}

// Harvest 网络
export interface HarvestNetwork {
  id: string;
  name: string;
  namespace: string;
  type: string;
  config: string;
  status: string;
}

// 部署概览统计
export interface DeployOverviewData {
  vms: {
    total: number;
    running: number;
    stopped: number;
    error: number;
    provisioning: number;
  };
  volumes: {
    total: number;
    bound: number;
    pending: number;
    lost: number;
    totalSize: string;
    usedSize: string;
  };
  nodes: {
    total: number;
    ready: number;
    notReady: number;
    cpuUsage: number;
    memoryUsage: number;
    storageUsage: number;
  };
  images: {
    total: number;
    active: number;
    pending: number;
  };
  costs: {
    daily: number;
    monthly: number;
    trend: 'up' | 'down' | 'stable';
  };
}

// 部署日志
export interface DeploymentLog {
  id: string;
  timestamp: string;
  level: 'info' | 'warning' | 'error';
  message: string;
  resourceType: 'vm' | 'volume' | 'node' | 'image';
  resourceId: string;
  namespace: string;
}

// 创建虚拟机请求
export interface CreateVMRequest {
  name: string;
  namespace: string;
  cpu: number;
  memory: string;
  storage: string;
  image: string;
  network?: string;
  cloudInit?: string;
  sshPublicKey?: string;
  tokenCost?: number;
}

// 创建卷请求
export interface CreateVolumeRequest {
  name: string;
  namespace: string;
  size: string;
  storageClassName: string;
  accessModes?: string[];
  tokenCost?: number;
}

// VM 操作
export interface VMActionRequest {
  action: 'start' | 'stop' | 'restart' | 'pause' | 'unpause' | 'migrate' | 'backup' | 'snapshot';
  force?: boolean;
  nodeName?: string;
  targetName?: string;
}

// ==================== API 函数 ====================

// 获取部署概览
export async function getDeployOverview(): Promise<DeployOverviewData> {
  const data = await apiClient.get<DeployOverviewData>('/v2/deploy/overview');
  return data;
}

// 获取虚拟机列表
export async function getVMs(params?: {
  page?: number;
  per_page?: number;
  namespace?: string;
  status?: string;
}): Promise<{ items: HarvestVM[]; total: number }> {
  const data = await apiClient.get<{ items: HarvestVM[]; total: number }>('/v2/deploy/vms', params);
  return data;
}

// 获取虚拟机详情
export async function getVMDetail(id: string, namespace: string): Promise<HarvestVM> {
  const data = await apiClient.get<HarvestVM>(`/v2/deploy/vms/${namespace}/${id}`);
  return data;
}

// 创建虚拟机
export async function createVM(vm: CreateVMRequest): Promise<HarvestVM> {
  const data = await apiClient.post<HarvestVM>('/v2/deploy/vms', vm);
  return data;
}

// 更新虚拟机
export async function updateVM(id: string, namespace: string, updates: Partial<CreateVMRequest>): Promise<HarvestVM> {
  const data = await apiClient.put<HarvestVM>(`/v2/deploy/vms/${namespace}/${id}`, updates);
  return data;
}

// 删除虚拟机
export async function deleteVM(id: string, namespace: string): Promise<void> {
  await apiClient.delete(`/v2/deploy/vms/${namespace}/${id}`);
}

// 执行虚拟机操作
export async function executeVMAction(id: string, namespace: string, action: VMActionRequest): Promise<void> {
  await apiClient.post(`/v2/deploy/vms/${namespace}/${id}/actions`, action);
}

// 获取卷列表
export async function getVolumes(params?: {
  page?: number;
  per_page?: number;
  namespace?: string;
}): Promise<{ items: HarvestVolume[]; total: number }> {
  const data = await apiClient.get<{ items: HarvestVolume[]; total: number }>('/v2/deploy/volumes', params);
  return data;
}

// 获取卷详情
export async function getVolumeDetail(id: string, namespace: string): Promise<HarvestVolume> {
  const data = await apiClient.get<HarvestVolume>(`/v2/deploy/volumes/${namespace}/${id}`);
  return data;
}

// 创建卷
export async function createVolume(volume: CreateVolumeRequest): Promise<HarvestVolume> {
  const data = await apiClient.post<HarvestVolume>('/v2/deploy/volumes', volume);
  return data;
}

// 删除卷
export async function deleteVolume(id: string, namespace: string): Promise<void> {
  await apiClient.delete(`/v2/deploy/volumes/${namespace}/${id}`);
}

// 扩展卷
export async function expandVolume(id: string, namespace: string, newSize: string): Promise<void> {
  await apiClient.post(`/v2/deploy/volumes/${namespace}/${id}/expand`, { size: newSize });
}

// 获取节点列表
export async function getNodes(): Promise<HarvestNode[]> {
  const data = await apiClient.get<{ items?: HarvestNode[] }>('/v2/deploy/nodes');
  return data?.items || [];
}

// 获取节点详情
export async function getNodeDetail(id: string): Promise<HarvestNode> {
  const data = await apiClient.get<HarvestNode>(`/v2/deploy/nodes/${id}`);
  return data;
}

// 节点操作
export async function executeNodeAction(id: string, action: 'enableMaintenance' | 'disableMaintenance' | 'cordon' | 'uncordon'): Promise<void> {
  await apiClient.post(`/v2/deploy/nodes/${id}/actions`, { action });
}

// 获取镜像列表
export async function getImages(params?: {
  page?: number;
  per_page?: number;
  namespace?: string;
}): Promise<{ items: HarvestImage[]; total: number }> {
  const data = await apiClient.get<{ items: HarvestImage[]; total: number }>('/v2/deploy/images', params);
  return data;
}

// 获取镜像详情
export async function getImageDetail(id: string, namespace: string): Promise<HarvestImage> {
  const data = await apiClient.get<HarvestImage>(`/v2/deploy/images/${namespace}/${id}`);
  return data;
}

// 上传镜像
export async function uploadImage(image: Partial<HarvestImage>): Promise<HarvestImage> {
  const data = await apiClient.post<HarvestImage>('/v2/deploy/images', image);
  return data;
}

// 删除镜像
export async function deleteImage(id: string, namespace: string): Promise<void> {
  await apiClient.delete(`/v2/deploy/images/${namespace}/${id}`);
}

// 获取网络列表
export async function getNetworks(): Promise<HarvestNetwork[]> {
  const data = await apiClient.get<{ items?: HarvestNetwork[] }>('/v2/deploy/networks');
  return data?.items || [];
}

// 获取部署日志
export async function getDeploymentLogs(params?: {
  page?: number;
  per_page?: number;
  resourceType?: string;
  resourceId?: string;
}): Promise<{ items: DeploymentLog[]; total: number }> {
  const data = await apiClient.get<{ items: DeploymentLog[]; total: number }>('/v2/deploy/logs', params);
  return data;
}

// 获取资源使用情况
export async function getResourceUsage(timeRange?: string): Promise<{
  cpu: { used: number; total: number; percentage: number };
  memory: { used: string; total: string; percentage: number };
  storage: { used: string; total: string; percentage: number };
}> {
  const data = await apiClient.get<{
    cpu: { used: number; total: number; percentage: number };
    memory: { used: string; total: string; percentage: number };
    storage: { used: string; total: string; percentage: number };
  }>('/v2/deploy/resources/usage', { timeRange });
  return data;
}

// 获取成本趋势
export async function getCostTrends(params?: {
  period?: 'daily' | 'weekly' | 'monthly';
  from?: string;
  to?: string;
}): Promise<{
  trends: { date: string; cost: number }[];
  total: number;
  period: string;
}> {
  const data = await apiClient.get<{
    trends: { date: string; cost: number }[];
    total: number;
    period: string;
  }>('/v2/deploy/costs/trends', params);
  return data;
}

// VM 模板
export interface VMTemplate {
  id: string;
  name: string;
  description: string;
  category: 'basic' | 'ai' | 'high_performance' | 'cost_optimized';
  resources: {
    cpu: number;
    memory: string;
    storage: string;
  };
  image: string;
  estimatedCost: number;
  tokenCost: number;
  recommended?: boolean;
}

// 获取 VM 模板
export async function getVMTemplates(): Promise<VMTemplate[]> {
  const data = await apiClient.get<{ items?: VMTemplate[] }>('/v2/deploy/templates');
  return data?.items || [];
}
