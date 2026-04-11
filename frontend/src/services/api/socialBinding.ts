// Social Account Binding API Service
import apiClient from './client';
import type {
  GetSocialIdentitiesResponse,
  LinkSocialAccountRequest,
  LinkSocialAccountResponse,
  UnlinkSocialAccountRequest,
  UnlinkSocialAccountResponse,
  CheckSocialAccountResponse,
  GetSocialAuthURLResponse,
  SocialProvider,
} from '@/types/api';

export const socialBindingApi = {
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

export default socialBindingApi;
