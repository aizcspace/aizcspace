/**
 * Offline Queue Manager Component
 * Allows users to view and manage offline queue items
 */

import React, { useState, useCallback } from 'react';
import {
  View,
  Text,
  StyleSheet,
  FlatList,
  TouchableOpacity,
  RefreshControl,
  Alert,
} from 'react-native';
import { useOfflineQueue } from '@hooks';
import {
  QueueItem,
  QueueItemStatus,
  QueueItemType,
} from '@services/offline/offlineQueueService';
import { colors } from '@theme';

interface OfflineQueueManagerProps {
  onClose?: () => void;
}

export function OfflineQueueManager({ onClose }: OfflineQueueManagerProps): JSX.Element {
  const {
    isInitialized,
    items,
    pendingCount,
    isProcessing,
    removeItem,
    retryItem,
    processQueue,
    clearCompleted,
    clearAll,
    refreshItems,
  } = useOfflineQueue();

  const [refreshing, setRefreshing] = useState(false);
  const [selectedFilter, setSelectedFilter] = useState<QueueItemStatus | 'all'>('all');

  // Handle refresh
  const handleRefresh = useCallback(async () => {
    setRefreshing(true);
    await refreshItems();
    setRefreshing(false);
  }, [refreshItems]);

  // Handle remove item
  const handleRemoveItem = useCallback(
    async (item: QueueItem) => {
      Alert.alert(
        'Remove Item',
        `Are you sure you want to remove this ${item.type} operation?`,
        [
          { text: 'Cancel', style: 'cancel' },
          {
            text: 'Remove',
            style: 'destructive',
            onPress: async () => {
              await removeItem(item.id);
            },
          },
        ]
      );
    },
    [removeItem]
  );

  // Handle retry item
  const handleRetryItem = useCallback(
    async (item: QueueItem) => {
      await retryItem(item.id);
    },
    [retryItem]
  );

  // Handle clear completed
  const handleClearCompleted = useCallback(async () => {
    const count = await clearCompleted();
    Alert.alert('Success', `${count} completed items cleared.`);
  }, [clearCompleted]);

  // Handle clear all
  const handleClearAll = useCallback(() => {
    Alert.alert(
      'Clear All Items',
      'Are you sure you want to clear all queue items? This cannot be undone.',
      [
        { text: 'Cancel', style: 'cancel' },
        {
          text: 'Clear All',
          style: 'destructive',
          onPress: async () => {
            await clearAll();
          },
        },
      ]
    );
  }, [clearAll]);

  // Get status color
  const getStatusColor = (status: QueueItemStatus) => {
    switch (status) {
      case QueueItemStatus.COMPLETED:
        return colors.success;
      case QueueItemStatus.FAILED:
        return colors.error;
      case QueueItemStatus.PROCESSING:
        return colors.info;
      case QueueItemStatus.RETRYING:
        return colors.warning;
      default:
        return colors.textSecondary;
    }
  };

  // Get type icon
  const getTypeIcon = (type: QueueItemType) => {
    switch (type) {
      case QueueItemType.TRANSACTION:
        return '💸';
      case QueueItemType.MESSAGE:
        return '💬';
      case QueueItemType.SYNC:
        return '🔄';
      case QueueItemType.UPLOAD:
        return '⬆️';
      case QueueItemType.DELETE:
        return '🗑️';
      case QueueItemType.UPDATE:
        return '✏️';
      default:
        return '📋';
    }
  };

  // Filter items
  const filteredItems =
    selectedFilter === 'all'
      ? items
      : items.filter((item) => item.status === selectedFilter);

  // Render item
  const renderItem = ({ item }: { item: QueueItem }) => (
    <View style={styles.itemContainer}>
      <View style={styles.itemHeader}>
        <Text style={styles.itemIcon}>{getTypeIcon(item.type)}</Text>
        <View style={styles.itemInfo}>
          <Text style={styles.itemType}>{item.type}</Text>
          <Text style={styles.itemId}>ID: {item.id.slice(-8)}</Text>
        </View>
        <View
          style={[
            styles.statusBadge,
            { backgroundColor: getStatusColor(item.status) + '20' },
          ]}
        >
          <Text
            style={[
              styles.statusText,
              { color: getStatusColor(item.status) },
            ]}
          >
            {item.status}
          </Text>
        </View>
      </View>

      {item.error && (
        <Text style={styles.errorText}>Error: {item.error}</Text>
      )}

      <View style={styles.itemFooter}>
        <Text style={styles.timestamp}>
          {new Date(item.createdAt).toLocaleString()}
        </Text>
        <View style={styles.actions}>
          {item.status === QueueItemStatus.FAILED && (
            <TouchableOpacity
              style={styles.actionButton}
              onPress={() => handleRetryItem(item)}
            >
              <Text style={styles.actionText}>Retry</Text>
            </TouchableOpacity>
          )}
          <TouchableOpacity
            style={[styles.actionButton, styles.removeButton]}
            onPress={() => handleRemoveItem(item)}
          >
            <Text style={[styles.actionText, styles.removeText]}>Remove</Text>
          </TouchableOpacity>
        </View>
      </View>
    </View>
  );

  if (!isInitialized) {
    return (
      <View style={styles.container}>
        <Text style={styles.loadingText}>Initializing offline queue...</Text>
      </View>
    );
  }

  return (
    <View style={styles.container}>
      <Text style={styles.title}>Offline Queue</Text>

      {/* Stats */}
      <View style={styles.statsContainer}>
        <View style={styles.statItem}>
          <Text style={styles.statValue}>{items.length}</Text>
          <Text style={styles.statLabel}>Total</Text>
        </View>
        <View style={styles.statItem}>
          <Text style={styles.statValue}>{pendingCount}</Text>
          <Text style={styles.statLabel}>Pending</Text>
        </View>
        <View style={styles.statItem}>
          <Text style={[styles.statValue, isProcessing && styles.processing]}>
            {isProcessing ? '...' : items.filter((i) => i.status === QueueItemStatus.COMPLETED).length}
          </Text>
          <Text style={styles.statLabel}>Completed</Text>
        </View>
        <View style={styles.statItem}>
          <Text style={styles.statValue}>
            {items.filter((i) => i.status === QueueItemStatus.FAILED).length}
          </Text>
          <Text style={styles.statLabel}>Failed</Text>
        </View>
      </View>

      {/* Filter Tabs */}
      <View style={styles.filterContainer}>
        {(['all', 'pending', 'processing', 'completed', 'failed'] as const).map(
          (filter) => (
            <TouchableOpacity
              key={filter}
              style={[
                styles.filterTab,
                selectedFilter === filter && styles.filterTabActive,
              ]}
              onPress={() => setSelectedFilter(filter)}
            >
              <Text
                style={[
                  styles.filterText,
                  selectedFilter === filter && styles.filterTextActive,
                ]}
              >
                {filter.charAt(0).toUpperCase() + filter.slice(1)}
              </Text>
            </TouchableOpacity>
          )
        )}
      </View>

      {/* Actions */}
      <View style={styles.actionsContainer}>
        <TouchableOpacity
          style={[styles.actionButton, styles.primaryButton]}
          onPress={processQueue}
          disabled={isProcessing || pendingCount === 0}
        >
          <Text style={styles.primaryButtonText}>
            {isProcessing ? 'Processing...' : 'Process Queue'}
          </Text>
        </TouchableOpacity>
        <TouchableOpacity
          style={styles.actionButton}
          onPress={handleClearCompleted}
        >
          <Text style={styles.actionText}>Clear Completed</Text>
        </TouchableOpacity>
        <TouchableOpacity
          style={[styles.actionButton, styles.dangerButton]}
          onPress={handleClearAll}
        >
          <Text style={[styles.actionText, styles.dangerText]}>Clear All</Text>
        </TouchableOpacity>
      </View>

      {/* List */}
      <FlatList
        data={filteredItems}
        keyExtractor={(item) => item.id}
        renderItem={renderItem}
        refreshControl={
          <RefreshControl refreshing={refreshing} onRefresh={handleRefresh} />
        }
        ListEmptyComponent={
          <View style={styles.emptyContainer}>
            <Text style={styles.emptyText}>
              {selectedFilter === 'all'
                ? 'No items in queue'
                : `No ${selectedFilter} items`}
            </Text>
          </View>
        }
        contentContainerStyle={styles.listContent}
      />

      {onClose && (
        <TouchableOpacity style={styles.closeButton} onPress={onClose}>
          <Text style={styles.closeButtonText}>Close</Text>
        </TouchableOpacity>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: colors.background,
    padding: 16,
  },
  loadingText: {
    textAlign: 'center',
    color: colors.textSecondary,
    marginTop: 24,
  },
  title: {
    fontSize: 24,
    fontWeight: 'bold',
    color: colors.text,
    marginBottom: 16,
  },
  statsContainer: {
    flexDirection: 'row',
    justifyContent: 'space-around',
    backgroundColor: colors.card,
    borderRadius: 12,
    padding: 16,
    marginBottom: 16,
  },
  statItem: {
    alignItems: 'center',
  },
  statValue: {
    fontSize: 20,
    fontWeight: 'bold',
    color: colors.text,
  },
  statLabel: {
    fontSize: 12,
    color: colors.textSecondary,
    marginTop: 4,
  },
  processing: {
    color: colors.info,
  },
  filterContainer: {
    flexDirection: 'row',
    marginBottom: 16,
  },
  filterTab: {
    paddingHorizontal: 12,
    paddingVertical: 6,
    marginRight: 8,
    borderRadius: 16,
    backgroundColor: colors.card,
  },
  filterTabActive: {
    backgroundColor: colors.primary,
  },
  filterText: {
    fontSize: 12,
    color: colors.textSecondary,
  },
  filterTextActive: {
    color: colors.white,
    fontWeight: '600',
  },
  actionsContainer: {
    flexDirection: 'row',
    marginBottom: 16,
  },
  actionButton: {
    paddingHorizontal: 12,
    paddingVertical: 8,
    borderRadius: 8,
    backgroundColor: colors.card,
    marginRight: 8,
  },
  primaryButton: {
    backgroundColor: colors.primary,
  },
  primaryButtonText: {
    color: colors.white,
    fontWeight: '600',
  },
  dangerButton: {
    backgroundColor: colors.error + '20',
  },
  actionText: {
    fontSize: 12,
    color: colors.text,
  },
  dangerText: {
    color: colors.error,
  },
  listContent: {
    paddingBottom: 16,
  },
  itemContainer: {
    backgroundColor: colors.card,
    borderRadius: 12,
    padding: 16,
    marginBottom: 12,
  },
  itemHeader: {
    flexDirection: 'row',
    alignItems: 'center',
    marginBottom: 8,
  },
  itemIcon: {
    fontSize: 24,
    marginRight: 12,
  },
  itemInfo: {
    flex: 1,
  },
  itemType: {
    fontSize: 14,
    fontWeight: '600',
    color: colors.text,
    textTransform: 'capitalize',
  },
  itemId: {
    fontSize: 12,
    color: colors.textSecondary,
  },
  statusBadge: {
    paddingHorizontal: 8,
    paddingVertical: 4,
    borderRadius: 4,
  },
  statusText: {
    fontSize: 11,
    fontWeight: '600',
    textTransform: 'uppercase',
  },
  errorText: {
    fontSize: 12,
    color: colors.error,
    marginBottom: 8,
  },
  itemFooter: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginTop: 8,
  },
  timestamp: {
    fontSize: 11,
    color: colors.textSecondary,
  },
  actions: {
    flexDirection: 'row',
  },
  removeButton: {
    backgroundColor: colors.error + '20',
  },
  removeText: {
    color: colors.error,
  },
  emptyContainer: {
    paddingVertical: 48,
    alignItems: 'center',
  },
  emptyText: {
    color: colors.textSecondary,
    fontSize: 14,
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

export default OfflineQueueManager;
