/**
 * VERTEX Protocol 合约地址配置
 * Arbitrum 主网合约地址
 */

export interface VertexContracts {
  endpoint: string;
  clearinghouse: string;
  spotEngine?: string;
  perpEngine?: string;
  chainId: number;
}

export const VERTEX_CONTRACTS: {
  arbitrum: VertexContracts;
  base: VertexContracts;
  blast: VertexContracts;
} = {
  // Arbitrum 主网
  arbitrum: {
    endpoint: '0xbbEE07B3e8121227AfCFe1E2B82772246226128e',
    clearinghouse: '0xAE1ec28d6225dCE2ff787dcb8CE11cF6D3AE064f',
    spotEngine: '0x32d91Af2B17054D575A7bF1ACfa7615f41CCEfaB',
    perpEngine: '0xb74C78cca0FADAFBeE52B2f48A67eE8c834b5fd1',
    chainId: 42161,
  },
  // Base 主网（如果需要）
  base: {
    endpoint: (import.meta as any).env?.VITE_VERTEX_BASE_ENDPOINT || '',
    clearinghouse: (import.meta as any).env?.VITE_VERTEX_BASE_CLEARINGHOUSE || '',
    chainId: 8453,
  },
  // Blast 主网（如果需要）
  blast: {
    endpoint: (import.meta as any).env?.VITE_VERTEX_BLAST_ENDPOINT || '',
    clearinghouse: (import.meta as any).env?.VITE_VERTEX_BLAST_CLEARINGHOUSE || '',
    chainId: 81457,
  },
} as const;

/**
 * 获取指定链的 VERTEX 合约地址
 */
export function getVertexContracts(chainId: number): VertexContracts {
  switch (chainId) {
    case 42161: // Arbitrum
      return VERTEX_CONTRACTS.arbitrum;
    case 8453: // Base
      return VERTEX_CONTRACTS.base;
    case 81457: // Blast
      return VERTEX_CONTRACTS.blast;
    default:
      // 默认返回 Arbitrum 主网
      return VERTEX_CONTRACTS.arbitrum;
  }
}

/**
 * 获取当前链的 VERTEX Endpoint 地址
 */
export function getVertexEndpointAddress(chainId?: number): string {
  const targetChainId = chainId || 42161; // 默认 Arbitrum
  const contracts = getVertexContracts(targetChainId);
  return contracts.endpoint;
}

/**
 * 获取当前链的 VERTEX Clearinghouse 地址
 */
export function getVertexClearinghouseAddress(chainId?: number): string {
  const targetChainId = chainId || 42161; // 默认 Arbitrum
  const contracts = getVertexContracts(targetChainId);
  return contracts.clearinghouse;
}

