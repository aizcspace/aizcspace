/**
 * useBiometric Hook
 * Hook for managing biometric authentication
 */

import { useState, useEffect, useCallback } from 'react';
import biometricService, {
  BiometricType,
  BiometricResult,
  BiometricConfig,
} from '@services/biometric/biometricService';

interface UseBiometricReturn {
  // State
  isInitialized: boolean;
  isAvailable: boolean;
  isEnrolled: boolean;
  isEnabled: boolean;
  availableTypes: BiometricType[];
  primaryType: BiometricType;
  typeDisplayName: string;
  config: BiometricConfig;

  // Actions
  authenticate: (options?: {
    promptMessage?: string;
    cancelLabel?: string;
  }) => Promise<BiometricResult>;
  enable: (options?: Partial<BiometricConfig>) => Promise<BiometricResult>;
  disable: () => Promise<void>;
  updateConfig: (config: Partial<BiometricConfig>) => Promise<void>;
  authenticateForTransaction: (amount?: string, token?: string) => Promise<BiometricResult>;
  authenticateForWalletAccess: () => Promise<BiometricResult>;
  authenticateForAppLaunch: () => Promise<BiometricResult>;
  refreshState: () => Promise<void>;
}

/**
 * Hook for managing biometric authentication
 */
export function useBiometric(): UseBiometricReturn {
  const [isInitialized, setIsInitialized] = useState(false);
  const [isAvailable, setIsAvailable] = useState(false);
  const [isEnrolled, setIsEnrolled] = useState(false);
  const [isEnabled, setIsEnabled] = useState(false);
  const [availableTypes, setAvailableTypes] = useState<BiometricType[]>([]);
  const [primaryType, setPrimaryType] = useState<BiometricType>(BiometricType.NONE);
  const [typeDisplayName, setTypeDisplayName] = useState<string>('Biometric Authentication');
  const [config, setConfig] = useState<BiometricConfig>(biometricService.getConfig());

  // Initialize biometric service
  useEffect(() => {
    let isMounted = true;

    const init = async () => {
      try {
        const initialized = await biometricService.initialize();
        if (!isMounted) return;

        setIsInitialized(initialized);
        await refreshState();
      } catch (error) {
        console.error('Failed to initialize biometric service:', error);
      }
    };

    init();

    return () => {
      isMounted = false;
    };
  }, []);

  // Refresh state
  const refreshState = useCallback(async (): Promise<void> => {
    setIsAvailable(await biometricService.isAvailable());
    setIsEnrolled(await biometricService.isEnrolled());
    setIsEnabled(biometricService.isEnabled());
    setAvailableTypes(biometricService.getAvailableTypes());
    setPrimaryType(biometricService.getPrimaryType());
    setTypeDisplayName(biometricService.getTypeDisplayName());
    setConfig(biometricService.getConfig());
  }, []);

  // Authenticate
  const authenticate = useCallback(
    async (options?: { promptMessage?: string; cancelLabel?: string }): Promise<BiometricResult> => {
      const result = await biometricService.authenticate(options);
      return result;
    },
    []
  );

  // Enable biometric
  const enable = useCallback(
    async (options?: Partial<BiometricConfig>): Promise<BiometricResult> => {
      const result = await biometricService.enable(options);
      if (result.success) {
        await refreshState();
      }
      return result;
    },
    [refreshState]
  );

  // Disable biometric
  const disable = useCallback(async (): Promise<void> => {
    await biometricService.disable();
    await refreshState();
  }, [refreshState]);

  // Update config
  const updateConfig = useCallback(
    async (newConfig: Partial<BiometricConfig>): Promise<void> => {
      await biometricService.updateConfig(newConfig);
      await refreshState();
    },
    [refreshState]
  );

  // Authenticate for transaction
  const authenticateForTransaction = useCallback(
    async (amount?: string, token?: string): Promise<BiometricResult> => {
      const result = await biometricService.authenticateForTransaction(amount, token);
      return result;
    },
    []
  );

  // Authenticate for wallet access
  const authenticateForWalletAccess = useCallback(async (): Promise<BiometricResult> => {
    const result = await biometricService.authenticateForWalletAccess();
    return result;
  }, []);

  // Authenticate for app launch
  const authenticateForAppLaunch = useCallback(async (): Promise<BiometricResult> => {
    const result = await biometricService.authenticateForAppLaunch();
    return result;
  }, []);

  return {
    isInitialized,
    isAvailable,
    isEnrolled,
    isEnabled,
    availableTypes,
    primaryType,
    typeDisplayName,
    config,
    authenticate,
    enable,
    disable,
    updateConfig,
    authenticateForTransaction,
    authenticateForWalletAccess,
    authenticateForAppLaunch,
    refreshState,
  };
}
