import { useEffect, useRef, useState, useCallback } from 'react';
import { useToast } from '@/hooks/use-toast';

export type WebSocketMessageType =
  | 'notification'
  | 'message'
  | 'post_update'
  | 'comment'
  | 'typing'
  | 'ping'
  | 'pong';

export interface WebSocketMessage {
  type: WebSocketMessageType;
  user_id?: string;
  data: unknown;
  timestamp: string;
}

export interface NotificationData {
  id: string;
  type: string;
  title: string;
  content: string;
  target_id: string;
  created_at: string;
}

export interface MessageData {
  id: string;
  sender_id: string;
  sender_name: string;
  content: string;
  created_at: string;
}

export interface PostUpdateData {
  post_id: string;
  action: 'created' | 'updated' | 'deleted';
  title: string;
  author_id: string;
  updated_at: string;
}

export interface CommentData {
  comment_id: string;
  post_id: string;
  author_id: string;
  author_name: string;
  content: string;
  parent_id?: string;
  created_at: string;
}

interface UseWebSocketOptions {
  userId: string;
  onNotification?: (data: NotificationData) => void;
  onMessage?: (data: MessageData) => void;
  onPostUpdate?: (data: PostUpdateData) => void;
  onComment?: (data: CommentData) => void;
  onConnect?: () => void;
  onDisconnect?: () => void;
  onError?: (error: Event) => void;
  reconnectInterval?: number;
  maxReconnectAttempts?: number;
}

export function useWebSocket(options: UseWebSocketOptions) {
  const {
    userId,
    onNotification,
    onMessage,
    onPostUpdate,
    onComment,
    onConnect,
    onDisconnect,
    onError,
    reconnectInterval = 3000,
    maxReconnectAttempts = 5,
  } = options;

  const [isConnected, setIsConnected] = useState(false);
  const [reconnectAttempts, setReconnectAttempts] = useState(0);
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<NodeJS.Timeout | null>(null);
  const pingIntervalRef = useRef<NodeJS.Timeout | null>(null);
  const { toast } = useToast();

  const connect = useCallback(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      return;
    }

    const wsUrl = `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}/api/v1/forum/ws?user_id=${userId}`;

    try {
      const ws = new WebSocket(wsUrl);
      wsRef.current = ws;

      ws.onopen = () => {
        setIsConnected(true);
        setReconnectAttempts(0);
        onConnect?.();

        // Start ping interval
        pingIntervalRef.current = setInterval(() => {
          if (ws.readyState === WebSocket.OPEN) {
            ws.send(JSON.stringify({ type: 'ping', timestamp: new Date().toISOString() }));
          }
        }, 30000);
      };

      ws.onmessage = (event) => {
        try {
          const message: WebSocketMessage = JSON.parse(event.data);

          switch (message.type) {
            case 'notification':
              onNotification?.(message.data as NotificationData);
              break;
            case 'message':
              onMessage?.(message.data as MessageData);
              break;
            case 'post_update':
              onPostUpdate?.(message.data as PostUpdateData);
              break;
            case 'comment':
              onComment?.(message.data as CommentData);
              break;
            case 'pong':
              // Pong received, connection is alive
              break;
          }
        } catch (error) {
          console.error('Failed to parse WebSocket message:', error);
        }
      };

      ws.onclose = () => {
        setIsConnected(false);
        onDisconnect?.();

        // Clear ping interval
        if (pingIntervalRef.current) {
          clearInterval(pingIntervalRef.current);
          pingIntervalRef.current = null;
        }

        // Attempt reconnection
        if (reconnectAttempts < maxReconnectAttempts) {
          reconnectTimeoutRef.current = setTimeout(() => {
            setReconnectAttempts((prev) => prev + 1);
            connect();
          }, reconnectInterval);
        } else {
          toast({
            title: '连接失败',
            description: '无法连接到实时通知服务，请刷新页面重试',
            variant: 'destructive',
          });
        }
      };

      ws.onerror = (error) => {
        console.error('WebSocket error:', error);
        onError?.(error);
      };
    } catch (error) {
      console.error('Failed to create WebSocket connection:', error);
    }
  }, [userId, onNotification, onMessage, onPostUpdate, onComment, onConnect, onDisconnect, onError, reconnectAttempts, maxReconnectAttempts, reconnectInterval, toast]);

  const disconnect = useCallback(() => {
    if (reconnectTimeoutRef.current) {
      clearTimeout(reconnectTimeoutRef.current);
      reconnectTimeoutRef.current = null;
    }

    if (pingIntervalRef.current) {
      clearInterval(pingIntervalRef.current);
      pingIntervalRef.current = null;
    }

    if (wsRef.current) {
      wsRef.current.close();
      wsRef.current = null;
    }
  }, []);

  const sendMessage = useCallback((message: Omit<WebSocketMessage, 'timestamp'>) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({
        ...message,
        timestamp: new Date().toISOString(),
      }));
      return true;
    }
    return false;
  }, []);

  // Connect on mount
  useEffect(() => {
    if (userId) {
      connect();
    }

    return () => {
      disconnect();
    };
  }, [userId, connect, disconnect]);

  return {
    isConnected,
    reconnectAttempts,
    connect,
    disconnect,
    sendMessage,
  };
}

// Hook for notifications
export function useForumNotifications(userId: string) {
  const [notifications, setNotifications] = useState<NotificationData[]>([]);
  const [unreadCount, setUnreadCount] = useState(0);
  const { toast } = useToast();

  const handleNotification = useCallback((data: NotificationData) => {
    setNotifications((prev) => [data, ...prev]);
    setUnreadCount((prev) => prev + 1);

    // Show toast notification
    toast({
      title: data.title,
      description: data.content,
    });
  }, [toast]);

  const handleMessage = useCallback((data: MessageData) => {
    setUnreadCount((prev) => prev + 1);

    toast({
      title: `新消息来自 ${data.sender_name}`,
      description: data.content.slice(0, 50) + (data.content.length > 50 ? '...' : ''),
    });
  }, [toast]);

  const { isConnected } = useWebSocket({
    userId,
    onNotification: handleNotification,
    onMessage: handleMessage,
  });

  const markAsRead = useCallback(() => {
    setUnreadCount(0);
  }, []);

  return {
    notifications,
    unreadCount,
    isConnected,
    markAsRead,
  };
}
