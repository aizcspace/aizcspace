/**
 * 协同工作台类型定义
 * 参考 Mattermost 布局设计
 */

// 频道类型
export type ChannelType = 'project' | 'team' | 'direct' | 'system';

// 频道
export interface Channel {
  id: string;
  name: string;
  displayName: string;
  type: ChannelType;
  description?: string;
  projectId?: string;
  teamId?: string;
  unreadCount: number;
  isPrivate: boolean;
  createdAt: string;
  updatedAt: string;
  lastMessageAt?: string;
  avatar?: string;
}

// 消息类型
export type MessageType = 'user' | 'agent' | 'system' | 'code' | 'file' | 'link';

// 消息
export interface Message {
  id: string;
  channelId: string;
  type: MessageType;
  content: string;
  sender: User | Agent;
  timestamp: string;
  editedAt?: string;
  replyTo?: string;
  reactions?: Reaction[];
  attachments?: Attachment[];
  metadata?: Record<string, any>;
}

// 用户
export interface User {
  id: string;
  type: 'user';
  username: string;
  displayName: string;
  avatar?: string;
  status: 'online' | 'away' | 'offline' | 'dnd';
  role?: 'owner' | 'admin' | 'member';
  email?: string;
  isAI?: boolean;
}

// AI Agent
export interface Agent {
  id: string;
  type: 'agent';
  name: string;
  displayName: string;
  avatar?: string;
  status: 'online' | 'busy' | 'offline';
  role: 'developer' | 'reviewer' | 'tester' | 'analyst' | 'assistant';
  capabilities: string[];
  description?: string;
  model?: string;
  currentTask?: AgentTask;
  lastActiveAt?: string;
}

// 消息反应
export interface Reaction {
  emoji: string;
  count: number;
  users: string[];
}

// 附件
export interface Attachment {
  id: string;
  type: 'image' | 'file' | 'code' | 'link';
  name: string;
  url: string;
  size?: number;
  mimeType?: string;
  thumbnail?: string;
  preview?: string;
}

// Agent 任务
export interface AgentTask {
  id: string;
  agentId: string;
  name: string;
  description: string;
  status: 'pending' | 'running' | 'completed' | 'failed';
  progress: number;
  priority: 'low' | 'medium' | 'high' | 'urgent';
  createdAt: string;
  startedAt?: string;
  completedAt?: string;
  logs: TaskLog[];
  result?: any;
}

// 任务日志
export interface TaskLog {
  id: string;
  timestamp: string;
  level: 'info' | 'warning' | 'error' | 'success';
  message: string;
  details?: any;
}

// 任务看板
export interface TaskBoard {
  id: string;
  projectId: string;
  name: string;
  columns: TaskColumn[];
}

// 看板列
export interface TaskColumn {
  id: string;
  name: string;
  color?: string;
  tasks: BoardTask[];
  wipLimit?: number;
}

// 看板任务
export interface BoardTask {
  id: string;
  title: string;
  description?: string;
  assignee?: User | Agent;
  labels: string[];
  priority: 'low' | 'medium' | 'high' | 'urgent';
  dueDate?: string;
  createdAt: string;
  updatedAt: string;
}

// 共享文件
export interface SharedFile {
  id: string;
  projectId: string;
  channelId?: string;
  name: string;
  path: string;
  size: number;
  mimeType: string;
  uploadedBy: User | Agent;
  uploadedAt: string;
  lastModifiedAt: string;
  version: number;
  versions?: FileVersion[];
  thumbnail?: string;
}

// 文件版本
export interface FileVersion {
  id: string;
  version: number;
  size: number;
  uploadedAt: string;
  uploadedBy: User | Agent;
  changes?: string;
}

// 系统通知
export interface SystemNotification {
  id: string;
  type: 'agent_complete' | 'agent_error' | 'code_push' | 'pr_merged' | 'build_success' | 'build_failed' | 'task_assigned';
  title: string;
  message: string;
  timestamp: string;
  channelId?: string;
  metadata?: Record<string, any>;
  read: boolean;
}

// 协作状态
export interface CollaborationState {
  // 当前选中的频道
  currentChannelId: string | null;
  // 频道列表
  channels: Channel[];
  // 当前频道消息
  messages: Message[];
  // 成员列表
  members: (User | Agent)[];
  // 当前用户信息
  currentUser: User | null;
  // Agent 工作数据
  agentTasks: AgentTask[];
  // 任务看板
  taskBoard: TaskBoard | null;
  // 共享文件
  sharedFiles: SharedFile[];
  // 系统通知
  notifications: SystemNotification[];
  // UI 状态
  isLoading: boolean;
  error: string | null;
  // 侧边栏展开状态
  sidebarExpanded: boolean;
  // Agent 面板展开状态
  agentPanelExpanded: boolean;
  // 搜索查询
  searchQuery: string;
}
