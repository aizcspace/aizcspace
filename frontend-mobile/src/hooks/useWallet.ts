/**
 * useWallet Hook
 * Custom hook for wallet operations
 */

import { useEffect } from 'react';
import { useWalletStore } from '@stores/walletStore';
import type { WalletAccount, WalletBalance, Transaction } from '@types/wallet';

export const useWallet = () => {
  const {
    account,
    balances,
    transactions,
    isLoading,
    error,
    loadAccount,
    createWallet,
    importWallet,
    logout,
    refreshBalances,
    refreshTransactions,
  } = useWalletStore();

  // Load account on mount
  useEffect(() => {
    loadAccount();
  }, []);

  // Auto-refresh balances every 30 seconds
  useEffect(() => {
    if (!account) return;

    const interval = setInterval(() => {
      refreshBalances();
      refreshTransactions();
    }, 30000);

    return () => clearInterval(interval);
  }, [account]);

  /**
   * Get balance for specific token
   */
  const getBalance = (token: string): WalletBalance | undefined => {
    return balances.find((b) => b.token === token);
  };

  /**
   * Get total USD value
   */
  const getTotalValue = (): number => {
    return balances.reduce((total, balance) => total + (balance.usdValue || 0), 0);
  };

  /**
   * Check if wallet is connected
   */
  const isConnected = (): boolean => {
    return account !== null;
  };

  /**
   * Get recent transactions
   */
  const getRecentTransactions = (limit: number = 10): Transaction[] => {
    return transactions.slice(0, limit);
  };

  return {
    // State
    account,
    balances,
    transactions,
    isLoading,
    error,

    // Actions
    createWallet,
    importWallet,
    logout,
    refreshBalances,
    refreshTransactions,

    // Helpers
    getBalance,
    getTotalValue,
    isConnected,
    getRecentTransactions,
  };
};
