import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useState } from 'react';
import { WalletDebugger } from '../components/WalletDebugger';
import { Button } from '../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/card';

export function WalletTestPage() {
  const [testResults, setTestResults] = useState<any[]>([]);

  const testNodeConnections = async () => {
    const nodes = [
      { name: 'Ethereum', url: 'https://ethereum.aizcspace.com' },
      { name: 'Arbitrum', url: 'https://arbitrum.aizcspace.com' },
      { name: 'Polygon', url: 'https://polygon.aizcspace.com' },
      { name: 'Base', url: 'https://base.aizcspace.com' },
    ];

    const results = [];
    
    for (const node of nodes) {
      try {
        console.log(`🔍 测试 ${node.name} 节点连接...`);
        const response = await fetch(node.url, {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
          },
          body: JSON.stringify({
            jsonrpc: '2.0',
            method: 'eth_blockNumber',
            params: [],
            id: 1
          })
        });

        if (response.ok) {
          const data = await response.json();
          results.push({
            name: node.name,
            url: node.url,
            status: 'success',
            blockNumber: data.result,
            responseTime: Date.now()
          });
          console.log(`✅ ${node.name} 连接成功:`, data.result);
        } else {
          results.push({
            name: node.name,
            url: node.url,
            status: 'error',
            error: `HTTP ${response.status}`
          });
          console.error(`❌ ${node.name} 连接失败:`, response.status);
        }
      } catch (error: any) {
        results.push({
          name: node.name,
          url: node.url,
          status: 'error',
          error: error.message
        });
        console.error(`❌ ${node.name} 连接异常:`, error.message);
      }
    }

    setTestResults(results);
  };

  return (
    <div className="max-w-6xl mx-auto p-6 space-y-6">
      <Card>
        <CardHeader>
          <CardTitle>区块链节点连接测试</CardTitle>
        </CardHeader>
        <CardContent>
          <Button onClick={testNodeConnections} className="mb-4">
            测试所有节点连接
          </Button>
          
          {testResults.length > 0 && (
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {testResults.map((result, index) => (
                <div
                  key={index}
                  className={`p-4 border rounded-lg ${
                    result.status === 'success' 
                      ? 'border-green-500 bg-green-50' 
                      : 'border-red-500 bg-red-50'
                  }`}
                >
                  <h3 className="font-semibold">{result.name}</h3>
                  <p className="text-sm text-gray-600">{result.url}</p>
                  {result.status === 'success' ? (
                    <div className="mt-2">
                      <p className="text-green-600 text-sm">
                        ✅ 连接成功
                      </p>
                      <p className="text-xs text-gray-500">
                        最新区块: {parseInt(result.blockNumber, 16)}
                      </p>
                    </div>
                  ) : (
                    <p className="text-red-600 text-sm mt-2">
                      ❌ {result.error}
                    </p>
                  )}
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>

      <WalletDebugger />
    </div>
  );
}
