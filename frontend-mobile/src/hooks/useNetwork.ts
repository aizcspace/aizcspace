/**
 * useNetwork Hook
 * Hook for monitoring network state and offline/online status
 */

import { useState, useEffect, useCallback } from 'react';
import networkService, {
  NetworkState,
  NetworkQuality,
} from '@services/offline/networkService';

interface UseNetworkReturn {
  // State
  isOnline: boolean;
  isOffline: boolean;
  networkState: NetworkState;
  quality: NetworkQuality;
  isExpensive: boolean;

  // Actions
  waitForOnline: (timeoutMs?: number) => Promise<boolean>;
}

/**
 * Hook for monitoring network state
 */
export function useNetwork(): UseNetworkReturn {
  const [networkState, setNetworkState] = useState<NetworkState>(
    networkService.getState()
  );

  // Initialize network monitoring
  useEffect(() => {
    let isMounted = true;

    const init = async () => {
      try {
        await networkService.initialize();
        if (isMounted) {
          setNetworkState(networkService.getState());
        }
      } catch (error) {
        console.error('Failed to initialize network service:', error);
      }
    };

    init();

    // Add listener
    const unsubscribe = networkService.addListener((state) => {
      if (isMounted) {
        setNetworkState(state);
      }
    });

    return () => {
      isMounted = false;
      unsubscribe();
      networkService.cleanup();
    };
  }, []);

  // Wait for online
  const waitForOnline = useCallback(
    async (timeoutMs?: number): Promise<boolean> => {
      return await networkService.waitForOnline(timeoutMs);
    },
    []
  );

  return {
    isOnline: networkState.isConnected && networkState.isInternetReachable !== false,
    isOffline: !networkState.isConnected || networkState.isInternetReachable === false,
    networkState,
    quality: networkState.quality,
    isExpensive: networkState.isExpensive,
    waitForOnline,
  };
}
