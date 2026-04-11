/**
 * WebSocket Hook - 简化版
 * 用于连接和管理 WebSocket 连接
 */

import { useEffect, useRef, useState } from 'react';
import { wsClient } from '../api/websocket';
import type { WebSocketEventType, Post, Channel, User } from '../types';

interface UseWebSocketOptions {
  token: string;
  onConnect?: () => void;
  onDisconnect?: () => void;
  onError?: (error: Event) => void;
}

export function useWebSocket({ token, onConnect, onDisconnect }: UseWebSocketOptions) {
  const [connected, setConnected] = useState(false);
  const initializedRef = useRef(false);

  useEffect(() => {
    if (!token || initializedRef.current) return;

    initializedRef.current = true;

    // 连接 WebSocket
    wsClient.connect(token);

    // 监听连接成功
    const unsubHello = wsClient.on('hello', () => {
      setConnected(true);
      onConnect?.();
    });

    // 监听断开连接
    const unsubDisconnect = wsClient.on('disconnect', () => {
      setConnected(false);
      onDisconnect?.();
    });

    return () => {
      unsubHello();
      unsubDisconnect();
      wsClient.disconnect();
      initializedRef.current = false;
    };
  }, [token]); // 只依赖 token

  return {
    connected,
    subscribeChannel: wsClient.subscribeChannel.bind(wsClient),
    unsubscribeChannel: wsClient.unsubscribeChannel.bind(wsClient),
    sendTyping: wsClient.sendTyping.bind(wsClient),
    updateStatus: wsClient.updateStatus.bind(wsClient),
  };
}

export default useWebSocket;
