/**
 * Chat Types
 */

export type ChatRole = 'user' | 'assistant' | 'system';

export type ChatModel =
  | 'gpt-3.5-turbo'
  | 'gpt-4'
  | 'claude-3-sonnet'
  | 'claude-3-opus'
  | 'gemini-pro';

export interface ChatMessage {
  id: string;
  role: ChatRole;
  content: string;
  timestamp: number;
  model?: ChatModel;
  tokens?: number;
  cost?: number;
}

export interface Conversation {
  id: string;
  title: string;
  messages: ChatMessage[];
  model: ChatModel;
  createdAt: number;
  updatedAt: number;
  totalCost: number;
  totalTokens: number;
}

export interface ChatCompletionRequest {
  model: ChatModel;
  messages: Array<{
    role: ChatRole;
    content: string;
  }>;
  stream?: boolean;
  temperature?: number;
  maxTokens?: number;
  topP?: number;
}

export interface ChatCompletionResponse {
  id: string;
  model: ChatModel;
  choices: Array<{
    message: {
      role: ChatRole;
      content: string;
    };
    finishReason: string;
  }>;
  usage: {
    promptTokens: number;
    completionTokens: number;
    totalTokens: number;
  };
  cost: number;
}

export interface ChatStreamChunk {
  id: string;
  model: ChatModel;
  choices: Array<{
    delta: {
      role?: ChatRole;
      content?: string;
    };
    finishReason?: string;
  }>;
}

export interface ChatState {
  conversations: Conversation[];
  currentConversation: Conversation | null;
  isLoading: boolean;
  isStreaming: boolean;
  error: string | null;
}

export interface ChatSettings {
  defaultModel: ChatModel;
  temperature: number;
  maxTokens: number;
  streamEnabled: boolean;
}

export interface ChatUsage {
  totalMessages: number;
  totalTokens: number;
  totalCost: number;
  dailyMessages: number;
  dailyLimit: number;
  remainingFreeMessages: number;
}
