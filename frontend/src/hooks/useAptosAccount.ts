/**
 * APTOS 账户管理 Hook
 * 用于查询和管理用户的 APTOS 账户（通过 EVM 地址映射）
 */

import { useState, useEffect, useCallback } from 'react';
import { useAccount } from 'wagmi';

export interface AptosAccountInfo {
  id: number;
  user_id: number;
  evm_address: string;
  evm_chain_id: string;
  aptos_address: string;
  aptos_network: string;
  aptos_public_key: string | null;
  account_type: 'managed' | 'self_custody';
  is_primary: boolean;
  is_active: boolean;
  created_at: string;
  updated_at: string;
  last_used_at: string | null;
}

export interface AptosBalance {
  balance: string;
  formattedBalance: string;
}

export function useAptosAccount() {
  const { address: evmAddress, isConnected } = useAccount();
  const [aptosAccount, setAptosAccount] = useState<AptosAccountInfo | null>(null);
  const [balance, setBalance] = useState<AptosBalance | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  /**
   * 获取 APTOS 账户信息
   */
  const fetchAptosAccount = useCallback(async () => {
    if (!evmAddress) {
      setAptosAccount(null);
      return;
    }

    setLoading(true);
    setError(null);

    try {
      console.log(`🔍 查询 APTOS 账户映射: ${evmAddress}`);

      const response = await fetch(`/api/aptos/account/${evmAddress}`, {
        method: 'GET',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include', // 包含认证 Cookie
      });

      if (!response.ok) {
        if (response.status === 404) {
          console.log('📭 未找到 APTOS 账户映射');
          setAptosAccount(null);
          return;
        }
        throw new Error(`查询失败: ${response.statusText}`);
      }

      const data = await response.json();
      console.log(`✅ 找到 APTOS 账户:`, {
        aptosAddress: data.aptos_address,
        accountType: data.account_type,
        network: data.aptos_network,
      });

      setAptosAccount(data);
    } catch (err: any) {
      console.error('❌ 查询 APTOS 账户失败:', err);
      setError(err.message || '查询失败');
      setAptosAccount(null);
    } finally {
      setLoading(false);
    }
  }, [evmAddress]);

  /**
   * 获取 APTOS 账户余额
   */
  const fetchBalance = useCallback(async () => {
    if (!aptosAccount?.aptos_address) {
      setBalance(null);
      return;
    }

    try {
      console.log(`💰 查询 APTOS 余额: ${aptosAccount.aptos_address}`);

      const response = await fetch(`/api/aptos/balance/${aptosAccount.aptos_address}`, {
        method: 'GET',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include',
      });

      if (!response.ok) {
        throw new Error(`查询余额失败: ${response.statusText}`);
      }

      const data = await response.json();
      console.log(`✅ APTOS 余额: ${data.balance} octas (${data.formattedBalance} APT)`);

      setBalance({
        balance: data.balance,
        formattedBalance: data.formattedBalance,
      });
    } catch (err: any) {
      console.error('❌ 查询 APTOS 余额失败:', err);
      // 余额查询失败不影响主流程，只记录错误
      setBalance(null);
    }
  }, [aptosAccount?.aptos_address]);

  /**
   * 绑定自托管的 APTOS 钱包
   */
  const bindSelfCustodyWallet = useCallback(async (aptosAddress: string, aptosPublicKey?: string) => {
    if (!evmAddress) {
      throw new Error('请先连接 EVM 钱包');
    }

    setLoading(true);
    setError(null);

    try {
      console.log(`🔗 绑定自托管 APTOS 钱包:`, {
        evmAddress,
        aptosAddress,
      });

      const response = await fetch('/api/aptos/bind', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include',
        body: JSON.stringify({
          evmAddress,
          aptosAddress,
          aptosPublicKey,
        }),
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.error || '绑定失败');
      }

      const data = await response.json();
      console.log(`✅ 绑定成功:`, data);

      // 刷新账户信息
      await fetchAptosAccount();

      return data;
    } catch (err: any) {
      console.error('❌ 绑定 APTOS 钱包失败:', err);
      setError(err.message || '绑定失败');
      throw err;
    } finally {
      setLoading(false);
    }
  }, [evmAddress, fetchAptosAccount]);

  /**
   * 通过托管账户提交交易
   */
  const submitManagedTransaction = useCallback(async (payload: any) => {
    if (!evmAddress) {
      throw new Error('请先连接 EVM 钱包');
    }

    if (!aptosAccount || aptosAccount.account_type !== 'managed') {
      throw new Error('只能通过托管账户提交交易');
    }

    setLoading(true);
    setError(null);

    try {
      console.log(`📤 提交托管交易:`, payload);

      const response = await fetch('/api/aptos/transaction', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: 'include',
        body: JSON.stringify({
          evmAddress,
          payload,
        }),
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.error || '交易提交失败');
      }

      const data = await response.json();
      console.log(`✅ 交易提交成功:`, data.hash);

      // 刷新余额
      await fetchBalance();

      return data;
    } catch (err: any) {
      console.error('❌ 交易提交失败:', err);
      setError(err.message || '交易提交失败');
      throw err;
    } finally {
      setLoading(false);
    }
  }, [evmAddress, aptosAccount, fetchBalance]);

  /**
   * 刷新所有数据
   */
  const refresh = useCallback(async () => {
    await fetchAptosAccount();
    if (aptosAccount) {
      await fetchBalance();
    }
  }, [fetchAptosAccount, fetchBalance, aptosAccount]);

  // 当 EVM 地址变化时，自动查询 APTOS 账户
  useEffect(() => {
    if (isConnected && evmAddress) {
      fetchAptosAccount();
    } else {
      setAptosAccount(null);
      setBalance(null);
    }
  }, [isConnected, evmAddress, fetchAptosAccount]);

  // 当 APTOS 账户变化时，自动查询余额
  useEffect(() => {
    if (aptosAccount) {
      fetchBalance();
    } else {
      setBalance(null);
    }
  }, [aptosAccount, fetchBalance]);

  return {
    // 账户信息
    aptosAccount,
    balance,

    // 状态
    loading,
    error,

    // 操作方法
    fetchAptosAccount,
    fetchBalance,
    bindSelfCustodyWallet,
    submitManagedTransaction,
    refresh,

    // 便捷属性
    isManaged: aptosAccount?.account_type === 'managed',
    isSelfCustody: aptosAccount?.account_type === 'self_custody',
    hasAptosAccount: !!aptosAccount,
    aptosAddress: aptosAccount?.aptos_address || null,
  };
}
