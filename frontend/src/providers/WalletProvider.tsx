/**
 * Aptos 钱包提供者组件
 * 包装 Wallet Adapter 并提供全局钱包上下文
 */

import React from 'react';
import {
  AptosWalletAdapterProvider,
  NetworkName,
} from '@aptos-labs/wallet-adapter-react';
import { PetraWallet } from 'petra-plugin-wallet-adapter';
import { MartianWallet } from '@martianwallet/aptos-wallet-adapter';
import { CURRENT_NETWORK, APTOS_NETWORKS } from '@/config/aptos';

interface WalletProviderProps {
  children: React.ReactNode;
}

/**
 * 钱包提供者
 */
export function WalletProvider({ children }: WalletProviderProps) {
  // 配置支持的钱包
  const wallets = [
    new PetraWallet(),
    new MartianWallet(),
  ];

  // 映射网络名称
  const networkName: NetworkName =
    CURRENT_NETWORK === APTOS_NETWORKS.LOCAL
      ? NetworkName.Devnet // 本地使用 devnet 作为默认
      : CURRENT_NETWORK === APTOS_NETWORKS.MAINNET
      ? NetworkName.Mainnet
      : CURRENT_NETWORK === APTOS_NETWORKS.TESTNET
      ? NetworkName.Testnet
      : NetworkName.Devnet;

  const Provider = AptosWalletAdapterProvider as any;
  return (
    <Provider
      plugins={wallets}
      autoConnect={true}
      dappConfig={{
        network: networkName as any,
      }}
      onError={(error: any) => {
        console.error('Wallet adapter error:', error);
      }}
    >
      {children}
    </Provider>
  );
}

export default WalletProvider;
