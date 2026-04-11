/**
 * GAAS Platform - Aptos SDK 封装
 * DEX (去中心化交易所) 模块
 *
 * 提供AMM流动性池管理、代币交换、流动性添加/移除等功能
 */

import {
  Aptos,
  Account,
} from '@aptos-labs/ts-sdk';
import { WalletService } from './wallet';

// ============================================================================
// 类型定义
// ============================================================================

/**
 * 流动性池信息
 */
export interface PoolInfo {
  poolId: number;
  tokenA: string;
  tokenB: string;
  reserveA: bigint;
  reserveB: bigint;
  totalLPSupply: bigint;
  feeRate: number;
  lastUpdateTime: number;
}

/**
 * 用户LP持仓
 */
export interface Position {
  poolId: number;
  lpAmount: bigint;
  tokenA: string;
  tokenB: string;
}

/**
 * 现货交易参数
 */
export interface SpotTradeParams {
  poolId: number;
  amountIn: bigint;
  minAmountOut: bigint;
  isAToB: boolean;
  deadline?: number;
}

/**
 * 添加流动性参数
 */
export interface AddLiquidityParams {
  poolId: number;
  amountADesired: bigint;
  amountBDesired: bigint;
  amountAMin: bigint;
  amountBMin: bigint;
  deadline?: number;
}

/**
 * 移除流动性参数
 */
export interface RemoveLiquidityParams {
  poolId: number;
  lpTokens: bigint;
  amountAMin: bigint;
  amountBMin: bigint;
  deadline?: number;
}

/**
 * 交易结果
 */
export interface TransactionResult {
  hash: string;
  success: boolean;
  gasUsed?: bigint;
  events?: any[];
}

/**
 * 交换事件
 */
export interface SwapEvent {
  poolId: number;
  trader: string;
  tokenIn: string;
  tokenOut: string;
  amountIn: bigint;
  amountOut: bigint;
  fee: bigint;
  timestamp: number;
}

/**
 * 流动性添加事件
 */
export interface LiquidityAddedEvent {
  poolId: number;
  provider: string;
  amountA: bigint;
  amountB: bigint;
  lpTokens: bigint;
  timestamp: number;
}

/**
 * 流动性移除事件
 */
export interface LiquidityRemovedEvent {
  poolId: number;
  provider: string;
  amountA: bigint;
  amountB: bigint;
  lpTokens: bigint;
  timestamp: number;
}

/**
 * 池子创建事件
 */
export interface PoolCreatedEvent {
  poolId: number;
  tokenA: string;
  tokenB: string;
  creator: string;
  timestamp: number;
}

/**
 * DEX错误类型
 */
export enum DexErrorCode {
  NOT_INITIALIZED = 'NOT_INITIALIZED',
  ALREADY_INITIALIZED = 'ALREADY_INITIALIZED',
  POOL_NOT_FOUND = 'POOL_NOT_FOUND',
  POOL_ALREADY_EXISTS = 'POOL_ALREADY_EXISTS',
  INVALID_AMOUNT = 'INVALID_AMOUNT',
  INSUFFICIENT_LIQUIDITY = 'INSUFFICIENT_LIQUIDITY',
  SLIPPAGE_EXCEEDED = 'SLIPPAGE_EXCEEDED',
  INVALID_TOKEN_PAIR = 'INVALID_TOKEN_PAIR',
  ZERO_LIQUIDITY = 'ZERO_LIQUIDITY',
  NOT_ADMIN = 'NOT_ADMIN',
  DEADLINE_EXCEEDED = 'DEADLINE_EXCEEDED',
  INSUFFICIENT_BALANCE = 'INSUFFICIENT_BALANCE',
  TRANSACTION_FAILED = 'TRANSACTION_FAILED',
}

/**
 * DEX错误
 */
export class DexError extends Error {
  constructor(
    public code: DexErrorCode,
    message: string,
    public originalError?: any
  ) {
    super(message);
    this.name = 'DexError';
  }
}

// ============================================================================
// DEX服务类
// ============================================================================

export class DexService {
  private walletService: WalletService;
  private aptos: Aptos;
  private contractAddress: string;

  // 常量
  static readonly FEE_DENOMINATOR = 10000;
  static readonly DEFAULT_FEE_RATE = 30; // 0.3%
  static readonly DEFAULT_DEADLINE_MINUTES = 20;

  constructor(walletService: WalletService, contractAddress: string) {
    this.walletService = walletService;
    this.aptos = walletService.getClient();
    this.contractAddress = contractAddress;
  }

  // ============================================================================
  // 流动性池管理
  // ============================================================================

  /**
   * 初始化AMM模块
   * @param admin 管理员账户
   * @returns 交易哈希
   */
  async initialize(admin: Account): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: admin.accountAddress,
        data: {
          function: `${this.contractAddress}::amm::initialize`,
          typeArguments: [],
          functionArguments: [],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: admin,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 创建流动性池
   * @param creator 创建者账户
   * @param tokenA 代币A地址
   * @param tokenB 代币B地址
   * @returns 交易哈希
   */
  async createPool(
    creator: Account,
    tokenA: string,
    tokenB: string
  ): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: creator.accountAddress,
        data: {
          function: `${this.contractAddress}::amm::create_pool`,
          typeArguments: [],
          functionArguments: [tokenA, tokenB],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: creator,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 获取流动性池信息
   * @param poolId 池子ID
   * @returns 池子信息
   */
  async getPoolInfo(poolId: number): Promise<PoolInfo> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::amm::get_pool`,
          typeArguments: [],
          functionArguments: [poolId.toString()],
        },
      });

      return {
        poolId,
        tokenA: result[0] as string,
        tokenB: result[1] as string,
        reserveA: BigInt(result[2] as string),
        reserveB: BigInt(result[3] as string),
        totalLPSupply: BigInt(result[4] as string),
        feeRate: Number(result[5]),
        lastUpdateTime: 0, // 合约返回中不包含此字段
      };
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 获取池子数量
   * @returns 池子总数
   */
  async getPoolCount(): Promise<number> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::amm::get_pool_count`,
          typeArguments: [],
          functionArguments: [],
        },
      });

      return Number(result[0]);
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  // ============================================================================
  // 流动性管理
  // ============================================================================

  /**
   * 添加流动性
   * @param provider 流动性提供者账户
   * @param params 添加流动性参数
   * @returns 交易哈希
   */
  async addLiquidity(
    provider: Account,
    params: AddLiquidityParams
  ): Promise<string> {
    try {
      const deadline = params.deadline || this.getDefaultDeadline();

      const transaction = await this.aptos.transaction.build.simple({
        sender: provider.accountAddress,
        data: {
          function: `${this.contractAddress}::amm::add_liquidity`,
          typeArguments: [],
          functionArguments: [
            params.poolId.toString(),
            params.amountADesired.toString(),
            params.amountBDesired.toString(),
            params.amountAMin.toString(),
            params.amountBMin.toString(),
            deadline.toString(),
          ],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: provider,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 移除流动性
   * @param provider 流动性提供者账户
   * @param params 移除流动性参数
   * @returns 交易哈希
   */
  async removeLiquidity(
    provider: Account,
    params: RemoveLiquidityParams
  ): Promise<string> {
    try {
      const deadline = params.deadline || this.getDefaultDeadline();

      const transaction = await this.aptos.transaction.build.simple({
        sender: provider.accountAddress,
        data: {
          function: `${this.contractAddress}::amm::remove_liquidity`,
          typeArguments: [],
          functionArguments: [
            params.poolId.toString(),
            params.lpTokens.toString(),
            params.amountAMin.toString(),
            params.amountBMin.toString(),
            deadline.toString(),
          ],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: provider,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 获取用户LP持仓
   * @param address 用户地址
   * @param poolId 池子ID
   * @returns LP代币数量
   */
  async getUserLPPosition(address: string, poolId: number): Promise<bigint> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::amm::get_user_lp_position`,
          typeArguments: [],
          functionArguments: [address, poolId.toString()],
        },
      });

      return BigInt(result[0] as string);
    } catch (error: any) {
      // 用户没有持仓时返回0
      return BigInt(0);
    }
  }

  /**
   * 获取用户所有持仓
   * @param address 用户地址
   * @param maxPoolId 最大池子ID (用于遍历)
   * @returns 持仓列表
   */
  async getUserPositions(
    address: string,
    maxPoolId: number = 100
  ): Promise<Position[]> {
    const positions: Position[] = [];

    for (let poolId = 0; poolId < maxPoolId; poolId++) {
      try {
        const lpAmount = await this.getUserLPPosition(address, poolId);
        if (lpAmount > BigInt(0)) {
          const poolInfo = await this.getPoolInfo(poolId);
          positions.push({
            poolId,
            lpAmount,
            tokenA: poolInfo.tokenA,
            tokenB: poolInfo.tokenB,
          });
        }
      } catch (error) {
        // 池子不存在，跳过
        continue;
      }
    }

    return positions;
  }

  // ============================================================================
  // 交易功能
  // ============================================================================

  /**
   * 执行现货交易 (Token A -> Token B)
   * @param trader 交易者账户
   * @param params 交易参数
   * @returns 交易哈希
   */
  async swapAForB(trader: Account, params: SpotTradeParams): Promise<string> {
    try {
      const deadline = params.deadline || this.getDefaultDeadline();

      const transaction = await this.aptos.transaction.build.simple({
        sender: trader.accountAddress,
        data: {
          function: `${this.contractAddress}::amm::swap_a_for_b`,
          typeArguments: [],
          functionArguments: [
            params.poolId.toString(),
            params.amountIn.toString(),
            params.minAmountOut.toString(),
            deadline.toString(),
          ],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: trader,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 执行现货交易 (Token B -> Token A)
   * @param trader 交易者账户
   * @param params 交易参数
   * @returns 交易哈希
   */
  async swapBForA(trader: Account, params: SpotTradeParams): Promise<string> {
    try {
      const deadline = params.deadline || this.getDefaultDeadline();

      const transaction = await this.aptos.transaction.build.simple({
        sender: trader.accountAddress,
        data: {
          function: `${this.contractAddress}::amm::swap_b_for_a`,
          typeArguments: [],
          functionArguments: [
            params.poolId.toString(),
            params.amountIn.toString(),
            params.minAmountOut.toString(),
            deadline.toString(),
          ],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: trader,
        transaction,
      });

      await this.aptos.waitForTransaction({
        transactionHash: committedTxn.hash,
      });

      return committedTxn.hash;
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 执行现货交易 (自动判断方向)
   * @param trader 交易者账户
   * @param params 交易参数
   * @returns 交易哈希
   */
  async spotTrade(trader: Account, params: SpotTradeParams): Promise<string> {
    if (params.isAToB) {
      return this.swapAForB(trader, params);
    } else {
      return this.swapBForA(trader, {
        ...params,
        isAToB: false,
      });
    }
  }

  // ============================================================================
  // 价格和计算
  // ============================================================================

  /**
   * 获取代币价格 (Token A / Token B)
   * @param poolId 池子ID
   * @returns 价格 (8位小数精度)
   */
  async getPrice(poolId: number): Promise<bigint> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::amm::get_price`,
          typeArguments: [],
          functionArguments: [poolId.toString()],
        },
      });

      return BigInt(result[0] as string);
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 根据输入计算输出数量
   * @param poolId 池子ID
   * @param amountIn 输入数量
   * @param isAToB 是否A换B
   * @returns 预估输出数量
   */
  async estimateSwapOutput(
    poolId: number,
    amountIn: bigint,
    isAToB: boolean
  ): Promise<bigint> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::amm::estimate_swap_output`,
          typeArguments: [],
          functionArguments: [
            poolId.toString(),
            amountIn.toString(),
            isAToB,
          ],
        },
      });

      return BigInt(result[0] as string);
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 根据输出计算输入数量
   * @param poolId 池子ID
   * @param amountOut 输出数量
   * @param isAToB 是否A换B
   * @returns 预估输入数量
   */
  async estimateSwapInput(
    poolId: number,
    amountOut: bigint,
    isAToB: boolean
  ): Promise<bigint> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::amm::estimate_swap_input`,
          typeArguments: [],
          functionArguments: [
            poolId.toString(),
            amountOut.toString(),
            isAToB,
          ],
        },
      });

      return BigInt(result[0] as string);
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 计算两个代币地址对应的价格
   * 注意: 需要先找到对应的池子ID
   * @param tokenA 代币A地址
   * @param tokenB 代币B地址
   * @returns 价格
   */
  async getPriceByTokens(tokenA: string, tokenB: string): Promise<bigint> {
    // 遍历所有池子找到匹配的池子
    const poolCount = await this.getPoolCount();

    for (let poolId = 0; poolId < poolCount; poolId++) {
      try {
        const poolInfo = await this.getPoolInfo(poolId);
        // 检查是否匹配 (考虑两种顺序)
        if (
          (poolInfo.tokenA === tokenA && poolInfo.tokenB === tokenB) ||
          (poolInfo.tokenA === tokenB && poolInfo.tokenB === tokenA)
        ) {
          const price = await this.getPrice(poolId);
          // 如果顺序相反，需要取倒数
          if (poolInfo.tokenA === tokenB && poolInfo.tokenB === tokenA) {
            // 价格精度是 10^8，计算倒数
            return BigInt(10 ** 16) / price;
          }
          return price;
        }
      } catch (error) {
        continue;
      }
    }

    throw new DexError(
      DexErrorCode.POOL_NOT_FOUND,
      `Pool not found for tokens ${tokenA} and ${tokenB}`
    );
  }

  /**
   * 计算滑点
   * @param expectedOutput 预期输出
   * @param actualOutput 实际输出
   * @returns 滑点百分比 (基点)
   */
  calculateSlippage(expectedOutput: bigint, actualOutput: bigint): number {
    if (expectedOutput === BigInt(0)) return 0;
    const diff = expectedOutput - actualOutput;
    return Number((diff * BigInt(10000)) / expectedOutput);
  }

  /**
   * 计算最小输出 (考虑滑点容忍度)
   * @param expectedOutput 预期输出
   * @param slippageTolerance 滑点容忍度 (基点, 如 50 = 0.5%)
   * @returns 最小输出
   */
  calculateMinOutput(
    expectedOutput: bigint,
    slippageTolerance: number = 50
  ): bigint {
    return (expectedOutput * BigInt(10000 - slippageTolerance)) / BigInt(10000);
  }

  // ============================================================================
  // 工具方法
  // ============================================================================

  /**
   * 获取默认截止时间 (当前时间 + 20分钟)
   */
  private getDefaultDeadline(): number {
    return Math.floor(Date.now() / 1000) + DexService.DEFAULT_DEADLINE_MINUTES * 60;
  }

  /**
   * 解析错误
   */
  private parseError(error: any): DexError {
    const message = error?.message || 'Unknown error';

    // 根据错误消息映射错误码
    if (message.includes('E_NOT_INITIALIZED')) {
      return new DexError(DexErrorCode.NOT_INITIALIZED, 'AMM not initialized', error);
    }
    if (message.includes('E_POOL_NOT_FOUND')) {
      return new DexError(DexErrorCode.POOL_NOT_FOUND, 'Pool not found', error);
    }
    if (message.includes('E_POOL_ALREADY_EXISTS')) {
      return new DexError(DexErrorCode.POOL_ALREADY_EXISTS, 'Pool already exists', error);
    }
    if (message.includes('E_INVALID_AMOUNT')) {
      return new DexError(DexErrorCode.INVALID_AMOUNT, 'Invalid amount', error);
    }
    if (message.includes('E_INSUFFICIENT_LIQUIDITY')) {
      return new DexError(DexErrorCode.INSUFFICIENT_LIQUIDITY, 'Insufficient liquidity', error);
    }
    if (message.includes('E_SLIPPAGE_EXCEEDED')) {
      return new DexError(DexErrorCode.SLIPPAGE_EXCEEDED, 'Slippage exceeded', error);
    }
    if (message.includes('E_INVALID_TOKEN_PAIR')) {
      return new DexError(DexErrorCode.INVALID_TOKEN_PAIR, 'Invalid token pair', error);
    }
    if (message.includes('E_ZERO_LIQUIDITY')) {
      return new DexError(DexErrorCode.ZERO_LIQUIDITY, 'Zero liquidity', error);
    }
    if (message.includes('E_DEADLINE_EXCEEDED')) {
      return new DexError(DexErrorCode.DEADLINE_EXCEEDED, 'Transaction deadline exceeded', error);
    }

    return new DexError(DexErrorCode.TRANSACTION_FAILED, message, error);
  }

  /**
   * 格式化价格显示
   * @param price 价格值 (8位小数)
   * @param decimals 显示小数位
   * @returns 格式化后的价格字符串
   */
  formatPrice(price: bigint, decimals: number = 6): string {
    const priceNumber = Number(price) / 10 ** 8;
    return priceNumber.toFixed(decimals);
  }

  /**
   * 计算LP价值
   * @param lpAmount LP代币数量
   * @param totalLPSupply 总LP供应量
   * @param reserveA 储备A
   * @param reserveB 储备B
   * @returns 代币A和代币B的数量
   */
  calculateLPValue(
    lpAmount: bigint,
    totalLPSupply: bigint,
    reserveA: bigint,
    reserveB: bigint
  ): { amountA: bigint; amountB: bigint } {
    if (totalLPSupply === BigInt(0)) {
      return { amountA: BigInt(0), amountB: BigInt(0) };
    }

    const amountA = (lpAmount * reserveA) / totalLPSupply;
    const amountB = (lpAmount * reserveB) / totalLPSupply;

    return { amountA, amountB };
  }
}

// ============================================================================
// 便捷函数
// ============================================================================

/**
 * 创建DEX服务实例
 */
export function createDexService(
  walletService: WalletService,
  contractAddress: string
): DexService {
  return new DexService(walletService, contractAddress);
}

// 导出类型
export type {
  PoolInfo,
  Position,
  SpotTradeParams,
  AddLiquidityParams,
  RemoveLiquidityParams,
  TransactionResult,
  SwapEvent,
  LiquidityAddedEvent,
  LiquidityRemovedEvent,
  PoolCreatedEvent,
};
