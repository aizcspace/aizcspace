/**
 * GAAS Platform - Global Stores
 * 统一状态管理导出
 */

// Auth Store
export { useAuthStore } from './authStore';
export type { AuthState, User } from './authStore';

// Wallet Store
export { useWalletStore } from './walletStore';
export type { WalletState } from './walletStore';

// Workflow Store
export { useWorkflowStore } from './workflowStore';
export type { WorkflowState, Workflow } from './workflowStore';

// Project Store
export { useProjectStore } from './projectStore';
export type { ProjectState, Project } from './projectStore';

// UI Store
export { useUIStore } from './uiStore';
export type { UIState } from './uiStore';
