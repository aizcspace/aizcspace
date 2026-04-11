// 多节点 RPC 路由和故障切换配置
export interface RpcNode {
  name: string;
  url: string;
  priority: number;
  chainId: number;
  timeout: number;
}

// 主网 RPC 节点配置 - 直接使用官方公共 RPC，支持多节点故障切换
export const MAINNET_RPC_NODES = {
  arbitrum: [
    {
      name: 'arbitrum-primary',
      url: 'https://arb1.arbitrum.io/rpc',
      priority: 1,
      chainId: 42161,
      timeout: 5000
    },
    {
      name: 'arbitrum-secondary',
      url: 'https://arb-mainnet.g.alchemy.com/v2/demo',
      priority: 2,
      chainId: 42161,
      timeout: 5000
    }
  ],
  ethereum: [
    {
      name: 'ethereum-primary',
      url: 'https://ethereum-rpc.publicnode.com',
      priority: 1,
      chainId: 1,
      timeout: 5000
    },
    {
      name: 'ethereum-secondary',
      url: 'https://eth.llamarpc.com',
      priority: 2,
      chainId: 1,
      timeout: 5000
    }
  ],
  polygon: [
    {
      name: 'polygon-primary',
      url: 'https://polygon-rpc.com',
      priority: 1,
      chainId: 137,
      timeout: 5000
    },
    {
      name: 'polygon-secondary',
      url: 'https://polygon.llamarpc.com',
      priority: 2,
      chainId: 137,
      timeout: 5000
    }
  ],
  base: [
    {
      name: 'base-primary',
      url: 'https://base-rpc.publicnode.com',
      priority: 1,
      chainId: 8453,
      timeout: 5000
    },
    {
      name: 'base-secondary',
      url: 'https://base.llamarpc.com',
      priority: 2,
      chainId: 8453,
      timeout: 5000
    }
  ]
};

// 节点健康检查
export async function checkNodeHealth(node: RpcNode): Promise<boolean> {
  try {
    const controller = new AbortController();
    const timeoutId = setTimeout(() => controller.abort(), node.timeout);
    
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
      }),
      signal: controller.signal
    });
    
    clearTimeout(timeoutId);
    return response.ok;
  } catch (error) {
    console.warn(`节点 ${node.name} 健康检查失败:`, error);
    return false;
  }
}

// 获取最佳可用节点
export async function getBestNode(chain: keyof typeof MAINNET_RPC_NODES): Promise<string> {
  const nodes = MAINNET_RPC_NODES[chain];
  
  // 按优先级排序
  const sortedNodes = nodes.sort((a, b) => a.priority - b.priority);
  
  for (const node of sortedNodes) {
    const isHealthy = await checkNodeHealth(node);
    if (isHealthy) {
      console.log(`✅ 使用节点: ${node.name} (${node.url})`);
      return node.url;
    } else {
      console.warn(`❌ 节点不可用: ${node.name} (${node.url})`);
    }
  }
  
  // 如果所有节点都不可用，返回第一个作为备用
  console.error(`⚠️ 所有 ${chain} 节点都不可用，使用备用节点`);
  return sortedNodes[0].url;
}

// 获取所有链的最佳节点
export async function getAllBestNodes() {
  const [arbitrum, ethereum, polygon, base] = await Promise.all([
    getBestNode('arbitrum'),
    getBestNode('ethereum'),
    getBestNode('polygon'),
    getBestNode('base')
  ]);
  
  return {
    arbitrum,
    ethereum,
    polygon,
    base
  };
}
