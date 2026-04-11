/**
 * Biometric Settings Component
 * Allows users to manage biometric authentication settings
 */

import React, { useState } from 'react';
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
import { useBiometric } from '@hooks';
import { colors } from '@theme';

interface BiometricSettingsProps {
  onClose?: () => void;
}

export function BiometricSettings({ onClose }: BiometricSettingsProps): JSX.Element {
  const {
    isInitialized,
    isAvailable,
    isEnrolled,
    isEnabled,
    availableTypes,
    primaryType,
    typeDisplayName,
    config,
    enable,
    disable,
    updateConfig,
    authenticate,
    refreshState,
  } = useBiometric();

  const [isLoading, setIsLoading] = useState(false);

  // Handle enable biometric
  const handleEnable = async () => {
    setIsLoading(true);
    try {
      const result = await enable({
        requiredForTransactions: true,
        requiredForWalletAccess: true,
      });

      if (result.success) {
        Alert.alert('Success', `${typeDisplayName} has been enabled!`);
      } else {
        Alert.alert('Error', result.error || 'Failed to enable biometric authentication');
      }
    } finally {
      setIsLoading(false);
      await refreshState();
    }
  };

  // Handle disable biometric
  const handleDisable = async () => {
    setIsLoading(true);
    try {
      await disable();
      Alert.alert('Success', `${typeDisplayName} has been disabled.`);
    } finally {
      setIsLoading(false);
      await refreshState();
    }
  };

  // Handle test authentication
  const handleTestAuth = async () => {
    setIsLoading(true);
    try {
      const result = await authenticate({
        promptMessage: `Test ${typeDisplayName} authentication`,
      });

      if (result.success) {
        Alert.alert('Success', 'Authentication successful!');
      } else {
        Alert.alert('Failed', result.error || 'Authentication failed');
      }
    } finally {
      setIsLoading(false);
    }
  };

  // Handle toggle settings
  const handleToggleSetting = async (key: keyof typeof config, value: boolean) => {
    setIsLoading(true);
    try {
      await updateConfig({ [key]: value });
    } finally {
      setIsLoading(false);
    }
  };

  if (!isInitialized) {
    return (
      <View style={styles.container}>
        <ActivityIndicator size="large" color={colors.primary} />
        <Text style={styles.loadingText}>Initializing biometric service...</Text>
      </View>
    );
  }

  if (!isAvailable) {
    return (
      <View style={styles.container}>
        <Text style={styles.title}>Biometric Authentication</Text>
        <View style={styles.section}>
          <Text style={styles.unavailableText}>
            Biometric authentication is not available on this device.
          </Text>
        </View>
        {onClose && (
          <TouchableOpacity style={styles.closeButton} onPress={onClose}>
            <Text style={styles.closeButtonText}>Close</Text>
          </TouchableOpacity>
        )}
      </View>
    );
  }

  if (!isEnrolled) {
    return (
      <View style={styles.container}>
        <Text style={styles.title}>Biometric Authentication</Text>
        <View style={styles.section}>
          <Text style={styles.unavailableText}>
            No biometric credentials are enrolled on this device.{'\n\n'}
            Please set up {typeDisplayName} in your device settings first.
          </Text>
        </View>
        {onClose && (
          <TouchableOpacity style={styles.closeButton} onPress={onClose}>
            <Text style={styles.closeButtonText}>Close</Text>
          </TouchableOpacity>
        )}
      </View>
    );
  }

  return (
    <ScrollView style={styles.container}>
      <Text style={styles.title}>Biometric Authentication</Text>

      {/* Status Section */}
      <View style={styles.section}>
        <Text style={styles.sectionTitle}>Status</Text>
        <View style={styles.statusRow}>
          <Text style={styles.label}>Available Types:</Text>
          <Text style={styles.value}>{availableTypes.join(', ')}</Text>
        </View>
        <View style={styles.statusRow}>
          <Text style={styles.label}>Primary Type:</Text>
          <Text style={styles.value}>{typeDisplayName}</Text>
        </View>
        <View style={styles.statusRow}>
          <Text style={styles.label}>Status:</Text>
          <Text style={[styles.value, isEnabled ? styles.enabled : styles.disabled]}>
            {isEnabled ? 'Enabled' : 'Disabled'}
          </Text>
        </View>
      </View>

      {/* Enable/Disable Section */}
      <View style={styles.section}>
        <Text style={styles.sectionTitle}>Enable/Disable</Text>
        {isEnabled ? (
          <TouchableOpacity
            style={[styles.button, styles.dangerButton]}
            onPress={handleDisable}
            disabled={isLoading}
          >
            <Text style={styles.buttonText}>Disable {typeDisplayName}</Text>
          </TouchableOpacity>
        ) : (
          <TouchableOpacity
            style={styles.button}
            onPress={handleEnable}
            disabled={isLoading}
          >
            <Text style={styles.buttonText}>Enable {typeDisplayName}</Text>
          </TouchableOpacity>
        )}
      </View>

      {/* Settings Section */}
      {isEnabled && (
        <View style={styles.section}>
          <Text style={styles.sectionTitle}>Settings</Text>
          <View style={styles.row}>
            <Text style={styles.label}>Require for Transactions</Text>
            <Switch
              value={config.requiredForTransactions}
              onValueChange={(value) => handleToggleSetting('requiredForTransactions', value)}
              disabled={isLoading}
            />
          </View>
          <View style={styles.row}>
            <Text style={styles.label}>Require for Wallet Access</Text>
            <Switch
              value={config.requiredForWalletAccess}
              onValueChange={(value) => handleToggleSetting('requiredForWalletAccess', value)}
              disabled={isLoading}
            />
          </View>
          <View style={styles.row}>
            <Text style={styles.label}>Require on App Launch</Text>
            <Switch
              value={config.requiredForAppLaunch}
              onValueChange={(value) => handleToggleSetting('requiredForAppLaunch', value)}
              disabled={isLoading}
            />
          </View>
          <View style={styles.row}>
            <Text style={styles.label}>Allow Passcode Fallback</Text>
            <Switch
              value={config.fallbackToPasscode}
              onValueChange={(value) => handleToggleSetting('fallbackToPasscode', value)}
              disabled={isLoading}
            />
          </View>
        </View>
      )}

      {/* Test Section */}
      {isEnabled && (
        <View style={styles.section}>
          <Text style={styles.sectionTitle}>Test</Text>
          <TouchableOpacity
            style={styles.button}
            onPress={handleTestAuth}
            disabled={isLoading}
          >
            <Text style={styles.buttonText}>Test Authentication</Text>
          </TouchableOpacity>
        </View>
      )}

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
  statusRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    marginBottom: 8,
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
  value: {
    fontSize: 14,
    color: colors.textSecondary,
    fontWeight: '500',
  },
  enabled: {
    color: colors.success,
  },
  disabled: {
    color: colors.error,
  },
  unavailableText: {
    fontSize: 14,
    color: colors.textSecondary,
    textAlign: 'center',
    lineHeight: 20,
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

export default BiometricSettings;
