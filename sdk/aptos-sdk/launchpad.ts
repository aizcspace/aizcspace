/**
 * GAAS Platform - Aptos SDK 封装
 * Launchpad (代币发行平台) 模块
 *
 * 提供代币销售(IDO/IEO)、代币释放(Vesting)、KYC验证等功能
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
 * 代币销售状态
 */
export enum SaleStatus {
  PENDING = 1,
  ACTIVE = 2,
  SUCCESS = 3,
  FAILED = 4,
  FINALIZED = 5,
}

/**
 * 释放类型
 */
export enum VestingType {
  LINEAR = 1,
  STEP = 2,
  EXPONENTIAL = 3,
}

/**
 * 释放状态
 */
export enum VestingStatus {
  ACTIVE = 1,
  COMPLETED = 2,
  REVOKED = 3,
}

/**
 * KYC等级
 */
export enum KYCLevel {
  NONE = 0,
  BASIC = 1,
  ADVANCED = 2,
  ENTERPRISE = 3,
}

/**
 * KYC状态
 */
export enum KYCStatus {
  NONE = 0,
  PENDING = 1,
  APPROVED = 2,
  REJECTED = 3,
  EXPIRED = 4,
}

/**
 * 代币销售信息
 */
export interface TokenSale {
  id: number;
  projectName: string;
  tokenAddress: string;
  tokenSymbol: string;
  price: bigint;
  totalSupply: bigint;
  tokensForSale: bigint;
  tokensSold: bigint;
  minPurchase: bigint;
  maxPurchase: bigint;
  softCap: bigint;
  hardCap: bigint;
  startTime: number;
  endTime: number;
  claimTime: number;
  owner: string;
  status: SaleStatus;
  whitelistEnabled: boolean;
  kycRequired: boolean;
  createdAt: number;
}

/**
 * 代币销售详情
 */
export interface TokenSaleDetails extends TokenSale {
  totalRaised: bigint;
  buyersCount: number;
  progress: number; // 百分比 (0-100)
  remaining: bigint;
}

/**
 * 购买记录
 */
export interface Participation {
  buyer: string;
  amount: bigint;
  paid: bigint;
  claimed: boolean;
  refunded: boolean;
  purchaseTime: number;
}

/**
 * 创建销售参数
 */
export interface CreateSaleParams {
  projectName: string;
  tokenAddress: string;
  tokenSymbol: string;
  price: bigint;
  tokensForSale: bigint;
  minPurchase: bigint;
  maxPurchase: bigint;
  softCap: bigint;
  hardCap: bigint;
  startTime: number;
  endTime: number;
  claimTime: number;
  whitelistEnabled: boolean;
  kycRequired: boolean;
}

/**
 * 参与参数
 */
export interface ParticipateParams {
  saleId: number;
  tokenAmount: bigint;
}

/**
 * 释放计划
 */
export interface VestingSchedule {
  id: number;
  beneficiary: string;
  tokenAddress: string;
  totalAmount: bigint;
  releasedAmount: bigint;
  startTime: number;
  cliffDuration: number;
  vestingDuration: number;
  vestingType: VestingType;
  stepCount: number;
  revocable: boolean;
  status: VestingStatus;
  createdAt: number;
  revokedAt: number;
}

/**
 * 创建释放计划参数
 */
export interface CreateVestingParams {
  beneficiary: string;
  tokenAddress: string;
  totalAmount: bigint;
  startTime: number;
  cliffDuration: number;
  vestingDuration: number;
  vestingType: VestingType;
  stepCount: number;
  revocable: boolean;
}

/**
 * 释放进度
 */
export interface VestingProgress {
  releasedAmount: bigint;
  releasableAmount: bigint;
  status: VestingStatus;
  progress: number; // 百分比 (0-100)
}

/**
 * KYC信息
 */
export interface KYCInfo {
  user: string;
  status: KYCStatus;
  level: KYCLevel;
  submittedAt: number;
  verifiedAt: number;
  expiresAt: number;
  verifier: string;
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
 * Launchpad错误类型
 */
export enum LaunchpadErrorCode {
  NOT_INITIALIZED = 'NOT_INITIALIZED',
  ALREADY_INITIALIZED = 'ALREADY_INITIALIZED',
  SALE_NOT_FOUND = 'SALE_NOT_FOUND',
  SALE_ALREADY_EXISTS = 'SALE_ALREADY_EXISTS',
  INVALID_AMOUNT = 'INVALID_AMOUNT',
  INVALID_TIME = 'INVALID_TIME',
  SALE_NOT_STARTED = 'SALE_NOT_STARTED',
  SALE_ENDED = 'SALE_ENDED',
  SALE_NOT_ENDED = 'SALE_NOT_ENDED',
  SALE_FINALIZED = 'SALE_FINALIZED',
  SALE_NOT_FINALIZED = 'SALE_NOT_FINALIZED',
  NOT_WHITELISTED = 'NOT_WHITELISTED',
  MAX_PURCHASE_EXCEEDED = 'MAX_PURCHASE_EXCEEDED',
  MIN_PURCHASE_NOT_MET = 'MIN_PURCHASE_NOT_MET',
  ALREADY_PURCHASED = 'ALREADY_PURCHASED',
  ALREADY_REFUNDED = 'ALREADY_REFUNDED',
  SALE_SUCCESSFUL = 'SALE_SUCCESSFUL',
  GOAL_NOT_REACHED = 'GOAL_NOT_REACHED',
  NOT_ADMIN = 'NOT_ADMIN',
  VESTING_NOT_FOUND = 'VESTING_NOT_FOUND',
  ALREADY_RELEASED = 'ALREADY_RELEASED',
  NO_TOKENS_TO_RELEASE = 'NO_TOKENS_TO_RELEASE',
  CLIFF_NOT_REACHED = 'CLIFF_NOT_REACHED',
  NOT_REVOCABLE = 'NOT_REVOCABLE',
  ALREADY_REVOKED = 'ALREADY_REVOKED',
  UNAUTHORIZED = 'UNAUTHORIZED',
  KYC_NOT_VERIFIED = 'KYC_NOT_VERIFIED',
  TRANSACTION_FAILED = 'TRANSACTION_FAILED',
}

/**
 * Launchpad错误
 */
export class LaunchpadError extends Error {
  constructor(
    public code: LaunchpadErrorCode,
    message: string,
    public originalError?: any
  ) {
    super(message);
    this.name = 'LaunchpadError';
  }
}

// ============================================================================
// Launchpad服务类
// ============================================================================

export class LaunchpadService {
  private walletService: WalletService;
  private aptos: Aptos;
  private contractAddress: string;

  constructor(walletService: WalletService, contractAddress: string) {
    this.walletService = walletService;
    this.aptos = walletService.getClient();
    this.contractAddress = contractAddress;
  }

  // ============================================================================
  // 初始化
  // ============================================================================

  /**
   * 初始化TokenSale模块
   * @param admin 管理员账户
   * @returns 交易哈希
   */
  async initializeTokenSale(admin: Account): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: admin.accountAddress,
        data: {
          function: `${this.contractAddress}::token_sale::initialize`,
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
   * 初始化Vesting模块
   * @param admin 管理员账户
   * @returns 交易哈希
   */
  async initializeVesting(admin: Account): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: admin.accountAddress,
        data: {
          function: `${this.contractAddress}::vesting::initialize`,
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

  // ============================================================================
  // 代币销售管理
  // ============================================================================

  /**
   * 创建代币销售
   * @param owner 项目方账户
   * @param params 销售参数
   * @returns 交易哈希
   */
  async createTokenSale(
    owner: Account,
    params: CreateSaleParams
  ): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: owner.accountAddress,
        data: {
          function: `${this.contractAddress}::token_sale::create_sale`,
          typeArguments: [],
          functionArguments: [
            params.projectName,
            params.tokenAddress,
            params.tokenSymbol,
            params.price.toString(),
            params.tokensForSale.toString(),
            params.minPurchase.toString(),
            params.maxPurchase.toString(),
            params.softCap.toString(),
            params.hardCap.toString(),
            params.startTime.toString(),
            params.endTime.toString(),
            params.claimTime.toString(),
            params.whitelistEnabled,
            params.kycRequired,
          ],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: owner,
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
   * 参与代币销售
   * @param buyer 购买者账户
   * @param params 参与参数
   * @returns 交易哈希
   */
  async participate(buyer: Account, params: ParticipateParams): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: buyer.accountAddress,
        data: {
          function: `${this.contractAddress}::token_sale::purchase`,
          typeArguments: [],
          functionArguments: [
            params.saleId.toString(),
            params.tokenAmount.toString(),
          ],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: buyer,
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
   * 领取代币
   * @param buyer 购买者账户
   * @param saleId 销售ID
   * @returns 交易哈希
   */
  async claimTokens(buyer: Account, saleId: number): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: buyer.accountAddress,
        data: {
          function: `${this.contractAddress}::token_sale::claim_tokens`,
          typeArguments: [],
          functionArguments: [saleId.toString()],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: buyer,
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
   * 退款 (销售失败时)
   * @param buyer 购买者账户
   * @param saleId 销售ID
   * @returns 交易哈希
   */
  async refund(buyer: Account, saleId: number): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: buyer.accountAddress,
        data: {
          function: `${this.contractAddress}::token_sale::refund`,
          typeArguments: [],
          functionArguments: [saleId.toString()],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: buyer,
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
   * 结束销售并确定状态
   * @param owner 项目方账户
   * @param saleId 销售ID
   * @returns 交易哈希
   */
  async finalizeSale(owner: Account, saleId: number): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: owner.accountAddress,
        data: {
          function: `${this.contractAddress}::token_sale::finalize_sale`,
          typeArguments: [],
          functionArguments: [saleId.toString()],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: owner,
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

  // ============================================================================
  // 白名单管理
  // ============================================================================

  /**
   * 添加白名单
   * @param owner 项目方账户
   * @param saleId 销售ID
   * @param addresses 地址列表
   * @returns 交易哈希
   */
  async addToWhitelist(
    owner: Account,
    saleId: number,
    addresses: string[]
  ): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: owner.accountAddress,
        data: {
          function: `${this.contractAddress}::token_sale::add_to_whitelist`,
          typeArguments: [],
          functionArguments: [saleId.toString(), addresses],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: owner,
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
   * 移除白名单
   * @param owner 项目方账户
   * @param saleId 销售ID
   * @param address 要移除的地址
   * @returns 交易哈希
   */
  async removeFromWhitelist(
    owner: Account,
    saleId: number,
    address: string
  ): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: owner.accountAddress,
        data: {
          function: `${this.contractAddress}::token_sale::remove_from_whitelist`,
          typeArguments: [],
          functionArguments: [saleId.toString(), address],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: owner,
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
   * 检查地址是否在白名单中
   * @param saleId 销售ID
   * @param address 要检查的地址
   * @returns 是否在白名单中
   */
  async isWhitelisted(saleId: number, address: string): Promise<boolean> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::token_sale::is_whitelisted`,
          typeArguments: [],
          functionArguments: [saleId.toString(), address],
        },
      });

      return result[0] as boolean;
    } catch (error: any) {
      return false;
    }
  }

  // ============================================================================
  // 查询功能
  // ============================================================================

  /**
   * 获取销售列表
   * @param limit 限制数量
   * @returns 销售列表
   */
  async getSales(limit: number = 100): Promise<TokenSale[]> {
    const sales: TokenSale[] = [];

    try {
      // 获取销售总数
      const countResult = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::token_sale::get_sale_stats`,
          typeArguments: [],
          functionArguments: ['0'],
        },
      });

      // 遍历获取所有销售
      for (let i = 0; i < limit; i++) {
        try {
          const sale = await this.getSale(i);
          sales.push(sale);
        } catch (error) {
          // 销售不存在，跳过
          break;
        }
      }
    } catch (error) {
      // 忽略错误
    }

    return sales;
  }

  /**
   * 获取销售详情
   * @param saleId 销售ID
   * @returns 销售详情
   */
  async getSale(saleId: number): Promise<TokenSale> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::token_sale::get_sale`,
          typeArguments: [],
          functionArguments: [saleId.toString()],
        },
      });

      return {
        id: Number(result[0]),
        projectName: result[1] as string,
        tokenAddress: result[2] as string,
        tokenSymbol: result[3] as string,
        price: BigInt(result[4] as string),
        totalSupply: BigInt(result[5] as string),
        tokensForSale: BigInt(result[6] as string),
        tokensSold: BigInt(result[7] as string),
        minPurchase: BigInt(result[8] as string),
        maxPurchase: BigInt(result[9] as string),
        softCap: BigInt(result[10] as string),
        hardCap: BigInt(result[11] as string),
        startTime: Number(result[12]),
        endTime: Number(result[13]),
        claimTime: Number(result[14]),
        owner: result[15] as string,
        status: Number(result[16]) as SaleStatus,
        whitelistEnabled: result[17] as boolean,
        kycRequired: result[18] as boolean,
        createdAt: Number(result[19]),
      };
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 获取完整销售详情 (包含统计信息)
   * @param saleId 销售ID
   * @returns 销售详情
   */
  async getSaleDetails(saleId: number): Promise<TokenSaleDetails> {
    const sale = await this.getSale(saleId);
    const stats = await this.getSaleStats(saleId);
    const buyersCount = await this.getBuyersCount(saleId);

    const progress =
      sale.tokensForSale > BigInt(0)
        ? Number((sale.tokensSold * BigInt(10000)) / sale.tokensForSale) / 100
        : 0;

    return {
      ...sale,
      totalRaised: stats.totalRaised,
      buyersCount,
      progress,
      remaining: sale.tokensForSale - sale.tokensSold,
    };
  }

  /**
   * 获取销售统计
   * @param saleId 销售ID
   * @returns 统计信息
   */
  async getSaleStats(saleId: number): Promise<{
    tokensSold: bigint;
    remaining: bigint;
    totalRaised: bigint;
    status: SaleStatus;
  }> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::token_sale::get_sale_stats`,
          typeArguments: [],
          functionArguments: [saleId.toString()],
        },
      });

      return {
        tokensSold: BigInt(result[0] as string),
        remaining: BigInt(result[1] as string),
        totalRaised: BigInt(result[2] as string),
        status: Number(result[3]) as SaleStatus,
      };
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 获取购买者数量
   * @param saleId 销售ID
   * @returns 购买者数量
   */
  async getBuyersCount(saleId: number): Promise<number> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::token_sale::get_buyers_count`,
          typeArguments: [],
          functionArguments: [saleId.toString()],
        },
      });

      return Number(result[0]);
    } catch (error: any) {
      return 0;
    }
  }

  /**
   * 获取用户认购记录
   * @param saleId 销售ID
   * @param buyer 购买者地址
   * @returns 认购记录
   */
  async getParticipation(saleId: number, buyer: string): Promise<Participation> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::token_sale::get_purchase`,
          typeArguments: [],
          functionArguments: [saleId.toString(), buyer],
        },
      });

      return {
        buyer: result[0] as string,
        amount: BigInt(result[1] as string),
        paid: BigInt(result[2] as string),
        claimed: result[3] as boolean,
        refunded: result[4] as boolean,
        purchaseTime: Number(result[5]),
      };
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 获取用户的所有参与记录
   * @param buyer 购买者地址
   * @param maxSaleId 最大销售ID
   * @returns 参与记录列表
   */
  async getUserParticipations(
    buyer: string,
    maxSaleId: number = 100
  ): Promise<{ saleId: number; participation: Participation }[]> {
    const participations: { saleId: number; participation: Participation }[] = [];

    for (let saleId = 0; saleId < maxSaleId; saleId++) {
      try {
        const participation = await this.getParticipation(saleId, buyer);
        participations.push({ saleId, participation });
      } catch (error) {
        // 没有参与记录，跳过
        continue;
      }
    }

    return participations;
  }

  /**
   * 计算支付金额
   * @param saleId 销售ID
   * @param tokenAmount 代币数量
   * @returns 需要支付的AIZC数量
   */
  async calculatePayment(saleId: number, tokenAmount: bigint): Promise<bigint> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::token_sale::calculate_payment`,
          typeArguments: [],
          functionArguments: [saleId.toString(), tokenAmount.toString()],
        },
      });

      return BigInt(result[0] as string);
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  // ============================================================================
  // 释放计划 (Vesting)
  // ============================================================================

  /**
   * 创建释放计划
   * @param creator 创建者账户
   * @param params 释放计划参数
   * @returns 交易哈希
   */
  async createVesting(
    creator: Account,
    params: CreateVestingParams
  ): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: creator.accountAddress,
        data: {
          function: `${this.contractAddress}::vesting::create_vesting`,
          typeArguments: [],
          functionArguments: [
            params.beneficiary,
            params.tokenAddress,
            params.totalAmount.toString(),
            params.startTime.toString(),
            params.cliffDuration.toString(),
            params.vestingDuration.toString(),
            params.vestingType,
            params.stepCount,
            params.revocable,
          ],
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
   * 释放代币
   * @param beneficiary 受益人账户
   * @param scheduleId 释放计划ID
   * @returns 交易哈希
   */
  async releaseTokens(beneficiary: Account, scheduleId: number): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: beneficiary.accountAddress,
        data: {
          function: `${this.contractAddress}::vesting::release`,
          typeArguments: [],
          functionArguments: [scheduleId.toString()],
        },
      });

      const committedTxn = await this.aptos.signAndSubmitTransaction({
        signer: beneficiary,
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
   * 撤销释放计划
   * @param creator 创建者账户
   * @param scheduleId 释放计划ID
   * @returns 交易哈希
   */
  async revokeVesting(creator: Account, scheduleId: number): Promise<string> {
    try {
      const transaction = await this.aptos.transaction.build.simple({
        sender: creator.accountAddress,
        data: {
          function: `${this.contractAddress}::vesting::revoke`,
          typeArguments: [],
          functionArguments: [scheduleId.toString()],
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
   * 获取释放计划
   * @param scheduleId 释放计划ID
   * @returns 释放计划
   */
  async getVesting(scheduleId: number): Promise<VestingSchedule> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::vesting::get_vesting`,
          typeArguments: [],
          functionArguments: [scheduleId.toString()],
        },
      });

      return {
        id: Number(result[0]),
        beneficiary: result[1] as string,
        tokenAddress: result[2] as string,
        totalAmount: BigInt(result[3] as string),
        releasedAmount: BigInt(result[4] as string),
        startTime: Number(result[5]),
        cliffDuration: Number(result[6]),
        vestingDuration: Number(result[7]),
        vestingType: Number(result[8]) as VestingType,
        stepCount: Number(result[9]),
        revocable: result[10] as boolean,
        status: Number(result[11]) as VestingStatus,
        createdAt: Number(result[12]),
        revokedAt: Number(result[13]),
      };
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 获取可释放数量
   * @param scheduleId 释放计划ID
   * @returns 可释放数量
   */
  async getReleasableAmount(scheduleId: number): Promise<bigint> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::vesting::get_releasable_amount`,
          typeArguments: [],
          functionArguments: [scheduleId.toString()],
        },
      });

      return BigInt(result[0] as string);
    } catch (error: any) {
      return BigInt(0);
    }
  }

  /**
   * 获取释放进度
   * @param scheduleId 释放计划ID
   * @returns 释放进度
   */
  async getVestingProgress(scheduleId: number): Promise<VestingProgress> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::vesting::get_vesting_progress`,
          typeArguments: [],
          functionArguments: [scheduleId.toString()],
        },
      });

      const releasedAmount = BigInt(result[0] as string);
      const releasableAmount = BigInt(result[1] as string);
      const status = Number(result[2]) as VestingStatus;

      return {
        releasedAmount,
        releasableAmount,
        status,
        progress: 0, // 需要额外计算
      };
    } catch (error: any) {
      throw this.parseError(error);
    }
  }

  /**
   * 获取受益人的所有释放计划
   * @param beneficiary 受益人地址
   * @returns 释放计划ID列表
   */
  async getBeneficiarySchedules(beneficiary: string): Promise<number[]> {
    try {
      const result = await this.aptos.view({
        payload: {
          function: `${this.contractAddress}::vesting::get_beneficiary_schedules`,
          typeArguments: [],
          functionArguments: [beneficiary],
        },
      });

      return (result[0] as string[]).map((id) => Number(id));
    } catch (error: any) {
      return [];
    }
  }

  // ============================================================================
  // 工具方法
  // ============================================================================

  /**
   * 计算销售进度百分比
   * @param tokensSold 已售出数量
   * @param tokensForSale 销售总量
   * @returns 进度百分比 (0-100)
   */
  calculateProgress(tokensSold: bigint, tokensForSale: bigint): number {
    if (tokensForSale === BigInt(0)) return 0;
    return Number((tokensSold * BigInt(10000)) / tokensForSale) / 100;
  }

  /**
   * 格式化销售状态
   * @param status 状态码
   * @returns 状态名称
   */
  formatSaleStatus(status: SaleStatus): string {
    switch (status) {
      case SaleStatus.PENDING:
        return '待开始';
      case SaleStatus.ACTIVE:
        return '进行中';
      case SaleStatus.SUCCESS:
        return '成功';
      case SaleStatus.FAILED:
        return '失败';
      case SaleStatus.FINALIZED:
        return '已结算';
      default:
        return '未知';
    }
  }

  /**
   * 格式化释放类型
   * @param type 类型码
   * @returns 类型名称
   */
  formatVestingType(type: VestingType): string {
    switch (type) {
      case VestingType.LINEAR:
        return '线性释放';
      case VestingType.STEP:
        return '阶梯释放';
      case VestingType.EXPONENTIAL:
        return '指数释放';
      default:
        return '未知';
    }
  }

  /**
   * 检查销售是否活跃
   * @param sale 销售信息
   * @returns 是否活跃
   */
  isSaleActive(sale: TokenSale): boolean {
    const now = Math.floor(Date.now() / 1000);
    return (
      sale.status === SaleStatus.ACTIVE ||
      (sale.status === SaleStatus.PENDING &&
        now >= sale.startTime &&
        now <= sale.endTime)
    );
  }

  /**
   * 检查是否可以领取
   * @param sale 销售信息
   * @returns 是否可以领取
   */
  canClaim(sale: TokenSale): boolean {
    const now = Math.floor(Date.now() / 1000);
    return (
      sale.status === SaleStatus.SUCCESS && now >= sale.claimTime
    );
  }

  /**
   * 检查是否可以退款
   * @param sale 销售信息
   * @returns 是否可以退款
   */
  canRefund(sale: TokenSale): boolean {
    return sale.status === SaleStatus.FAILED;
  }

  /**
   * 解析错误
   */
  private parseError(error: any): LaunchpadError {
    const message = error?.message || 'Unknown error';

    // 根据错误消息映射错误码
    if (message.includes('E_NOT_INITIALIZED')) {
      return new LaunchpadError(
        LaunchpadErrorCode.NOT_INITIALIZED,
        'Module not initialized',
        error
      );
    }
    if (message.includes('E_SALE_NOT_FOUND')) {
      return new LaunchpadError(
        LaunchpadErrorCode.SALE_NOT_FOUND,
        'Sale not found',
        error
      );
    }
    if (message.includes('E_SALE_ALREADY_EXISTS')) {
      return new LaunchpadError(
        LaunchpadErrorCode.SALE_ALREADY_EXISTS,
        'Sale already exists',
        error
      );
    }
    if (message.includes('E_INVALID_AMOUNT')) {
      return new LaunchpadError(
        LaunchpadErrorCode.INVALID_AMOUNT,
        'Invalid amount',
        error
      );
    }
    if (message.includes('E_INVALID_TIME')) {
      return new LaunchpadError(
        LaunchpadErrorCode.INVALID_TIME,
        'Invalid time',
        error
      );
    }
    if (message.includes('E_SALE_NOT_STARTED')) {
      return new LaunchpadError(
        LaunchpadErrorCode.SALE_NOT_STARTED,
        'Sale has not started',
        error
      );
    }
    if (message.includes('E_SALE_ENDED')) {
      return new LaunchpadError(
        LaunchpadErrorCode.SALE_ENDED,
        'Sale has ended',
        error
      );
    }
    if (message.includes('E_NOT_WHITELISTED')) {
      return new LaunchpadError(
        LaunchpadErrorCode.NOT_WHITELISTED,
        'Address not in whitelist',
        error
      );
    }
    if (message.includes('E_MAX_PURCHASE_EXCEEDED')) {
      return new LaunchpadError(
        LaunchpadErrorCode.MAX_PURCHASE_EXCEEDED,
        'Maximum purchase exceeded',
        error
      );
    }
    if (message.includes('E_MIN_PURCHASE_NOT_MET')) {
      return new LaunchpadError(
        LaunchpadErrorCode.MIN_PURCHASE_NOT_MET,
        'Minimum purchase not met',
        error
      );
    }
    if (message.includes('E_ALREADY_PURCHASED')) {
      return new LaunchpadError(
        LaunchpadErrorCode.ALREADY_PURCHASED,
        'Already purchased',
        error
      );
    }
    if (message.includes('E_VESTING_NOT_FOUND')) {
      return new LaunchpadError(
        LaunchpadErrorCode.VESTING_NOT_FOUND,
        'Vesting schedule not found',
        error
      );
    }

    return new LaunchpadError(LaunchpadErrorCode.TRANSACTION_FAILED, message, error);
  }
}

// ============================================================================
// 便捷函数
// ============================================================================

/**
 * 创建Launchpad服务实例
 */
export function createLaunchpadService(
  walletService: WalletService,
  contractAddress: string
): LaunchpadService {
  return new LaunchpadService(walletService, contractAddress);
}

// 导出类型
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
  TransactionResult,
};
