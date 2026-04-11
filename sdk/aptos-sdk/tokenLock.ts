/**
 * GAAS Platform - Aptos SDK 封装
 * 代币锁定操作模块
 */

import {
  Aptos,
  Account,
} from '@aptos-labs/ts-sdk';
import { WalletService } from './wallet';

export interface LockInfo {
  amount: bigint;
  lockTime: bigint;
  unlockTime: bigint;
}

export interface LockRecord extends LockInfo {
  lockId: number;
  canUnlock: boolean;
  remainingTime: bigint;
}

export class TokenLockService {
  private walletService: WalletService;
  private aptos: Aptos;
  private contractAddress: string;

  constructor(walletService: WalletService, contractAddress: string) {
    this.walletService = walletService;
    this.aptos = walletService.getClient();
    this.contractAddress = contractAddress;
  }

  /**
   * 初始化用户锁定信息
   */
  async initialize(user: Account, tokenType: string): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: user.accountAddress,
      data: {
        function: `${this.contractAddress}::token_lock::initialize`,
        typeArguments: [tokenType],
        functionArguments: [],
      },
    });

    const committedTxn = await this.aptos.signAndSubmitTransaction({
      signer: user,
      transaction,
    });

    await this.aptos.waitForTransaction({
      transactionHash: committedTxn.hash,
    });

    return committedTxn.hash;
  }

  /**
   * 锁定代币
   */
  async lock(
    user: Account,
    amount: bigint,
    tokenType: string
  ): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: user.accountAddress,
      data: {
        function: `${this.contractAddress}::token_lock::lock`,
        typeArguments: [tokenType],
        functionArguments: [amount.toString()],
      },
    });

    const committedTxn = await this.aptos.signAndSubmitTransaction({
      signer: user,
      transaction,
    });

    await this.aptos.waitForTransaction({
      transactionHash: committedTxn.hash,
    });

    return committedTxn.hash;
  }

  /**
   * 解锁代币
   */
  async unlock(
    user: Account,
    lockId: number,
    tokenType: string
  ): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: user.accountAddress,
      data: {
        function: `${this.contractAddress}::token_lock::unlock`,
        typeArguments: [tokenType],
        functionArguments: [lockId.toString()],
      },
    });

    const committedTxn = await this.aptos.signAndSubmitTransaction({
      signer: user,
      transaction,
    });

    await this.aptos.waitForTransaction({
      transactionHash: committedTxn.hash,
    });

    return committedTxn.hash;
  }

  /**
   * 批量解锁所有到期的代币
   */
  async unlockAll(user: Account, tokenType: string): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: user.accountAddress,
      data: {
        function: `${this.contractAddress}::token_lock::unlock_all`,
        typeArguments: [tokenType],
        functionArguments: [],
      },
    });

    const committedTxn = await this.aptos.signAndSubmitTransaction({
      signer: user,
      transaction,
    });

    await this.aptos.waitForTransaction({
      transactionHash: committedTxn.hash,
    });

    return committedTxn.hash;
  }

  /**
   * 获取锁定记录信息
   */
  async getLockInfo(
    userAddress: string,
    lockId: number,
    tokenType: string
  ): Promise<LockInfo> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::token_lock::get_lock_info`,
        typeArguments: [tokenType],
        functionArguments: [userAddress, lockId.toString()],
      },
    });

    return {
      amount: BigInt(result[0] as string),
      lockTime: BigInt(result[1] as string),
      unlockTime: BigInt(result[2] as string),
    };
  }

  /**
   * 获取总锁定金额
   */
  async getTotalLocked(
    userAddress: string,
    tokenType: string
  ): Promise<bigint> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::token_lock::get_total_locked`,
        typeArguments: [tokenType],
        functionArguments: [userAddress],
      },
    });

    return BigInt(result[0] as string);
  }

  /**
   * 检查是否可以解锁
   */
  async canUnlock(
    userAddress: string,
    lockId: number,
    tokenType: string
  ): Promise<boolean> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::token_lock::can_unlock`,
        typeArguments: [tokenType],
        functionArguments: [userAddress, lockId.toString()],
      },
    });

    return result[0] as boolean;
  }

  /**
   * 获取剩余锁定时间 (秒)
   */
  async getRemainingLockTime(
    userAddress: string,
    lockId: number,
    tokenType: string
  ): Promise<bigint> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::token_lock::remaining_lock_time`,
        typeArguments: [tokenType],
        functionArguments: [userAddress, lockId.toString()],
      },
    });

    return BigInt(result[0] as string);
  }

  /**
   * 获取用户所有锁定记录
   * 注意: 这个函数需要遍历所有可能的 lockId，效率较低
   * 建议在后端实现索引服务
   */
  async getAllLockRecords(
    userAddress: string,
    tokenType: string,
    maxLockId: number = 100
  ): Promise<LockRecord[]> {
    const records: LockRecord[] = [];

    for (let lockId = 0; lockId < maxLockId; lockId++) {
      try {
        const lockInfo = await this.getLockInfo(userAddress, lockId, tokenType);
        const canUnlock = await this.canUnlock(userAddress, lockId, tokenType);
        const remainingTime = await this.getRemainingLockTime(
          userAddress,
          lockId,
          tokenType
        );

        records.push({
          lockId,
          ...lockInfo,
          canUnlock,
          remainingTime,
        });
      } catch (error) {
        // 锁定记录不存在，跳过
        continue;
      }
    }

    return records;
  }

  /**
   * 格式化剩余时间为人类可读格式
   */
  formatRemainingTime(seconds: bigint): string {
    const totalSeconds = Number(seconds);

    if (totalSeconds === 0) {
      return '已解锁';
    }

    const days = Math.floor(totalSeconds / (24 * 60 * 60));
    const hours = Math.floor((totalSeconds % (24 * 60 * 60)) / (60 * 60));
    const minutes = Math.floor((totalSeconds % (60 * 60)) / 60);

    const parts: string[] = [];
    if (days > 0) parts.push(`${days}天`);
    if (hours > 0) parts.push(`${hours}小时`);
    if (minutes > 0) parts.push(`${minutes}分钟`);

    return parts.join(' ') || '不到1分钟';
  }

  /**
   * 计算解锁时间戳
   */
  calculateUnlockTimestamp(lockTime: bigint, lockDuration: number = 30 * 24 * 60 * 60): Date {
    const unlockTimestamp = Number(lockTime) + lockDuration;
    return new Date(unlockTimestamp * 1000);
  }

  /**
   * 获取 AIZC 代币类型
   */
  getAIZCTokenType(): string {
    return `${this.contractAddress}::aizc_token::AIZC`;
  }

  /**
   * 获取 AIT 代币类型
   */
  getAITTokenType(): string {
    return `${this.contractAddress}::ait_token::AIT`;
  }
}

// 导出便捷函数
export function createTokenLockService(
  walletService: WalletService,
  contractAddress: string
): TokenLockService {
  return new TokenLockService(walletService, contractAddress);
}

// 常量
export const LOCK_DURATION_SECONDS = 30 * 24 * 60 * 60; // 30天
export const LOCK_DURATION_DAYS = 30;
