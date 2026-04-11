/**
 * useNotifications Hook
 * Hook for managing push notifications
 */

import { useState, useEffect, useCallback, useRef } from 'react';
import * as Notifications from 'expo-notifications';
import notificationService, {
  NotificationCategory,
  NotificationData,
  FCMTokenInfo,
} from '@services/notifications/notificationService';

interface UseNotificationsReturn {
  // State
  isInitialized: boolean;
  hasPermission: boolean;
  fcmToken: string | null;
  tokenInfo: FCMTokenInfo | null;
  badgeCount: number;

  // Actions
  requestPermission: () => Promise<boolean>;
  scheduleNotification: (
    title: string,
    body: string,
    data?: NotificationData,
    trigger?: Notifications.NotificationTriggerInput,
    category?: NotificationCategory
  ) => Promise<string>;
  cancelNotification: (notificationId: string) => Promise<void>;
  clearAllNotifications: () => Promise<void>;
  setBadgeCount: (count: number) => Promise<void>;
  refreshToken: () => Promise<string | null>;
}

/**
 * Hook for managing push notifications
 */
export function useNotifications(): UseNotificationsReturn {
  const [isInitialized, setIsInitialized] = useState(false);
  const [hasPermission, setHasPermission] = useState(false);
  const [fcmToken, setFcmToken] = useState<string | null>(null);
  const [tokenInfo, setTokenInfo] = useState<FCMTokenInfo | null>(null);
  const [badgeCount, setBadgeCountState] = useState(0);
  const notificationListener = useRef<(() => void) | null>(null);
  const responseListener = useRef<(() => void) | null>(null);

  // Initialize notification service
  useEffect(() => {
    let isMounted = true;

    const init = async () => {
      try {
        const initialized = await notificationService.initialize();
        if (!isMounted) return;

        setIsInitialized(initialized);
        setHasPermission(await notificationService.checkPermissions());
        setFcmToken(notificationService.getFCMToken());
        setTokenInfo(await notificationService.getStoredFCMTokenInfo());
        setBadgeCountState(await notificationService.getBadgeCount());

        // Add listeners
        notificationListener.current = notificationService.addNotificationListener((notification) => {
          console.log('Notification received:', notification);
        });

        responseListener.current = notificationService.addResponseListener((response) => {
          console.log('Notification response:', response);
        });
      } catch (error) {
        console.error('Failed to initialize notifications:', error);
      }
    };

    init();

    return () => {
      isMounted = false;
      notificationListener.current?.();
      responseListener.current?.();
    };
  }, []);

  // Request permission
  const requestPermission = useCallback(async (): Promise<boolean> => {
    const granted = await notificationService.requestPermissions();
    setHasPermission(granted);
    return granted;
  }, []);

  // Schedule local notification
  const scheduleNotification = useCallback(
    async (
      title: string,
      body: string,
      data?: NotificationData,
      trigger?: Notifications.NotificationTriggerInput,
      category?: NotificationCategory
    ): Promise<string> => {
      return await notificationService.scheduleLocalNotification(title, body, data, trigger, category);
    },
    []
  );

  // Cancel notification
  const cancelNotification = useCallback(async (notificationId: string): Promise<void> => {
    await notificationService.cancelNotification(notificationId);
  }, []);

  // Clear all notifications
  const clearAllNotifications = useCallback(async (): Promise<void> => {
    await notificationService.clearAllNotifications();
    setBadgeCountState(0);
  }, []);

  // Set badge count
  const setBadgeCount = useCallback(async (count: number): Promise<void> => {
    await notificationService.setBadgeCount(count);
    setBadgeCountState(count);
  }, []);

  // Refresh FCM token
  const refreshToken = useCallback(async (): Promise<string | null> => {
    const token = await notificationService.registerForPushNotifications();
    setFcmToken(token);
    setTokenInfo(await notificationService.getStoredFCMTokenInfo());
    return token;
  }, []);

  return {
    isInitialized,
    hasPermission,
    fcmToken,
    tokenInfo,
    badgeCount,
    requestPermission,
    scheduleNotification,
    cancelNotification,
    clearAllNotifications,
    setBadgeCount,
    refreshToken,
  };
}
