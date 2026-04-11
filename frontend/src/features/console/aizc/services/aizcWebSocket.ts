// AIZC WebSocket Manager - 流式响应管理
// 管理WebSocket连接，支持流式聊天、任务执行等

import { ChatMessage, AIZCTask, TaskResult } from './aizcApi';

type WebSocketStatus = 'connecting' | 'connected' | 'disconnected' | 'error';

interface WebSocketCallbacks {
  onMessage?: (message: ChatMessage) => void;
  onStreamChunk?: (chunk: string, isComplete: boolean) => void;
  onTaskUpdate?: (task: AIZCTask) => void;
  onError?: (error: Error) => void;
  onStatusChange?: (status: WebSocketStatus) => void;
}

interface StreamResponse {
  type: 'chunk' | 'complete' | 'error';
  data?: string;
  error?: string;
  message?: ChatMessage;
}

/**
 * AIZC WebSocket管理器
 */
export class AIZCWebSocketManager {
  private ws: WebSocket | null = null;
  private sessionId: string | null = null;
  private callbacks: WebSocketCallbacks = {};
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectDelay = 1000;
  private messageQueue: string[] = [];
  private status: WebSocketStatus = 'disconnected';
  private pingInterval: NodeJS.Timeout | null = null;
  private wsUrl: string;

  constructor(wsUrl?: string) {
    // 从HTTP URL转换为WebSocket URL
    const baseUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8051';
    this.wsUrl = wsUrl || `${baseUrl}/ws/aizc`;
  }

  /**
   * 设置回调函数
   */
  setCallbacks(callbacks: WebSocketCallbacks): void {
    this.callbacks = { ...this.callbacks, ...callbacks };
  }

  /**
   * 获取当前连接状态
   */
  getStatus(): WebSocketStatus {
    return this.status;
  }

  /**
   * 连接到WebSocket
   */
  connect(sessionId: string): Promise<void> {
    return new Promise((resolve, reject) => {
      if (this.ws?.readyState === WebSocket.OPEN) {
        resolve();
        return;
      }

      this.sessionId = sessionId;
      this.updateStatus('connecting');

      try {
        const url = `${this.wsUrl}?session_id=${sessionId}`;
        this.ws = new WebSocket(url);

        this.ws.onopen = () => {
          console.log('[AIZC WebSocket] Connected');
          this.updateStatus('connected');
          this.reconnectAttempts = 0;

          // 发送队列中的消息
          while (this.messageQueue.length > 0) {
            const msg = this.messageQueue.shift();
            if (msg) this.sendRaw(msg);
          }

          // 启动心跳
          this.startPing();

          resolve();
        };

        this.ws.onmessage = (event) => {
          this.handleMessage(event.data);
        };

        this.ws.onerror = (error) => {
          console.error('[AIZC WebSocket] Error:', error);
          this.updateStatus('error');
          this.callbacks.onError?.(new Error('WebSocket error'));
          reject(error);
        };

        this.ws.onclose = (event) => {
          console.log('[AIZC WebSocket] Closed:', event.code, event.reason);
          this.updateStatus('disconnected');
          this.stopPing();

          // 自动重连
          if (this.reconnectAttempts < this.maxReconnectAttempts) {
            this.reconnectAttempts++;
            const delay = this.reconnectDelay * this.reconnectAttempts;
            console.log(`[AIZC WebSocket] Reconnecting in ${delay}ms... (attempt ${this.reconnectAttempts})`);
            setTimeout(() => {
              if (this.sessionId) {
                this.connect(this.sessionId).catch(console.error);
              }
            }, delay);
          }
        };
      } catch (error) {
        this.updateStatus('error');
        reject(error);
      }
    });
  }

  /**
   * 断开连接
   */
  disconnect(): void {
    this.stopPing();
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
    this.sessionId = null;
    this.updateStatus('disconnected');
  }

  /**
   * 发送流式聊天消息
   */
  async sendStreamMessage(
    message: string,
    attachments?: Array<{ type: string; name: string; content: string }>
  ): Promise<void> {
    const payload = {
      type: 'chat_stream',
      data: {
        role: 'user',
        content: message,
        attachments,
        timestamp: Date.now(),
      },
    };

    await this.send(JSON.stringify(payload));
  }

  /**
   * 执行流式命令
   */
  async executeStreamCommand(
    workbenchType: string,
    command: string,
    payload: Record<string, any>
  ): Promise<void> {
    const data = {
      type: 'execute_stream',
      data: {
        workbench_type: workbenchType,
        command,
        payload,
        timeout_seconds: 60,
      },
    };

    await this.send(JSON.stringify(data));
  }

  /**
   * 订阅任务更新
   */
  async subscribeTask(taskId: string): Promise<void> {
    const data = {
      type: 'subscribe_task',
      data: { task_id: taskId },
    };

    await this.send(JSON.stringify(data));
  }

  /**
   * 取消正在进行的流式请求
   */
  async cancelStream(): Promise<void> {
    const data = {
      type: 'cancel',
      data: {},
    };

    await this.send(JSON.stringify(data));
  }

  /**
   * 发送原始消息
   */
  private sendRaw(data: string): void {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(data);
    }
  }

  /**
   * 发送消息（带队列）
   */
  private async send(data: string): Promise<void> {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.sendRaw(data);
    } else {
      // 如果未连接，加入队列
      this.messageQueue.push(data);

      // 尝试连接
      if (this.sessionId && this.status === 'disconnected') {
        await this.connect(this.sessionId);
      }
    }
  }

  /**
   * 处理收到的消息
   */
  private handleMessage(data: string): void {
    try {
      const response: StreamResponse = JSON.parse(data);

      switch (response.type) {
        case 'chunk':
          // 流式数据块
          if (response.data !== undefined) {
            this.callbacks.onStreamChunk?.(response.data, false);
          }
          break;

        case 'complete':
          // 流完成
          if (response.message) {
            this.callbacks.onMessage?.(response.message);
          }
          if (response.data !== undefined) {
            this.callbacks.onStreamChunk?.(response.data, true);
          }
          break;

        case 'error':
          // 错误
          this.callbacks.onError?.(new Error(response.error || 'Unknown error'));
          break;

        default:
          console.warn('[AIZC WebSocket] Unknown message type:', response.type);
      }
    } catch (error) {
      console.error('[AIZC WebSocket] Failed to parse message:', error);
    }
  }

  /**
   * 更新状态
   */
  private updateStatus(status: WebSocketStatus): void {
    this.status = status;
    this.callbacks.onStatusChange?.(status);
  }

  /**
   * 启动心跳
   */
  private startPing(): void {
    this.pingInterval = setInterval(() => {
      if (this.ws?.readyState === WebSocket.OPEN) {
        this.sendRaw(JSON.stringify({ type: 'ping', data: {} }));
      }
    }, 30000); // 30秒心跳
  }

  /**
   * 停止心跳
   */
  private stopPing(): void {
    if (this.pingInterval) {
      clearInterval(this.pingInterval);
      this.pingInterval = null;
    }
  }
}

// 单例实例
let globalWebSocketManager: AIZCWebSocketManager | null = null;

/**
 * 获取全局WebSocket管理器
 */
export function getGlobalWebSocketManager(): AIZCWebSocketManager {
  if (!globalWebSocketManager) {
    globalWebSocketManager = new AIZCWebSocketManager();
  }
  return globalWebSocketManager;
}

/**
 * 重置全局WebSocket管理器
 */
export function resetGlobalWebSocketManager(): void {
  if (globalWebSocketManager) {
    globalWebSocketManager.disconnect();
    globalWebSocketManager = null;
  }
}

export default AIZCWebSocketManager;
