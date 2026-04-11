/**
 * App Services
 * Central initialization and management of all app services
 */

import { AppState, AppStateStatus } from 'react-native';
import {
  notificationService,
  networkService,
  offlineQueueService,
  cacheService,
  biometricService,
  deepLinkService,
} from './index';

// Service initialization options
export interface AppServicesOptions {
  notifications?: {
    enabled: boolean;
    categories?: string[];
  };
  offline?: {
    autoSync: boolean;
    syncOnWifiOnly: boolean;
    maxRetries: number;
  };
  cache?: {
    maxSize: number;
    defaultTTL: number;
  };
  biometric?: {
    enabled: boolean;
  };
}

// Default options
const DEFAULT_OPTIONS: AppServicesOptions = {
  notifications: {
    enabled: true,
  },
  offline: {
    autoSync: true,
    syncOnWifiOnly: false,
    maxRetries: 3,
  },
  cache: {
    maxSize: 50 * 1024 * 1024,
    defaultTTL: 24 * 60 * 60 * 1000,
  },
  biometric: {
    enabled: true,
  },
};

/**
 * Initialize all app services
 */
export async function initializeAppServices(
  options: Partial<AppServicesOptions> = {}
): Promise<{ success: boolean; errors: string[] }> {
  const opts = { ...DEFAULT_OPTIONS, ...options };
  const errors: string[] = [];

  console.log('Initializing app services...');

  // 1. Initialize network service (required first)
  try {
    await networkService.initialize();
    console.log('Network service initialized');
  } catch (error) {
    errors.push(`Network service: ${error}`);
    console.error('Failed to initialize network service:', error);
  }

  // 2. Initialize cache service
  try {
    await cacheService.initialize(opts.cache);
    console.log('Cache service initialized');
  } catch (error) {
    errors.push(`Cache service: ${error}`);
    console.error('Failed to initialize cache service:', error);
  }

  // 3. Initialize offline queue service
  try {
    await offlineQueueService.initialize(opts.offline);
    console.log('Offline queue service initialized');
  } catch (error) {
    errors.push(`Offline queue service: ${error}`);
    console.error('Failed to initialize offline queue service:', error);
  }

  // 4. Initialize notification service
  if (opts.notifications?.enabled) {
    try {
      await notificationService.initialize();
      console.log('Notification service initialized');
    } catch (error) {
      errors.push(`Notification service: ${error}`);
      console.error('Failed to initialize notification service:', error);
    }
  }

  // 5. Initialize biometric service
  if (opts.biometric?.enabled) {
    try {
      await biometricService.initialize();
      console.log('Biometric service initialized');
    } catch (error) {
      errors.push(`Biometric service: ${error}`);
      console.error('Failed to initialize biometric service:', error);
    }
  }

  // 6. Initialize deep link service
  try {
    await deepLinkService.initialize();
    console.log('Deep link service initialized');
  } catch (error) {
    errors.push(`Deep link service: ${error}`);
    console.error('Failed to initialize deep link service:', error);
  }

  // Setup app state listener
  setupAppStateListener();

  console.log('App services initialization complete');
  return { success: errors.length === 0, errors };
}

/**
 * Cleanup all app services
 */
export async function cleanupAppServices(): Promise<void> {
  console.log('Cleaning up app services...');

  notificationService.unregister();
  networkService.cleanup();
  offlineQueueService.cleanup();
  cacheService.cleanup();
  deepLinkService.cleanup();

  console.log('App services cleanup complete');
}

/**
 * Setup app state listener
 */
function setupAppStateListener(): void {
  AppState.addEventListener('change', (nextAppState: AppStateStatus) => {
    if (nextAppState === 'active') {
      // App came to foreground
      handleAppForeground();
    } else if (nextAppState === 'background') {
      // App went to background
      handleAppBackground();
    }
  });
}

/**
 * Handle app coming to foreground
 */
async function handleAppForeground(): Promise<void> {
  console.log('App came to foreground');

  // Clear badge
  try {
    await notificationService.setBadgeCount(0);
  } catch (error) {
    console.error('Failed to clear badge:', error);
  }

  // Process offline queue if online
  if (networkService.isOnline()) {
    try {
      await offlineQueueService.processQueue();
    } catch (error) {
      console.error('Failed to process queue:', error);
    }
  }
}

/**
 * Handle app going to background
 */
async function handleAppBackground(): Promise<void> {
  console.log('App went to background');

  // Save cache stats
  try {
    await cacheService.cleanup();
  } catch (error) {
    console.error('Failed to cleanup cache:', error);
  }
}

/**
 * Get services health status
 */
export function getServicesHealth(): {
  notifications: boolean;
  network: boolean;
  offlineQueue: boolean;
  cache: boolean;
  biometric: boolean;
  deepLink: boolean;
} {
  return {
    notifications: notificationService.getFCMToken() !== null,
    network: networkService.isOnline(),
    offlineQueue: true, // Always available if initialized
    cache: true, // Always available if initialized
    biometric: biometricService.isServiceInitialized() && biometricService.isAvailable(),
    deepLink: deepLinkService.isServiceInitialized(),
  };
}

/**
 * Retry failed service initializations
 */
export async function retryFailedServices(
  options: Partial<AppServicesOptions> = {}
): Promise<{ success: boolean; errors: string[] }> {
  // Cleanup and reinitialize
  await cleanupAppServices();
  return await initializeAppServices(options);
}
