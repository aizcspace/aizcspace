/**
 * Notification Service
 * Handles push notifications (FCM) and local notifications
 */

import * as Notifications from 'expo-notifications';
import * as Device from 'expo-device';
import { Platform } from 'react-native';
import Constants from 'expo-constants';
import { Linking } from 'react-native';
import { secureStorage } from '@utils/storage';
import { STORAGE_KEYS } from '@config/constants';

// Notification categories for different types
export enum NotificationCategory {
  TRANSACTION = 'transaction',
  MESSAGE = 'message',
  SYSTEM = 'system',
  MARKETING = 'marketing',
  SECURITY = 'security',
}

// Notification data structure
export interface NotificationData {
  type: NotificationCategory;
  screen?: string;
  params?: Record<string, any>;
  action?: string;
  [key: string]: any;
}

// FCM Token info
export interface FCMTokenInfo {
  token: string;
  deviceId: string;
  platform: string;
  appVersion: string;
  createdAt: string;
}

/**
 * Configure notification behavior
 */
Notifications.setNotificationHandler({
  handleNotification: async () => ({
    shouldShowAlert: true,
    shouldPlaySound: true,
    shouldSetBadge: true,
  }),
});

/**
 * Notification Service
 */
class NotificationService {
  private fcmToken: string | null = null;
  private notificationListeners: Array<(notification: Notifications.Notification) => void> = [];
  private responseListeners: Array<(response: Notifications.NotificationResponse) => void> = [];

  /**
   * Initialize notification service
   */
  async initialize(): Promise<boolean> {
    try {
      // Request permissions
      const hasPermission = await this.requestPermissions();
      if (!hasPermission) {
        console.log('Notification permissions not granted');
        return false;
      }

      // Set up notification categories
      await this.setupNotificationCategories();

      // Get FCM token
      await this.registerForPushNotifications();

      // Set up notification listeners
      this.setupListeners();

      return true;
    } catch (error) {
      console.error('Failed to initialize notification service:', error);
      return false;
    }
  }

  /**
   * Request notification permissions
   */
  async requestPermissions(): Promise<boolean> {
    try {
      if (!Device.isDevice) {
        console.log('Must use physical device for push notifications');
        return false;
      }

      const { status: existingStatus } = await Notifications.getPermissionsAsync();
      let finalStatus = existingStatus;

      if (existingStatus !== 'granted') {
        const { status } = await Notifications.requestPermissionsAsync();
        finalStatus = status;
      }

      if (finalStatus !== 'granted') {
        console.log('Failed to get push token for push notification!');
        return false;
      }

      return true;
    } catch (error) {
      console.error('Failed to request notification permissions:', error);
      return false;
    }
  }

  /**
   * Check if notifications are enabled
   */
  async checkPermissions(): Promise<boolean> {
    try {
      const { status } = await Notifications.getPermissionsAsync();
      return status === 'granted';
    } catch (error) {
      console.error('Failed to check notification permissions:', error);
      return false;
    }
  }

  /**
   * Register for push notifications and get FCM token
   */
  async registerForPushNotifications(): Promise<string | null> {
    try {
      if (!Device.isDevice) {
        return null;
      }

      // Get push token
      const tokenData = await Notifications.getExpoPushTokenAsync({
        projectId: Constants.expoConfig?.extra?.eas?.projectId,
      });

      this.fcmToken = tokenData.data;

      // Save token info
      const tokenInfo: FCMTokenInfo = {
        token: this.fcmToken,
        deviceId: await this.getDeviceId(),
        platform: Platform.OS,
        appVersion: Constants.expoConfig?.version || '1.0.0',
        createdAt: new Date().toISOString(),
      };

      await secureStorage.setItem(
        STORAGE_KEYS.FCM_TOKEN,
        JSON.stringify(tokenInfo)
      );

      // Configure Android notification channel
      if (Platform.OS === 'android') {
        await this.setupAndroidChannels();
      }

      console.log('FCM Token:', this.fcmToken);
      return this.fcmToken;
    } catch (error) {
      console.error('Failed to register for push notifications:', error);
      return null;
    }
  }

  /**
   * Setup Android notification channels
   */
  private async setupAndroidChannels(): Promise<void> {
    await Notifications.setNotificationChannelAsync('transactions', {
      name: 'Transactions',
      importance: Notifications.AndroidImportance.HIGH,
      vibrationPattern: [0, 250, 250, 250],
      lightColor: '#FF6B35',
    });

    await Notifications.setNotificationChannelAsync('messages', {
      name: 'Messages',
      importance: Notifications.AndroidImportance.DEFAULT,
      vibrationPattern: [0, 250, 250, 250],
      lightColor: '#4A90D9',
    });

    await Notifications.setNotificationChannelAsync('system', {
      name: 'System',
      importance: Notifications.AndroidImportance.LOW,
      lightColor: '#666666',
    });

    await Notifications.setNotificationChannelAsync('security', {
      name: 'Security',
      importance: Notifications.AndroidImportance.HIGH,
      vibrationPattern: [0, 500, 500, 500],
      lightColor: '#FF0000',
    });
  }

  /**
   * Setup notification categories for action buttons
   */
  private async setupNotificationCategories(): Promise<void> {
    await Notifications.setNotificationCategoryAsync(NotificationCategory.TRANSACTION, [
      {
        identifier: 'view',
        buttonTitle: 'View',
        options: {
          isDestructive: false,
          isAuthenticationRequired: false,
        },
      },
      {
        identifier: 'dismiss',
        buttonTitle: 'Dismiss',
        options: {
          isDestructive: true,
          isAuthenticationRequired: false,
        },
      },
    ]);

    await Notifications.setNotificationCategoryAsync(NotificationCategory.MESSAGE, [
      {
        identifier: 'reply',
        buttonTitle: 'Reply',
        options: {
          isDestructive: false,
          isAuthenticationRequired: false,
        },
        textInput: {
          submitButtonTitle: 'Send',
          placeholder: 'Type your reply...',
        },
      },
      {
        identifier: 'mark_read',
        buttonTitle: 'Mark as Read',
        options: {
          isDestructive: false,
          isAuthenticationRequired: false,
        },
      },
    ]);

    await Notifications.setNotificationCategoryAsync(NotificationCategory.SECURITY, [
      {
        identifier: 'approve',
        buttonTitle: 'Approve',
        options: {
          isDestructive: false,
          isAuthenticationRequired: true,
        },
      },
      {
        identifier: 'deny',
        buttonTitle: 'Deny',
        options: {
          isDestructive: true,
          isAuthenticationRequired: false,
        },
      },
    ]);
  }

  /**
   * Setup notification listeners
   */
  private setupListeners(): void {
    // Foreground notification received
    Notifications.addNotificationReceivedListener((notification) => {
      console.log('Notification received in foreground:', notification);
      this.notificationListeners.forEach((listener) => listener(notification));
    });

    // Notification response (user tapped notification)
    Notifications.addNotificationResponseReceivedListener((response) => {
      console.log('Notification response received:', response);
      this.handleNotificationResponse(response);
      this.responseListeners.forEach((listener) => listener(response));
    });
  }

  /**
   * Handle notification response (deep linking)
   */
  private async handleNotificationResponse(response: Notifications.NotificationResponse): Promise<void> {
    const data = response.notification.request.content.data as NotificationData;

    if (data?.screen) {
      const url = this.buildDeepLink(data.screen, data.params);
      await Linking.openURL(url);
    }
  }

  /**
   * Build deep link URL
   */
  private buildDeepLink(screen: string, params?: Record<string, any>): string {
    const queryParams = params
      ? '?' + new URLSearchParams(params).toString()
      : '';
    return `gaas://${screen}${queryParams}`;
  }

  /**
   * Add notification received listener
   */
  addNotificationListener(listener: (notification: Notifications.Notification) => void): () => void {
    this.notificationListeners.push(listener);
    return () => {
      const index = this.notificationListeners.indexOf(listener);
      if (index > -1) {
        this.notificationListeners.splice(index, 1);
      }
    };
  }

  /**
   * Add notification response listener
   */
  addResponseListener(listener: (response: Notifications.NotificationResponse) => void): () => void {
    this.responseListeners.push(listener);
    return () => {
      const index = this.responseListeners.indexOf(listener);
      if (index > -1) {
        this.responseListeners.splice(index, 1);
      }
    };
  }

  /**
   * Schedule a local notification
   */
  async scheduleLocalNotification(
    title: string,
    body: string,
    data?: NotificationData,
    trigger?: Notifications.NotificationTriggerInput,
    category?: NotificationCategory
  ): Promise<string> {
    try {
      const notificationId = await Notifications.scheduleNotificationAsync({
        content: {
          title,
          body,
          data: data || {},
          categoryIdentifier: category,
          sound: true,
          badge: 1,
        },
        trigger: trigger || null,
      });

      return notificationId;
    } catch (error) {
      console.error('Failed to schedule local notification:', error);
      throw error;
    }
  }

  /**
   * Cancel a scheduled notification
   */
  async cancelNotification(notificationId: string): Promise<void> {
    try {
      await Notifications.cancelScheduledNotificationAsync(notificationId);
    } catch (error) {
      console.error('Failed to cancel notification:', error);
      throw error;
    }
  }

  /**
   * Cancel all scheduled notifications
   */
  async cancelAllNotifications(): Promise<void> {
    try {
      await Notifications.cancelAllScheduledNotificationsAsync();
    } catch (error) {
      console.error('Failed to cancel all notifications:', error);
      throw error;
    }
  }

  /**
   * Clear all delivered notifications
   */
  async clearAllNotifications(): Promise<void> {
    try {
      await Notifications.dismissAllNotificationsAsync();
      await Notifications.setBadgeCountAsync(0);
    } catch (error) {
      console.error('Failed to clear notifications:', error);
      throw error;
    }
  }

  /**
   * Set badge count
   */
  async setBadgeCount(count: number): Promise<void> {
    try {
      await Notifications.setBadgeCountAsync(count);
    } catch (error) {
      console.error('Failed to set badge count:', error);
      throw error;
    }
  }

  /**
   * Get badge count
   */
  async getBadgeCount(): Promise<number> {
    try {
      return await Notifications.getBadgeCountAsync();
    } catch (error) {
      console.error('Failed to get badge count:', error);
      return 0;
    }
  }

  /**
   * Get FCM token
   */
  getFCMToken(): string | null {
    return this.fcmToken;
  }

  /**
   * Get stored FCM token info
   */
  async getStoredFCMTokenInfo(): Promise<FCMTokenInfo | null> {
    try {
      const tokenData = await secureStorage.getItem(STORAGE_KEYS.FCM_TOKEN);
      return tokenData ? JSON.parse(tokenData) : null;
    } catch (error) {
      console.error('Failed to get stored FCM token:', error);
      return null;
    }
  }

  /**
   * Get device ID
   */
  private async getDeviceId(): Promise<string> {
    // In a real app, you might want to use a more persistent device ID
    return `${Platform.OS}_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;
  }

  /**
   * Unregister from push notifications
   */
  async unregister(): Promise<void> {
    try {
      this.fcmToken = null;
      await secureStorage.removeItem(STORAGE_KEYS.FCM_TOKEN);
      await this.cancelAllNotifications();
      await this.clearAllNotifications();
    } catch (error) {
      console.error('Failed to unregister notifications:', error);
      throw error;
    }
  }
}

export default new NotificationService();
