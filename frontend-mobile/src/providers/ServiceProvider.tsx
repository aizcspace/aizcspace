/**
 * Service Provider
 * Initializes and manages all services (notifications, network, offline, biometric, deep link)
 */

import React, { createContext, useContext, useEffect, useState, useCallback } from 'react';
import { AppState, AppStateStatus } from 'react-native';
import {
  notificationService,
  networkService,
  offlineQueueService,
  cacheService,
  biometricService,
  deepLinkService,
} from '@services';

// Service initialization status
interface ServiceStatus {
  notifications: boolean;
  network: boolean;
  offlineQueue: boolean;
  cache: boolean;
  biometric: boolean;
  deepLink: boolean;
}

// Context type
interface ServiceContextType {
  isInitialized: boolean;
  isLoading: boolean;
  error: string | null;
  serviceStatus: ServiceStatus;
  retryInitialization: () => Promise<void>;
}

// Create context
const ServiceContext = createContext<ServiceContextType | undefined>(undefined);

// Provider props
interface ServiceProviderProps {
  children: React.ReactNode;
  config?: {
    enableNotifications?: boolean;
    enableBiometric?: boolean;
    cacheConfig?: Parameters<typeof cacheService.initialize>[0];
    offlineQueueConfig?: Parameters<typeof offlineQueueService.initialize>[0];
  };
}

/**
 * Service Provider Component
 */
export function ServiceProvider({ children, config = {} }: ServiceProviderProps): JSX.Element {
  const [isInitialized, setIsInitialized] = useState(false);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [serviceStatus, setServiceStatus] = useState<ServiceStatus>({
    notifications: false,
    network: false,
    offlineQueue: false,
    cache: false,
    biometric: false,
    deepLink: false,
  });

  // Initialize all services
  const initializeServices = useCallback(async () => {
    setIsLoading(true);
    setError(null);

    const status: ServiceStatus = {
      notifications: false,
      network: false,
      offlineQueue: false,
      cache: false,
      biometric: false,
      deepLink: false,
    };

    try {
      // Initialize network service first (required by other services)
      try {
        await networkService.initialize();
        status.network = true;
        console.log('Network service initialized');
      } catch (err) {
        console.error('Network service initialization failed:', err);
      }

      // Initialize cache service
      try {
        await cacheService.initialize(config.cacheConfig);
        status.cache = true;
        console.log('Cache service initialized');
      } catch (err) {
        console.error('Cache service initialization failed:', err);
      }

      // Initialize offline queue service
      try {
        await offlineQueueService.initialize(config.offlineQueueConfig);
        status.offlineQueue = true;
        console.log('Offline queue service initialized');
      } catch (err) {
        console.error('Offline queue service initialization failed:', err);
      }

      // Initialize notification service
      if (config.enableNotifications !== false) {
        try {
          const notificationsInitialized = await notificationService.initialize();
          status.notifications = notificationsInitialized;
          console.log('Notification service initialized:', notificationsInitialized);
        } catch (err) {
          console.error('Notification service initialization failed:', err);
        }
      }

      // Initialize biometric service
      if (config.enableBiometric !== false) {
        try {
          const biometricInitialized = await biometricService.initialize();
          status.biometric = biometricInitialized;
          console.log('Biometric service initialized:', biometricInitialized);
        } catch (err) {
          console.error('Biometric service initialization failed:', err);
        }
      }

      // Initialize deep link service
      try {
        await deepLinkService.initialize();
        status.deepLink = true;
        console.log('Deep link service initialized');
      } catch (err) {
        console.error('Deep link service initialization failed:', err);
      }

      setServiceStatus(status);
      setIsInitialized(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to initialize services');
    } finally {
      setIsLoading(false);
    }
  }, [config]);

  // Initialize on mount
  useEffect(() => {
    initializeServices();

    // Cleanup on unmount
    return () => {
      notificationService.unregister();
      networkService.cleanup();
      offlineQueueService.cleanup();
      cacheService.cleanup();
      deepLinkService.cleanup();
    };
  }, [initializeServices]);

  // Handle app state changes
  useEffect(() => {
    const handleAppStateChange = async (nextAppState: AppStateStatus) => {
      if (nextAppState === 'active') {
        // App came to foreground
        // Refresh services that need it
        if (serviceStatus.notifications) {
          await notificationService.clearAllNotifications();
        }

        // Process offline queue if online
        if (serviceStatus.offlineQueue && networkService.isOnline()) {
          await offlineQueueService.processQueue();
        }
      }
    };

    const subscription = AppState.addEventListener('change', handleAppStateChange);

    return () => {
      subscription.remove();
    };
  }, [serviceStatus.notifications, serviceStatus.offlineQueue]);

  // Retry initialization
  const retryInitialization = useCallback(async () => {
    await initializeServices();
  }, [initializeServices]);

  const value: ServiceContextType = {
    isInitialized,
    isLoading,
    error,
    serviceStatus,
    retryInitialization,
  };

  return <ServiceContext.Provider value={value}>{children}</ServiceContext.Provider>;
}

/**
 * Hook to access service context
 */
export function useServices(): ServiceContextType {
  const context = useContext(ServiceContext);
  if (context === undefined) {
    throw new Error('useServices must be used within a ServiceProvider');
  }
  return context;
}

export default ServiceProvider;
