// Auth API Service
import apiClient from './client';
import type {
  LoginRequest,
  LoginResponse,
  RegisterRequest,
  RegisterResponse,
  RefreshRequest,
  RefreshResponse,
  LogoutRequest,
  UserInfo,
  WalletLoginRequest,
  WalletLinkRequest,
  GetSocialIdentitiesResponse,
  LinkSocialAccountRequest,
  LinkSocialAccountResponse,
  UnlinkSocialAccountRequest,
  UnlinkSocialAccountResponse,
  CheckSocialAccountResponse,
  GetSocialAuthURLResponse,
  SocialProvider,
} from '@/types/api';

export const authApi = {
  // Login with email and password
  login: (data: LoginRequest): Promise<LoginResponse> =>
    apiClient.post<LoginResponse>('/v1/auth/login', data),

  // Register new user
  register: (data: RegisterRequest): Promise<RegisterResponse> =>
    apiClient.post<RegisterResponse>('/v1/auth/register', data),

  // Refresh access token
  refresh: (data: RefreshRequest): Promise<RefreshResponse> =>
    apiClient.post<RefreshResponse>('/v1/auth/refresh', data),

  // Logout
  logout: (data: LogoutRequest): Promise<void> =>
    apiClient.post<void>('/v1/auth/logout', data),

  // Get current user info
  me: (): Promise<UserInfo> =>
    apiClient.get<UserInfo>('/v1/auth/me'),

  // Wallet login
  walletLogin: (data: WalletLoginRequest): Promise<LoginResponse> =>
    apiClient.post<LoginResponse>('/v1/auth/wallet/login', data),

  // Link wallet to account
  linkWallet: (data: WalletLinkRequest): Promise<UserInfo> =>
    apiClient.post<UserInfo>('/v1/auth/wallet/link', data),

  // ========== Social Account Binding ==========

  // Get all social identities linked to current user
  getSocialIdentities: (): Promise<GetSocialIdentitiesResponse> =>
    apiClient.get<GetSocialIdentitiesResponse>('/auth/social/identities'),

  // Link a social account to current user
  linkSocialAccount: (data: LinkSocialAccountRequest): Promise<LinkSocialAccountResponse> =>
    apiClient.post<LinkSocialAccountResponse>('/auth/social/link', data),

  // Unlink a social account from current user
  unlinkSocialAccount: (data: UnlinkSocialAccountRequest): Promise<UnlinkSocialAccountResponse> =>
    apiClient.post<UnlinkSocialAccountResponse>('/auth/social/unlink', data),

  // Check if a social account is already linked to any user
  checkSocialAccount: (provider: string, socialUserId: string): Promise<CheckSocialAccountResponse> =>
    apiClient.get<CheckSocialAccountResponse>('/auth/social/check', {
      provider,
      social_user_id: socialUserId,
    }),

  // Get OAuth URL for social login/binding
  getSocialAuthURL: (
    provider: SocialProvider,
    redirectURI: string,
    state?: string
  ): Promise<GetSocialAuthURLResponse> =>
    apiClient.get<GetSocialAuthURLResponse>('/auth/social/auth-url', {
      provider,
      redirect_uri: redirectURI,
      state: state || generateState(),
    }),
};

// Generate random state for OAuth security
function generateState(): string {
  const array = new Uint8Array(32);
  crypto.getRandomValues(array);
  return Array.from(array, (byte) => byte.toString(16).padStart(2, '0')).join('');
}

export default authApi;
