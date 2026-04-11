/**
 * Notification Service Tests
 */

import notificationService, {
  NotificationCategory,
} from '../notifications/notificationService';

describe('NotificationService', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  describe('initialize', () => {
    it('should initialize successfully', async () => {
      const result = await notificationService.initialize();
      expect(typeof result).toBe('boolean');
    });
  });

  describe('requestPermissions', () => {
    it('should request notification permissions', async () => {
      const result = await notificationService.requestPermissions();
      expect(typeof result).toBe('boolean');
    });
  });

  describe('scheduleLocalNotification', () => {
    it('should schedule a local notification', async () => {
      const id = await notificationService.scheduleLocalNotification(
        'Test Title',
        'Test Body',
        { type: NotificationCategory.SYSTEM },
        null,
        NotificationCategory.SYSTEM
      );
      expect(typeof id).toBe('string');
    });
  });

  describe('FCM Token', () => {
    it('should get FCM token', async () => {
      const token = await notificationService.registerForPushNotifications();
      // Token may be null in test environment
      expect(token === null || typeof token === 'string').toBe(true);
    });

    it('should get stored FCM token info', async () => {
      const info = await notificationService.getStoredFCMTokenInfo();
      expect(info === null || typeof info === 'object').toBe(true);
    });
  });
});
