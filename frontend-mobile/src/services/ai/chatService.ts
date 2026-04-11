/**
 * Chat Service
 * Handles AI chat interactions
 */

import apiClient from '@services/api/client';
import { API_ENDPOINTS } from '@config/api';
import type {
  ChatCompletionRequest,
  ChatCompletionResponse,
  ChatStreamChunk,
  Conversation,
  ChatMessage,
} from '@types/chat';

class ChatService {
  /**
   * Send chat message (non-streaming)
   */
  async sendMessage(request: ChatCompletionRequest): Promise<ChatCompletionResponse> {
    try {
      const response = await apiClient.post<ChatCompletionResponse>(
        API_ENDPOINTS.chat.completions,
        {
          ...request,
          stream: false,
        }
      );

      return response.data;
    } catch (error) {
      console.error('Failed to send message:', error);
      throw error;
    }
  }

  /**
   * Send chat message with streaming
   */
  async sendMessageStream(
    request: ChatCompletionRequest,
    onChunk: (chunk: string) => void,
    onComplete: (response: ChatCompletionResponse) => void,
    onError: (error: Error) => void
  ): Promise<void> {
    try {
      const response = await fetch(`${API_ENDPOINTS.chat.stream}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          ...request,
          stream: true,
        }),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const reader = response.body?.getReader();
      const decoder = new TextDecoder();

      if (!reader) {
        throw new Error('Response body is not readable');
      }

      let buffer = '';
      let fullContent = '';

      while (true) {
        const { done, value } = await reader.read();

        if (done) {
          break;
        }

        buffer += decoder.decode(value, { stream: true });
        const lines = buffer.split('\n');
        buffer = lines.pop() || '';

        for (const line of lines) {
          if (line.startsWith('data: ')) {
            const data = line.slice(6);

            if (data === '[DONE]') {
              onComplete({
                id: 'stream-complete',
                model: request.model,
                choices: [
                  {
                    message: {
                      role: 'assistant',
                      content: fullContent,
                    },
                    finishReason: 'stop',
                  },
                ],
                usage: {
                  promptTokens: 0,
                  completionTokens: 0,
                  totalTokens: 0,
                },
                cost: 0,
              });
              return;
            }

            try {
              const chunk: ChatStreamChunk = JSON.parse(data);
              const content = chunk.choices[0]?.delta?.content;

              if (content) {
                fullContent += content;
                onChunk(content);
              }
            } catch (parseError) {
              console.error('Failed to parse chunk:', parseError);
            }
          }
        }
      }
    } catch (error) {
      console.error('Stream error:', error);
      onError(error as Error);
    }
  }

  /**
   * Get chat history
   */
  async getChatHistory(): Promise<Conversation[]> {
    try {
      const response = await apiClient.get<Conversation[]>(API_ENDPOINTS.chat.history);
      return response.data;
    } catch (error) {
      console.error('Failed to get chat history:', error);
      throw error;
    }
  }

  /**
   * Delete conversation
   */
  async deleteConversation(conversationId: string): Promise<void> {
    try {
      await apiClient.delete(API_ENDPOINTS.chat.delete(conversationId));
    } catch (error) {
      console.error('Failed to delete conversation:', error);
      throw error;
    }
  }

  /**
   * Calculate message cost
   */
  calculateCost(model: string, tokens: number): number {
    const pricing: Record<string, number> = {
      'gpt-3.5-turbo': 0.1,
      'gpt-4': 1.0,
      'claude-3-sonnet': 0.5,
      'claude-3-opus': 1.5,
      'gemini-pro': 0.3,
    };

    return pricing[model] || 0;
  }

  /**
   * Format conversation for display
   */
  formatConversation(conversation: Conversation): string {
    return conversation.messages
      .map((msg) => `${msg.role}: ${msg.content}`)
      .join('\n\n');
  }
}

export default new ChatService();
