/**
 * API Configuration
 */

export const API_CONFIG = {
  gatewayUrl: process.env.EXPO_PUBLIC_GATEWAY_URL || 'https://api.aizcspace.com',
  litellmUrl: process.env.EXPO_PUBLIC_LITELLM_URL || 'https://litellm.aizcspace.com',
  timeout: 30000, // 30 seconds
  retryAttempts: 3,
  retryDelay: 1000, // 1 second
} as const;

/**
 * API Endpoints
 */
export const API_ENDPOINTS = {
  // Authentication
  auth: {
    walletLogin: '/api/auth/wallet-login',
    refreshToken: '/api/auth/refresh-token',
    logout: '/api/auth/logout',
  },

  // User
  user: {
    profile: '/api/users/profile',
    balance: '/api/users/balance',
    usage: '/api/users/usage',
  },

  // AI Chat
  chat: {
    completions: '/api/ai/chat/completions',
    stream: '/api/ai/chat/stream',
    history: '/api/ai/chat/history',
    delete: (id: string) => `/api/ai/chat/${id}`,
  },

  // Tokens
  tokens: {
    balance: '/api/tokens/balance',
    transfer: '/api/tokens/transfer',
    history: '/api/tokens/history',
  },

  // GAAS Services
  gaas: {
    models: '/api/gaas/models',
    apis: '/api/gaas/apis',
    skills: '/api/gaas/skills',
    workflows: '/api/gaas/workflows',
  },
} as const;

/**
 * Request Headers
 */
export const getDefaultHeaders = (token?: string) => ({
  'Content-Type': 'application/json',
  ...(token && { Authorization: `Bearer ${token}` }),
});
