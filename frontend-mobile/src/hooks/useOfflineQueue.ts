/**
 * useOfflineQueue Hook
 * Hook for managing offline queue operations
 */

import { useState, useEffect, useCallback } from 'react';
import offlineQueueService, {
  QueueItem,
  QueueItemType,
  QueueItemStatus,
  QueueItemPriority,
  QueueProcessor,
  SyncConfig,
} from '@services/offline/offlineQueueService';

interface UseOfflineQueueReturn {
  // State
  isInitialized: boolean;
  pendingCount: number;
  items: QueueItem[];
  isProcessing: boolean;
  config: SyncConfig;

  // Actions
  enqueue: (
    type: QueueItemType,
    data: any,
    priority?: QueueItemPriority,
    maxRetries?: number
  ) => Promise<QueueItem>;
  removeItem: (itemId: string) => Promise<void>;
  retryItem: (itemId: string) => Promise<void>;
  processQueue: () => Promise<void>;
  clearCompleted: () => Promise<number>;
  clearAll: () => Promise<void>;
  refreshItems: () => Promise<void>;
  updateConfig: (config: Partial<SyncConfig>) => Promise<void>;
  registerProcessor: (type: QueueItemType, processor: QueueProcessor) => void;
}

/**
 * Hook for managing offline queue
 */
export function useOfflineQueue(): UseOfflineQueueReturn {
  const [isInitialized, setIsInitialized] = useState(false);
  const [pendingCount, setPendingCount] = useState(0);
  const [items, setItems] = useState<QueueItem[]>([]);
  const [isProcessing, setIsProcessing] = useState(false);
  const [config, setConfig] = useState<SyncConfig>(offlineQueueService.getConfig());

  // Initialize offline queue service
  useEffect(() => {
    let isMounted = true;

    const init = async () => {
      try {
        await offlineQueueService.initialize();
        if (!isMounted) return;

        setIsInitialized(true);
        setConfig(offlineQueueService.getConfig());
        await refreshItems();

        // Add listeners
        offlineQueueService.on('processingStarted', () => {
          if (isMounted) setIsProcessing(true);
        });

        offlineQueueService.on('processingCompleted', () => {
          if (isMounted) {
            setIsProcessing(false);
            refreshItems();
          }
        });

        offlineQueueService.on('itemAdded', () => {
          if (isMounted) refreshItems();
        });

        offlineQueueService.on('itemCompleted', () => {
          if (isMounted) refreshItems();
        });

        offlineQueueService.on('itemFailed', () => {
          if (isMounted) refreshItems();
        });
      } catch (error) {
        console.error('Failed to initialize offline queue:', error);
      }
    };

    init();

    return () => {
      isMounted = false;
      offlineQueueService.cleanup();
    };
  }, []);

  // Refresh items
  const refreshItems = useCallback(async (): Promise<void> => {
    const allItems = await offlineQueueService.getItems();
    setItems(allItems);
    const count = await offlineQueueService.getPendingCount();
    setPendingCount(count);
  }, []);

  // Enqueue item
  const enqueue = useCallback(
    async (
      type: QueueItemType,
      data: any,
      priority?: QueueItemPriority,
      maxRetries?: number
    ): Promise<QueueItem> => {
      const item = await offlineQueueService.enqueue(type, data, priority, maxRetries);
      await refreshItems();
      return item;
    },
    [refreshItems]
  );

  // Remove item
  const removeItem = useCallback(
    async (itemId: string): Promise<void> => {
      await offlineQueueService.removeItem(itemId);
      await refreshItems();
    },
    [refreshItems]
  );

  // Retry item
  const retryItem = useCallback(
    async (itemId: string): Promise<void> => {
      await offlineQueueService.retryItem(itemId);
      await refreshItems();
    },
    [refreshItems]
  );

  // Process queue
  const processQueue = useCallback(async (): Promise<void> => {
    await offlineQueueService.processQueue();
  }, []);

  // Clear completed items
  const clearCompleted = useCallback(async (): Promise<number> => {
    const count = await offlineQueueService.clearCompleted();
    await refreshItems();
    return count;
  }, [refreshItems]);

  // Clear all items
  const clearAll = useCallback(async (): Promise<void> => {
    await offlineQueueService.clearAll();
    await refreshItems();
  }, [refreshItems]);

  // Update config
  const updateConfig = useCallback(
    async (newConfig: Partial<SyncConfig>): Promise<void> => {
      await offlineQueueService.updateConfig(newConfig);
      setConfig(offlineQueueService.getConfig());
    },
    []
  );

  // Register processor
  const registerProcessor = useCallback(
    (type: QueueItemType, processor: QueueProcessor): void => {
      offlineQueueService.registerProcessor(type, processor);
    },
    []
  );

  return {
    isInitialized,
    pendingCount,
    items,
    isProcessing,
    config,
    enqueue,
    removeItem,
    retryItem,
    processQueue,
    clearCompleted,
    clearAll,
    refreshItems,
    updateConfig,
    registerProcessor,
  };
}
