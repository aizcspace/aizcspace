/**
 * Services Index
 * Export all services for easy importing
 */

// App Services
export {
  initializeAppServices,
  cleanupAppServices,
  getServicesHealth,
  retryFailedServices,
} from './appServices';
export type { AppServicesOptions } from './appServices';

// API Services
export { default as apiClient } from './api/client';

// Notification Services
export { default as notificationService } from './notifications/notificationService';
export type {
  NotificationCategory,
  NotificationData,
  FCMTokenInfo,
} from './notifications/notificationService';

// Offline Services
export { default as networkService } from './offline/networkService';
export type {
  NetworkState,
  NetworkQuality,
  NetworkChangeListener,
} from './offline/networkService';

export { default as offlineQueueService } from './offline/offlineQueueService';
export type {
  QueueItem,
  QueueItemType,
  QueueItemStatus,
  QueueItemPriority,
  QueueProcessor,
  SyncConfig,
} from './offline/offlineQueueService';

export { default as cacheService } from './offline/cacheService';
export type {
  CacheEntry,
  CacheConfig,
  CacheStats,
} from './offline/cacheService';

// Biometric Services
export { default as biometricService } from './biometric/biometricService';
export type {
  BiometricType,
  BiometricResult,
  BiometricConfig,
} from './biometric/biometricService';

// Deep Link Services
export { default as deepLinkService } from './deeplink/deepLinkService';
export type {
  DeepLinkRoute,
  DeepLinkAction,
  DeepLinkData,
  ParsedDeepLink,
} from './deeplink/deepLinkService';

// Wallet Services
export { default as walletService } from './wallet/walletService';

// AI Services
export { default as chatService } from './ai/chatService';
