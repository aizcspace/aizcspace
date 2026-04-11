/**
 * Biometric Service
 * Handles Face ID, Touch ID, and fingerprint authentication
 */

import * as LocalAuthentication from 'expo-local-authentication';
import { Platform } from 'react-native';
import { secureStorage } from '@utils/storage';
import { STORAGE_KEYS } from '@config/constants';

// Biometric types
export enum BiometricType {
  FACE_ID = 'FaceID',
  TOUCH_ID = 'TouchID',
  FINGERPRINT = 'Fingerprint',
  IRIS = 'Iris',
  NONE = 'None',
}

// Authentication result
export interface BiometricResult {
  success: boolean;
  error?: string;
  warning?: string;
}

// Biometric configuration
export interface BiometricConfig {
  enabled: boolean;
  requiredForTransactions: boolean;
  requiredForWalletAccess: boolean;
  requiredForAppLaunch: boolean;
  fallbackToPasscode: boolean;
  cancelLabel?: string;
  promptMessage?: string;
}

// Default configuration
const DEFAULT_CONFIG: BiometricConfig = {
  enabled: false,
  requiredForTransactions: true,
  requiredForWalletAccess: true,
  requiredForAppLaunch: false,
  fallbackToPasscode: true,
  promptMessage: 'Authenticate to access your wallet',
};

/**
 * Biometric Service
 * Manages biometric authentication (Face ID, Touch ID, Fingerprint)
 */
class BiometricService {
  private config: BiometricConfig = DEFAULT_CONFIG;
  private availableBiometrics: BiometricType[] = [];
  private isInitialized: boolean = false;

  /**
   * Initialize biometric service
   */
  async initialize(): Promise<boolean> {
    try {
      // Check if hardware supports biometrics
      const isAvailable = await LocalAuthentication.hasHardwareAsync();
      if (!isAvailable) {
        console.log('Biometric hardware not available');
        return false;
      }

      // Get supported biometric types
      const supportedTypes = await LocalAuthentication.supportedAuthenticationTypesAsync();
      this.availableBiometrics = this.mapSupportedTypes(supportedTypes);

      // Load saved configuration
      await this.loadConfig();

      this.isInitialized = true;
      console.log('Biometric service initialized:', this.availableBiometrics);
      return true;
    } catch (error) {
      console.error('Failed to initialize biometric service:', error);
      return false;
    }
  }

  /**
   * Map supported authentication types to BiometricType
   */
  private mapSupportedTypes(types: LocalAuthentication.AuthenticationType[]): BiometricType[] {
    const mapping: Record<LocalAuthentication.AuthenticationType, BiometricType> = {
      [LocalAuthentication.AuthenticationType.FACIAL_RECOGNITION]: BiometricType.FACE_ID,
      [LocalAuthentication.AuthenticationType.FINGERPRINT]: Platform.OS === 'ios' ? BiometricType.TOUCH_ID : BiometricType.FINGERPRINT,
      [LocalAuthentication.AuthenticationType.IRIS]: BiometricType.IRIS,
    };

    return types.map((type) => mapping[type] || BiometricType.NONE).filter((t) => t !== BiometricType.NONE);
  }

  /**
   * Load saved configuration
   */
  private async loadConfig(): Promise<void> {
    try {
      const savedConfig = await secureStorage.getItem(STORAGE_KEYS.BIOMETRIC_CONFIG);
      if (savedConfig) {
        this.config = { ...DEFAULT_CONFIG, ...JSON.parse(savedConfig) };
      }
    } catch (error) {
      console.error('Failed to load biometric config:', error);
    }
  }

  /**
   * Save configuration
   */
  private async saveConfig(): Promise<void> {
    try {
      await secureStorage.setItem(STORAGE_KEYS.BIOMETRIC_CONFIG, JSON.stringify(this.config));
    } catch (error) {
      console.error('Failed to save biometric config:', error);
    }
  }

  /**
   * Check if biometric authentication is available
   */
  async isAvailable(): Promise<boolean> {
    try {
      const isHardwareAvailable = await LocalAuthentication.hasHardwareAsync();
      if (!isHardwareAvailable) return false;

      const isEnrolled = await LocalAuthentication.isEnrolledAsync();
      return isEnrolled;
    } catch (error) {
      console.error('Failed to check biometric availability:', error);
      return false;
    }
  }

  /**
   * Check if biometrics is enrolled
   */
  async isEnrolled(): Promise<boolean> {
    try {
      return await LocalAuthentication.isEnrolledAsync();
    } catch (error) {
      console.error('Failed to check biometric enrollment:', error);
      return false;
    }
  }

  /**
   * Get available biometric types
   */
  getAvailableTypes(): BiometricType[] {
    return [...this.availableBiometrics];
  }

  /**
   * Get primary biometric type
   */
  getPrimaryType(): BiometricType {
    if (this.availableBiometrics.length > 0) {
      return this.availableBiometrics[0];
    }
    return BiometricType.NONE;
  }

  /**
   * Get biometric type display name
   */
  getTypeDisplayName(type?: BiometricType): string {
    const biometricType = type || this.getPrimaryType();

    switch (biometricType) {
      case BiometricType.FACE_ID:
        return 'Face ID';
      case BiometricType.TOUCH_ID:
        return 'Touch ID';
      case BiometricType.FINGERPRINT:
        return 'Fingerprint';
      case BiometricType.IRIS:
        return 'Iris Recognition';
      default:
        return 'Biometric Authentication';
    }
  }

  /**
   * Authenticate with biometrics
   */
  async authenticate(options?: {
    promptMessage?: string;
    cancelLabel?: string;
    fallbackLabel?: string;
    disableDeviceFallback?: boolean;
  }): Promise<BiometricResult> {
    try {
      // Check if biometrics is available
      const isAvailable = await this.isAvailable();
      if (!isAvailable) {
        return {
          success: false,
          error: 'Biometric authentication is not available on this device',
        };
      }

      // Check if enabled
      if (!this.config.enabled) {
        return {
          success: false,
          error: 'Biometric authentication is not enabled',
        };
      }

      const result = await LocalAuthentication.authenticateAsync({
        promptMessage: options?.promptMessage || this.config.promptMessage,
        cancelLabel: options?.cancelLabel || this.config.cancelLabel,
        fallbackLabel: options?.fallbackLabel,
        disableDeviceFallback: options?.disableDeviceFallback ?? !this.config.fallbackToPasscode,
        biometricsSecurityLevel: 'strong' as LocalAuthentication.SecurityLevel,
      });

      if (result.success) {
        return { success: true };
      } else {
        return {
          success: false,
          error: this.getErrorMessage(result.error),
          warning: result.warning,
        };
      }
    } catch (error) {
      console.error('Biometric authentication error:', error);
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Authentication failed',
      };
    }
  }

  /**
   * Get error message from error code
   */
  private getErrorMessage(error: string): string {
    const errorMessages: Record<string, string> = {
      'user_cancel': 'Authentication was cancelled',
      'user_fallback': 'User chose to use fallback authentication',
      'biometric_not_recognized': 'Biometric not recognized',
      'biometric_not_enrolled': 'No biometric credentials are enrolled',
      'biometric_lockout': 'Too many failed attempts, biometric authentication is locked',
      'biometric_lockout_permanent': 'Biometric authentication is permanently locked',
      'not_available': 'Biometric authentication is not available',
      'not_enrolled': 'No biometric credentials are enrolled',
      'passcode_not_set': 'Passcode is not set on the device',
      'system_cancel': 'System cancelled authentication',
      'invalid_context': 'Invalid authentication context',
    };

    return errorMessages[error] || `Authentication failed: ${error}`;
  }

  /**
   * Enable biometric authentication
   */
  async enable(options?: Partial<BiometricConfig>): Promise<BiometricResult> {
    try {
      // Verify biometrics is available
      const isAvailable = await this.isAvailable();
      if (!isAvailable) {
        return {
          success: false,
          error: 'Biometric authentication is not available',
        };
      }

      // Authenticate to confirm user identity
      const authResult = await this.authenticate({
        promptMessage: `Enable ${this.getTypeDisplayName()} to secure your wallet`,
      });

      if (!authResult.success) {
        return authResult;
      }

      // Update config
      this.config = {
        ...this.config,
        ...options,
        enabled: true,
      };

      await this.saveConfig();

      return { success: true };
    } catch (error) {
      console.error('Failed to enable biometrics:', error);
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Failed to enable biometrics',
      };
    }
  }

  /**
   * Disable biometric authentication
   */
  async disable(): Promise<void> {
    this.config.enabled = false;
    await this.saveConfig();
  }

  /**
   * Update configuration
   */
  async updateConfig(config: Partial<BiometricConfig>): Promise<void> {
    this.config = { ...this.config, ...config };
    await this.saveConfig();
  }

  /**
   * Get current configuration
   */
  getConfig(): BiometricConfig {
    return { ...this.config };
  }

  /**
   * Check if biometrics is enabled
   */
  isEnabled(): boolean {
    return this.config.enabled;
  }

  /**
   * Check if biometrics is required for transactions
   */
  isRequiredForTransactions(): boolean {
    return this.config.enabled && this.config.requiredForTransactions;
  }

  /**
   * Check if biometrics is required for wallet access
   */
  isRequiredForWalletAccess(): boolean {
    return this.config.enabled && this.config.requiredForWalletAccess;
  }

  /**
   * Check if biometrics is required for app launch
   */
  isRequiredForAppLaunch(): boolean {
    return this.config.enabled && this.config.requiredForAppLaunch;
  }

  /**
   * Authenticate for transaction confirmation
   */
  async authenticateForTransaction(amount?: string, token?: string): Promise<BiometricResult> {
    if (!this.isRequiredForTransactions()) {
      return { success: true };
    }

    const tokenDisplay = token ? ` ${token}` : '';
    const amountDisplay = amount ? ` ${amount}${tokenDisplay}` : '';

    return await this.authenticate({
      promptMessage: `Confirm transaction${amountDisplay}`,
    });
  }

  /**
   * Authenticate for wallet access
   */
  async authenticateForWalletAccess(): Promise<BiometricResult> {
    if (!this.isRequiredForWalletAccess()) {
      return { success: true };
    }

    return await this.authenticate({
      promptMessage: 'Authenticate to access your wallet',
    });
  }

  /**
   * Authenticate for app launch
   */
  async authenticateForAppLaunch(): Promise<BiometricResult> {
    if (!this.isRequiredForAppLaunch()) {
      return { success: true };
    }

    return await this.authenticate({
      promptMessage: 'Unlock GAAS Platform',
    });
  }

  /**
   * Cancel ongoing authentication
   */
  async cancelAuthentication(): Promise<void> {
    try {
      await LocalAuthentication.cancelAuthenticate();
    } catch (error) {
      console.error('Failed to cancel authentication:', error);
    }
  }

  /**
   * Check if service is initialized
   */
  isServiceInitialized(): boolean {
    return this.isInitialized;
  }

  /**
   * Reset configuration to defaults
   */
  async resetConfig(): Promise<void> {
    this.config = { ...DEFAULT_CONFIG };
    await this.saveConfig();
  }
}

export default new BiometricService();
