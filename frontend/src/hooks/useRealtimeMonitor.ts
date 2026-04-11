import { useState, useEffect, useRef, useCallback } from 'react';
import { useQuery } from '@tanstack/react-query';

export interface RealtimeMinerStatus {
  miner_address: string;
  latency_ms: number;
  workload_percent: number;
  online: boolean;
  gpu_utilization: number;
  gpu_temperature: number;
  available_memory_gb: number;
  active_tasks: number;
  queue_length: number;
  last_heartbeat: number;
  timestamp: number;
}

export interface RealtimeTaskStatus {
  task_id: string;
  status: number;
  miner_address: string;
  progress_percent: number;
  estimated_completion_time: number;
  timestamp: number;
}

export interface RealtimeNetworkStats {
  total_miners: number;
  online_miners: number;
  total_tasks: number;
  active_tasks: number;
  avg_latency_ms: number;
  avg_workload_percent: number;
  timestamp: number;
}

/**
 * WebSocket实时监控Hook
 */
export function useRealtimeMonitor(
  minerAddress?: string,
  options: {
    enabled?: boolean;
    reconnectInterval?: number;
    heartbeatInterval?: number;
  } = {}
) {
  const {
    enabled = true,
    reconnectInterval = 5000,
    heartbeatInterval = 30000,
  } = options;

  const [minerStatus, setMinerStatus] = useState<RealtimeMinerStatus | null>(null);
  const [taskStatuses, setTaskStatuses] = useState<Map<string, RealtimeTaskStatus>>(new Map());
  const [networkStats, setNetworkStats] = useState<RealtimeNetworkStats | null>(null);
  const [isConnected, setIsConnected] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<NodeJS.Timeout | null>(null);
  const heartbeatIntervalRef = useRef<NodeJS.Timeout | null>(null);

  const connect = useCallback(() => {
    if (!enabled) return;

    try {
      // TODO: 从配置获取WebSocket URL
      const wsUrl = import.meta.env.VITE_WS_URL || 'ws://localhost:8080';
      const url = minerAddress
        ? `${wsUrl}/power/miner/${minerAddress}/realtime`
        : `${wsUrl}/power/network/realtime`;

      const ws = new WebSocket(url);

      ws.onopen = () => {
        console.log('WebSocket connected');
        setIsConnected(true);
        setError(null);

        // 发送订阅消息
        ws.send(JSON.stringify({
          type: 'subscribe',
          miner_address: minerAddress,
        }));

        // 启动心跳
        heartbeatIntervalRef.current = setInterval(() => {
          if (ws.readyState === WebSocket.OPEN) {
            ws.send(JSON.stringify({ type: 'ping' }));
          }
        }, heartbeatInterval);
      };

      ws.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);

          switch (data.type) {
            case 'miner_status':
              setMinerStatus(data.payload);
              break;
            case 'task_status':
              setTaskStatuses((prev) => {
                const newMap = new Map(prev);
                newMap.set(data.payload.task_id, data.payload);
                return newMap;
              });
              break;
            case 'network_stats':
              setNetworkStats(data.payload);
              break;
            case 'pong':
              // 心跳响应
              break;
            default:
              console.warn('Unknown message type:', data.type);
          }
        } catch (err) {
          console.error('Failed to parse WebSocket message:', err);
        }
      };

      ws.onerror = (event) => {
        console.error('WebSocket error:', event);
        setError(new Error('WebSocket connection error'));
        setIsConnected(false);
      };

      ws.onclose = () => {
        console.log('WebSocket disconnected');
        setIsConnected(false);

        // 清理心跳
        if (heartbeatIntervalRef.current) {
          clearInterval(heartbeatIntervalRef.current);
          heartbeatIntervalRef.current = null;
        }

        // 尝试重连
        if (enabled) {
          reconnectTimeoutRef.current = setTimeout(() => {
            connect();
          }, reconnectInterval);
        }
      };

      wsRef.current = ws;
    } catch (err) {
      console.error('Failed to create WebSocket:', err);
      setError(err instanceof Error ? err : new Error('Failed to create WebSocket'));
    }
  }, [enabled, minerAddress, reconnectInterval, heartbeatInterval]);

  const disconnect = useCallback(() => {
    if (wsRef.current) {
      wsRef.current.close();
      wsRef.current = null;
    }
    if (reconnectTimeoutRef.current) {
      clearTimeout(reconnectTimeoutRef.current);
      reconnectTimeoutRef.current = null;
    }
    if (heartbeatIntervalRef.current) {
      clearInterval(heartbeatIntervalRef.current);
      heartbeatIntervalRef.current = null;
    }
    setIsConnected(false);
  }, []);

  useEffect(() => {
    if (enabled) {
      connect();
    }

    return () => {
      disconnect();
    };
  }, [enabled, connect, disconnect]);

  const sendMessage = useCallback((message: any) => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(message));
    }
  }, []);

  return {
    minerStatus,
    taskStatuses: Array.from(taskStatuses.values()),
    networkStats,
    isConnected,
    error,
    connect,
    disconnect,
    sendMessage,
  };
}

/**
 * 使用轮询方式的实时监控Hook（作为WebSocket的降级方案）
 */
export function useRealtimeMonitorPolling(
  minerAddress?: string,
  options: {
    enabled?: boolean;
    interval?: number;
  } = {}
) {
  const { enabled = true, interval = 5000 } = options;

  const { data: minerStatus } = useQuery({
    queryKey: ['realtime-miner-status', minerAddress],
    queryFn: async () => {
      // TODO: 实现轮询API
      const response = await fetch(
        `/api/v1/aptos/power/routing/miner-status/${encodeURIComponent(minerAddress || '')}`
      );
      return response.json();
    },
    enabled: enabled && !!minerAddress,
    refetchInterval: interval,
  });

  const { data: networkStats } = useQuery({
    queryKey: ['realtime-network-stats'],
    queryFn: async () => {
      // TODO: 实现网络统计API
      const response = await fetch('/api/v1/aptos/power/routing/stats');
      return response.json();
    },
    enabled,
    refetchInterval: interval,
  });

  return {
    minerStatus,
    networkStats,
    isConnected: true, // 轮询方式总是"连接"的
    error: null,
  };
}
