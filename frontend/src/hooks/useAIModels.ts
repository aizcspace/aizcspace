// AI Models Hooks with TanStack Query
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { aiModelsApi } from '@/services/api';
import type { AIModel } from '@/types/api';
import type {
  ChatCompletionRequest,
  ChatCompletionResponse,
} from '@/services/api/bifrost';

// Query keys
export const aiModelsKeys = {
  all: ['ai-models'] as const,
  lists: () => [...aiModelsKeys.all, 'list'] as const,
  list: (filters: Record<string, unknown>) => [...aiModelsKeys.lists(), filters] as const,
  details: () => [...aiModelsKeys.all, 'detail'] as const,
  detail: (id: string) => [...aiModelsKeys.details(), id] as const,
};

// List all AI models
export function useAIModels() {
  return useQuery({
    queryKey: aiModelsKeys.lists(),
    queryFn: () => aiModelsApi.listModels(),
    staleTime: 10 * 60 * 1000, // 10 minutes - models don't change often
  });
}

// Get specific AI model
export function useAIModel(id: string) {
  return useQuery({
    queryKey: aiModelsKeys.detail(id),
    queryFn: () => aiModelsApi.getModel(id),
    enabled: !!id,
    staleTime: 10 * 60 * 1000,
  });
}

// Chat completion mutation
export function useChatCompletion() {
  return useMutation({
    mutationFn: (data: ChatCompletionRequest) => aiModelsApi.chat(data),
  });
}

// Chat with optimistic updates
export function useChatWithHistory() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: ChatCompletionRequest) => aiModelsApi.chat(data),
    onMutate: async (newMessage) => {
      // Cancel any outgoing refetches
      await queryClient.cancelQueries({ queryKey: aiModelsKeys.all });

      // Snapshot previous value
      const previousMessages = queryClient.getQueryData<ChatCompletionResponse[]>(['chat-history']) || [];

      // Optimistically update cache
      queryClient.setQueryData(['chat-history'], [
        ...previousMessages,
        { id: 'temp', model: newMessage.model, content: newMessage.message, usage: { prompt_tokens: 0, completion_tokens: 0, total_tokens: 0 } },
      ]);

      return { previousMessages };
    },
    onError: (err, newMessage, context) => {
      // Rollback on error
      queryClient.setQueryData(['chat-history'], context?.previousMessages);
    },
    onSettled: () => {
      // Always refetch after error or success
      queryClient.invalidateQueries({ queryKey: ['chat-history'] });
    },
  });
}

// Predefined model categories
export const modelCategories = {
  openai: ['gpt-4', 'gpt-4-turbo', 'gpt-4o', 'gpt-4o-mini', 'gpt-3.5-turbo'],
  anthropic: ['claude-3-opus', 'claude-3-sonnet', 'claude-3-haiku', 'claude-3-5-sonnet'],
  google: ['gemini-1.5-pro', 'gemini-1.5-flash', 'gemini-2.0-flash'],
};

// Get models by provider
export function useModelsByProvider(provider: keyof typeof modelCategories) {
  const { data, ...rest } = useAIModels();

  const filteredModels = data?.data.filter((model: AIModel) =>
    modelCategories[provider]?.includes(model.id)
  ) || [];

  return {
    data: filteredModels,
    ...rest,
  };
}

// Get recommended models
export function useRecommendedModels() {
  const { data, ...rest } = useAIModels();

  const recommendedIds = ['gpt-4o', 'claude-3-5-sonnet', 'gemini-2.0-flash'];

  const recommendedModels = data?.data.filter((model: AIModel) =>
    recommendedIds.includes(model.id)
  ) || [];

  return {
    data: recommendedModels,
    ...rest,
  };
}
