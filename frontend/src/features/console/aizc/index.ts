// AIZC Feature Module - AI工作空间功能模块

// Services
export { AIZCApi } from './services/aizcApi';
export type {
  AIZCSession,
  WorkbenchInfo,
  ChatMessage,
  Attachment,
  AIZCTask,
  TaskResult,
  WorkbenchCommand,
  WorkbenchResult,
  CodeGenerateRequest,
  CodeReviewRequest,
  CodeReviewResult,
  CodeCompletion,
  TokenCount,
} from './services/aizcApi';

export { AIZCWebSocketManager, getGlobalWebSocketManager, resetGlobalWebSocketManager } from './services/aizcWebSocket';

// Hooks
export { useAIZC } from './hooks/useAIZC';
export type { UseAIZCOptions, UseAIZCReturn } from './hooks/useAIZC';

export { useAIZCCodeAssistant } from './hooks/useAIZCCodeAssistant';
export type { UseAIZCCodeAssistantOptions, UseAIZCCodeAssistantReturn } from './hooks/useAIZCCodeAssistant';
