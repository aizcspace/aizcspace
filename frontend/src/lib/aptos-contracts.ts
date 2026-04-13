/**
 * Aptos 智能合约配置和网关
 * 提供与 AIT 和 AIZC 代币合约的交互接口
 */

import { Aptos, AptosConfig, Network } from '@aptos-labs/ts-sdk';

// 从环境变量读取配置
const APTOS_NETWORK = (import.meta as any).env?.VITE_APTOS_NETWORK || 'testnet';
const APTOS_NODE_URL = (import.meta as any).env?.VITE_APTOS_NODE_URL || 'http://10.54.1.21/v1';
const APTOS_FAUCET_URL = (import.meta as any).env?.VITE_APTOS_FAUCET_URL;

// 合约地址
export const AIZC_ADMIN_ADDRESS = (import.meta as any).env?.VITE_AIZC_ADMIN_ADDRESS || '0x5bea7869d14f242ebc1e6abd60bf3dd60ba10771cf253c3daa5fb6c2fb4a605b';
export const FEE_ADMIN_ADDRESS = (import.meta as any).env?.VITE_FEE_ADMIN_ADDRESS || '0x5bea7869d14f242ebc1e6abd60bf3dd60ba10771cf253c3daa5fb6c2fb4a605b';

// 代币类型
export const AIT_TOKEN_TYPE = `${AIZC_ADMIN_ADDRESS}::ai_token::AIToken` as `${string}::${string}::${string}`;
export const AIZC_TOKEN_TYPE = `${AIZC_ADMIN_ADDRESS}::aizc_token::AIZCCoin` as `${string}::${string}::${string}`;
export const POWER_TOKEN_TYPE = `${AIZC_ADMIN_ADDRESS}::power_token::PowerToken` as `${string}::${string}::${string}`;

// 初始化 Aptos 客户端
let aptosConfig: AptosConfig;
if (APTOS_NODE_URL) {
  aptosConfig = new AptosConfig({
    network: APTOS_NETWORK as Network,
    fullnode: APTOS_NODE_URL,
    faucet: APTOS_FAUCET_URL
  });
} else {
  aptosConfig = new AptosConfig({
    network: APTOS_NETWORK as Network
  });
}

export const aptosClient = new Aptos(aptosConfig);

/**
 * AIT 代币合约接口
 */
export class AITContract {
  /**
   * 注册 AIT 代币
   */
  static async register(account: any) {
    const transaction = await aptosClient.transaction.build.simple({
      sender: account.address,
      data: {
        function: `${AIZC_ADMIN_ADDRESS}::ai_token::register`,
        functionArguments: []
      }
    });
    return transaction;
  }

  /**
   * 获取 AIT 余额
   */
  static async getBalance(address: string): Promise<number> {
    try {
      const resource = await aptosClient.getAccountCoinAmount({
        accountAddress: address,
        coinType: AIT_TOKEN_TYPE
      });
      return resource / 100_000_000; // 转换为实际数量（8 位小数）
    } catch (error) {
      console.error('获取 AIT 余额失败:', error);
      return 0;
    }
  }

  /**
   * 获取基础价格
   */
  static async getBasePrice(): Promise<number> {
    try {
      const [result] = await aptosClient.view({
        payload: {
          function: `${AIZC_ADMIN_ADDRESS}::ai_token::base_price`,
          functionArguments: []
        }
      });
      return Number(result) / 100_000_000; // 转换为实际价格
    } catch (error) {
      console.error('获取 AIT 基础价格失败:', error);
      return 0;
    }
  }

  /**
   * 获取释放信息
   */
  static async getReleaseInfo(): Promise<{
    startTs: number;
    cliffTs: number;
    released: number;
    total: number;
  }> {
    try {
      const [startTs, cliffTs, released, total] = await aptosClient.view({
        payload: {
          function: `${AIZC_ADMIN_ADDRESS}::ai_token::release_info`,
          functionArguments: []
        }
      });
      return {
        startTs: Number(startTs),
        cliffTs: Number(cliffTs),
        released: Number(released) / 100_000_000,
        total: Number(total) / 100_000_000
      };
    } catch (error) {
      console.error('获取 AIT 释放信息失败:', error);
      return {
        startTs: 0,
        cliffTs: 0,
        released: 0,
        total: 0
      };
    }
  }

  /**
   * 销毁 AIT（AI 服务消耗）
   */
  static async burn(account: any, amount: number, reason: string) {
    const amountInSmallestUnit = Math.floor(amount * 100_000_000);
    const transaction = await aptosClient.transaction.build.simple({
      sender: account.address,
      data: {
        function: `${AIZC_ADMIN_ADDRESS}::ai_token::burn`,
        functionArguments: [amountInSmallestUnit, Array.from(new TextEncoder().encode(reason))]
      }
    });
    return transaction;
  }
}

/**
 * AIZC 代币合约接口
 */
export class AIZCContract {
  /**
   * 注册 AIZC 代币
   */
  static async register(account: any) {
    const transaction = await aptosClient.transaction.build.simple({
      sender: account.address,
      data: {
        function: `${AIZC_ADMIN_ADDRESS}::aizc_token::register`,
        functionArguments: []
      }
    });
    return transaction;
  }

  /**
   * 获取 AIZC 余额
   */
  static async getBalance(address: string): Promise<number> {
    try {
      const resource = await aptosClient.getAccountCoinAmount({
        accountAddress: address,
        coinType: AIZC_TOKEN_TYPE
      });
      return resource / 100_000_000; // 转换为实际数量（8 位小数）
    } catch (error) {
      console.error('获取 AIZC 余额失败:', error);
      return 0;
    }
  }

  /**
   * 获取费率档位
   */
  static async getFeeTiers(): Promise<Array<{ minStake: number; discountBps: number }>> {
    try {
      const [tiers] = await aptosClient.view({
        payload: {
          function: `${AIZC_ADMIN_ADDRESS}::aizc_token::fee_tiers`,
          functionArguments: []
        }
      });
      return (tiers as any[]).map((tier: any) => ({
        minStake: Number(tier.min_stake) / 100_000_000,
        discountBps: Number(tier.discount_bps)
      }));
    } catch (error) {
      console.error('获取 AIZC 费率档位失败:', error);
      return [];
    }
  }

  /**
   * 获取释放信息
   */
  static async getReleaseInfo(): Promise<{
    startTs: number;
    cliffTs: number;
    released: number;
    total: number;
  }> {
    try {
      const [startTs, cliffTs, released, total] = await aptosClient.view({
        payload: {
          function: `${AIZC_ADMIN_ADDRESS}::aizc_token::release_info`,
          functionArguments: []
        }
      });
      return {
        startTs: Number(startTs),
        cliffTs: Number(cliffTs),
        released: Number(released) / 100_000_000,
        total: Number(total) / 100_000_000
      };
    } catch (error) {
      console.error('获取 AIZC 释放信息失败:', error);
      return {
        startTs: 0,
        cliffTs: 0,
        released: 0,
        total: 0
      };
    }
  }

  /**
   * 解析费率折扣
   */
  static async resolveDiscount(stakeAmount: number): Promise<number> {
    try {
      const amountInSmallestUnit = Math.floor(stakeAmount * 100_000_000);
      const [discount] = await aptosClient.view({
        payload: {
          function: `${AIZC_ADMIN_ADDRESS}::aizc_token::resolve_discount`,
          functionArguments: [amountInSmallestUnit]
        }
      });
      return Number(discount);
    } catch (error) {
      console.error('解析 AIZC 费率折扣失败:', error);
      return 0;
    }
  }
}

/**
 * 通用工具函数
 */
export class ContractUtils {
  /**
   * 检查账户是否已注册代币
   */
  static async isTokenRegistered(address: string, tokenType: string): Promise<boolean> {
    try {
      await aptosClient.getAccountCoinAmount({
        accountAddress: address,
        coinType: tokenType as `${string}::${string}::${string}`
      });
      return true;
    } catch (error) {
      return false;
    }
  }

  /**
   * 转账
   */
  static async transfer(account: any, recipient: string, amount: number, tokenType: string) {
    const amountInSmallestUnit = Math.floor(amount * 100_000_000);
    const transaction = await aptosClient.transaction.build.simple({
      sender: account.address,
      data: {
        function: '0x1::coin::transfer',
        typeArguments: [tokenType],
        functionArguments: [recipient, amountInSmallestUnit]
      }
    });
    return transaction;
  }

  /**
   * 格式化地址
   */
  static formatAddress(address: string): string {
    if (address.length <= 10) return address;
    return `${address.slice(0, 6)}...${address.slice(-4)}`;
  }

  /**
   * 格式化金额
   */
  static formatAmount(amount: number, decimals: number = 2): string {
    return amount.toLocaleString('en-US', {
      minimumFractionDigits: decimals,
      maximumFractionDigits: decimals
    });
  }
}

export default {
  AITContract,
  AIZCContract,
  ContractUtils,
  aptosClient
};
