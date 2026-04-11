/**
 * Notification Settings Component
 * Allows users to manage notification preferences
 */

import React, { useState, useEffect } from 'react';
import {
  View,
  Text,
  StyleSheet,
  Switch,
  TouchableOpacity,
  ScrollView,
  ActivityIndicator,
  Alert,
} from 'react-native';
import { useNotifications } from '@hooks';
import { colors } from '@theme';

interface NotificationSettingsProps {
  onClose?: () => void;
}

export function NotificationSettings({ onClose }: NotificationSettingsProps): JSX.Element {
  const {
    isInitialized,
    hasPermission,
    fcmToken,
    badgeCount,
    requestPermission,
    scheduleNotification,
    clearAllNotifications,
    setBadgeCount,
    refreshToken,
  } = useNotifications();

  const [isLoading, setIsLoading] = useState(false);
  const [testNotificationId, setTestNotificationId] = useState<string | null>(null);

  // Handle permission request
  const handleRequestPermission = async () => {
    setIsLoading(true);
    try {
      const granted = await requestPermission();
      if (granted) {
        Alert.alert('Success', 'Notification permissions granted!');
      } else {
        Alert.alert('Permission Denied', 'Please enable notifications in settings.');
      }
    } finally {
      setIsLoading(false);
    }
  };

  // Handle test notification
  const handleTestNotification = async () => {
    setIsLoading(true);
    try {
      const id = await scheduleNotification(
        'Test Notification',
        'This is a test notification from GAAS Platform!',
        {
          type: 'system',
          screen: 'settings',
        },
        null,
        'system'
      );
      setTestNotificationId(id);
      Alert.alert('Success', 'Test notification scheduled!');
    } catch (error) {
      Alert.alert('Error', 'Failed to schedule notification');
    } finally {
      setIsLoading(false);
    }
  };

  // Handle clear notifications
  const handleClearNotifications = async () => {
    setIsLoading(true);
    try {
      await clearAllNotifications();
      Alert.alert('Success', 'All notifications cleared!');
    } catch (error) {
      Alert.alert('Error', 'Failed to clear notifications');
    } finally {
      setIsLoading(false);
    }
  };

  // Handle refresh token
  const handleRefreshToken = async () => {
    setIsLoading(true);
    try {
      const token = await refreshToken();
      if (token) {
        Alert.alert('Success', 'FCM token refreshed!');
      } else {
        Alert.alert('Error', 'Failed to refresh token');
      }
    } finally {
      setIsLoading(false);
    }
  };

  if (!isInitialized) {
    return (
      <View style={styles.container}>
        <ActivityIndicator size="large" color={colors.primary} />
        <Text style={styles.loadingText}>Initializing notifications...</Text>
      </View>
    );
  }

  return (
    <ScrollView style={styles.container}>
      <Text style={styles.title}>Notification Settings</Text>

      {/* Permission Status */}
      <View style={styles.section}>
        <Text style={styles.sectionTitle}>Permission Status</Text>
        <View style={styles.row}>
          <Text style={styles.label}>Notifications Enabled</Text>
          <Switch
            value={hasPermission}
            onValueChange={handleRequestPermission}
            disabled={isLoading}
          />
        </View>
        {!hasPermission && (
          <TouchableOpacity
            style={styles.button}
            onPress={handleRequestPermission}
            disabled={isLoading}
          >
            <Text style={styles.buttonText}>Request Permission</Text>
          </TouchableOpacity>
        )}
      </View>

      {/* FCM Token */}
      <View style={styles.section}>
        <Text style={styles.sectionTitle}>FCM Token</Text>
        <Text style={styles.tokenText} numberOfLines={2}>
          {fcmToken || 'Not available'}
        </Text>
        <TouchableOpacity
          style={styles.button}
          onPress={handleRefreshToken}
          disabled={isLoading}
        >
          <Text style={styles.buttonText}>Refresh Token</Text>
        </TouchableOpacity>
      </View>

      {/* Badge Count */}
      <View style={styles.section}>
        <Text style={styles.sectionTitle}>Badge Count</Text>
        <View style={styles.row}>
          <Text style={styles.label}>Current Badge: {badgeCount}</Text>
          <TouchableOpacity
            style={styles.smallButton}
            onPress={() => setBadgeCount(0)}
            disabled={isLoading}
          >
            <Text style={styles.smallButtonText}>Clear</Text>
          </TouchableOpacity>
        </View>
      </View>

      {/* Test Notifications */}
      <View style={styles.section}>
        <Text style={styles.sectionTitle}>Test Notifications</Text>
        <TouchableOpacity
          style={styles.button}
          onPress={handleTestNotification}
          disabled={isLoading || !hasPermission}
        >
          <Text style={styles.buttonText}>Send Test Notification</Text>
        </TouchableOpacity>
        {testNotificationId && (
          <Text style={styles.infoText}>Test notification ID: {testNotificationId}</Text>
        )}
      </View>

      {/* Clear Notifications */}
      <View style={styles.section}>
        <Text style={styles.sectionTitle}>Clear Notifications</Text>
        <TouchableOpacity
          style={[styles.button, styles.dangerButton]}
          onPress={handleClearNotifications}
          disabled={isLoading}
        >
          <Text style={styles.buttonText}>Clear All Notifications</Text>
        </TouchableOpacity>
      </View>

      {onClose && (
        <TouchableOpacity style={styles.closeButton} onPress={onClose}>
          <Text style={styles.closeButtonText}>Close</Text>
        </TouchableOpacity>
      )}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: colors.background,
    padding: 16,
  },
  loadingText: {
    marginTop: 16,
    textAlign: 'center',
    color: colors.textSecondary,
  },
  title: {
    fontSize: 24,
    fontWeight: 'bold',
    color: colors.text,
    marginBottom: 24,
  },
  section: {
    marginBottom: 24,
    backgroundColor: colors.card,
    borderRadius: 12,
    padding: 16,
  },
  sectionTitle: {
    fontSize: 16,
    fontWeight: '600',
    color: colors.text,
    marginBottom: 12,
  },
  row: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: 12,
  },
  label: {
    fontSize: 14,
    color: colors.text,
  },
  tokenText: {
    fontSize: 12,
    color: colors.textSecondary,
    marginBottom: 12,
    fontFamily: 'monospace',
  },
  button: {
    backgroundColor: colors.primary,
    paddingVertical: 12,
    paddingHorizontal: 16,
    borderRadius: 8,
    alignItems: 'center',
  },
  dangerButton: {
    backgroundColor: colors.error,
  },
  buttonText: {
    color: colors.white,
    fontSize: 14,
    fontWeight: '600',
  },
  smallButton: {
    backgroundColor: colors.secondary,
    paddingVertical: 6,
    paddingHorizontal: 12,
    borderRadius: 6,
  },
  smallButtonText: {
    color: colors.white,
    fontSize: 12,
    fontWeight: '600',
  },
  infoText: {
    fontSize: 12,
    color: colors.textSecondary,
    marginTop: 8,
  },
  closeButton: {
    marginTop: 16,
    marginBottom: 32,
    paddingVertical: 12,
    alignItems: 'center',
  },
  closeButtonText: {
    color: colors.primary,
    fontSize: 16,
    fontWeight: '600',
  },
});

export default NotificationSettings;
