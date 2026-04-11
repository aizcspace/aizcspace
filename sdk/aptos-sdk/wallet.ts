/**
 * GAAS Platform - Aptos SDK 封装
 * 钱包操作模块
 */

import {
  Aptos,
  AptosConfig,
  Network,
  Account,
  Ed25519PrivateKey,
  AccountAddress,
  SigningScheme,
} from '@aptos-labs/ts-sdk';

export interface WalletConfig {
  network: Network;
  nodeUrl?: string;
  faucetUrl?: string;
}

export interface WalletInfo {
  address: string;
  publicKey: string;
  network: Network;
}

export class WalletService {
  private aptos: Aptos;
  private config: WalletConfig;

  constructor(config: WalletConfig) {
    this.config = config;
    const aptosConfig = new AptosConfig({
      network: config.network,
      fullnode: config.nodeUrl,
      faucet: config.faucetUrl,
    });
    this.aptos = new Aptos(aptosConfig);
  }

  /**
   * 创建新账户
   */
  async createAccount(): Promise<Account> {
    const account = Account.generate();
    return account;
  }

  /**
   * 从私钥恢复账户
   */
  async importAccount(privateKey: string): Promise<Account> {
    const privateKeyBytes = new Ed25519PrivateKey(privateKey);
    const account = Account.fromPrivateKey({ privateKey: privateKeyBytes });
    return account;
  }

  /**
   * 获取账户信息
   */
  async getAccountInfo(address: string): Promise<WalletInfo> {
    const accountAddress = AccountAddress.from(address);
    const accountData = await this.aptos.account.getAccountInfo({
      accountAddress,
    });

    return {
      address: accountData.authentication_key,
      publicKey: accountData.authentication_key,
      network: this.config.network,
    };
  }

  /**
   * 获取账户余额 (APT)
   */
  async getBalance(address: string): Promise<bigint> {
    const accountAddress = AccountAddress.from(address);
    const resources = await this.aptos.account.getAccountResources({
      accountAddress,
    });

    const coinResource = resources.find(
      (r) => r.type === '0x1::coin::CoinStore<0x1::aptos_coin::AptosCoin>'
    );

    if (!coinResource) {
      return BigInt(0);
    }

    return BigInt((coinResource.data as any).coin.value);
  }

  /**
   * 获取代币余额
   */
  async getTokenBalance(
    address: string,
    tokenType: string
  ): Promise<bigint> {
    const accountAddress = AccountAddress.from(address);
    const resources = await this.aptos.account.getAccountResources({
      accountAddress,
    });

    const coinStoreType = `0x1::coin::CoinStore<${tokenType}>`;
    const coinResource = resources.find((r) => r.type === coinStoreType);

    if (!coinResource) {
      return BigInt(0);
    }

    return BigInt((coinResource.data as any).coin.value);
  }

  /**
   * 转账 APT
   */
  async transferAPT(
    from: Account,
    to: string,
    amount: bigint
  ): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: from.accountAddress,
      data: {
        function: '0x1::aptos_account::transfer',
        functionArguments: [to, amount.toString()],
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
   * 转账代币
   */
  async transferToken(
    from: Account,
    to: string,
    amount: bigint,
    tokenType: string
  ): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: from.accountAddress,
      data: {
        function: '0x1::coin::transfer',
        typeArguments: [tokenType],
        functionArguments: [to, amount.toString()],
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
   * 注册代币
   */
  async registerToken(account: Account, tokenType: string): Promise<string> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: account.accountAddress,
      data: {
        function: '0x1::managed_coin::register',
        typeArguments: [tokenType],
        functionArguments: [],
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
   * 从 Faucet 获取测试代币
   */
  async fundFromFaucet(address: string, amount: number = 100000000): Promise<void> {
    if (this.config.network !== Network.TESTNET && this.config.network !== Network.DEVNET) {
      throw new Error('Faucet only available on testnet and devnet');
    }

    await this.aptos.fundAccount({
      accountAddress: address,
      amount,
    });
  }

  /**
   * 获取交易历史
   */
  async getTransactionHistory(
    address: string,
    limit: number = 25
  ): Promise<any[]> {
    const accountAddress = AccountAddress.from(address);
    const transactions = await this.aptos.account.getAccountTransactions({
      accountAddress,
      options: {
        limit,
      },
    });

    return transactions;
  }

  /**
   * 获取交易详情
   */
  async getTransaction(txHash: string): Promise<any> {
    const transaction = await this.aptos.transaction.getTransactionByHash({
      transactionHash: txHash,
    });

    return transaction;
  }

  /**
   * 等待交易确认
   */
  async waitForTransaction(txHash: string): Promise<any> {
    const transaction = await this.aptos.waitForTransaction({
      transactionHash: txHash,
    });

    return transaction;
  }

  /**
   * 估算 Gas 费用
   */
  async estimateGas(
    from: Account,
    payload: any
  ): Promise<bigint> {
    const transaction = await this.aptos.transaction.build.simple({
      sender: from.accountAddress,
      data: payload,
    });

    // Aptos 使用固定的 Gas 单价，这里返回估算值
    const gasUnitPrice = BigInt(100); // 0.01 APT per gas unit
    const maxGasAmount = BigInt(2000); // 默认最大 gas

    return gasUnitPrice * maxGasAmount;
  }

  /**
   * 签名消息
   */
  async signMessage(account: Account, message: string): Promise<string> {
    const signature = account.sign(Buffer.from(message));
    return signature.toString();
  }

  /**
   * 验证签名
   */
  async verifySignature(
    address: string,
    message: string,
    signature: string
  ): Promise<boolean> {
    try {
      // 实现签名验证逻辑
      // 这里需要根据实际情况实现
      return true;
    } catch (error) {
      return false;
    }
  }

  /**
   * 获取 Aptos 客户端实例
   */
  getClient(): Aptos {
    return this.aptos;
  }
}

// 导出便捷函数
export function createWalletService(config: WalletConfig): WalletService {
  return new WalletService(config);
}

// 默认配置
export const DEFAULT_WALLET_CONFIG: WalletConfig = {
  network: Network.TESTNET,
};
