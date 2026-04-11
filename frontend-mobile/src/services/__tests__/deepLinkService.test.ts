/**
 * Deep Link Service Tests
 */

import deepLinkService, {
  DeepLinkRoute,
  DeepLinkAction,
} from '../deeplink/deepLinkService';

describe('DeepLinkService', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  describe('parseUrl', () => {
    it('should parse valid URL scheme', () => {
      const result = deepLinkService.parseUrl('gaas://wallet');
      expect(result.valid).toBe(true);
      expect(result.data?.route).toBe(DeepLinkRoute.WALLET);
    });

    it('should parse URL with query params', () => {
      const result = deepLinkService.parseUrl('gaas://wallet/send?to=0x123&amount=100');
      expect(result.valid).toBe(true);
      expect(result.data?.route).toBe(DeepLinkRoute.SEND);
      expect(result.data?.query).toEqual({ to: '0x123', amount: '100' });
    });

    it('should return invalid for unknown scheme', () => {
      const result = deepLinkService.parseUrl('unknown://test');
      expect(result.valid).toBe(false);
    });

    it('should parse web URL', () => {
      const result = deepLinkService.parseUrl('https://aizcspace.com/wallet');
      expect(result.valid).toBe(true);
      expect(result.data?.route).toBe(DeepLinkRoute.WALLET);
    });
  });

  describe('generateUrl', () => {
    it('should generate URL for route', () => {
      const url = deepLinkService.generateUrl(DeepLinkRoute.WALLET);
      expect(url).toBe('gaas://wallet');
    });

    it('should generate URL with query params', () => {
      const url = deepLinkService.generateUrl(
        DeepLinkRoute.SEND,
        {},
        { to: '0x123', amount: '100' }
      );
      expect(url).toContain('gaas://wallet/send');
      expect(url).toContain('to=0x123');
      expect(url).toContain('amount=100');
    });
  });

  describe('generateWebUrl', () => {
    it('should generate web URL', () => {
      const url = deepLinkService.generateWebUrl(DeepLinkRoute.WALLET);
      expect(url).toBe('https://aizcspace.com/wallet');
    });
  });

  describe('createPaymentRequest', () => {
    it('should create payment request URL', () => {
      const url = deepLinkService.createPaymentRequest('0x123', '100', 'APT', 'Test');
      expect(url).toContain('https://aizcspace.com/wallet/send');
      expect(url).toContain('to=0x123');
      expect(url).toContain('amount=100');
      expect(url).toContain('token=APT');
      expect(url).toContain('memo=Test');
    });
  });

  describe('isValidDeepLink', () => {
    it('should return true for valid scheme URL', () => {
      expect(deepLinkService.isValidDeepLink('gaas://wallet')).toBe(true);
    });

    it('should return true for valid web URL', () => {
      expect(deepLinkService.isValidDeepLink('https://aizcspace.com/wallet')).toBe(true);
    });

    it('should return false for invalid URL', () => {
      expect(deepLinkService.isValidDeepLink('https://example.com')).toBe(false);
    });
  });

  describe('listeners', () => {
    it('should add and remove listener', () => {
      const listener = jest.fn();
      const unsubscribe = deepLinkService.addListener(listener);
      expect(typeof unsubscribe).toBe('function');

      unsubscribe();
    });
  });
});
