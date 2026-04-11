import { useState, useEffect, useCallback } from 'react';
import { vertexApi } from '../services/vertexApi';
import type { VertexMarketData, VertexPosition, VertexWalletBalance, VertexLBAProject } from '../services/vertexApi';
import { vertexWallet } from '../services/vertexWallet';
import type { VertexWalletConnection } from '../services/vertexWallet';

export interface UseVertexMarketDataReturn {
  marketData: VertexMarketData[];
  loading: boolean;
  error: string | null;
  refetch: () => Promise<void>;
}

export interface UseVertexWalletReturn {
  connection: VertexWalletConnection | null;
  isConnected: boolean;
  connect: () => Promise<void>;
  disconnect: () => Promise<void>;
  switchNetwork: (chainId: number) => Promise<void>;
  signMessage: (message: string) => Promise<string>;
  sendTransaction: (transaction: any) => Promise<string>;
}

export interface UseVertexPositionsReturn {
  positions: VertexPosition[];
  loading: boolean;
  error: string | null;
  refetch: () => Promise<void>;
}

export interface UseVertexBalancesReturn {
  balances: VertexWalletBalance[];
  loading: boolean;
  error: string | null;
  refetch: () => Promise<void>;
}

export interface UseVertexLBAReturn {
  projects: VertexLBAProject[];
  loading: boolean;
  error: string | null;
  refetch: () => Promise<void>;
  participate: (projectId: string, amount: number) => Promise<void>;
}

// 市场数据 Hook
export function useVertexMarketData(symbol?: string): UseVertexMarketDataReturn {
  const [marketData, setMarketData] = useState<VertexMarketData[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchMarketData = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await vertexApi.getMarketData(symbol);
      setMarketData(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch market data');
    } finally {
      setLoading(false);
    }
  }, [symbol]);

  useEffect(() => {
    fetchMarketData();
  }, [fetchMarketData]);

  return {
    marketData,
    loading,
    error,
    refetch: fetchMarketData
  };
}

// 钱包连接 Hook
export function useVertexWallet(): UseVertexWalletReturn {
  const [connection, setConnection] = useState<VertexWalletConnection | null>(null);
  const [isConnected, setIsConnected] = useState(false);

  useEffect(() => {
    // 初始化钱包
    vertexWallet.initializeWallet().then(() => {
      const conn = vertexWallet.getConnection();
      setConnection(conn);
      setIsConnected(!!conn);
    });

    // 设置事件监听器
    vertexWallet.setupWalletEventListeners();
  }, []);

  const connect = useCallback(async () => {
    try {
      const conn = await vertexWallet.connectWallet();
      setConnection(conn);
      setIsConnected(true);
    } catch (error) {
      console.error('Failed to connect wallet:', error);
      throw error;
    }
  }, []);

  const disconnect = useCallback(async () => {
    try {
      await vertexWallet.disconnectWallet();
      setConnection(null);
      setIsConnected(false);
    } catch (error) {
      console.error('Failed to disconnect wallet:', error);
    }
  }, []);

  const switchNetwork = useCallback(async (chainId: number) => {
    try {
      await vertexWallet.switchNetwork(chainId);
      const conn = vertexWallet.getConnection();
      if (conn) {
        setConnection(conn);
      }
    } catch (error) {
      console.error('Failed to switch network:', error);
      throw error;
    }
  }, []);

  const signMessage = useCallback(async (message: string) => {
    try {
      return await vertexWallet.signMessage(message);
    } catch (error) {
      console.error('Failed to sign message:', error);
      throw error;
    }
  }, []);

  const sendTransaction = useCallback(async (transaction: any) => {
    try {
      return await vertexWallet.sendTransaction(transaction);
    } catch (error) {
      console.error('Failed to send transaction:', error);
      throw error;
    }
  }, []);

  return {
    connection,
    isConnected,
    connect,
    disconnect,
    switchNetwork,
    signMessage,
    sendTransaction
  };
}

// 持仓 Hook
export function useVertexPositions(address?: string): UseVertexPositionsReturn {
  const [positions, setPositions] = useState<VertexPosition[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchPositions = useCallback(async () => {
    if (!address) return;
    
    try {
      setLoading(true);
      setError(null);
      const data = await vertexApi.getPositions(address);
      setPositions(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch positions');
    } finally {
      setLoading(false);
    }
  }, [address]);

  useEffect(() => {
    fetchPositions();
  }, [fetchPositions]);

  return {
    positions,
    loading,
    error,
    refetch: fetchPositions
  };
}

// 余额 Hook
export function useVertexBalances(address?: string): UseVertexBalancesReturn {
  const [balances, setBalances] = useState<VertexWalletBalance[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchBalances = useCallback(async () => {
    if (!address) return;
    
    try {
      setLoading(true);
      setError(null);
      const data = await vertexApi.getWalletBalances(address);
      setBalances(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch balances');
    } finally {
      setLoading(false);
    }
  }, [address]);

  useEffect(() => {
    fetchBalances();
  }, [fetchBalances]);

  return {
    balances,
    loading,
    error,
    refetch: fetchBalances
  };
}

// LBA 项目 Hook
export function useVertexLBA(
  page: number = 1,
  limit: number = 20,
  status?: string,
  category?: string
): UseVertexLBAReturn {
  const [projects, setProjects] = useState<VertexLBAProject[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchProjects = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await vertexApi.getLBAProjects(page, limit, status, category);
      setProjects(data.items);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch LBA projects');
    } finally {
      setLoading(false);
    }
  }, [page, limit, status, category]);

  useEffect(() => {
    fetchProjects();
  }, [fetchProjects]);

  const participate = useCallback(async (projectId: string, amount: number) => {
    try {
      const connection = vertexWallet.getConnection();
      if (!connection) {
        throw new Error('Wallet not connected');
      }

      // 签名消息
      const message = `Participate in LBA project ${projectId} with amount ${amount}`;
      const signature = await vertexWallet.signMessage(message);

      // 参与项目
      await vertexApi.participateInLBA(projectId, connection.address, amount, signature);
      
      // 刷新项目列表
      await fetchProjects();
    } catch (err) {
      console.error('Failed to participate in LBA:', err);
      throw err;
    }
  }, [fetchProjects]);

  return {
    projects,
    loading,
    error,
    refetch: fetchProjects,
    participate
  };
}

// 组合 Hook - 获取完整的 VERTEX 数据
export function useVertexData(address?: string) {
  const wallet = useVertexWallet();
  const marketData = useVertexMarketData();
  const positions = useVertexPositions(address);
  const balances = useVertexBalances(address);
  const lbaProjects = useVertexLBA();

  return {
    wallet,
    marketData,
    positions,
    balances,
    lbaProjects
  };
}




