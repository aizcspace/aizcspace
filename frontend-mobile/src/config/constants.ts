/**
 * Application Constants
 */

/**
 * Storage Keys
 */
export const STORAGE_KEYS = {
  // Wallet (Secure Storage)
  WALLET_MNEMONIC: 'wallet_mnemonic',
  WALLET_PRIVATE_KEY: 'wallet_private_key',
  WALLET_ADDRESS: 'wallet_address',

  // Auth (Secure Storage)
  AUTH_TOKEN: 'auth_token',
  REFRESH_TOKEN: 'refresh_token',

  // Settings (Async Storage)
  SELECTED_NETWORK: 'selected_network',
  BIOMETRIC_ENABLED: 'biometric_enabled',
  BIOMETRIC_CONFIG: 'biometric_config',
  THEME_MODE: 'theme_mode',
  LANGUAGE: 'language',

  // Chat (Async Storage)
  CHAT_HISTORY: 'chat_history',
  CHAT_SETTINGS: 'chat_settings',

  // Notifications (Secure Storage)
  FCM_TOKEN: 'fcm_token',

  // Offline Queue (Async Storage)
  OFFLINE_QUEUE_CONFIG: 'offline_queue_config',
  PENDING_DEEP_LINK: 'pending_deep_link',

  // Cache (Async Storage)
  CACHE_STATS: 'cache_stats',
} as const;

/**
 * AI Model Pricing (in AIT)
 */
export const AI_MODEL_PRICING = {
  'gpt-3.5-turbo': 0.1,
  'gpt-4': 1.0,
  'claude-3-sonnet': 0.5,
  'claude-3-opus': 1.5,
  'gemini-pro': 0.3,
} as const;

/**
 * Free Tier Limits
 */
export const FREE_TIER_LIMITS = {
  dailyMessages: 10,
  maxTokensPerMessage: 1000,
  maxConversations: 5,
} as const;

/**
 * Subscription Plans (in AIT)
 */
export const SUBSCRIPTION_PLANS = {
  monthly: {
    price: 100,
    benefits: ['Unlimited messages', 'All models', 'Priority support'],
  },
  annual: {
    price: 1000,
    benefits: ['Unlimited messages', 'All models', 'Priority support', '20% discount'],
  },
} as const;

/**
 * Token Decimals
 */
export const TOKEN_DECIMALS = {
  APT: 8,
  AIZC: 8,
  AIT: 8,
} as const;

/**
 * Transaction Status
 */
export const TRANSACTION_STATUS = {
  PENDING: 'pending',
  SUCCESS: 'success',
  FAILED: 'failed',
} as const;

/**
 * Chat Message Roles
 */
export const CHAT_ROLES = {
  USER: 'user',
  ASSISTANT: 'assistant',
  SYSTEM: 'system',
} as const;

/**
 * App Configuration
 */
export const APP_CONFIG = {
  name: process.env.EXPO_PUBLIC_APP_NAME || 'GAAS Platform',
  version: process.env.EXPO_PUBLIC_APP_VERSION || '1.0.0',
  supportEmail: process.env.EXPO_PUBLIC_SUPPORT_EMAIL || 'support@aizcspace.com',
  websiteUrl: 'https://aizcspace.com',
  termsUrl: 'https://aizcspace.com/terms',
  privacyUrl: 'https://aizcspace.com/privacy',
} as const;

/**
 * Validation Rules
 */
export const VALIDATION = {
  minPasswordLength: 8,
  maxPasswordLength: 128,
  minMnemonicWords: 12,
  maxMnemonicWords: 24,
  addressLength: 66, // 0x + 64 hex chars
  maxMessageLength: 4000,
} as const;
