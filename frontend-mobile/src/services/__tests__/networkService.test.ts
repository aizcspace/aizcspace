/**
 * Network Service Tests
 */

import networkService, {
  NetworkQuality,
} from '../offline/networkService';

describe('NetworkService', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  afterEach(() => {
    networkService.cleanup();
  });

  describe('initialize', () => {
    it('should initialize successfully', async () => {
      await expect(networkService.initialize()).resolves.not.toThrow();
    });
  });

  describe('getState', () => {
    it('should return network state', () => {
      const state = networkService.getState();
      expect(state).toHaveProperty('isConnected');
      expect(state).toHaveProperty('isInternetReachable');
      expect(state).toHaveProperty('type');
      expect(state).toHaveProperty('quality');
      expect(state).toHaveProperty('isExpensive');
    });
  });

  describe('isOnline/isOffline', () => {
    it('should return boolean for online status', () => {
      expect(typeof networkService.isOnline()).toBe('boolean');
      expect(typeof networkService.isOffline()).toBe('boolean');
    });

    it('isOnline and isOffline should be opposites', () => {
      expect(networkService.isOnline()).toBe(!networkService.isOffline());
    });
  });

  describe('getQuality', () => {
    it('should return network quality', () => {
      const quality = networkService.getQuality();
      expect(Object.values(NetworkQuality)).toContain(quality);
    });
  });

  describe('listeners', () => {
    it('should add and remove listener', () => {
      const listener = jest.fn();
      const unsubscribe = networkService.addListener(listener);
      expect(typeof unsubscribe).toBe('function');

      unsubscribe();
    });

    it('should subscribe to online event', () => {
      const callback = jest.fn();
      const unsubscribe = networkService.onOnline(callback);
      expect(typeof unsubscribe).toBe('function');

      unsubscribe();
    });

    it('should subscribe to offline event', () => {
      const callback = jest.fn();
      const unsubscribe = networkService.onOffline(callback);
      expect(typeof unsubscribe).toBe('function');

      unsubscribe();
    });
  });
});
