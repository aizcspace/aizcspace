// Wallet Auth API Service
import apiClient from './client';
import type { UserInfo } from '@/types/api';

export interface WalletLoginRequest {
  address: string;
  message: string;
  signature: string;
  publicKey?: string;
}

export interface WalletLoginResponse {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
  user: UserInfo;
}

export interface NonceResponse {
  nonce: string;
  message: string;
  expires_at: string;
}

export const walletAuthApi = {
  // Get nonce for wallet signature
  getNonce: (address: string): Promise<NonceResponse> =>
    apiClient.post<NonceResponse>('/v1/auth/wallet/nonce', { address }),

  // Login with wallet signature
  login: (data: WalletLoginRequest): Promise<WalletLoginResponse> =>
    apiClient.post<WalletLoginResponse>('/v1/auth/wallet/login', data),

  // Link wallet to existing account
  linkWallet: (data: WalletLoginRequest): Promise<void> =>
    apiClient.post<void>('/v1/auth/wallet/link', data),

  // Unlink wallet from account
  unlinkWallet: (address: string): Promise<void> =>
    apiClient.post<void>('/v1/auth/wallet/unlink', { address }),
};

export default walletAuthApi;
