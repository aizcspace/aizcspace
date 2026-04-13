// Aptos Wallet Adapter Provider
import { AptosWalletAdapterProvider } from '@aptos-labs/wallet-adapter-react';
import { PetraWallet } from 'petra-plugin-wallet-adapter';
import { MartianWallet } from '@martianwallet/aptos-wallet-adapter';
// import { PontemWallet } from '@pontem/wallet-adapter-plugin';
// import { RiseWallet } from '@rise-wallet/wallet-adapter';
// import { FewchaWallet } from 'fewcha-plugin-wallet-adapter';
// import { MSafeWalletAdapter } from 'msafe-plugin-wallet-adapter';
import { type ReactNode } from 'react';
import { CURRENT_NETWORK } from '@/config/aptos';

const wallets = [
  new PetraWallet(),
  new MartianWallet(),
  // new PontemWallet(),
  // new RiseWallet(),
  // new FewchaWallet(),
  // new MSafeWalletAdapter(),
];

interface WalletAdapterProviderProps {
  children: ReactNode;
}

export function WalletAdapterProvider({ children }: WalletAdapterProviderProps) {
  const Provider = AptosWalletAdapterProvider as any;
  return (
    <Provider
      plugins={wallets}
      autoConnect={true}
      dappConfig={{
        network: CURRENT_NETWORK as any,
      }}
    >
      {children}
    </Provider>
  );
}
