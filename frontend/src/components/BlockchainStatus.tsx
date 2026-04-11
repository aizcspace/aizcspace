import { useState, useEffect } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from './ui/card';
import { Button } from './ui/button';
import { CheckCircle, XCircle, RefreshCw } from 'lucide-react';

interface NodeStatus {
  name: string;
  url: string;
  chainId: number;
  status: 'healthy' | 'unhealthy';
  blockNumber?: string;
  responseTime?: number;
  error?: string;
}

interface BlockchainStatusProps {
  onRpcUpdate?: (rpcEndpoints: Record<string, string>) => void;
}

export function BlockchainStatus({ onRpcUpdate }: BlockchainStatusProps) {
  const [nodes, setNodes] = useState<NodeStatus[]>([]);
  const [loading, setLoading] = useState(false);
  const [lastUpdate, setLastUpdate] = useState<Date | null>(null);

  const checkHealth = async () => {
    setLoading(true);
    try {
      const response = await fetch('/api/blockchain/health');
      if (!response.ok) {
        throw new Error('健康检查失败');
      }
      
      const data = await response.json();
      if (data.success) {
        setNodes([...data.healthyNodes, ...data.unhealthyNodes]);
        setLastUpdate(new Date());
        
        // 通知父组件RPC端点更新
        if (onRpcUpdate && data.healthyNodes.length > 0) {
          const rpcEndpoints = {
            ethereum: data.healthyNodes.find((n: NodeStatus) => n.chainId === 1)?.url || '',
            arbitrum: data.healthyNodes.find((n: NodeStatus) => n.chainId === 42161)?.url || '',
            polygon: data.healthyNodes.find((n: NodeStatus) => n.chainId === 137)?.url || '',
            base: data.healthyNodes.find((n: NodeStatus) => n.chainId === 8453)?.url || ''
          };
          onRpcUpdate(rpcEndpoints);
        }
      }
    } catch (error) {
      console.error('区块链节点健康检查失败:', error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    checkHealth();
  }, []);

  const healthyNodes = nodes.filter(node => node.status === 'healthy');
  const unhealthyNodes = nodes.filter(node => node.status === 'unhealthy');

  return (
    <Card className="w-full max-w-2xl">
      <CardHeader>
        <div className="flex items-center justify-between">
          <CardTitle className="text-lg flex items-center space-x-2">
            <RefreshCw className="h-5 w-5" />
            <span>区块链节点状态</span>
          </CardTitle>
          <Button
            onClick={checkHealth}
            disabled={loading}
            size="sm"
            variant="outline"
          >
            {loading ? (
              <>
                <RefreshCw className="h-4 w-4 animate-spin mr-2" />
                检查中...
              </>
            ) : (
              <>
                <RefreshCw className="h-4 w-4 mr-2" />
                刷新
              </>
            )}
          </Button>
        </div>
        {lastUpdate && (
          <p className="text-sm text-gray-500">
            最后更新: {lastUpdate.toLocaleTimeString()}
          </p>
        )}
      </CardHeader>
      
      <CardContent>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {/* 健康节点 */}
          <div>
            <h3 className="font-medium text-green-700 mb-2 flex items-center">
              <CheckCircle className="h-4 w-4 mr-1" />
              健康节点 ({healthyNodes.length})
            </h3>
            <div className="space-y-2">
              {healthyNodes.map((node) => (
                <div key={node.name} className="p-2 bg-green-50 border border-green-200 rounded">
                  <div className="flex items-center justify-between">
                    <div>
                      <div className="font-medium text-green-800">{node.name}</div>
                      <div className="text-xs text-green-600">{node.url}</div>
                    </div>
                    <div className="text-right">
                      <div className="text-xs text-green-600">
                        {node.responseTime}ms
                      </div>
                      <div className="text-xs text-green-500">
                        区块: {node.blockNumber ? parseInt(node.blockNumber, 16).toLocaleString() : 'N/A'}
                      </div>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* 不健康节点 */}
          <div>
            <h3 className="font-medium text-red-700 mb-2 flex items-center">
              <XCircle className="h-4 w-4 mr-1" />
              不健康节点 ({unhealthyNodes.length})
            </h3>
            <div className="space-y-2">
              {unhealthyNodes.map((node) => (
                <div key={node.name} className="p-2 bg-red-50 border border-red-200 rounded">
                  <div className="flex items-center justify-between">
                    <div>
                      <div className="font-medium text-red-800">{node.name}</div>
                      <div className="text-xs text-red-600">{node.url}</div>
                    </div>
                    <div className="text-right">
                      <div className="text-xs text-red-500">
                        {node.error}
                      </div>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* 状态总结 */}
        <div className="mt-4 p-3 bg-gray-50 rounded-lg">
          <div className="flex items-center justify-between text-sm">
            <div className="flex items-center space-x-4">
              <div className="flex items-center space-x-1">
                <CheckCircle className="h-4 w-4 text-green-500" />
                <span>健康: {healthyNodes.length}</span>
              </div>
              <div className="flex items-center space-x-1">
                <XCircle className="h-4 w-4 text-red-500" />
                <span>不健康: {unhealthyNodes.length}</span>
              </div>
            </div>
            <div className="text-gray-500">
              总计: {nodes.length} 个节点
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
