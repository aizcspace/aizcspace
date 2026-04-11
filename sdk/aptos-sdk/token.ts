/**
 * GAAS Platform - Aptos SDK 封装
 * 代币操作模块
 */

import {
  Aptos,
  Account,
  AccountAddress,
} from '@aptos-labs/ts-sdk';
import { WalletService } from './wallet';

export interface TokenInfo {
  name: string;
  symbol: string;
  decimals: number;
  totalSupply?: bigint;
  maxSupply?: bigint;
}

export interface TransferOptions {
  memo?: string;
  maxGasAmount?: bigint;
}

export class TokenService {
  private walletService: WalletService;
  private aptos: Aptos;
  private contractAddress: string;

  constructor(walletService: WalletService, contractAddress: string) {
    this.walletService = walletService;
    this.aptos = walletService.getClient();
    this.contractAddress = contractAddress;
  }

  /**
   * 获取 AIZC 代币信息
   */
  async getAIZCInfo(): Promise<TokenInfo> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::aizc_token::token_info`,
        typeArguments: [],
        functionArguments: [],
      },
    });

    return {
      name: result[0] as string,
      symbol: result[1] as string,
      decimals: result[2] as number,
    };
  }

  /**
   * 获取 AIT 代币信息
   */
  async getAITInfo(): Promise<TokenInfo> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::ait_token::token_info`,
        typeArguments: [],
        functionArguments: [],
      },
    });

    return {
      name: result[0] as string,
      symbol: result[1] as string,
      decimals: result[2] as number,
    };
  }

  /**
   * 获取 AIZC 余额
   */
  async getAIZCBalance(address: string): Promise<bigint> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::aizc_token::balance_of`,
        typeArguments: [],
        functionArguments: [address],
      },
    });

    return BigInt(result[0] as string);
  }

  /**
   * 获取 AIT 余额
   */
  async getAITBalance(address: string): Promise<bigint> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::ait_token::balance_of`,
        typeArguments: [],
        functionArguments: [address],
      },
    });

    return BigInt(result[0] as string);
  }

  /**
   * 转账 AIZC
   */
  async transferAIZC(
    from: Account,
    to: string,
    amount: bigint,
    options?: TransferOptions
  ): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: from.accountAddress,
      data: {
        function: `${this.contractAddress}::aizc_token::transfer`,
        typeArguments: [],
        functionArguments: [to, amount.toString()],
      },
      options: {
        maxGasAmount: options?.maxGasAmount?.toString(),
      },
    });

    const committedTxn = await this.aptos.signAndSubmitTransaction({
      signer: from,
      transaction,
    });

    await this.aptos.waitForTransaction({
      transactionHash: committedTxn.hash,
    });

    return committedTxn.hash;
  }

  /**
   * 转账 AIT
   */
  async transferAIT(
    from: Account,
    to: string,
    amount: bigint,
    options?: TransferOptions
  ): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: from.accountAddress,
      data: {
        function: `${this.contractAddress}::ait_token::transfer`,
        typeArguments: [],
        functionArguments: [to, amount.toString()],
      },
      options: {
        maxGasAmount: options?.maxGasAmount?.toString(),
      },
    });

    const committedTxn = await this.aptos.signAndSubmitTransaction({
      signer: from,
      transaction,
    });

    await this.aptos.waitForTransaction({
      transactionHash: committedTxn.hash,
    });

    return committedTxn.hash;
  }

  /**
   * 铸造 AIZC (仅管理员)
   */
  async mintAIZC(
    admin: Account,
    to: string,
    amount: bigint
  ): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: admin.accountAddress,
      data: {
        function: `${this.contractAddress}::aizc_token::mint`,
        typeArguments: [],
        functionArguments: [to, amount.toString()],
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
  }

  /**
   * 铸造 AIT (仅管理员)
   */
  async mintAIT(
    admin: Account,
    to: string,
    amount: bigint
  ): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: admin.accountAddress,
      data: {
        function: `${this.contractAddress}::ait_token::mint`,
        typeArguments: [],
        functionArguments: [to, amount.toString()],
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
  }

  /**
   * 销毁 AIZC
   */
  async burnAIZC(account: Account, amount: bigint): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: account.accountAddress,
      data: {
        function: `${this.contractAddress}::aizc_token::burn`,
        typeArguments: [],
        functionArguments: [amount.toString()],
      },
    });

    const committedTxn = await this.aptos.signAndSubmitTransaction({
      signer: account,
      transaction,
    });

    await this.aptos.waitForTransaction({
      transactionHash: committedTxn.hash,
    });

    return committedTxn.hash;
  }

  /**
   * 销毁 AIT
   */
  async burnAIT(account: Account, amount: bigint): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: account.accountAddress,
      data: {
        function: `${this.contractAddress}::ait_token::burn`,
        typeArguments: [],
        functionArguments: [amount.toString()],
      },
    });

    const committedTxn = await this.aptos.signAndSubmitTransaction({
      signer: account,
      transaction,
    });

    await this.aptos.waitForTransaction({
      transactionHash: committedTxn.hash,
    });

    return committedTxn.hash;
  }

  /**
   * 获取 AIZC 总供应量
   */
  async getAIZCTotalSupply(): Promise<bigint> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::aizc_token::total_supply`,
        typeArguments: [],
        functionArguments: [],
      },
    });

    return BigInt(result[0] as string);
  }

  /**
   * 获取 AIT 总供应量
   */
  async getAITTotalSupply(): Promise<bigint> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::ait_token::total_supply`,
        typeArguments: [],
        functionArguments: [],
      },
    });

    return BigInt(result[0] as string);
  }

  /**
   * 获取 AIZC 最大供应量
   */
  async getAIZCMaxSupply(): Promise<bigint> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::aizc_token::max_supply`,
        typeArguments: [],
        functionArguments: [],
      },
    });

    return BigInt(result[0] as string);
  }

  /**
   * 获取 AIZC 已铸造总量
   */
  async getAIZCTotalMinted(): Promise<bigint> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::aizc_token::total_minted`,
        typeArguments: [],
        functionArguments: [],
      },
    });

    return BigInt(result[0] as string);
  }

  /**
   * 获取 AIZC 已销毁总量
   */
  async getAIZCTotalBurned(): Promise<bigint> {
    const result = await this.aptos.view({
      payload: {
        function: `${this.contractAddress}::aizc_token::total_burned`,
        typeArguments: [],
        functionArguments: [],
      },
    });

    return BigInt(result[0] as string);
  }

  /**
   * 格式化代币数量 (考虑小数位)
   */
  formatAmount(amount: bigint, decimals: number = 8): string {
    const divisor = BigInt(10 ** decimals);
    const integerPart = amount / divisor;
    const fractionalPart = amount % divisor;

    if (fractionalPart === BigInt(0)) {
      return integerPart.toString();
    }

    const fractionalStr = fractionalPart.toString().padStart(decimals, '0');
    return `${integerPart}.${fractionalStr}`.replace(/\.?0+$/, '');
  }

  /**
   * 解析代币数量 (考虑小数位)
   */
  parseAmount(amount: string, decimals: number = 8): bigint {
    const [integerPart, fractionalPart = ''] = amount.split('.');
    const paddedFractional = fractionalPart.padEnd(decimals, '0').slice(0, decimals);
    const fullAmount = integerPart + paddedFractional;
    return BigInt(fullAmount);
  }
}

// 导出便捷函数
export function createTokenService(
  walletService: WalletService,
  contractAddress: string
): TokenService {
  return new TokenService(walletService, contractAddress);
}
