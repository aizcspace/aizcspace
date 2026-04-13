/**
 * Community WebSocket 客户端
 * 实现实时消息推送
 */

import type { WebSocketEvent, WebSocketEventType } from '../types';

type EventHandler = (data: Record<string, unknown>) => void;

export class WebSocketClient {
  private ws: WebSocket | null = null;
  private url: string;
  private reconnectInterval: number = 3000;
  private maxReconnectAttempts: number = 10;
  private reconnectAttempts: number = 0;
  private eventHandlers: Map<WebSocketEventType, Set<EventHandler>> = new Map();
  private messageQueue: string[] = [];
  private isConnected: boolean = false;
  private heartbeatInterval: number | null = null;
  private seq: number = 0;

  constructor(url: string) {
    this.url = url;
  }

  private authToken: string | null = null;

  connect(token: string): void {
    if (this.ws?.readyState === WebSocket.OPEN) {
      return;
    }

    // 安全修复: 不将令牌放在 URL 查询参数中
    // 而是存储起来，在连接成功后通过消息发送
    this.authToken = token;
    this.ws = new WebSocket(this.url);

    this.ws.onopen = () => {
      console.log('[WebSocket] Connected');
      this.isConnected = true;
      this.reconnectAttempts = 0;

      // 安全修复: 连接成功后发送认证消息
      if (this.authToken) {
        this.send({
          action: 'authenticate',
          token: this.authToken,
        });
      }

      this.startHeartbeat();
      this.flushMessageQueue();
      this.emit('hello', {});
    };

    this.ws.onmessage = (event) => {
      try {
        const messages = event.data.split('\n');
        messages.forEach((msg: string) => {
          if (msg.trim()) {
            this.handleMessage(JSON.parse(msg));
          }
        });
      } catch (error) {
        console.error('[WebSocket] Parse error:', error);
      }
    };

    this.ws.onclose = () => {
      console.log('[WebSocket] Disconnected');
      this.isConnected = false;
      this.stopHeartbeat();
      this.attemptReconnect(token);
    };

    this.ws.onerror = (error) => {
      console.error('[WebSocket] Error:', error);
    };
  }

  disconnect(): void {
    this.stopHeartbeat();
    // 安全修复: 断开连接时清除令牌
    this.authToken = null;
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
    this.isConnected = false;
  }

  private attemptReconnect(token: string): void {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.error('[WebSocket] Max reconnection attempts reached');
      return;
    }

    this.reconnectAttempts++;
    console.log(`[WebSocket] Reconnecting... (${this.reconnectAttempts}/${this.maxReconnectAttempts})`);

    setTimeout(() => {
      this.connect(token);
    }, this.reconnectInterval);
  }

  private startHeartbeat(): void {
    this.heartbeatInterval = window.setInterval(() => {
      this.send({ action: 'ping' });
    }, 30000);
  }

  private stopHeartbeat(): void {
    if (this.heartbeatInterval) {
      clearInterval(this.heartbeatInterval);
      this.heartbeatInterval = null;
    }
  }

  private handleMessage(event: WebSocketEvent): void {
    const handlers = this.eventHandlers.get(event.event);
    if (handlers) {
      handlers.forEach((handler) => {
        try {
          handler(event.data);
        } catch (error) {
          console.error('[WebSocket] Handler error:', error);
        }
      });
    }
  }

  private send(data: unknown): void {
    const message = JSON.stringify(data);
    if (this.isConnected && this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(message);
    } else {
      this.messageQueue.push(message);
    }
  }

  private flushMessageQueue(): void {
    while (this.messageQueue.length > 0) {
      const message = this.messageQueue.shift();
      if (message && this.ws?.readyState === WebSocket.OPEN) {
        this.ws.send(message);
      }
    }
  }

  // Public methods
  on(event: WebSocketEventType, handler: EventHandler): () => void {
    if (!this.eventHandlers.has(event)) {
      this.eventHandlers.set(event, new Set());
    }
    this.eventHandlers.get(event)!.add(handler);

    // Return unsubscribe function
    return () => {
      this.eventHandlers.get(event)?.delete(handler);
    };
  }

  off(event: WebSocketEventType, handler: EventHandler): void {
    this.eventHandlers.get(event)?.delete(handler);
  }

  private emit(event: WebSocketEventType, data: Record<string, unknown>): void {
    const handlers = this.eventHandlers.get(event);
    handlers?.forEach((handler) => handler(data));
  }

  // Channel subscription
  subscribeChannel(channelId: string): void {
    this.send({
      action: 'subscribe_channel',
      channel_id: channelId,
    });
  }

  unsubscribeChannel(channelId: string): void {
    this.send({
      action: 'unsubscribe_channel',
      channel_id: channelId,
    });
  }

  // Typing indicator
  sendTyping(channelId: string): void {
    this.send({
      action: 'typing',
      channel_id: channelId,
    });
  }

  // Status change
  updateStatus(status: 'online' | 'away' | 'dnd' | 'offline'): void {
    this.send({
      action: 'status_change',
      status,
    });
  }

  get connected(): boolean {
    return this.isConnected;
  }
}

// Singleton instance
const WS_URL = import.meta.env.VITE_WS_URL || 'ws://localhost:8080/api/v1/community/ws';
export const wsClient = new WebSocketClient(WS_URL);
export default wsClient;
