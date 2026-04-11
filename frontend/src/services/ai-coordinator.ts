import { apiClient } from './api';

/**
 * AI协调器服务 - 前端API封装
 */

export interface ChatMessage {
  role: 'user' | 'assistant' | 'system';
  content: string;
}

export interface ChatRequest {
  message: string;
  task_type?: 'chat' | 'code' | 'analysis' | 'automation';
  conversation_history?: ChatMessage[];
  project_id?: string;
}

export interface ChatResponse {
  agent: {
    id: string;
    name: string;
    type: string;
  };
  response: string;
  usage?: {
    prompt_tokens?: number;
    completion_tokens?: number;
    total_tokens?: number;
  };
  model?: string;
}

export interface AssignRequest {
  agent_id: string;
  message: string;
  conversation_history?: ChatMessage[];
  project_id?: string;
}

export interface MultiAgentTask {
  id?: string;
  type: 'chat' | 'code' | 'analysis' | 'automation';
  message: string;
  conversation_history?: ChatMessage[];
}

export interface MultiAgentRequest {
  tasks: MultiAgentTask[];
  project_id?: string;
}

export interface MultiAgentResponse {
  successful: Array<{
    task_id: string;
    agent: { id: string; name: string; type: string };
    response: string;
    usage?: any;
  }>;
  failed: Array<{
    task_id: string;
    error: string;
  }>;
  total: number;
  success_count: number;
  failed_count: number;
}

export async function sendChatMessage(request: ChatRequest): Promise<ChatResponse> {
  const { data } = await apiClient.post<ChatResponse>('/v2/ai-coordinator/chat', request);
  return data;
}

export async function assignTask(request: AssignRequest): Promise<ChatResponse> {
  const { data } = await apiClient.post<ChatResponse>('/v2/ai-coordinator/assign', request);
  return data;
}

export async function multiAgentCoordination(
  request: MultiAgentRequest,
): Promise<MultiAgentResponse> {
  const { data } = await apiClient.post<MultiAgentResponse>(
    '/v2/ai-coordinator/multi-agent',
    request,
  );
  return data;
}

