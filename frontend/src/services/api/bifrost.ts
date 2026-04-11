// Bifrost AI Gateway API Service
// Manages AI providers, keys, and model routing through Bifrost
import apiClient from './client';
import type { AIModel } from '@/types/api';

// Provider configuration types
export interface BifrostKey {
  id?: string;
  name: string;
  value: string;
  models?: string[];
  weight?: number;
  enabled?: boolean;
  description?: string;
}

export interface NetworkConfig {
  base_url?: string;
  extra_headers?: Record<string, string>;
  default_request_timeout_in_seconds?: number;
  max_retries?: number;
  retry_backoff_initial?: number;
  retry_backoff_max?: number;
  insecure_skip_verify?: boolean;
  stream_idle_timeout_in_seconds?: number;
  max_conns_per_host?: number;
  enforce_http2?: boolean;
}

export interface ConcurrencyConfig {
  concurrency: number;
  buffer_size: number;
}

export interface ProxyConfig {
  type: 'none' | 'http' | 'socks5' | 'environment';
  url?: string;
  username?: string;
  password?: string;
}

export interface CustomProviderConfig {
  is_key_less?: boolean;
  base_provider_type: string;
  allowed_requests?: {
    list_models?: boolean;
    chat_completion?: boolean;
    chat_completion_stream?: boolean;
    embedding?: boolean;
  };
}

export interface ProviderConfig {
  provider: string;
  keys: BifrostKey[];
  network_config?: NetworkConfig;
  concurrency_and_buffer_size?: ConcurrencyConfig;
  proxy_config?: ProxyConfig;
  send_back_raw_request?: boolean;
  send_back_raw_response?: boolean;
  custom_provider_config?: CustomProviderConfig;
  pricing_overrides?: unknown[];
}

export interface ProviderResponse {
  name: string;
  keys: BifrostKey[];
  network_config: NetworkConfig;
  concurrency_and_buffer_size: ConcurrencyConfig;
  proxy_config?: ProxyConfig;
  custom_provider_config?: CustomProviderConfig;
  pricing_overrides?: unknown[];
  provider_status: 'active' | 'error' | 'deleted';
  status?: string;
  description?: string;
}

export interface ListProvidersResponse {
  providers: ProviderResponse[];
  total: number;
}

export interface ChatCompletionRequest {
  model: string;
  messages: Array<{
    role: 'system' | 'user' | 'assistant';
    content: string;
  }>;
  temperature?: number;
  max_tokens?: number;
  stream?: boolean;
}

export interface ChatCompletionResponse {
  id: string;
  object: string;
  created: number;
  model: string;
  choices: Array<{
    index: number;
    message: {
      role: string;
      content: string;
    };
    finish_reason: string;
  }>;
  usage?: {
    prompt_tokens: number;
    completion_tokens: number;
    total_tokens: number;
  };
}

// Bifrost API Service
export const bifrostApi = {
  // ==================== Provider Management ====================

  // List all configured providers
  listProviders: async (): Promise<ListProvidersResponse> => {
    return apiClient.get('/api/providers');
  },

  // Get specific provider details
  getProvider: async (provider: string): Promise<ProviderResponse> => {
    return apiClient.get(`/api/providers/${provider}`);
  },

  // Add a new provider
  addProvider: async (config: ProviderConfig): Promise<ProviderResponse> => {
    return apiClient.post('/api/providers', config);
  },

  // Update provider configuration
  updateProvider: async (provider: string, config: Partial<ProviderConfig>): Promise<ProviderResponse> => {
    return apiClient.put(`/api/providers/${provider}`, config);
  },

  // Delete a provider
  deleteProvider: async (provider: string): Promise<void> => {
    return apiClient.delete(`/api/providers/${provider}`);
  },

  // ==================== Key Management ====================

  // Add a key to an existing provider
  addKey: async (provider: string, key: BifrostKey): Promise<ProviderResponse> => {
    const current = await bifrostApi.getProvider(provider);
    const updatedKeys = [...current.keys, key];
    return bifrostApi.updateProvider(provider, { keys: updatedKeys });
  },

  // Update a key
  updateKey: async (provider: string, keyId: string, updates: Partial<BifrostKey>): Promise<ProviderResponse> => {
    const current = await bifrostApi.getProvider(provider);
    const updatedKeys = current.keys.map(k =>
      (k.id === keyId || k.name === keyId) ? { ...k, ...updates } : k
    );
    return bifrostApi.updateProvider(provider, { keys: updatedKeys });
  },

  // Delete a key
  deleteKey: async (provider: string, keyId: string): Promise<ProviderResponse> => {
    const current = await bifrostApi.getProvider(provider);
    const updatedKeys = current.keys.filter(k => k.id !== keyId && k.name !== keyId);
    return bifrostApi.updateProvider(provider, { keys: updatedKeys });
  },

  // ==================== Model Management ====================

  // List all available models from all providers
  listModels: async (): Promise<{ data: AIModel[] }> => {
    return apiClient.get('/v1/models');
  },

  // Get models with detailed information
  listModelsDetailed: async (): Promise<{ data: AIModel[]; total: number }> => {
    const result = await apiClient.get<{ data: AIModel[] }>('/v1/models');
    return {
      data: result.data || [],
      total: result.data?.length || 0,
    };
  },

  // List base models (from Bifrost's built-in catalog)
  listBaseModels: async (): Promise<{ data: AIModel[] }> => {
    return apiClient.get('/api/models/base');
  },

  // ==================== Chat Completions ====================

  // Create chat completion (non-streaming)
  chatCompletion: async (request: ChatCompletionRequest): Promise<ChatCompletionResponse> => {
    return apiClient.post('/v1/chat/completions', request);
  },

  // Create streaming chat completion
  chatCompletionStream: async (
    request: ChatCompletionRequest,
    onChunk: (chunk: string) => void,
    onDone: () => void,
    onError: (error: Error) => void
  ): Promise<void> => {
    const response = await fetch(`${apiClient['baseURL']}/v1/chat/completions`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${localStorage.getItem('gaas_access_token')}`,
      },
      body: JSON.stringify({ ...request, stream: true }),
    });

    if (!response.ok) {
      const error = await response.text();
      onError(new Error(error));
      return;
    }

    const reader = response.body?.getReader();
    if (!reader) {
      onError(new Error('No response body'));
      return;
    }

    const decoder = new TextDecoder();
    let buffer = '';

    try {
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;

        buffer += decoder.decode(value, { stream: true });
        const lines = buffer.split('\n');
        buffer = lines.pop() || '';

        for (const line of lines) {
          if (line.startsWith('data: ')) {
            const data = line.slice(6);
            if (data === '[DONE]') {
              onDone();
              return;
            }
            try {
              const parsed = JSON.parse(data);
              const content = parsed.choices?.[0]?.delta?.content;
              if (content) {
                onChunk(content);
              }
            } catch {
              // Ignore parse errors
            }
          }
        }
      }
      onDone();
    } catch (error) {
      onError(error instanceof Error ? error : new Error('Stream error'));
    }
  },

  // ==================== Convenience Methods ====================

  // Add LiteLLM as a provider (convenience method)
  addLiteLLMProvider: async (
    name: string,
    baseUrl: string,
    apiKey: string,
    models: string[]
  ): Promise<ProviderResponse> => {
    return bifrostApi.addProvider({
      provider: name,
      keys: [{
        name: 'default',
        value: apiKey,
        models,
        weight: 100,
        enabled: true,
      }],
      network_config: {
        base_url: baseUrl,
        default_request_timeout_in_seconds: 30,
        max_retries: 3,
      },
      concurrency_and_buffer_size: {
        concurrency: 100,
        buffer_size: 500,
      },
    });
  },

  // Check if provider exists
  providerExists: async (provider: string): Promise<boolean> => {
    try {
      await bifrostApi.getProvider(provider);
      return true;
    } catch {
      return false;
    }
  },
};

export default bifrostApi;
