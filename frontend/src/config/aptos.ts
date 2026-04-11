/**
 * Aptos 链配置
 * 支持本地节点、测试网、主网
 */

import { AptosClient, Network, type ClientConfig } from 'aptos';

// ================================================================
// 网络配置
// ================================================================

export const APTOS_NETWORKS = {
  LOCAL: 'local',
  DEVNET: 'devnet',
  TESTNET: 'testnet',
  MAINNET: 'mainnet',
} as const;

export type AptosNetworkType = typeof APTOS_NETWORKS[keyof typeof APTOS_NETWORKS];

// ================================================================
// 本地 Aptos 节点配置
// ================================================================

// 从环境变量读取，默认使用本地节点
export const CURRENT_NETWORK: AptosNetworkType =
  (import.meta.env.VITE_APTOS_NETWORK as AptosNetworkType) || APTOS_NETWORKS.LOCAL;

// 本地节点 URL
export const LOCAL_NODE_URL = import.meta.env.VITE_APTOS_NODE_URL || 'http://10.54.1.21/v1';
export const LOCAL_FAUCET_URL = import.meta.env.VITE_APTOS_FAUCET_URL || 'http://10.54.1.52';

// ================================================================
// 合约地址配置
// ================================================================

export const CONTRACT_ADDRESSES = {
  // 线性释放合约
  LINEAR_VESTING: import.meta.env.VITE_LINEAR_VESTING_ADDRESS || '0x5bea7869d14f242ebc1e6abd60bf3dd60ba10771cf253c3daa5fb6c2fb4a605b',

  // AIZC 代币合约
  AIZC_TOKEN: import.meta.env.VITE_AIZC_TOKEN_ADDRESS || '0x5bea7869d14f242ebc1e6abd60bf3dd60ba10771cf253c3daa5fb6c2fb4a605b',

  // 项目投资合约
  PROJECT_INVESTMENT: import.meta.env.VITE_PROJECT_INVESTMENT_ADDRESS || '0x5bea7869d14f242ebc1e6abd60bf3dd60ba10771cf253c3daa5fb6c2fb4a605b',

  // 国库地址
  TREASURY: import.meta.env.VITE_TREASURY_ADDRESS || '0x5bea7869d14f242ebc1e6abd60bf3dd60ba10771cf253c3daa5fb6c2fb4a605b',

  // 诚实矿工池地址
  HONEST_MINER_POOL: import.meta.env.VITE_MINER_POOL_ADDRESS || '0x5bea7869d14f242ebc1e6abd60bf3dd60ba10771cf253c3daa5fb6c2fb4a605b',

  // 矿工注册合约
  MINER_REGISTRY: import.meta.env.VITE_MINER_REGISTRY_ADDRESS || '0x5bea7869d14f242ebc1e6abd60bf3dd60ba10771cf253c3daa5fb6c2fb4a605b',
};

// ================================================================
// 创建 Aptos 客户端
// ================================================================

export function createAptosClient(network: AptosNetworkType = CURRENT_NETWORK): AptosClient {
  if (network === APTOS_NETWORKS.LOCAL) {
    // 本地节点配置
    return new AptosClient(LOCAL_NODE_URL);
  } else {
    // 公共网络配置
    const networkMap: Record<string, string> = {
      [APTOS_NETWORKS.DEVNET]: 'https://fullnode.devnet.aptoslabs.com/v1',
      [APTOS_NETWORKS.TESTNET]: 'https://fullnode.testnet.aptoslabs.com/v1',
      [APTOS_NETWORKS.MAINNET]: 'https://fullnode.mainnet.aptoslabs.com/v1',
    };

    return new AptosClient(networkMap[network] || networkMap[APTOS_NETWORKS.DEVNET]);
  }
}

// 默认客户端实例
export const aptosClient = createAptosClient();

// ================================================================
// 合约模块名称
// ================================================================

export const MODULES = {
  LINEAR_VESTING: `${CONTRACT_ADDRESSES.LINEAR_VESTING}::linear_vesting`,
  AIZC_TOKEN: `${CONTRACT_ADDRESSES.AIZC_TOKEN}::aizc_token`,
  PROJECT_INVESTMENT: `${CONTRACT_ADDRESSES.PROJECT_INVESTMENT}::project_investment`,
  MINER_REGISTRY: `${CONTRACT_ADDRESSES.MINER_REGISTRY}::registry`,
};

// ================================================================
// 合约函数名称
// ================================================================

export const FUNCTIONS = {
  // 线性释放
  CREATE_VESTING: `${MODULES.LINEAR_VESTING}::create_vesting`,
  ADD_TO_VESTING: `${MODULES.LINEAR_VESTING}::add_to_vesting`,
  CLAIM_VESTED: `${MODULES.LINEAR_VESTING}::claim_vested`,
  EARLY_EXIT: `${MODULES.LINEAR_VESTING}::early_exit`,
  GET_VESTING_INFO: `${MODULES.LINEAR_VESTING}::get_vesting_info`,

  // AIZC 代币
  MINT_AIZC: `${MODULES.AIZC_TOKEN}::mint`,
  TRANSFER_AIZC: `${MODULES.AIZC_TOKEN}::transfer`,

  // 项目投资
  INVEST_WITH_AIT: `${MODULES.PROJECT_INVESTMENT}::invest_with_ait`,
  INVEST_WITH_AIZC: `${MODULES.PROJECT_INVESTMENT}::invest_with_aizc`,
};

// ================================================================
// 代币类型
// ================================================================

export const TOKEN_TYPES = {
  AIZC: `${CONTRACT_ADDRESSES.AIZC_TOKEN}::aizc_token::AIZC`,
};

// ================================================================
// 工具函数
// ================================================================

/**
 * 将金额转换为链上格式（8位小数）
 */
export function toChainAmount(amount: number): bigint {
  return BigInt(Math.floor(amount * 100000000)); // 8位小数
}

/**
 * 将链上金额转换为显示格式
 */
export function fromChainAmount(amount: bigint | string): number {
  const amountBigInt = typeof amount === 'string' ? BigInt(amount) : amount;
  return Number(amountBigInt) / 100000000;
}

/**
 * 检查是否为有效的 Aptos 地址
 */
export function isValidAptosAddress(address: string): boolean {
  return /^0x[a-fA-F0-9]{1,64}$/.test(address);
}

/**
 * 格式化 Aptos 地址（显示前6位和后4位）
 */
export function formatAddress(address: string): string {
  if (!address) return '';
  if (address.length < 12) return address;
  return `${address.slice(0, 6)}...${address.slice(-4)}`;
}

/**
 * 获取区块链浏览器链接
 */
export function getExplorerUrl(type: 'account' | 'transaction', value: string): string {
  const baseUrls: Record<AptosNetworkType, string> = {
    [APTOS_NETWORKS.LOCAL]: 'http://localhost:8080/explorer',
    [APTOS_NETWORKS.DEVNET]: 'https://explorer.aptoslabs.com',
    [APTOS_NETWORKS.TESTNET]: 'https://explorer.aptoslabs.com',
    [APTOS_NETWORKS.MAINNET]: 'https://explorer.aptoslabs.com',
  };

  const baseUrl = baseUrls[CURRENT_NETWORK];
  const networkParam = CURRENT_NETWORK !== APTOS_NETWORKS.MAINNET
    ? `?network=${CURRENT_NETWORK}`
    : '';

  if (type === 'account') {
    return `${baseUrl}/account/${value}${networkParam}`;
  } else {
    return `${baseUrl}/txn/${value}${networkParam}`;
  }
}

// ================================================================
// 导出配置摘要（用于调试）
// ================================================================

export function getConfigSummary() {
  return {
    network: CURRENT_NETWORK,
    nodeUrl: CURRENT_NETWORK === APTOS_NETWORKS.LOCAL ? LOCAL_NODE_URL : 'Public Network',
    faucetUrl: CURRENT_NETWORK === APTOS_NETWORKS.LOCAL ? LOCAL_FAUCET_URL : 'Public Faucet',
    contracts: CONTRACT_ADDRESSES,
    modules: MODULES,
  };
}

// 开发环境下打印配置
if (import.meta.env.DEV) {
  console.log('🔗 Aptos Configuration:', getConfigSummary());
}
