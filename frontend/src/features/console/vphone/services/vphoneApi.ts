/**
 * VPhone API Service - 虚拟手机 API 服务
 * 对接后端 VPhone gRPC Service (端口 9090) 和 HTTP Gateway (端口 8080)
 */

import { apiClient } from '@/services/api/client';
import type {
  VirtualPhone,
  Task,
  WorkbenchType,
  DeviceStatus,
  TaskStatus,
  QueueStatus,
  InputEvent,
  CreateDeviceRequest,
  CreateTaskRequest,
} from '../types';

const API_BASE = '/api/v1/vphone';

export const vphoneApi = {
  // ========== 设备管理 ==========

  /** 获取设备列表 */
  getDevices: (params?: { workbench?: WorkbenchType; status?: DeviceStatus; agent_id?: string }) =>
    apiClient.get<{ devices: VirtualPhone[]; total: number }>(`${API_BASE}/devices`, { params }),

  /** 获取单个设备 */
  getDevice: (id: string) =>
    apiClient.get<VirtualPhone>(`${API_BASE}/devices/${id}`),

  /** 创建设备 */
  createDevice: (data: CreateDeviceRequest) =>
    apiClient.post<VirtualPhone>(`${API_BASE}/devices`, data),

  /** 更新设备 */
  updateDevice: (id: string, data: Partial<CreateDeviceRequest>) =>
    apiClient.put<VirtualPhone>(`${API_BASE}/devices/${id}`, data),

  /** 删除设备 */
  deleteDevice: (id: string) =>
    apiClient.delete(`${API_BASE}/devices/${id}`),

  /** 连接设备 */
  connectDevice: (id: string) =>
    apiClient.post<VirtualPhone>(`${API_BASE}/devices/${id}/connect`, {}),

  /** 断开设备 */
  disconnectDevice: (id: string) =>
    apiClient.post<VirtualPhone>(`${API_BASE}/devices/${id}/disconnect`, {}),

  /** 更新设备状态 */
  updateDeviceStatus: (id: string, status: DeviceStatus) =>
    apiClient.put<VirtualPhone>(`${API_BASE}/devices/${id}/status`, { status }),

  // ========== 工作台绑定 ==========

  /** 获取设备绑定的工作台 */
  getDeviceWorkbenches: (id: string) =>
    apiClient.get<{
      device_id: string;
      bound_workbenches: WorkbenchType[];
      current_workbench?: WorkbenchType;
    }>(`${API_BASE}/devices/${id}/workbenches`),

  /** 更新设备绑定的工作台 */
  updateDeviceWorkbenches: (id: string, boundWorkbenches: WorkbenchType[]) =>
    apiClient.put<VirtualPhone>(`${API_BASE}/devices/${id}/workbenches`, {
      bound_workbenches: boundWorkbenches,
    }),

  // ========== 任务管理 ==========

  /** 创建任务 */
  createTask: (deviceId: string, workbench: WorkbenchType, data: CreateTaskRequest) =>
    apiClient.post<Task>(`${API_BASE}/tasks`, {
      device_id: deviceId,
      workbench_id: workbench,
      ...data,
    }),

  /** 获取任务列表 */
  getTasks: (params?: { device_id?: string; workbench?: WorkbenchType; status?: TaskStatus }) =>
    apiClient.get<{ tasks: Task[]; total: number }>(`${API_BASE}/tasks`, { params }),

  /** 获取单个任务 */
  getTask: (taskId: string) =>
    apiClient.get<Task>(`${API_BASE}/tasks/${taskId}`),

  /** 取消任务 */
  cancelTask: (taskId: string) =>
    apiClient.post<Task>(`${API_BASE}/tasks/${taskId}/cancel`, {}),

  /** 获取队列状态 */
  getQueueStatus: (deviceId: string, workbench: WorkbenchType) =>
    apiClient.get<QueueStatus>(`${API_BASE}/devices/${deviceId}/queue`, {
      params: { workbench_id: workbench },
    }),

  // ========== 设备控制 ==========

  /** 点击屏幕 */
  tap: (deviceId: string, x: number, y: number) =>
    apiClient.post(`${API_BASE}/devices/${deviceId}/input`, {
      type: 'tap',
      x,
      y,
    }),

  /** 滑动屏幕 */
  swipe: (deviceId: string, x1: number, y1: number, x2: number, y2: number, duration?: number) =>
    apiClient.post(`${API_BASE}/devices/${deviceId}/input`, {
      type: 'swipe',
      x: x1,
      y: y1,
      x2,
      y2,
      duration: duration || 300,
    }),

  /** 输入文本 */
  inputText: (deviceId: string, text: string) =>
    apiClient.post(`${API_BASE}/devices/${deviceId}/input`, {
      type: 'text',
      text,
    }),

  /** 按键事件 */
  keyEvent: (deviceId: string, keycode: number) =>
    apiClient.post(`${API_BASE}/devices/${deviceId}/input`, {
      type: 'key',
      keycode,
    }),

  /** 发送复杂输入事件 */
  sendInput: (deviceId: string, event: InputEvent) =>
    apiClient.post(`${API_BASE}/devices/${deviceId}/input`, event),

  /** 截图 */
  screenshot: (deviceId: string) =>
    apiClient.get<{ image: string; timestamp: number }>(`${API_BASE}/devices/${deviceId}/screenshot`),

  // ========== WebSocket ==========

  /** 获取屏幕流 WebSocket URL */
  getScreenStreamUrl: (deviceId: string, quality: 'high' | 'medium' | 'low' = 'medium', fps: number = 30) => {
    const baseUrl = import.meta.env.VITE_GATEWAY_URL?.replace('https://', 'wss://').replace('http://', 'ws://') || 'wss://gateway.aizcspace.com';
    return `${baseUrl}/ws/v1/vphone/devices/${deviceId}/stream?quality=${quality}&fps=${fps}`;
  },

  /** 获取事件订阅 WebSocket URL */
  getEventStreamUrl: (deviceId?: string) => {
    const baseUrl = import.meta.env.VITE_GATEWAY_URL?.replace('https://', 'wss://').replace('http://', 'ws://') || 'wss://gateway.aizcspace.com';
    return deviceId
      ? `${baseUrl}/ws/v1/vphone/devices/${deviceId}/events`
      : `${baseUrl}/ws/v1/vphone/events`;
  },

  /** 获取WebSocket URL（兼容别名） */
  getWebSocketUrl: (deviceId: string, quality: 'high' | 'medium' | 'low' = 'medium', fps: number = 30) => {
    const baseUrl = import.meta.env.VITE_GATEWAY_URL?.replace('https://', 'wss://').replace('http://', 'ws://') || 'wss://gateway.aizcspace.com';
    return `${baseUrl}/ws/v1/vphone/devices/${deviceId}/stream?quality=${quality}&fps=${fps}`;
  },

  // ========== 工作台特定接口 ==========

  /** 获取工作台可用的虚拟手机设备 */
  getWorkbenchDevices: (workbench: WorkbenchType) =>
    apiClient.get<VirtualPhone[]>(`${API_BASE}/workbenches/${workbench}/devices`),

  /** 获取工作台的任务列表 */
  getWorkbenchTasks: (workbench: WorkbenchType, params?: { status?: TaskStatus; limit?: number }) =>
    apiClient.get<{ tasks: Task[]; total: number }>(`${API_BASE}/workbenches/${workbench}/tasks`, { params }),

  /** 分配设备给工作台 */
  allocateDevice: (workbench: WorkbenchType, requirements?: { min_count?: number; max_count?: number }) =>
    apiClient.post<VirtualPhone[]>(`${API_BASE}/workbenches/${workbench}/allocate`, requirements),

  /** 释放工作台的设备 */
  releaseDevice: (deviceId: string, workbench: WorkbenchType) =>
    apiClient.post(`${API_BASE}/devices/${deviceId}/release`, { workbench_id: workbench }),
};

export default vphoneApi;
