/**
 * Chat Store
 * Global state management for AI chat
 */

import { create } from 'zustand';
import type { Conversation, ChatMessage, ChatModel, ChatSettings } from '@types/chat';
import chatService from '@services/ai/chatService';
import { storage } from '@utils/storage';
import { STORAGE_KEYS } from '@config/constants';

interface ChatStore {
  // State
  conversations: Conversation[];
  currentConversation: Conversation | null;
  isLoading: boolean;
  isStreaming: boolean;
  error: string | null;
  settings: ChatSettings;

  // Actions
  setConversations: (conversations: Conversation[]) => void;
  setCurrentConversation: (conversation: Conversation | null) => void;
  setLoading: (isLoading: boolean) => void;
  setStreaming: (isStreaming: boolean) => void;
  setError: (error: string | null) => void;
  setSettings: (settings: Partial<ChatSettings>) => void;

  // Async Actions
  loadConversations: () => Promise<void>;
  createConversation: (model?: ChatModel) => Conversation;
  sendMessage: (content: string, onChunk?: (chunk: string) => void) => Promise<void>;
  deleteConversation: (conversationId: string) => Promise<void>;
  clearHistory: () => Promise<void>;
}

const DEFAULT_SETTINGS: ChatSettings = {
  defaultModel: 'gpt-3.5-turbo',
  temperature: 0.7,
  maxTokens: 2000,
  streamEnabled: true,
};

export const useChatStore = create<ChatStore>((set, get) => ({
  // Initial State
  conversations: [],
  currentConversation: null,
  isLoading: false,
  isStreaming: false,
  error: null,
  settings: DEFAULT_SETTINGS,

  // Setters
  setConversations: (conversations) => set({ conversations }),
  setCurrentConversation: (conversation) => set({ currentConversation: conversation }),
  setLoading: (isLoading) => set({ isLoading }),
  setStreaming: (isStreaming) => set({ isStreaming }),
  setError: (error) => set({ error }),
  setSettings: (newSettings) =>
    set((state) => ({
      settings: { ...state.settings, ...newSettings },
    })),

  // Load conversations from storage
  loadConversations: async () => {
    try {
      const conversations = await storage.getItem<Conversation[]>(STORAGE_KEYS.CHAT_HISTORY);
      if (conversations) {
        set({ conversations });
      }
    } catch (error) {
      console.error('Failed to load conversations:', error);
    }
  },

  // Create new conversation
  createConversation: (model = 'gpt-3.5-turbo') => {
    const conversation: Conversation = {
      id: Date.now().toString(),
      title: 'New Conversation',
      messages: [],
      model,
      createdAt: Date.now(),
      updatedAt: Date.now(),
      totalCost: 0,
      totalTokens: 0,
    };

    set((state) => ({
      conversations: [conversation, ...state.conversations],
      currentConversation: conversation,
    }));

    // Save to storage
    storage.setItem(STORAGE_KEYS.CHAT_HISTORY, get().conversations);

    return conversation;
  },

  // Send message
  sendMessage: async (content, onChunk) => {
    const { currentConversation, settings } = get();

    if (!currentConversation) {
      throw new Error('No active conversation');
    }

    try {
      set({ isLoading: true, error: null });

      // Add user message
      const userMessage: ChatMessage = {
        id: Date.now().toString(),
        role: 'user',
        content,
        timestamp: Date.now(),
      };

      const updatedMessages = [...currentConversation.messages, userMessage];

      // Update conversation with user message
      const updatedConversation = {
        ...currentConversation,
        messages: updatedMessages,
        updatedAt: Date.now(),
      };

      set({ currentConversation: updatedConversation });

      // Prepare request
      const request = {
        model: currentConversation.model,
        messages: updatedMessages.map((msg) => ({
          role: msg.role,
          content: msg.content,
        })),
        temperature: settings.temperature,
        maxTokens: settings.maxTokens,
      };

      if (settings.streamEnabled && onChunk) {
        // Streaming response
        set({ isStreaming: true });

        let assistantContent = '';
        const assistantMessage: ChatMessage = {
          id: (Date.now() + 1).toString(),
          role: 'assistant',
          content: '',
          timestamp: Date.now(),
          model: currentConversation.model,
        };

        await chatService.sendMessageStream(
          request,
          (chunk) => {
            assistantContent += chunk;
            assistantMessage.content = assistantContent;

            const messages = [...updatedMessages, assistantMessage];
            set({
              currentConversation: {
                ...updatedConversation,
                messages,
              },
            });

            onChunk(chunk);
          },
          (response) => {
            // Stream complete
            assistantMessage.tokens = response.usage.totalTokens;
            assistantMessage.cost = response.cost;

            const finalConversation = {
              ...updatedConversation,
              messages: [...updatedMessages, assistantMessage],
              totalTokens: updatedConversation.totalTokens + response.usage.totalTokens,
              totalCost: updatedConversation.totalCost + response.cost,
              updatedAt: Date.now(),
            };

            set({
              currentConversation: finalConversation,
              isStreaming: false,
              isLoading: false,
            });

            // Update conversations list
            const conversations = get().conversations.map((conv) =>
              conv.id === finalConversation.id ? finalConversation : conv
            );
            set({ conversations });

            // Save to storage
            storage.setItem(STORAGE_KEYS.CHAT_HISTORY, conversations);
          },
          (error) => {
            set({
              error: error.message,
              isStreaming: false,
              isLoading: false,
            });
          }
        );
      } else {
        // Non-streaming response
        const response = await chatService.sendMessage(request);

        const assistantMessage: ChatMessage = {
          id: (Date.now() + 1).toString(),
          role: 'assistant',
          content: response.choices[0].message.content,
          timestamp: Date.now(),
          model: currentConversation.model,
          tokens: response.usage.totalTokens,
          cost: response.cost,
        };

        const finalConversation = {
          ...updatedConversation,
          messages: [...updatedMessages, assistantMessage],
          totalTokens: updatedConversation.totalTokens + response.usage.totalTokens,
          totalCost: updatedConversation.totalCost + response.cost,
          updatedAt: Date.now(),
        };

        set({
          currentConversation: finalConversation,
          isLoading: false,
        });

        // Update conversations list
        const conversations = get().conversations.map((conv) =>
          conv.id === finalConversation.id ? finalConversation : conv
        );
        set({ conversations });

        // Save to storage
        storage.setItem(STORAGE_KEYS.CHAT_HISTORY, conversations);
      }
    } catch (error) {
      set({
        error: error instanceof Error ? error.message : 'Failed to send message',
        isLoading: false,
        isStreaming: false,
      });
      throw error;
    }
  },

  // Delete conversation
  deleteConversation: async (conversationId) => {
    try {
      const conversations = get().conversations.filter((conv) => conv.id !== conversationId);
      set({ conversations });

      if (get().currentConversation?.id === conversationId) {
        set({ currentConversation: null });
      }

      // Save to storage
      await storage.setItem(STORAGE_KEYS.CHAT_HISTORY, conversations);
    } catch (error) {
      console.error('Failed to delete conversation:', error);
      throw error;
    }
  },

  // Clear all history
  clearHistory: async () => {
    try {
      set({
        conversations: [],
        currentConversation: null,
      });

      await storage.removeItem(STORAGE_KEYS.CHAT_HISTORY);
    } catch (error) {
      console.error('Failed to clear history:', error);
      throw error;
    }
  },
}));
