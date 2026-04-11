/**
 * Offline Status Component
 * Shows network status and offline queue information
 */

import React, { useEffect, useState } from 'react';
import {
  View,
  Text,
  StyleSheet,
  TouchableOpacity,
  Animated,
} from 'react-native';
import { useNetwork, useOfflineQueue } from '@hooks';
import { NetworkQuality } from '@services/offline/networkService';
import { colors } from '@theme';

interface OfflineStatusProps {
  showDetails?: boolean;
  onPress?: () => void;
}

export function OfflineStatus({ showDetails = false, onPress }: OfflineStatusProps): JSX.Element | null {
  const { isOnline, quality, isExpensive } = useNetwork();
  const { pendingCount, isProcessing } = useOfflineQueue();
  const [fadeAnim] = useState(new Animated.Value(0));

  // Animate visibility
  useEffect(() => {
    if (!isOnline || pendingCount > 0 || isProcessing) {
      Animated.timing(fadeAnim, {
        toValue: 1,
        duration: 300,
        useNativeDriver: true,
      }).start();
    } else {
      Animated.timing(fadeAnim, {
        toValue: 0,
        duration: 300,
        useNativeDriver: true,
      }).start();
    }
  }, [isOnline, pendingCount, isProcessing, fadeAnim]);

  // Get quality color
  const getQualityColor = () => {
    switch (quality) {
      case NetworkQuality.EXCELLENT:
        return colors.success;
      case NetworkQuality.GOOD:
        return colors.info;
      case NetworkQuality.FAIR:
        return colors.warning;
      case NetworkQuality.POOR:
        return colors.error;
      default:
        return colors.error;
    }
  };

  // Get quality text
  const getQualityText = () => {
    switch (quality) {
      case NetworkQuality.EXCELLENT:
        return 'Excellent';
      case NetworkQuality.GOOD:
        return 'Good';
      case NetworkQuality.FAIR:
        return 'Fair';
      case NetworkQuality.POOR:
        return 'Poor';
      default:
        return 'Offline';
    }
  };

  // Don't show if everything is fine
  if (isOnline && pendingCount === 0 && !isProcessing && !showDetails) {
    return null;
  }

  const content = (
    <Animated.View
      style={[
        styles.container,
        !isOnline && styles.offlineContainer,
        { opacity: fadeAnim },
      ]}
    >
      {!isOnline ? (
        <>
          <View style={styles.iconContainer}>
            <Text style={styles.icon}>📡</Text>
          </View>
          <View style={styles.textContainer}>
            <Text style={styles.title}>You're Offline</Text>
            <Text style={styles.subtitle}>
              {pendingCount > 0
                ? `${pendingCount} operation${pendingCount > 1 ? 's' : ''} queued`
                : 'Some features may be unavailable'}
            </Text>
          </View>
        </>
      ) : (
        <>
          <View style={styles.iconContainer}>
            <Text style={styles.icon}>{isProcessing ? '🔄' : '📶'}</Text>
          </View>
          <View style={styles.textContainer}>
            <View style={styles.row}>
              <Text style={styles.title}>
                {isProcessing ? 'Syncing...' : 'Online'}
              </Text>
              {showDetails && (
                <View
                  style={[
                    styles.qualityIndicator,
                    { backgroundColor: getQualityColor() },
                  ]}
                >
                  <Text style={styles.qualityText}>{getQualityText()}</Text>
                </View>
              )}
            </View>
            <Text style={styles.subtitle}>
              {isProcessing
                ? 'Processing offline queue...'
                : pendingCount > 0
                ? `${pendingCount} item${pendingCount > 1 ? 's' : ''} pending sync`
                : isExpensive
                ? 'Using metered connection'
                : 'Connected'}
            </Text>
          </View>
        </>
      )}
    </Animated.View>
  );

  if (onPress) {
    return (
      <TouchableOpacity onPress={onPress} activeOpacity={0.8}>
        {content}
      </TouchableOpacity>
    );
  }

  return content;
}

const styles = StyleSheet.create({
  container: {
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: colors.info + '20',
    paddingVertical: 12,
    paddingHorizontal: 16,
    borderRadius: 12,
    marginHorizontal: 16,
    marginVertical: 8,
  },
  offlineContainer: {
    backgroundColor: colors.error + '20',
  },
  iconContainer: {
    marginRight: 12,
  },
  icon: {
    fontSize: 24,
  },
  textContainer: {
    flex: 1,
  },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
  },
  title: {
    fontSize: 16,
    fontWeight: '600',
    color: colors.text,
  },
  subtitle: {
    fontSize: 13,
    color: colors.textSecondary,
    marginTop: 2,
  },
  qualityIndicator: {
    marginLeft: 8,
    paddingHorizontal: 8,
    paddingVertical: 2,
    borderRadius: 4,
  },
  qualityText: {
    fontSize: 11,
    fontWeight: '600',
    color: colors.white,
  },
});

export default OfflineStatus;
