/**
 * GAAS Platform - Aptos SDK 封装
 * 主入口文件
 *
 * 提供完整的GAAS平台区块链交互功能，包括:
 * - 钱包管理
 * - 代币操作
 * - 代币锁定
 * - DEX交易
 * - Launchpad代币发行
 * - DAO治理
 */

// 导出所有子模块
export * from './wallet';
export * from './token';
export * from './tokenLock';
export * from './dex';
export * from './launchpad';
export * from './governance';

import { Network } from '@aptos-labs/ts-sdk';
import { WalletService, WalletConfig } from './wallet';
import { TokenService } from './token';
import { TokenLockService } from './tokenLock';
import { DexService } from './dex';
import { LaunchpadService } from './launchpad';
import { GovernanceService } from './governance';

/**
 * GAAS SDK 配置
 */
export interface GaasSDKConfig {
  network: Network;
  contractAddress: string;
  nodeUrl?: string;
  faucetUrl?: string;
}

/**
 * GAAS SDK 主类
 *
 * @example
 * ```typescript
 * import { createGaasSDK, Network } from '@gaas-platform/sdk';
 *
 * const sdk = createGaasSDK({
 *   network: Network.TESTNET,
 *   contractAddress: '0x...',
 * });
 *
 * // 查询余额
 * const balance = await sdk.token.getAIZCBalance('0x...');
 *
 * // DEX交易
 * const txHash = await sdk.dex.spotTrade(account, {
 *   poolId: 0,
 *   amountIn: BigInt(100000000),
 *   minAmountOut: BigInt(90000000),
 *   isAToB: true,
 * });
 *
 * // 参与代币销售
 * const saleTx = await sdk.launchpad.participate(account, {
 *   saleId: 0,
 *   tokenAmount: BigInt(100000000),
 * });
 *
 * // 投票
 * const voteTx = await sdk.governance.vote(account, {
 *   proposalId: 0,
 *   support: VoteType.YES,
 *   votingPower: BigInt(1000),
 * });
 * ```
 */
export class GaasSDK {
  public wallet: WalletService;
  public token: TokenService;
  public tokenLock: TokenLockService;
  public dex: DexService;
  public launchpad: LaunchpadService;
  public governance: GovernanceService;
  private config: GaasSDKConfig;

  constructor(config: GaasSDKConfig) {
    this.config = config;

    // 初始化钱包服务
    const walletConfig: WalletConfig = {
      network: config.network,
      nodeUrl: config.nodeUrl,
      faucetUrl: config.faucetUrl,
    };
    this.wallet = new WalletService(walletConfig);

    // 初始化代币服务
    this.token = new TokenService(this.wallet, config.contractAddress);

    // 初始化代币锁定服务
    this.tokenLock = new TokenLockService(this.wallet, config.contractAddress);

    // 初始化DEX服务
    this.dex = new DexService(this.wallet, config.contractAddress);

    // 初始化Launchpad服务
    this.launchpad = new LaunchpadService(this.wallet, config.contractAddress);

    // 初始化治理服务
    this.governance = new GovernanceService(this.wallet, config.contractAddress);
  }

  /**
   * 获取配置信息
   */
  getConfig(): GaasSDKConfig {
    return { ...this.config };
  }

  /**
   * 获取合约地址
   */
  getContractAddress(): string {
    return this.config.contractAddress;
  }

  /**
   * 获取网络信息
   */
  getNetwork(): Network {
    return this.config.network;
  }

  /**
   * 获取 AIZC 代币类型
   */
  getAIZCTokenType(): string {
    return `${this.config.contractAddress}::aizc_token::AIZC`;
  }

  /**
   * 获取 AIT 代币类型
   */
  getAITTokenType(): string {
    return `${this.config.contractAddress}::ait_token::AIT`;
  }

  /**
   * 获取代币类型字符串
   * @param tokenSymbol 代币符号 (AIZC 或 AIT)
   */
  getTokenType(tokenSymbol: 'AIZC' | 'AIT'): string {
    return tokenSymbol === 'AIZC'
      ? this.getAIZCTokenType()
      : this.getAITTokenType();
  }

  /**
   * 获取代币小数位数
   */
  getTokenDecimals(): number {
    return 8;
  }

  /**
   * 格式化代币金额
   * @param amount 原始金额
   * @returns 格式化后的金额字符串
   */
  formatTokenAmount(amount: bigint): string {
    return this.token.formatAmount(amount, this.getTokenDecimals());
  }

  /**
   * 解析代币金额
   * @param amount 金额字符串
   * @returns 原始金额
   */
  parseTokenAmount(amount: string): bigint {
    return this.token.parseAmount(amount, this.getTokenDecimals());
  }
}

/**
 * 创建 GAAS SDK 实例
 *
 * @param config SDK配置
 * @returns GaasSDK实例
 *
 * @example
 * ```typescript
 * const sdk = createGaasSDK({
 *   network: Network.TESTNET,
 *   contractAddress: '0x123...',
 * });
 * ```
 */
export function createGaasSDK(config: GaasSDKConfig): GaasSDK {
  return new GaasSDK(config);
}

/**
 * 默认配置
 */
export const DEFAULT_CONFIG: Partial<GaasSDKConfig> = {
  network: Network.TESTNET,
};

// 导出类型
export type { WalletConfig, WalletInfo } from './wallet';
export type { TokenInfo, TransferOptions } from './token';
export type { LockInfo, LockRecord } from './tokenLock';
export type {
  PoolInfo,
  Position,
  SpotTradeParams,
  AddLiquidityParams,
  RemoveLiquidityParams,
  SwapEvent,
  LiquidityAddedEvent,
  LiquidityRemovedEvent,
  PoolCreatedEvent,
  DexError,
} from './dex';
export type {
  TokenSale,
  TokenSaleDetails,
  Participation,
  CreateSaleParams,
  ParticipateParams,
  VestingSchedule,
  CreateVestingParams,
  VestingProgress,
  KYCInfo,
  LaunchpadError,
} from './launchpad';
export type {
  Proposal,
  ProposalDetails,
  ProposalAction,
  VoteRecord,
  DAOConfig,
  Delegation,
  VotingPowerSnapshot,
  CreateProposalParams,
  VoteParams,
  GovernanceError,
} from './governance';
