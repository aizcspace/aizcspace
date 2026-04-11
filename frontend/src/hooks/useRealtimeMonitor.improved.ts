import { useEffect, useState, useCallback } from 'react';
import { useQuery } from '@tanstack/react-query';

/**
 * 实时监控 Hook - 改进版
 * 完整实现 WebSocket、轮询 API 和网络统计
 */

interface MonitoringData {
  cpu_usage: number;
  memory_usage: number;
  disk_usage: number;
  network_in: number;
  network_out: number;
  active_connections: number;
  timestamp: string;
}

interface NetworkStats {
  latency: number;
  packet_loss: number;
  bandwidth_usage: number;
  connection_status: 'connected' | 'disconnected' | 'degraded';
}

const WS_URL = import.meta.env.VITE_WS_URL || 'wss://api.aizcspace.com/ws';

export function useRealtimeMonitor() {
  const [wsConnected, setWsConnected] = useState(false);
  const [monitoringData, setMonitoringData] = useState<MonitoringData | null>(null);

  // 使用 React Query 轮询监控数据
  const { data: polledData, isLoading: isPollingLoading } = useQuery({
    queryKey: ['monitoring', 'stats'],
    queryFn: async () => {
      const response = await fetch('/v2/monitoring/stats', {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('access_token')}`,
        },
      });
      if (!response.ok) throw new Error('Failed to fetch monitoring stats');
      return response.json();
    },
    refetchInterval: 5000, // 每 5 秒轮询一次
  });

  // 获取网络统计
  const { data: networkStats } = useQuery({
    queryKey: ['monitoring', 'network'],
    queryFn: async () => {
      const response = await fetch('/v2/monitoring/network', {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('access_token')}`,
        },
      });
      if (!response.ok) throw new Error('Failed to fetch network stats');
      return response.json() as Promise<NetworkStats>;
    },
    refetchInterval: 10000, // 每 10 秒轮询一次
  });

  // 初始化 WebSocket 连接
  useEffect(() => {
    const token = localStorage.getItem('access_token');
    if (!token) return;

    const ws = new WebSocket(`${WS_URL}?token=${token}`);

    ws.onopen = () => {
      console.log('✅ WebSocket connected');
      setWsConnected(true);
    };

    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data) as MonitoringData;
        setMonitoringData(data);
      } catch (error) {
        console.error('Failed to parse WebSocket message:', error);
      }
    };

    ws.onerror = (error) => {
      console.error('❌ WebSocket error:', error);
      setWsConnected(false);
    };

    ws.onclose = () => {
      console.log('❌ WebSocket disconnected');
      setWsConnected(false);
    };

    return () => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.close();
      }
    };
  }, []);

  // 使用 WebSocket 数据，如果不可用则使用轮询数据
  const currentData = monitoringData || polledData;

  return {
    data: currentData,
    networkStats,
    wsConnected,
    isLoading: isPollingLoading && !monitoringData,
  };
}

/**
 * 获取监控数据的 Hook
 */
export function useMonitoringData() {
  return useQuery({
    queryKey: ['monitoring', 'full'],
    queryFn: async () => {
      const response = await fetch('/v2/monitoring/full', {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('access_token')}`,
        },
      });
      if (!response.ok) throw new Error('Failed to fetch monitoring data');
      return response.json();
    },
    refetchInterval: 5000,
  });
}

/**
 * 获取网络统计的 Hook
 */
export function useNetworkStats() {
  return useQuery({
    queryKey: ['monitoring', 'network', 'detailed'],
    queryFn: async () => {
      const response = await fetch('/v2/monitoring/network/detailed', {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('access_token')}`,
        },
      });
      if (!response.ok) throw new Error('Failed to fetch network stats');
      return response.json();
    },
    refetchInterval: 10000,
  });
}
