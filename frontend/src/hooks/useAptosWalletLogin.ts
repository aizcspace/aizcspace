// Aptos Wallet Authentication Hook with TanStack Query
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useWallet } from '@aptos-labs/wallet-adapter-react';
import { walletAuthApi, type WalletLoginRequest } from '@/services/api/walletAuth';
import { apiClient } from '@/services/api';
import { authKeys } from './useAuthQuery';

// Generate login message
function generateLoginMessage(nonce: string): string {
  return `Welcome to GAAS Platform!\n\nPlease sign this message to authenticate your wallet.\n\nNonce: ${nonce}\n\nThis signature will not trigger any blockchain transaction.`;
}

// Aptos wallet login hook
export function useAptosWalletLogin() {
  const queryClient = useQueryClient();
  const { account, signMessage } = useWallet();

  return useMutation({
    mutationFn: async () => {
      if (!account?.address) {
        throw new Error('Wallet not connected');
      }

      // 1. Get nonce from server
      const { nonce } = await walletAuthApi.getNonce(account.address.toString());

      // 2. Generate message
      const message = generateLoginMessage(nonce);

      // 3. Sign message with wallet
      const signatureResult = await signMessage({
        message,
        nonce,
      });

      // 4. Send login request
      const loginData: WalletLoginRequest = {
        address: account.address.toString(),
        message,
        signature: signatureResult.signature.toString(),
        publicKey: account.publicKey?.toString(),
      };

      const response = await walletAuthApi.login(loginData);

      // Store tokens
      apiClient.setToken(response.access_token);
      if (response.refresh_token) {
        (apiClient as any).setRefreshToken(response.refresh_token);
      }

      return response;
    },
    onSuccess: (data) => {
      // Update user cache
      queryClient.setQueryData(authKeys.user(), data.user);
    },
  });
}

// Link Aptos wallet to existing account
export function useLinkAptosWallet() {
  const { account, signMessage } = useWallet();

  return useMutation({
    mutationFn: async () => {
      if (!account?.address) {
        throw new Error('Wallet not connected');
      }

      const { nonce } = await walletAuthApi.getNonce(account.address.toString());
      const message = generateLoginMessage(nonce);

      const signatureResult = await signMessage({
        message,
        nonce,
      });

      return walletAuthApi.linkWallet({
        address: account.address.toString(),
        message,
        signature: signatureResult.signature.toString(),
        publicKey: account.publicKey?.toString(),
      });
    },
  });
}

// Unlink wallet
export function useUnlinkAptosWallet() {
  return useMutation({
    mutationFn: (address: string) => walletAuthApi.unlinkWallet(address),
  });
}

// Combined wallet connect + login
export function useAptosConnectAndLogin() {
  const { connect, account, connected } = useWallet();
  const walletLogin = useAptosWalletLogin();

  return useMutation({
    mutationFn: async (walletName: string) => {
      // 1. Connect wallet if not connected
      if (!connected) {
        await connect(walletName);
      }

      // 2. Wait a bit for connection to establish
      await new Promise((resolve) => setTimeout(resolve, 500));

      // 3. Login with wallet
      return walletLogin.mutateAsync();
    },
  });
}
