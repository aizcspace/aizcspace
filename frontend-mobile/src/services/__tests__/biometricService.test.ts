/**
 * Biometric Service Tests
 */

import biometricService, {
  BiometricType,
} from '../biometric/biometricService';

describe('BiometricService', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  describe('initialize', () => {
    it('should initialize and return availability', async () => {
      const result = await biometricService.initialize();
      expect(typeof result).toBe('boolean');
    });
  });

  describe('isAvailable', () => {
    it('should check biometric availability', async () => {
      const result = await biometricService.isAvailable();
      expect(typeof result).toBe('boolean');
    });
  });

  describe('isEnrolled', () => {
    it('should check biometric enrollment', async () => {
      const result = await biometricService.isEnrolled();
      expect(typeof result).toBe('boolean');
    });
  });

  describe('getAvailableTypes', () => {
    it('should return available biometric types', () => {
      const types = biometricService.getAvailableTypes();
      expect(Array.isArray(types)).toBe(true);
    });
  });

  describe('getPrimaryType', () => {
    it('should return primary biometric type', () => {
      const type = biometricService.getPrimaryType();
      expect(Object.values(BiometricType)).toContain(type);
    });
  });

  describe('getTypeDisplayName', () => {
    it('should return display name for biometric type', () => {
      const name = biometricService.getTypeDisplayName();
      expect(typeof name).toBe('string');
      expect(name.length).toBeGreaterThan(0);
    });
  });

  describe('config', () => {
    it('should get default config', () => {
      const config = biometricService.getConfig();
      expect(config).toHaveProperty('enabled');
      expect(config).toHaveProperty('requiredForTransactions');
      expect(config).toHaveProperty('requiredForWalletAccess');
      expect(config).toHaveProperty('requiredForAppLaunch');
      expect(config).toHaveProperty('fallbackToPasscode');
    });

    it('should check if enabled', () => {
      expect(typeof biometricService.isEnabled()).toBe('boolean');
    });
  });
});
