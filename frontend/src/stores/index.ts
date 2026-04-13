/**
 * GAAS Platform - Global Stores
 * 统一状态管理导出
 */

// Auth Store (前端特定，保留在 src/stores)
export { useAuthStore } from './authStore';
export type { AuthState, User } from './authStore';

// Core Stores (迁移到 @packages/core/stores)
export {
  useWalletStore,
  useWorkflowStore,
  useProjectStore,
  useUIStore,
} from '@packages/core/stores';
export type {
  WalletState,
  WorkflowState,
  Workflow,
  ProjectState,
  Project,
  UIState,
} from '@packages/core/stores';
