// AI Models API Service
// Uses Bifrost AI Gateway for unified model access
import bifrostApi from './bifrost';
import type { AIModel } from '@/types/api';
import type {
  ChatCompletionRequest,
  ChatCompletionResponse,
} from './bifrost';

export interface ListModelsResponse {
  data: AIModel[];
  models?: AIModel[]; // 兼容性别名
  total?: number;
}

export const aiModelsApi = {
  // List all available AI models from Bifrost gateway
  // Aggregates models from all configured providers
  listModels: async (): Promise<ListModelsResponse> => {
    return bifrostApi.listModelsDetailed();
  },

  // Get model details
  getModel: async (id: string): Promise<AIModel> => {
    // Get from Bifrost model list and find by ID
    const { data: models } = await bifrostApi.listModelsDetailed();
    const model = models.find(m => m.id === id);
    if (!model) {
      throw new Error(`Model ${id} not found`);
    }
    return model;
  },

  // Create chat completion through Bifrost
  chat: (data: ChatCompletionRequest): Promise<ChatCompletionResponse> =>
    bifrostApi.chatCompletion(data),

  // Create streaming chat completion
  chatStream: (
    data: ChatCompletionRequest,
    onChunk: (chunk: string) => void,
    onDone: () => void,
    onError: (error: Error) => void
  ): Promise<void> =>
    bifrostApi.chatCompletionStream(data, onChunk, onDone, onError),
};

// Re-export Bifrost API for advanced usage
export { bifrostApi };

export default aiModelsApi;
