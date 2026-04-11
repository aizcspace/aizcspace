// RPC健康检查工具
export interface RpcNode {
  name: string;
  url: string;
  chainId: number;
  status: 'healthy' | 'unhealthy';
  responseTime?: number;
  error?: string;
}

export interface RpcEndpoints {
  ethereum: string;
  arbitrum: string;
  polygon: string;
  base: string;
}

// 官方公共 RPC 节点配置 - 直接使用，支持多节点故障切换
const DEFAULT_NODES: Omit<RpcNode, 'status' | 'responseTime' | 'error'>[] = [
  { name: 'Ethereum', url: 'https://ethereum-rpc.publicnode.com', chainId: 1 },
  { name: 'Arbitrum', url: 'https://arb1.arbitrum.io/rpc', chainId: 42161 },
  { name: 'Polygon', url: 'https://polygon-rpc.com', chainId: 137 },
  { name: 'Base', url: 'https://base-rpc.publicnode.com', chainId: 8453 },
  { name: 'Blast', url: 'https://rpc.blast.io', chainId: 81457 },
  { name: 'BSC', url: 'https://bsc-rpc.publicnode.com', chainId: 56 }
];

// 备用RPC端点（如果本地节点都不可用）
const FALLBACK_RPCS = {
  ethereum: 'https://ethereum-rpc.publicnode.com',
  arbitrum: 'https://arb1.arbitrum.io/rpc',
  polygon: 'https://polygon-rpc.com',
  base: 'https://base-rpc.publicnode.com',
  blast: 'https://rpc.blast.io',
  bsc: 'https://bsc-rpc.publicnode.com'
};

// 检查单个RPC节点的健康状态
async function checkNodeHealth(node: Omit<RpcNode, 'status' | 'responseTime' | 'error'>): Promise<RpcNode> {
  try {
    const startTime = Date.now();
    
    const response = await fetch(node.url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        jsonrpc: '2.0',
        method: 'eth_blockNumber',
        params: [],
        id: 1
      }),
      signal: AbortSignal.timeout(5000) // 5秒超时
    });

    const responseTime = Date.now() - startTime;
    
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }
    
    const data = await response.json();
    if (data.error) {
      throw new Error(data.error.message);
    }
    
    return {
      ...node,
      status: 'healthy',
      responseTime
    };
  } catch (error) {
    return {
      ...node,
      status: 'unhealthy',
      error: error instanceof Error ? error.message : 'Unknown error'
    };
  }
}

// 检查所有RPC节点的健康状态
export async function checkAllNodesHealth(): Promise<RpcNode[]> {
  console.log('🔍 开始检查RPC节点健康状态...');
  
  const healthChecks = await Promise.allSettled(
    DEFAULT_NODES.map(node => checkNodeHealth(node))
  );
  
  const results = healthChecks.map(result => 
    result.status === 'fulfilled' ? result.value : {
      name: 'Unknown',
      url: 'unknown',
      chainId: 0,
      status: 'unhealthy' as const,
      error: result.reason?.message || 'Unknown error'
    }
  );
  
  const healthyNodes = results.filter(node => node.status === 'healthy');
  const unhealthyNodes = results.filter(node => node.status === 'unhealthy');
  
  console.log(`✅ 健康节点: ${healthyNodes.length}/${DEFAULT_NODES.length}`);
  console.log(`❌ 不健康节点: ${unhealthyNodes.length}/${DEFAULT_NODES.length}`);
  
  if (unhealthyNodes.length > 0) {
    console.log('❌ 不健康的节点:', unhealthyNodes.map(n => `${n.name}: ${n.error}`));
  }
  
  return results;
}

// 获取健康的RPC端点
export async function getHealthyRpcEndpoints(): Promise<RpcEndpoints> {
  const nodes = await checkAllNodesHealth();
  const healthyNodes = nodes.filter(node => node.status === 'healthy');
  
  // 按响应时间排序，选择最快的
  healthyNodes.sort((a, b) => (a.responseTime || 0) - (b.responseTime || 0));
  
  const endpoints: RpcEndpoints = {
    ethereum: healthyNodes.find(node => node.chainId === 1)?.url || FALLBACK_RPCS.ethereum,
    arbitrum: healthyNodes.find(node => node.chainId === 42161)?.url || FALLBACK_RPCS.arbitrum,
    polygon: healthyNodes.find(node => node.chainId === 137)?.url || FALLBACK_RPCS.polygon,
    base: healthyNodes.find(node => node.chainId === 8453)?.url || FALLBACK_RPCS.base
  };
  
  console.log('🎯 选择的RPC端点:', endpoints);
  
  return endpoints;
}

// 缓存RPC端点（5分钟）
let cachedEndpoints: RpcEndpoints | null = null;
let cacheTimestamp = 0;
const CACHE_DURATION = 5 * 60 * 1000; // 5分钟

export async function getCachedRpcEndpoints(): Promise<RpcEndpoints> {
  const now = Date.now();
  
  // 如果缓存有效，直接返回
  if (cachedEndpoints && (now - cacheTimestamp) < CACHE_DURATION) {
    console.log('📦 使用缓存的RPC端点');
    return cachedEndpoints;
  }
  
  // 获取新的健康端点
  const endpoints = await getHealthyRpcEndpoints();
  cachedEndpoints = endpoints;
  cacheTimestamp = now;
  
  return endpoints;
}
