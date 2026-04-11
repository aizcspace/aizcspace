/**
 * Network Service
 * Handles network state monitoring and offline/online transitions
 */

import NetInfo, { NetInfoState, NetInfoSubscription } from '@react-native-community/netinfo';
import { EventEmitter } from 'events';

// Network quality levels
export enum NetworkQuality {
  EXCELLENT = 'excellent', // > 10 Mbps
  GOOD = 'good',           // 2-10 Mbps
  FAIR = 'fair',           // 0.5-2 Mbps
  POOR = 'poor',           // < 0.5 Mbps
  OFFLINE = 'offline',
}

// Network state with quality
export interface NetworkState {
  isConnected: boolean;
  isInternetReachable: boolean | null;
  type: string;
  quality: NetworkQuality;
  downlinkMbps: number | null;
  isExpensive: boolean;
  isLowDataMode: boolean | null;
}

// Network change listener type
export type NetworkChangeListener = (state: NetworkState) => void;

/**
 * Network Service
 * Monitors network connectivity and provides offline/online state management
 */
class NetworkService extends EventEmitter {
  private currentState: NetworkState = {
    isConnected: true,
    isInternetReachable: true,
    type: 'unknown',
    quality: NetworkQuality.GOOD,
    downlinkMbps: null,
    isExpensive: false,
    isLowDataMode: false,
  };
  private unsubscribe: NetInfoSubscription | null = null;
  private listeners: Set<NetworkChangeListener> = new Set();

  /**
   * Initialize network monitoring
   */
  async initialize(): Promise<void> {
    // Get initial state
    const state = await NetInfo.fetch();
    this.updateState(state);

    // Subscribe to network changes
    this.unsubscribe = NetInfo.addEventListener((state) => {
      this.updateState(state);
    });
  }

  /**
   * Update internal state and notify listeners
   */
  private updateState(netInfoState: NetInfoState): void {
    const newState: NetworkState = {
      isConnected: netInfoState.isConnected ?? false,
      isInternetReachable: netInfoState.isInternetReachable,
      type: netInfoState.type,
      quality: this.calculateQuality(netInfoState),
      downlinkMbps: this.estimateDownlink(netInfoState),
      isExpensive: netInfoState.details?.isConnectionExpensive ?? false,
      isLowDataMode: (netInfoState.details as any)?.isLowDataMode ?? false,
    };

    const wasOffline = !this.currentState.isConnected;
    const isOffline = !newState.isConnected;

    this.currentState = newState;

    // Notify listeners
    this.listeners.forEach((listener) => listener(newState));
    this.emit('change', newState);

    // Emit specific events
    if (wasOffline && !isOffline) {
      this.emit('online', newState);
    } else if (!wasOffline && isOffline) {
      this.emit('offline', newState);
    }
  }

  /**
   * Calculate network quality based on connection type and details
   */
  private calculateQuality(state: NetInfoState): NetworkQuality {
    if (!state.isConnected) {
      return NetworkQuality.OFFLINE;
    }

    // Estimate based on connection type
    switch (state.type) {
      case 'wifi':
        // WiFi is generally good, but check details if available
        const wifiStrength = (state.details as any)?.strength;
        if (wifiStrength !== undefined) {
          if (wifiStrength > 80) return NetworkQuality.EXCELLENT;
          if (wifiStrength > 50) return NetworkQuality.GOOD;
          if (wifiStrength > 30) return NetworkQuality.FAIR;
          return NetworkQuality.POOR;
        }
        return NetworkQuality.GOOD;

      case 'cellular':
        const cellularGeneration = (state.details as any)?.cellularGeneration;
        switch (cellularGeneration) {
          case '5g':
            return NetworkQuality.EXCELLENT;
          case '4g':
          case 'lte':
            return NetworkQuality.GOOD;
          case '3g':
            return NetworkQuality.FAIR;
          case '2g':
          default:
            return NetworkQuality.POOR;
        }

      case 'ethernet':
        return NetworkQuality.EXCELLENT;

      default:
        return NetworkQuality.FAIR;
    }
  }

  /**
   * Estimate downlink speed in Mbps
   */
  private estimateDownlink(state: NetInfoState): number | null {
    if (!state.isConnected) return 0;

    switch (state.type) {
      case 'wifi':
        return 50; // Assume good WiFi
      case 'cellular':
        const cellularGeneration = (state.details as any)?.cellularGeneration;
        switch (cellularGeneration) {
          case '5g': return 100;
          case '4g':
          case 'lte': return 20;
          case '3g': return 2;
          case '2g': return 0.1;
          default: return 1;
        }
      case 'ethernet':
        return 100;
      default:
        return null;
    }
  }

  /**
   * Get current network state
   */
  getState(): NetworkState {
    return { ...this.currentState };
  }

  /**
   * Check if device is online
   */
  isOnline(): boolean {
    return this.currentState.isConnected && this.currentState.isInternetReachable !== false;
  }

  /**
   * Check if device is offline
   */
  isOffline(): boolean {
    return !this.isOnline();
  }

  /**
   * Get network quality
   */
  getQuality(): NetworkQuality {
    return this.currentState.quality;
  }

  /**
   * Check if connection is metered/expensive
   */
  isExpensive(): boolean {
    return this.currentState.isExpensive;
  }

  /**
   * Add network change listener
   */
  addListener(listener: NetworkChangeListener): () => void {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  }

  /**
   * Subscribe to online event
   */
  onOnline(callback: (state: NetworkState) => void): () => void {
    this.on('online', callback);
    return () => this.off('online', callback);
  }

  /**
   * Subscribe to offline event
   */
  onOffline(callback: (state: NetworkState) => void): () => void {
    this.on('offline', callback);
    return () => this.off('offline', callback);
  }

  /**
   * Wait for online connection
   */
  async waitForOnline(timeoutMs: number = 30000): Promise<boolean> {
    if (this.isOnline()) {
      return true;
    }

    return new Promise((resolve) => {
      const timeout = setTimeout(() => {
        unsubscribe();
        resolve(false);
      }, timeoutMs);

      const unsubscribe = this.onOnline(() => {
        clearTimeout(timeout);
        resolve(true);
      });
    });
  }

  /**
   * Cleanup and unsubscribe
   */
  cleanup(): void {
    if (this.unsubscribe) {
      this.unsubscribe();
      this.unsubscribe = null;
    }
    this.listeners.clear();
    this.removeAllListeners();
  }
}

export default new NetworkService();
