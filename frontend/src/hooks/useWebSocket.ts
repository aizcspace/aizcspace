/**
 * WebSocket Hook
 * 用于实时数据推送
 */

import { useEffect, useRef, useState, useCallback } from 'react';

interface WebSocketMessage {
  type: string;
  data: any;
}

interface UseWebSocketOptions {
  url: string;
  onMessage?: (message: WebSocketMessage) => void;
  onOpen?: () => void;
  onClose?: () => void;
  onError?: (error: Event) => void;
  reconnect?: boolean;
  reconnectInterval?: number;
  reconnectAttempts?: number;
}

export function useWebSocket(options: UseWebSocketOptions) {
  const {
    url,
    onMessage,
    onOpen,
    onClose,
    onError,
    reconnect = true,
    reconnectInterval = 3000,
    reconnectAttempts = 5,
  } = options;

  const ws = useRef<WebSocket | null>(null);
  const reconnectCount = useRef(0);
  const reconnectTimer = useRef<NodeJS.Timeout>();
  
  const [isConnected, setIsConnected] = useState(false);
  const [lastMessage, setLastMessage] = useState<WebSocketMessage | null>(null);

  const connect = useCallback(() => {
    try {
      // 获取认证 Token
      const token = localStorage.getItem('access_token') || sessionStorage.getItem('access_token');
      
      // 构建 WebSocket URL (添加 token 作为查询参数)
      const wsUrl = token ? `${url}?token=${token}` : url;
      
      ws.current = new WebSocket(wsUrl);

      ws.current.onopen = () => {
        console.log('WebSocket connected');
        setIsConnected(true);
        reconnectCount.current = 0;
        onOpen?.();
      };

      ws.current.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data) as WebSocketMessage;
          setLastMessage(message);
          onMessage?.(message);
        } catch (error) {
          console.error('Failed to parse WebSocket message:', error);
        }
      };

      ws.current.onclose = () => {
        console.log('WebSocket disconnected');
        setIsConnected(false);
        onClose?.();

        // 自动重连
        if (reconnect && reconnectCount.current < reconnectAttempts) {
          reconnectCount.current++;
          console.log(`Reconnecting... (${reconnectCount.current}/${reconnectAttempts})`);
          
          reconnectTimer.current = setTimeout(() => {
            connect();
          }, reconnectInterval);
        }
      };

      ws.current.onerror = (error) => {
        console.error('WebSocket error:', error);
        onError?.(error);
      };
    } catch (error) {
      console.error('Failed to create WebSocket connection:', error);
    }
  }, [url, onMessage, onOpen, onClose, onError, reconnect, reconnectInterval, reconnectAttempts]);

  const disconnect = useCallback(() => {
    if (reconnectTimer.current) {
      clearTimeout(reconnectTimer.current);
    }
    
    if (ws.current) {
      ws.current.close();
      ws.current = null;
    }
    
    setIsConnected(false);
  }, []);

  const send = useCallback((message: any) => {
    if (ws.current && ws.current.readyState === WebSocket.OPEN) {
      ws.current.send(JSON.stringify(message));
    } else {
      console.warn('WebSocket is not connected');
    }
  }, []);

  useEffect(() => {
    connect();

    return () => {
      disconnect();
    };
  }, [connect, disconnect]);

  return {
    isConnected,
    lastMessage,
    send,
    disconnect,
    reconnect: connect,
  };
}

/**
 * 订单簿 WebSocket Hook
 */
export function useOrderBookWebSocket(pair: string) {
  const [orderBook, setOrderBook] = useState<any>(null);

  const { isConnected, send } = useWebSocket({
    url: `${import.meta.env.VITE_WS_URL || 'ws://localhost:8051'}/ws`,
    onMessage: (message) => {
      if (message.type === 'orderbook' && message.data.pair === pair) {
        setOrderBook(message.data);
      }
    },
    onOpen: () => {
      // 订阅订单簿更新
      send({
        type: 'subscribe',
        channel: 'orderbook',
        pair,
      });
    },
  });

  return {
    orderBook,
    isConnected,
  };
}

/**
 * 交易记录 WebSocket Hook
 */
export function useTradesWebSocket(pair: string) {
  const [trades, setTrades] = useState<any[]>([]);

  const { isConnected, send } = useWebSocket({
    url: `${import.meta.env.VITE_WS_URL || 'ws://localhost:8051'}/ws`,
    onMessage: (message) => {
      if (message.type === 'trade' && message.data.pair === pair) {
        setTrades((prev) => [message.data, ...prev].slice(0, 50));
      }
    },
    onOpen: () => {
      // 订阅交易记录更新
      send({
        type: 'subscribe',
        channel: 'trades',
        pair,
      });
    },
  });

  return {
    trades,
    isConnected,
  };
}

/**
 * 用户订单 WebSocket Hook
 */
export function useUserOrdersWebSocket() {
  const [orders, setOrders] = useState<any[]>([]);

  const { isConnected, send } = useWebSocket({
    url: `${import.meta.env.VITE_WS_URL || 'ws://localhost:8051'}/ws`,
    onMessage: (message) => {
      if (message.type === 'order') {
        // 更新订单状态
        setOrders((prev) => {
          const index = prev.findIndex((o) => o.id === message.data.id);
          if (index >= 0) {
            const newOrders = [...prev];
            newOrders[index] = message.data;
            return newOrders;
          } else {
            return [message.data, ...prev];
          }
        });
      }
    },
    onOpen: () => {
      // 订阅用户订单更新
      send({
        type: 'subscribe',
        channel: 'orders',
      });
    },
  });

  return {
    orders,
    isConnected,
  };
}
