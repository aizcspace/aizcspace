// AI Models API Service
// Uses Bifrost AI Gateway for unified model access
import bifrostApi from './bifrost';
import type {
  AIModel,
  ChatCompletionRequest,
  ChatCompletionResponse,
} from '@/types/api';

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
  chat: async (data: ChatCompletionRequest): Promise<ChatCompletionResponse> => {
    const result = await bifrostApi.chatCompletion({
      model: data.model,
      messages: [{ role: 'user', content: data.message }],
      stream: data.stream,
    });
    return {
      id: result.id,
      model: result.model,
      content: result.choices[0]?.message?.content || '',
      usage: result.usage ? {
        prompt_tokens: result.usage.prompt_tokens,
        completion_tokens: result.usage.completion_tokens,
        total_tokens: result.usage.total_tokens,
      } : { prompt_tokens: 0, completion_tokens: 0, total_tokens: 0 },
    };
  },

  // Create streaming chat completion
  chatStream: (
    data: ChatCompletionRequest,
    onChunk: (chunk: string) => void,
    onDone: () => void,
    onError: (error: Error) => void
  ): Promise<void> =>
    bifrostApi.chatCompletionStream(
      {
        model: data.model,
        messages: [{ role: 'user', content: data.message }],
        stream: data.stream,
      },
      onChunk,
      onDone,
      onError
    ),
};

// Re-export Bifrost API for advanced usage
export { bifrostApi };

export default aiModelsApi;
