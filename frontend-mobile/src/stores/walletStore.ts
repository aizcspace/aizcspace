/**
 * Wallet Store
 * Global state management for wallet
 */

import { create } from 'zustand';
import type { WalletAccount, WalletBalance, Transaction } from '@types/wallet';
import walletService from '@services/wallet/walletService';

interface WalletStore {
  // State
  account: WalletAccount | null;
  balances: WalletBalance[];
  transactions: Transaction[];
  isLoading: boolean;
  error: string | null;

  // Actions
  setAccount: (account: WalletAccount | null) => void;
  setBalances: (balances: WalletBalance[]) => void;
  setTransactions: (transactions: Transaction[]) => void;
  setLoading: (isLoading: boolean) => void;
  setError: (error: string | null) => void;

  // Async Actions
  loadAccount: () => Promise<void>;
  createWallet: (mnemonicStrength?: 128 | 256) => Promise<{ mnemonic: string }>;
  importWallet: (params: { mnemonic?: string; privateKey?: string }) => Promise<void>;
  logout: () => Promise<void>;
  refreshBalances: () => Promise<void>;
  refreshTransactions: () => Promise<void>;
}

export const useWalletStore = create<WalletStore>((set, get) => ({
  // Initial State
  account: null,
  balances: [],
  transactions: [],
  isLoading: false,
  error: null,

  // Setters
  setAccount: (account) => set({ account }),
  setBalances: (balances) => set({ balances }),
  setTransactions: (transactions) => set({ transactions }),
  setLoading: (isLoading) => set({ isLoading }),
  setError: (error) => set({ error }),

  // Load current account
  loadAccount: async () => {
    try {
      set({ isLoading: true, error: null });
      const account = await walletService.getCurrentAccount();
      set({ account, isLoading: false });

      if (account) {
        // Load balances and transactions
        await get().refreshBalances();
        await get().refreshTransactions();
      }
    } catch (error) {
      set({
        error: error instanceof Error ? error.message : 'Failed to load account',
        isLoading: false,
      });
    }
  },

  // Create new wallet
  createWallet: async (mnemonicStrength = 128) => {
    try {
      set({ isLoading: true, error: null });
      const { account, mnemonic } = await walletService.createWallet({ mnemonicStrength });
      set({ account, isLoading: false });

      // Load initial data
      await get().refreshBalances();
      await get().refreshTransactions();

      return { mnemonic };
    } catch (error) {
      set({
        error: error instanceof Error ? error.message : 'Failed to create wallet',
        isLoading: false,
      });
      throw error;
    }
  },

  // Import wallet
  importWallet: async (params) => {
    try {
      set({ isLoading: true, error: null });
      const account = await walletService.importWallet(params);
      set({ account, isLoading: false });

      // Load initial data
      await get().refreshBalances();
      await get().refreshTransactions();
    } catch (error) {
      set({
        error: error instanceof Error ? error.message : 'Failed to import wallet',
        isLoading: false,
      });
      throw error;
    }
  },

  // Logout
  logout: async () => {
    try {
      set({ isLoading: true, error: null });
      await walletService.deleteWallet();
      set({
        account: null,
        balances: [],
        transactions: [],
        isLoading: false,
      });
    } catch (error) {
      set({
        error: error instanceof Error ? error.message : 'Failed to logout',
        isLoading: false,
      });
      throw error;
    }
  },

  // Refresh balances
  refreshBalances: async () => {
    const { account } = get();
    if (!account) return;

    try {
      // TODO: Implement balance fetching from Aptos
      // This is a placeholder
      const balances: WalletBalance[] = [
        { token: 'APT', amount: '0', decimals: 8 },
        { token: 'AIZC', amount: '0', decimals: 8 },
        { token: 'AIT', amount: '0', decimals: 8 },
      ];

      set({ balances });
    } catch (error) {
      console.error('Failed to refresh balances:', error);
    }
  },

  // Refresh transactions
  refreshTransactions: async () => {
    const { account } = get();
    if (!account) return;

    try {
      // TODO: Implement transaction fetching from Aptos
      // This is a placeholder
      const transactions: Transaction[] = [];

      set({ transactions });
    } catch (error) {
      console.error('Failed to refresh transactions:', error);
    }
  },
}));
