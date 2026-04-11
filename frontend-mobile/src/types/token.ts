/**
 * Token Types
 */

export type TokenSymbol = 'APT' | 'AIZC' | 'AIT';

export interface Token {
  symbol: TokenSymbol;
  name: string;
  address: string;
  decimals: number;
  logoUrl?: string;
  description?: string;
}

export interface TokenBalance {
  token: TokenSymbol;
  balance: string;
  balanceFormatted: string;
  usdValue: number;
  priceUsd: number;
  change24h: number;
}

export interface TokenPrice {
  symbol: TokenSymbol;
  priceUsd: number;
  change24h: number;
  change7d: number;
  marketCap: number;
  volume24h: number;
  updatedAt: number;
}

export interface TokenTransfer {
  from: string;
  to: string;
  amount: string;
  token: TokenSymbol;
  hash: string;
  timestamp: number;
  status: 'pending' | 'success' | 'failed';
}

export const SUPPORTED_TOKENS: Record<TokenSymbol, Token> = {
  APT: {
    symbol: 'APT',
    name: 'Aptos Coin',
    address: '0x1::aptos_coin::AptosCoin',
    decimals: 8,
    description: 'Native token of Aptos blockchain',
  },
  AIZC: {
    symbol: 'AIZC',
    name: 'AI Zone Coin',
    address: process.env.EXPO_PUBLIC_AIZC_ADDRESS || '',
    decimals: 8,
    description: 'GAAS platform governance token',
  },
  AIT: {
    symbol: 'AIT',
    name: 'AI Token',
    address: process.env.EXPO_PUBLIC_AIT_ADDRESS || '',
    decimals: 8,
    description: 'AI service consumption token',
  },
};
