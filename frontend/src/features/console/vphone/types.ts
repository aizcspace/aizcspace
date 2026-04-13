/**
 * VPhone Types - 虚拟手机类型定义
 * 对接后端 VPhone Service (proto/vphone.proto)
 */

/** 工作台类型 */
export type WorkbenchType = 'dev' | 'video' | 'quant' | 'ecommerce';

/** 设备状态 */
export type DeviceStatus = 'online' | 'offline' | 'busy' | 'idle' | 'error' | 'in_use';

/** 任务状态 */
export type TaskStatus = 'pending' | 'queued' | 'executing' | 'completed' | 'failed' | 'cancelled';

/** 任务类型 */
export type TaskType = 'autoglm' | 'control';

/** 输入类型 */
export type InputType = 'tap' | 'swipe' | 'text' | 'key';

/** 分配策略 */
export type VPhoneAllocationStrategy = 'round_robin' | 'least_used' | 'platform_bind' | 'dedicated';

/** 当前任务信息 */
export interface CurrentTask {
  id: string;
  workbench: WorkbenchType;
  instruction: string;
  started_at: string;
}

/** 虚拟手机设备 */
export interface VirtualPhone {
  id: string;
  name: string;
  serial?: string;
  agent_id?: string;
  status: DeviceStatus;
  model?: string;
  android_version?: string;
  resolution?: string;
  adb_host?: string;
  adb_port?: number;
  bound_workbenches?: WorkbenchType[];
  current_workbench?: WorkbenchType;
  current_user_id?: string;
  current_task_id?: string;
  current_task?: CurrentTask;
  project_id?: string;
  user_id?: string;
  phone_index?: number;
  platform?: string;
  ip?: string;
  device_model?: string;
  last_used_at?: string;
  created_at: string;
  updated_at: string;
}

/** 任务 */
export interface Task {
  id: string;
  device_id: string;
  workbench_id: WorkbenchType;
  user_id: string;
  type: TaskType;
  instruction: string;
  priority: number;
  status: TaskStatus;
  result?: string;
  error?: string;
  screenshot?: string;
  timeout: number;
  created_at: string;
  queued_at?: string;
  started_at?: string;
  completed_at?: string;
}

/** 队列状态 */
export interface QueueStatus {
  pending: number;
  executing: number;
  completed: number;
}

/** 屏幕帧 */
export interface ScreenFrame {
  data: string; // base64 encoded JPEG
  timestamp: number;
  width: number;
  height: number;
}

/** 输入事件 */
export interface InputEvent {
  type: InputType;
  x?: number;
  y?: number;
  x2?: number; // for swipe
  y2?: number; // for swipe
  text?: string; // for text input
  keycode?: number; // for key event
  duration?: number; // for swipe duration
}

/** 工作台虚拟手机配置 */
export interface WorkbenchVPhoneConfig {
  enabled: boolean;
  count: number;
  strategy: VPhoneAllocationStrategy;
  platform_bindings?: VPhonePlatformBinding[];
}

/** 虚拟手机需求 */
export interface VPhoneRequirement {
  workbench_type: WorkbenchType;
  min_count: number;
  recommended: number;
  max_count: number;
  required: boolean;
  use_cases: string[];
}

/** VPhone事件类型 */
export type VPhoneEventType =
  | 'device_connected'
  | 'device_disconnected'
  | 'device_status_changed'
  | 'task_created'
  | 'task_queued'
  | 'task_started'
  | 'task_completed'
  | 'task_failed'
  | 'task_cancelled'
  | 'screen_frame';

/** VPhone事件 */
export interface VPhoneEvent {
  id: string;
  type: VPhoneEventType;
  device_id?: string;
  task_id?: string;
  agent_id?: string;
  payload?: any;
  timestamp: string;
}

/** WebSocket消息 */
export interface WebSocketMessage {
  type: 'screen' | 'input' | 'event' | 'ping' | 'pong';
  data?: any;
  timestamp: number;
}

/** 设备过滤器 */
export interface DeviceFilter {
  workbench?: WorkbenchType;
  status?: DeviceStatus;
  agent_id?: string;
}

/** 任务过滤器 */
export interface TaskFilter {
  device_id?: string;
  workbench?: WorkbenchType;
  status?: TaskStatus;
  user_id?: string;
}

/** 工作台特定的VPhone配置 */
export interface WorkbenchVPhoneSettings {
  workbenchType: WorkbenchType;
  devices: VirtualPhone[];
  activeDevice?: VirtualPhone;
  isLoading: boolean;
  error?: string;
}

/** 平台绑定 */
export interface VPhonePlatformBinding {
  phone_index: number;
  platform: string;
  account?: string;
}

/** VPhone 状态别名 */
export type VPhoneStatus = DeviceStatus;

/** 工作台信息 */
export interface WorkbenchInfo {
  id: WorkbenchType;
  name: string;
  desc: string;
  descEn: string;
  icon: string;
  color: string;
}

/** AutoGLM 步骤 */
export interface AutoGLMStep {
  id: string;
  command_id: string;
  type: string;
  description: string;
  status: string;
  screenshot?: string;
  created_at: string;
}

/** AutoGLM 命令 */
export interface AutoGLMCommand {
  id: string;
  phone_id: string;
  command: string;
  natural_language: string;
  status: 'pending' | 'executing' | 'completed' | 'failed' | 'cancelled';
  created_at: string;
  steps?: AutoGLMStep[];
  result?: string;
  error?: string;
}

/** VPhone 任务 */
export interface VPhoneTask {
  id: string;
  phone_id: string;
  type: string;
  params: Record<string, any>;
  status: string;
  created_at: string;
  result?: string;
  error?: string;
}

/** VPhone 活动事件 */
export interface VPhoneActivityEvent {
  id: string;
  phone_id: string;
  type: string;
  description: string;
  timestamp: string;
}

/** 创建设备请求 */
export interface CreateDeviceRequest {
  name: string;
  serial?: string;
  serial_number?: string;
  model?: string;
  android_version?: string;
  resolution?: string;
  adb_host?: string;
  adb_port?: number;
  bound_workbenches?: WorkbenchType[];
  boundWorkbenches?: WorkbenchType[];
}

/** 创建任务请求 */
export interface CreateTaskRequest {
  type: string;
  instruction: string;
  priority?: number;
  params?: Record<string, any>;
}

/** 任务日志 */
export interface TaskLog {
  id: string;
  timestamp: string;
  level: 'info' | 'warn' | 'error';
  message: string;
  screenshot?: string;
}

/** 队列信息 */
export interface QueueInfo {
  position: number;
  total_ahead: number;
  estimated_wait: number;
}

/** 投屏配置 */
export interface StreamConfig {
  quality: number;
  fps: number;
  scale?: number;
}

/** WebSocket 消息类型 */
export type WsMessageType = 'auth' | 'stream_start' | 'stream_stop' | 'touch' | 'key' | 'task' | 'frame' | 'status' | 'log';

/** WebSocket 消息 */
export interface WsMessage {
  type: WsMessageType;
  data: unknown;
}
