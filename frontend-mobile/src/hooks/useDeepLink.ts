/**
 * useDeepLink Hook
 * Hook for handling deep links
 */

import { useState, useEffect, useCallback } from 'react';
import deepLinkService, {
  DeepLinkRoute,
  DeepLinkAction,
  DeepLinkData,
  ParsedDeepLink,
} from '@services/deeplink/deepLinkService';

interface UseDeepLinkReturn {
  // State
  isInitialized: boolean;
  lastDeepLink: DeepLinkData | null;

  // Actions
  generateUrl: (
    route: DeepLinkRoute,
    params?: Record<string, string>,
    query?: Record<string, string>
  ) => string;
  generateWebUrl: (
    route: DeepLinkRoute,
    params?: Record<string, string>,
    query?: Record<string, string>
  ) => string;
  parseUrl: (url: string) => ParsedDeepLink;
  openExternalUrl: (url: string) => Promise<boolean>;
  openAppSettings: () => Promise<void>;
  createPaymentRequest: (address: string, amount: string, token?: string, memo?: string) => string;
  isValidDeepLink: (url: string) => boolean;
}

/**
 * Hook for handling deep links
 */
export function useDeepLink(): UseDeepLinkReturn {
  const [isInitialized, setIsInitialized] = useState(false);
  const [lastDeepLink, setLastDeepLink] = useState<DeepLinkData | null>(null);

  // Initialize deep link service
  useEffect(() => {
    let isMounted = true;

    const init = async () => {
      try {
        await deepLinkService.initialize();
        if (!isMounted) return;

        setIsInitialized(true);

        // Add listener
        deepLinkService.addListener((data) => {
          if (isMounted) {
            setLastDeepLink(data);
          }
        });
      } catch (error) {
        console.error('Failed to initialize deep link service:', error);
      }
    };

    init();

    return () => {
      isMounted = false;
      deepLinkService.cleanup();
    };
  }, []);

  // Generate URL
  const generateUrl = useCallback(
    (route: DeepLinkRoute, params?: Record<string, string>, query?: Record<string, string>): string => {
      return deepLinkService.generateUrl(route, params, query);
    },
    []
  );

  // Generate web URL
  const generateWebUrl = useCallback(
    (route: DeepLinkRoute, params?: Record<string, string>, query?: Record<string, string>): string => {
      return deepLinkService.generateWebUrl(route, params, query);
    },
    []
  );

  // Parse URL
  const parseUrl = useCallback((url: string): ParsedDeepLink => {
    return deepLinkService.parseUrl(url);
  }, []);

  // Open external URL
  const openExternalUrl = useCallback(async (url: string): Promise<boolean> => {
    return await deepLinkService.openExternalUrl(url);
  }, []);

  // Open app settings
  const openAppSettings = useCallback(async (): Promise<void> => {
    await deepLinkService.openAppSettings();
  }, []);

  // Create payment request
  const createPaymentRequest = useCallback(
    (address: string, amount: string, token?: string, memo?: string): string => {
      return deepLinkService.createPaymentRequest(address, amount, token, memo);
    },
    []
  );

  // Check if valid deep link
  const isValidDeepLink = useCallback((url: string): boolean => {
    return deepLinkService.isValidDeepLink(url);
  }, []);

  return {
    isInitialized,
    lastDeepLink,
    generateUrl,
    generateWebUrl,
    parseUrl,
    openExternalUrl,
    openAppSettings,
    createPaymentRequest,
    isValidDeepLink,
  };
}
