/**
 * Organizations Feature - 协同工作台
 * 类似 Mattermost 的协同工作台，支持开发人员和 AI Agent 协同
 */

// 页面
export { OrganizationsPage } from './OrganizationsPage';

// 组件
export { ChannelList } from './components/ChannelList';
export { MessageArea } from './components/MessageArea';
export { MemberList } from './components/MemberList';
export { AgentDashboard } from './components/AgentDashboard';

// Store
export {
  useCollaborationStore,
} from './store/collaborationStore';

// Types
export type {
  Channel,
  ChannelType,
  Message,
  MessageType,
  User,
  Agent,
  AgentTask,
  TaskLog,
  TaskBoard,
  TaskColumn,
  BoardTask,
  SharedFile,
  FileVersion,
  SystemNotification,
  Reaction,
  Attachment,
  CollaborationState,
} from './types';

// Mock Data (开发用)
export {
  MOCK_CURRENT_USER,
  MOCK_AGENTS,
  MOCK_USERS,
  MOCK_CHANNELS,
  MOCK_MESSAGES,
  MOCK_AGENT_TASKS,
  MOCK_TASK_BOARD,
  MOCK_SHARED_FILES,
  MOCK_NOTIFICATIONS,
} from './mock/data';
