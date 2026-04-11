/**
 * VPhone Types - 虚拟手机类型定义
 */

// 工作台类型
export type WorkbenchType = 'dev' | 'video' | 'quant' | 'ecommerce';

// 设备状态
export type DeviceStatus = 'online' | 'offline' | 'busy' | 'idle' | 'error';

// 任务状态
export type TaskStatus = 'pending' | 'queued' | 'executing' | 'completed' | 'failed' | 'cancelled';

// 队列状态
export interface QueueStatus {
  pending: number;
  executing: number;
  completed: number;
}

// 当前任务信息
export interface CurrentTask {
  id: string;
  workbench: WorkbenchType;
  instruction: string;
  started_at: string;
}

// 虚拟手机设备
export interface VirtualPhone {
  id: string;
  name: string;
  status: DeviceStatus;
  model: string;
  android_version: string;
  resolution: string;  // e.g., "1080x1920"
  adb_host: string;
  adb_port: number;
  bound_workbenches: WorkbenchType[];
  current_workbench?: WorkbenchType;
  current_user?: string;
  current_task?: CurrentTask;
  workbench_queues?: Record<WorkbenchType, QueueStatus>;
  created_at: string;
  updated_at: string;
}

// 任务队列信息
export interface QueueInfo {
  position: number;
  total_ahead: number;
  estimated_wait: number;
}

// 任务日志
export interface TaskLog {
  id: string;
  timestamp: string;
  level: 'info' | 'warn' | 'error';
  message: string;
  screenshot?: string;
}

// 任务
export interface Task {
  id: string;
  device_id: string;
  workbench_id: WorkbenchType;
  user_id: string;
  type: 'autoglm' | 'control';
  instruction: string;
  priority: number;
  status: TaskStatus;
  result?: string;
  error?: string;
  logs: TaskLog[];
  screenshot?: string;
  queue_info: QueueInfo;
  created_at: string;
  queued_at?: string;
  started_at?: string;
  completed_at?: string;
}

// WebSocket 消息类型
export type WsMessageType = 'auth' | 'stream_start' | 'stream_stop' | 'touch' | 'key' | 'task' | 'frame' | 'status' | 'log';

export interface WsMessage {
  type: WsMessageType;
  data: unknown;
}

// 投屏配置
export interface StreamConfig {
  quality: number;  // 10-100
  fps: number;      // 1-30
  scale?: number;   // 10-100
}
