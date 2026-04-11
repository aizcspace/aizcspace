/**
 * Wallet Types
 */

export interface WalletAccount {
  address: string;
  publicKey: string;
  name?: string;
  createdAt: number;
}

export interface WalletMnemonic {
  phrase: string;
  strength: 128 | 256; // 12 or 24 words
}

export interface WalletBalance {
  token: string;
  amount: string;
  decimals: number;
  usdValue?: number;
}

export interface TokenInfo {
  address: string;
  symbol: string;
  name: string;
  decimals: number;
  logoUrl?: string;
  balance?: string;
  usdPrice?: number;
}

export interface Transaction {
  hash: string;
  from: string;
  to: string;
  amount: string;
  token: string;
  status: 'pending' | 'success' | 'failed';
  timestamp: number;
  gasUsed?: string;
  blockNumber?: number;
  type: 'send' | 'receive';
}

export interface TransactionRequest {
  to: string;
  amount: string;
  token: string;
  memo?: string;
}

export interface GasEstimate {
  gasAmount: number;
  gasUnitPrice: number;
  totalGas: string;
  totalGasUsd?: number;
}

export interface WalletState {
  account: WalletAccount | null;
  balances: WalletBalance[];
  transactions: Transaction[];
  isLoading: boolean;
  error: string | null;
}

export interface CreateWalletParams {
  mnemonicStrength?: 128 | 256;
  name?: string;
}

export interface ImportWalletParams {
  mnemonic?: string;
  privateKey?: string;
  name?: string;
}

export interface SendTransactionParams {
  to: string;
  amount: string;
  token: string;
  memo?: string;
}
