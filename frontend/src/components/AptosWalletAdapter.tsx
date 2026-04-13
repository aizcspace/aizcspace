import React, { useEffect, useCallback, useState } from 'react';
import { useWallet } from '@aptos-labs/wallet-adapter-react';
import { useWalletStore } from '../stores/walletStore';
import { aptosClient, TOKEN_TYPES } from '../config/aptos';
import { fromChainAmount } from '../config/aptos';
import { walletApi } from '../services/walletApi';

/**
 * Aptos 钱包适配器组件
 * 负责监听 Aptos 钱包状态变化，并同步到全局状态和后端
 */
const AptosWalletAdapter: React.FC = () => {
  const { connected, account, network, wallet } = useWallet();
  const { connect, disconnect, updateBalance } = useWalletStore();
  const [isSyncing, setIsSyncing] = useState(false);

  // 1. 监听连接状态变化
  useEffect(() => {
    if (connected && account && network) {
      console.log('🔗 Aptos Wallet Connected:', {
        address: account.address,
        network: network.name,
        wallet: wallet?.name,
      });
      // 连接到全局状态
      connect(account.address.toString(), network.name, '0', wallet?.name);
      // 触发余额和同步
      fetchBalanceAndSync(account.address.toString());
    } else {
      console.log('❌ Aptos Wallet Disconnected');
      disconnect();
    }
  }, [connected, account, network, wallet, connect, disconnect]);

  // 2. 获取 AIZC 余额并同步到后端
  const fetchBalanceAndSync = useCallback(async (address: string) => {
    if (isSyncing) return;
    setIsSyncing(true);
    try {
      // 获取 AIZC 余额 - 使用 getAccountResource 替代 getAccountCoinBalance
      const coinStoreType = `0x1::coin::CoinStore<${TOKEN_TYPES.AIZC}>`;
      const resource = await aptosClient.getAccountResource(
        address,
        coinStoreType
      );
      const balance = resource && (resource as any).coin?.value
        ? fromChainAmount((resource as any).coin.value)
        : 0;
      
      // 更新前端状态
      updateBalance(balance.toFixed(4));

      // 同步钱包地址到后端
      await walletApi.syncWalletAddress({
        address: address,
        chain: 'Aptos',
        network: network?.name || 'Unknown',
        wallet_name: wallet?.name || 'Unknown',
      });

      console.log(`✅ Aptos Balance (${TOKEN_TYPES.AIZC}): ${balance.toFixed(4)}`);
      console.log('✅ Aptos Wallet Synced to Backend');

    } catch (error: any) {
      console.error('❌ Error fetching Aptos balance or syncing:', error);
      // 如果是资源未找到错误，说明用户没有该代币，余额为 0
      if (error?.errorCode === 'resource_not_found' || error?.message?.includes('Resource not found')) {
        updateBalance('0');
        console.log('ℹ️ AIZC CoinStore not found, balance set to 0.');
      }
    } finally {
      setIsSyncing(false);
    }
  }, [network, wallet, updateBalance, isSyncing]);

  // 3. 定时刷新余额
  useEffect(() => {
    if (connected && account) {
      const interval = setInterval(() => {
        fetchBalanceAndSync(account.address.toString());
      }, 60000); // 每分钟刷新一次
      return () => clearInterval(interval);
    }
  }, [connected, account, fetchBalanceAndSync]);

  return null; // 这是一个无 UI 组件，只负责逻辑
};

export default AptosWalletAdapter;
