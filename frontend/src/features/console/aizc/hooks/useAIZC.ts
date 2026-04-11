import { useState, useCallback, useEffect, useRef } from 'react';
import { AIZCApi, AIZCSession, ChatMessage, AIZCTask, WorkbenchResult } from '../services/aizcApi';
import { AIZCWebSocketManager, getGlobalWebSocketManager } from '../services/aizcWebSocket';

export interface UseAIZCOptions {
  workbenchType: string;
  modelPreference?: string;
  autoConnect?: boolean;
}

export interface UseAIZCReturn {
  // 状态
  session: AIZCSession | null;
  isLoading: boolean;
  isConnected: boolean;
  error: Error | null;
  messages: ChatMessage[];
  currentStreamingMessage: string;
  isStreaming: boolean;
  activeTask: AIZCTask | null;

  // 操作方法
  connect: () => Promise<void>;
  disconnect: () => void;
  sendMessage: (message: string, attachments?: ChatMessage['attachments']) => Promise<void>;
  sendStreamMessage: (message: string, attachments?: ChatMessage['attachments']) => Promise<void>;
  cancelStream: () => Promise<void>;
  clearMessages: () => void;
  submitTask: (description: string, strategy?: AIZCTask['strategy'], params?: Record<string, any>) => Promise<AIZCTask>;
  executeCommand: (command: string, payload: Record<string, any>) => Promise<WorkbenchResult>;
  regenerateResponse: () => Promise<void>;
}

/**
 * AIZC Hook - 管理AIZC会话和交互
 */
export function useAIZC(options: UseAIZCOptions): UseAIZCReturn {
  const { workbenchType, modelPreference, autoConnect = false } = options;

  // 状态
  const [session, setSession] = useState<AIZCSession | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [currentStreamingMessage, setCurrentStreamingMessage] = useState('');
  const [isStreaming, setIsStreaming] = useState(false);
  const [activeTask, setActiveTask] = useState<AIZCTask | null>(null);

  // Refs
  const wsManager = useRef<AIZCWebSocketManager>(getGlobalWebSocketManager());
  const lastUserMessage = useRef<string>('');

  // 自动连接
  useEffect(() => {
    if (autoConnect) {
      connect();
    }

    return () => {
      // 清理时不断开会话，允许页面切换后恢复
    };
  }, [autoConnect, workbenchType]);

  // 设置WebSocket回调
  useEffect(() => {
    wsManager.current.setCallbacks({
      onMessage: (message) => {
        setMessages((prev) => [...prev, message]);
        setIsStreaming(false);
        setCurrentStreamingMessage('');
      },
      onStreamChunk: (chunk, isComplete) => {
        if (isComplete) {
          setIsStreaming(false);
          setCurrentStreamingMessage('');
        } else {
          setCurrentStreamingMessage((prev) => prev + chunk);
        }
      },
      onTaskUpdate: (task) => {
        setActiveTask(task);
        if (task.status === 'completed' || task.status === 'failed') {
          setIsLoading(false);
        }
      },
      onError: (err) => {
        setError(err);
        setIsLoading(false);
        setIsStreaming(false);
      },
      onStatusChange: (status) => {
        // WebSocket状态变更
        console.log('[useAIZC] WebSocket status:', status);
      },
    });
  }, []);

  /**
   * 连接到AIZC
   */
  const connect = useCallback(async () => {
    setIsLoading(true);
    setError(null);

    try {
      // 1. 创建会话
      const newSession = await AIZCApi.createSession(workbenchType, modelPreference);
      setSession(newSession);

      // 2. 连接工作台
      await AIZCApi.connectWorkbench(newSession.session_id, workbenchType);

      // 3. 连接WebSocket
      await wsManager.current.connect(newSession.session_id);

      // 4. 加载历史消息
      const history = await AIZCApi.getChatHistory(newSession.session_id, 20);
      setMessages(history);
    } catch (err) {
      const error = err instanceof Error ? err : new Error('Failed to connect to AIZC');
      setError(error);
      throw error;
    } finally {
      setIsLoading(false);
    }
  }, [workbenchType, modelPreference]);

  /**
   * 断开连接
   */
  const disconnect = useCallback(async () => {
    if (session) {
      try {
        await AIZCApi.disconnectWorkbench(session.session_id, workbenchType);
        await AIZCApi.deleteSession(session.session_id);
      } catch (err) {
        console.error('Failed to disconnect:', err);
      }
    }

    wsManager.current.disconnect();
    setSession(null);
    setMessages([]);
    setActiveTask(null);
  }, [session, workbenchType]);

  /**
   * 发送消息（非流式）
   */
  const sendMessage = useCallback(
    async (message: string, attachments?: ChatMessage['attachments']) => {
      if (!session) {
        throw new Error('Not connected to AIZC');
      }

      setIsLoading(true);
      setError(null);
      lastUserMessage.current = message;

      // 添加用户消息到列表
      const userMessage: ChatMessage = {
        role: 'user',
        content: message,
        attachments,
        timestamp: Date.now(),
      };
      setMessages((prev) => [...prev, userMessage]);

      try {
        const response = await AIZCApi.sendMessage(session.session_id, message, attachments);
        setMessages((prev) => [...prev, response]);
      } catch (err) {
        const error = err instanceof Error ? err : new Error('Failed to send message');
        setError(error);
        throw error;
      } finally {
        setIsLoading(false);
      }
    },
    [session]
  );

  /**
   * 发送流式消息
   */
  const sendStreamMessage = useCallback(
    async (message: string, attachments?: ChatMessage['attachments']) => {
      if (!session) {
        throw new Error('Not connected to AIZC');
      }

      setIsStreaming(true);
      setError(null);
      lastUserMessage.current = message;

      // 添加用户消息到列表
      const userMessage: ChatMessage = {
        role: 'user',
        content: message,
        attachments,
        timestamp: Date.now(),
      };
      setMessages((prev) => [...prev, userMessage]);

      try {
        await wsManager.current.sendStreamMessage(message, attachments);
      } catch (err) {
        const error = err instanceof Error ? err : new Error('Failed to send stream message');
        setError(error);
        setIsStreaming(false);
        throw error;
      }
    },
    [session]
  );

  /**
   * 取消流式响应
   */
  const cancelStream = useCallback(async () => {
    await wsManager.current.cancelStream();
    setIsStreaming(false);
    setCurrentStreamingMessage('');
  }, []);

  /**
   * 清空消息
   */
  const clearMessages = useCallback(() => {
    setMessages([]);
    setCurrentStreamingMessage('');
  }, []);

  /**
   * 提交任务
   */
  const submitTask = useCallback(
    async (description: string, strategy: AIZCTask['strategy'] = 'auto', params?: Record<string, any>) => {
      if (!session) {
        throw new Error('Not connected to AIZC');
      }

      setIsLoading(true);
      setError(null);

      try {
        const task = await AIZCApi.submitTask(session.session_id, description, strategy, params);
        setActiveTask(task);

        // 订阅任务更新
        await wsManager.current.subscribeTask(task.task_id);

        return task;
      } catch (err) {
        const error = err instanceof Error ? err : new Error('Failed to submit task');
        setError(error);
        throw error;
      } finally {
        setIsLoading(false);
      }
    },
    [session]
  );

  /**
   * 执行工作台命令
   */
  const executeCommand = useCallback(
    async (command: string, payload: Record<string, any>) => {
      if (!session) {
        throw new Error('Not connected to AIZC');
      }

      setIsLoading(true);
      setError(null);

      try {
        const result = await AIZCApi.executeCommand(session.session_id, workbenchType, command, payload);
        return result;
      } catch (err) {
        const error = err instanceof Error ? err : new Error('Failed to execute command');
        setError(error);
        throw error;
      } finally {
        setIsLoading(false);
      }
    },
    [session, workbenchType]
  );

  /**
   * 重新生成响应
   */
  const regenerateResponse = useCallback(async () => {
    if (!session || !lastUserMessage.current) {
      throw new Error('No previous message to regenerate');
    }

    // 移除最后一条助手消息
    setMessages((prev) => {
      const lastIndex = prev.length - 1;
      if (prev[lastIndex]?.role === 'assistant') {
        return prev.slice(0, lastIndex);
      }
      return prev;
    });

    // 重新发送
    await sendStreamMessage(lastUserMessage.current);
  }, [session, sendStreamMessage]);

  return {
    session,
    isLoading,
    isConnected: !!session && wsManager.current.getStatus() === 'connected',
    error,
    messages,
    currentStreamingMessage,
    isStreaming,
    activeTask,
    connect,
    disconnect,
    sendMessage,
    sendStreamMessage,
    cancelStream,
    clearMessages,
    submitTask,
    executeCommand,
    regenerateResponse,
  };
}

export default useAIZC;
