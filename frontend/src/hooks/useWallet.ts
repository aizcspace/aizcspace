/**
 * Aptos 钱包连接 Hook
 * 支持 Petra Wallet 和 Martian Wallet
 */

import { useWallet as useAptosWallet } from '@aptos-labs/wallet-adapter-react';
import { Types } from 'aptos';
import { aptosClient, formatAddress, isValidAptosAddress } from '@/config/aptos';
import { useToast } from '@/hooks/use-toast';

export interface UseWalletReturn {
  // 钱包状态
  connected: boolean;
  connecting: boolean;
  disconnecting: boolean;
  address: string | null;
  publicKey: string | null;
  walletName: string | null;

  // 钱包信息
  formattedAddress: string;
  balance: bigint | null;

  // 钱包操作
  connect: () => Promise<void>;
  disconnect: () => Promise<void>;
  switchWallet: (walletName: string) => Promise<void>;

  // 交易操作
  signAndSubmitTransaction: (payload: Types.TransactionPayload) => Promise<Types.PendingTransaction>;
  signMessage: (message: string) => Promise<{ signature: string }>;

  // 查询操作
  getBalance: () => Promise<bigint>;
  getAccountResources: () => Promise<Types.MoveResource[]>;
}

/**
 * Aptos 钱包 Hook
 */
export function useWallet(): UseWalletReturn {
  const {
    connected,
    account,
    wallet,
    connect: connectWallet,
    disconnect: disconnectWallet,
    signAndSubmitTransaction: signAndSubmit,
    signMessage: sign,
  } = useAptosWallet() as any;

  const { toast } = useToast();

  // ================================================================
  // 计算属性
  // ================================================================

  const address = (account?.address as any)?.toString() || null;
  const publicKey = (account?.publicKey as any)?.toString() || null;
  const walletName = wallet?.name || null;
  const formattedAddress = address ? formatAddress(address) : '';

  // ================================================================
  // 连接钱包
  // ================================================================

  const connect = async (): Promise<void> => {
    try {
      await (connectWallet as any)();
      toast({
        title: '钱包已连接',
        description: `已连接到 ${walletName || '钱包'}`,
      });
    } catch (error) {
      console.error('Failed to connect wallet:', error);
      toast({
        title: '连接失败',
        description: error instanceof Error ? error.message : '请检查钱包扩展是否已安装',
        variant: 'destructive',
      });
      throw error;
    }
  };

  // ================================================================
  // 断开连接
  // ================================================================

  const disconnect = async (): Promise<void> => {
    try {
      await disconnectWallet();
      toast({
        title: '钱包已断开',
        description: '您已安全断开钱包连接',
      });
    } catch (error) {
      console.error('Failed to disconnect wallet:', error);
      toast({
        title: '断开连接失败',
        description: error instanceof Error ? error.message : '未知错误',
        variant: 'destructive',
      });
      throw error;
    }
  };

  // ================================================================
  // 切换钱包
  // ================================================================

  const switchWallet = async (newWalletName: string): Promise<void> => {
    try {
      if (connected) {
        await disconnectWallet();
      }
      // 注意：实际切换逻辑取决于钱包适配器的实现
      // 可能需要用户手动在浏览器扩展中切换
      await connectWallet(newWalletName);
    } catch (error) {
      console.error('Failed to switch wallet:', error);
      toast({
        title: '切换钱包失败',
        description: error instanceof Error ? error.message : '未知错误',
        variant: 'destructive',
      });
      throw error;
    }
  };

  // ================================================================
  // 签名并提交交易
  // ================================================================

  const signAndSubmitTransaction = async (
    payload: Types.TransactionPayload
  ): Promise<Types.PendingTransaction> => {
    if (!connected || !address) {
      throw new Error('钱包未连接');
    }

    try {
      const response = await signAndSubmit({
        type: 'entry_function_payload',
        ...payload,
      } as any);

      toast({
        title: '交易已提交',
        description: '交易正在处理中...',
      });

      return response as Types.PendingTransaction;
    } catch (error) {
      console.error('Transaction failed:', error);
      toast({
        title: '交易失败',
        description: error instanceof Error ? error.message : '交易被拒绝或失败',
        variant: 'destructive',
      });
      throw error;
    }
  };

  // ================================================================
  // 签名消息
  // ================================================================

  const signMessage = async (message: string): Promise<{ signature: string }> => {
    if (!connected) {
      throw new Error('钱包未连接');
    }

    try {
      const result = await sign({
        message,
        nonce: Date.now().toString(),
      });

      return { signature: (result.signature as any)?.toString() || '' };
    } catch (error) {
      console.error('Message signing failed:', error);
      toast({
        title: '签名失败',
        description: error instanceof Error ? error.message : '签名被拒绝',
        variant: 'destructive',
      });
      throw error;
    }
  };

  // ================================================================
  // 获取余额
  // ================================================================

  const getBalance = async (): Promise<bigint> => {
    if (!address) {
      return BigInt(0);
    }

    try {
      // 获取 APT 余额
      const resources = await (aptosClient as any).getAccountResources({
        accountAddress: address,
      });

      const accountResource = resources.find(
        (r) => r.type === '0x1::coin::CoinStore<0x1::aptos_coin::AptosCoin>'
      );

      if (accountResource && 'data' in accountResource) {
        const data = accountResource.data as { coin: { value: string } };
        return BigInt(data.coin.value);
      }

      return BigInt(0);
    } catch (error) {
      console.error('Failed to get balance:', error);
      return BigInt(0);
    }
  };

  // ================================================================
  // 获取账户资源
  // ================================================================

  const getAccountResources = async (): Promise<Types.MoveResource[]> => {
    if (!address) {
      return [];
    }

    try {
      return await (aptosClient as any).getAccountResources({
        accountAddress: address,
      });
    } catch (error) {
      console.error('Failed to get account resources:', error);
      return [];
    }
  };

  // ================================================================
  // 返回
  // ================================================================

  return {
    // 状态
    connected,
    connecting: false,
    disconnecting: false,
    address,
    publicKey,
    walletName,

    // 信息
    formattedAddress,
    balance: null, // 可以通过 getBalance() 获取

    // 操作
    connect,
    disconnect,
    switchWallet,

    // 交易
    signAndSubmitTransaction,
    signMessage,

    // 查询
    getBalance,
    getAccountResources,
  };
}

/**
 * 验证钱包地址
 */
export function useValidateAddress() {
  return {
    isValid: isValidAptosAddress,
    format: formatAddress,
  };
}
