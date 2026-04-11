import { create } from 'zustand';
import { persist } from 'zustand/middleware';

export interface WalletState {
  isConnected: boolean;
  address: string | null;
  network: string | null;
  balance: string | null;
  provider: string | null;
  connect: (address: string, network?: string, balance?: string, provider?: string) => void;
  disconnect: () => void;
  updateBalance: (balance: string) => void;
}

export const useWalletStore = create<WalletState>()(
  persist(
    (set) => ({
      isConnected: false,
      address: null,
      network: null,
      balance: null,
      provider: null,
      connect: (address: string, network?: string, balance?: string, provider?: string) =>
        set({
          isConnected: true,
          address,
          network: network || 'Ethereum',
          balance: balance || '0',
          provider: provider || 'MetaMask',
        }),
      disconnect: () =>
        set({
          isConnected: false,
          address: null,
          network: null,
          balance: null,
          provider: null,
        }),
      updateBalance: (balance: string) => set({ balance }),
    }),
    {
      name: 'wallet-storage',
    }
  )
);
