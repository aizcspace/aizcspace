import { useState, useEffect } from 'react';
import { CheckCircle, XCircle, RefreshCw } from 'lucide-react';
import { checkAllNodesHealth } from '../utils/rpcHealthCheck';

// 定义 RpcNode 接口
interface RpcNode {
  name: string;
  url: string;
  chainId: number;
  status: 'healthy' | 'unhealthy';
  responseTime?: number;
  error?: string;
}

interface RpcStatusIndicatorProps {
  onRpcUpdate?: (endpoints: Record<string, string>) => void;
  showDetails?: boolean;
}

export function RpcStatusIndicator({ onRpcUpdate, showDetails = false }: RpcStatusIndicatorProps) {
  const [nodes, setNodes] = useState<RpcNode[]>([]);
  const [loading, setLoading] = useState(false);
  const [lastUpdate, setLastUpdate] = useState<Date | null>(null);

  const checkHealth = async () => {
    setLoading(true);
    try {
      const results = await checkAllNodesHealth();
      setNodes(results);
      setLastUpdate(new Date());
      
      // 通知父组件RPC端点更新
      if (onRpcUpdate) {
        const healthyNodes = results.filter(node => node.status === 'healthy');
        const endpoints: Record<string, string> = {};
        
        healthyNodes.forEach(node => {
          switch (node.chainId) {
            case 1:
              endpoints.ethereum = node.url;
              break;
            case 42161:
              endpoints.arbitrum = node.url;
              break;
            case 137:
              endpoints.polygon = node.url;
              break;
            case 8453:
              endpoints.base = node.url;
              break;
          }
        });
        
        onRpcUpdate(endpoints);
      }
    } catch (error) {
      console.error('RPC健康检查失败:', error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    checkHealth();
  }, []);

  const healthyNodes = nodes.filter(node => node.status === 'healthy');
  const unhealthyNodes = nodes.filter(node => node.status === 'unhealthy');

  if (!showDetails) {
    return (
      <div className="flex items-center space-x-2 text-xs">
        <div className="flex items-center space-x-1">
          <CheckCircle className="h-3 w-3 text-green-500" />
          <span className="text-green-600">{healthyNodes.length}</span>
        </div>
        <div className="flex items-center space-x-1">
          <XCircle className="h-3 w-3 text-red-500" />
          <span className="text-red-600">{unhealthyNodes.length}</span>
        </div>
        <button
          onClick={checkHealth}
          disabled={loading}
          className="text-blue-600 hover:text-blue-800 disabled:opacity-50"
        >
          {loading ? (
            <RefreshCw className="h-3 w-3 animate-spin" />
          ) : (
            <RefreshCw className="h-3 w-3" />
          )}
        </button>
      </div>
    );
  }

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between">
        <div className="flex items-center space-x-2">
          <span className="text-sm font-medium">RPC节点状态</span>
          <div className="flex items-center space-x-1">
            <CheckCircle className="h-4 w-4 text-green-500" />
            <span className="text-green-600 text-sm">{healthyNodes.length}</span>
            <XCircle className="h-4 w-4 text-red-500" />
            <span className="text-red-600 text-sm">{unhealthyNodes.length}</span>
          </div>
        </div>
        <button
          onClick={checkHealth}
          disabled={loading}
          className="text-blue-600 hover:text-blue-800 disabled:opacity-50"
        >
          {loading ? (
            <RefreshCw className="h-4 w-4 animate-spin" />
          ) : (
            <RefreshCw className="h-4 w-4" />
          )}
        </button>
      </div>
      
      {lastUpdate && (
        <p className="text-xs text-gray-500">
          最后更新: {lastUpdate.toLocaleTimeString()}
        </p>
      )}
      
      <div className="grid grid-cols-2 gap-2">
        {nodes.map((node) => (
          <div
            key={node.name}
            className={`p-2 rounded text-xs ${
              node.status === 'healthy'
                ? 'bg-green-50 border border-green-200'
                : 'bg-red-50 border border-red-200'
            }`}
          >
            <div className="flex items-center justify-between">
              <div className="flex items-center space-x-1">
                {node.status === 'healthy' ? (
                  <CheckCircle className="h-3 w-3 text-green-500" />
                ) : (
                  <XCircle className="h-3 w-3 text-red-500" />
                )}
                <span className="font-medium">{node.name}</span>
              </div>
              {node.status === 'healthy' && node.responseTime && (
                <span className="text-green-600">{node.responseTime}ms</span>
              )}
            </div>
            {node.status === 'unhealthy' && (
              <div className="text-red-600 text-xs mt-1">
                {node.error}
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}
