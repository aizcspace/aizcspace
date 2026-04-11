// API Types for GAAS Platform

// Common API Response wrapper
export interface ApiResponse<T> {
  data: T;
  message?: string;
  code: number;
}

// Pagination
export interface PaginationParams {
  page?: number;
  limit?: number;
  sort?: string;
  order?: 'asc' | 'desc';
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  limit: number;
  totalPages: number;
}

// Auth Types
export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
  username: string;
}

export interface RegisterResponse {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
  user: UserInfo;
}

export interface WalletLoginRequest {
  wallet_address: string;
  signature: string;
  message: string;
}

export interface WalletLinkRequest {
  wallet_address: string;
  signature: string;
  message: string;
}

export interface LoginResponse {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
  user: UserInfo;
}

export interface RefreshRequest {
  refresh_token: string;
}

export interface RefreshResponse {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
}

export interface LogoutRequest {
  refresh_token: string;
}

export interface UserInfo {
  id: string;
  email: string;
  username: string;
  roles: string[];
  wallet?: string;
}

// AI Model Types
export interface AIModel {
  id: string;
  name: string;
  provider: string;
  description: string;
  context_length?: number;
  pricing?: ModelPricing;
  capabilities?: string[];
  // 市场页面需要的额外字段
  type?: 'online' | 'local';
  category?: string;
  isOfficial?: boolean;
  status?: 'active' | 'inactive' | 'maintenance';
  latency?: string;
  accuracy?: string;
  color?: string;
  icon?: string;
  usage?: number;
  // 价格相关
  officialPrice?: string;
  platformPrice?: string;
  priceRatio?: string;
  discount?: string;
}

export interface ModelPricing {
  input_price_per_1k: number;
  output_price_per_1k: number;
}

export interface ChatCompletionRequest {
  model: string;
  message: string;
  stream?: boolean;
}

export interface ChatCompletionResponse {
  id: string;
  model: string;
  content: string;
  usage: TokenUsage;
}

export interface TokenUsage {
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
}

// Error Types
export interface ApiError {
  error?: string;
  message?: string;
  details?: string;
  code?: number;
}

// Social Account Binding Types
export interface SocialIdentity {
  provider: string;
  userId: string;
  userName: string;
  email: string;
}

export interface GetSocialIdentitiesResponse {
  identities: SocialIdentity[];
}

export interface LinkSocialAccountRequest {
  provider: string;
  accessToken: string;
}

export interface LinkSocialAccountResponse {
  success: boolean;
  message?: string;
}

export interface UnlinkSocialAccountRequest {
  provider: string;
}

export interface UnlinkSocialAccountResponse {
  success: boolean;
  message?: string;
}

export interface CheckSocialAccountResponse {
  exists: boolean;
  userId?: string;
}

export interface GetSocialAuthURLResponse {
  url: string;
}

export type SocialProvider = 'google' | 'github' | 'gitlab' | 'microsoft';
