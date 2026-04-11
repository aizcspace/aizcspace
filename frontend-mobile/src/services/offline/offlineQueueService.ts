/**
 * Offline Queue Service
 * Manages offline operations queue with automatic sync when online
 */

import * as SQLite from 'expo-sqlite';
import { storage } from '@utils/storage';
import networkService, { NetworkQuality } from './networkService';
import { EventEmitter } from 'events';

// Queue item status
export enum QueueItemStatus {
  PENDING = 'pending',
  PROCESSING = 'processing',
  COMPLETED = 'completed',
  FAILED = 'failed',
  RETRYING = 'retrying',
}

// Queue item priority
export enum QueueItemPriority {
  CRITICAL = 0,  // Process first
  HIGH = 1,
  NORMAL = 2,
  LOW = 3,       // Process last
}

// Queue item types
export enum QueueItemType {
  TRANSACTION = 'transaction',
  MESSAGE = 'message',
  SYNC = 'sync',
  UPLOAD = 'upload',
  DELETE = 'delete',
  UPDATE = 'update',
  CUSTOM = 'custom',
}

// Queue item data
export interface QueueItem {
  id: string;
  type: QueueItemType;
  status: QueueItemStatus;
  priority: QueueItemPriority;
  data: any;
  retryCount: number;
  maxRetries: number;
  createdAt: string;
  updatedAt: string;
  error?: string;
  result?: any;
}

// Queue processor function type
export type QueueProcessor = (item: QueueItem) => Promise<any>;

// Sync configuration
export interface SyncConfig {
  autoSync: boolean;
  syncOnWifiOnly: boolean;
  maxRetries: number;
  retryDelayMs: number;
  batchSize: number;
}

// Default sync configuration
const DEFAULT_SYNC_CONFIG: SyncConfig = {
  autoSync: true,
  syncOnWifiOnly: false,
  maxRetries: 3,
  retryDelayMs: 5000,
  batchSize: 10,
};

/**
 * Offline Queue Service
 * Manages operations that need to be performed when offline
 */
class OfflineQueueService extends EventEmitter {
  private db: SQLite.SQLiteDatabase | null = null;
  private processors: Map<QueueItemType, QueueProcessor> = new Map();
  private config: SyncConfig = DEFAULT_SYNC_CONFIG;
  private isProcessing: boolean = false;
  private unsubscribeNetwork: (() => void) | null = null;

  /**
   * Initialize the offline queue service
   */
  async initialize(config?: Partial<SyncConfig>): Promise<void> {
    try {
      // Merge config
      this.config = { ...DEFAULT_SYNC_CONFIG, ...config };

      // Initialize SQLite database
      this.db = await SQLite.openDatabaseAsync('offline_queue.db');
      await this.createTables();

      // Load saved config
      await this.loadConfig();

      // Listen for network changes
      this.unsubscribeNetwork = networkService.onOnline(() => {
        if (this.config.autoSync) {
          this.processQueue();
        }
      });

      // Try to process queue if online
      if (networkService.isOnline()) {
        this.processQueue();
      }

      console.log('Offline queue service initialized');
    } catch (error) {
      console.error('Failed to initialize offline queue service:', error);
      throw error;
    }
  }

  /**
   * Create database tables
   */
  private async createTables(): Promise<void> {
    if (!this.db) return;

    await this.db.execAsync(`
      CREATE TABLE IF NOT EXISTS queue_items (
        id TEXT PRIMARY KEY,
        type TEXT NOT NULL,
        status TEXT NOT NULL,
        priority INTEGER NOT NULL,
        data TEXT NOT NULL,
        retry_count INTEGER DEFAULT 0,
        max_retries INTEGER DEFAULT 3,
        created_at TEXT NOT NULL,
        updated_at TEXT NOT NULL,
        error TEXT,
        result TEXT
      );

      CREATE INDEX IF NOT EXISTS idx_queue_status ON queue_items(status);
      CREATE INDEX IF NOT EXISTS idx_queue_priority ON queue_items(priority);
      CREATE INDEX IF NOT EXISTS idx_queue_type ON queue_items(type);
      CREATE INDEX IF NOT EXISTS idx_queue_created ON queue_items(created_at);
    `);
  }

  /**
   * Load saved configuration
   */
  private async loadConfig(): Promise<void> {
    try {
      const savedConfig = await storage.getItem<SyncConfig>('offline_queue_config');
      if (savedConfig) {
        this.config = { ...this.config, ...savedConfig };
      }
    } catch (error) {
      console.error('Failed to load queue config:', error);
    }
  }

  /**
   * Save configuration
   */
  async saveConfig(): Promise<void> {
    try {
      await storage.setItem('offline_queue_config', this.config);
    } catch (error) {
      console.error('Failed to save queue config:', error);
    }
  }

  /**
   * Register a processor for a queue item type
   */
  registerProcessor(type: QueueItemType, processor: QueueProcessor): void {
    this.processors.set(type, processor);
  }

  /**
   * Unregister a processor
   */
  unregisterProcessor(type: QueueItemType): void {
    this.processors.delete(type);
  }

  /**
   * Add an item to the queue
   */
  async enqueue(
    type: QueueItemType,
    data: any,
    priority: QueueItemPriority = QueueItemPriority.NORMAL,
    maxRetries?: number
  ): Promise<QueueItem> {
    if (!this.db) {
      throw new Error('Queue service not initialized');
    }

    const now = new Date().toISOString();
    const item: QueueItem = {
      id: `${type}_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`,
      type,
      status: QueueItemStatus.PENDING,
      priority,
      data,
      retryCount: 0,
      maxRetries: maxRetries ?? this.config.maxRetries,
      createdAt: now,
      updatedAt: now,
    };

    try {
      await this.db.runAsync(
        `INSERT INTO queue_items (id, type, status, priority, data, retry_count, max_retries, created_at, updated_at)
         VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
        [
          item.id,
          item.type,
          item.status,
          item.priority,
          JSON.stringify(data),
          item.retryCount,
          item.maxRetries,
          item.createdAt,
          item.updatedAt,
        ]
      );

      this.emit('itemAdded', item);

      // Try to process immediately if online
      if (networkService.isOnline() && this.config.autoSync) {
        this.processQueue();
      }

      return item;
    } catch (error) {
      console.error('Failed to enqueue item:', error);
      throw error;
    }
  }

  /**
   * Get queue items by status
   */
  async getItems(status?: QueueItemStatus): Promise<QueueItem[]> {
    if (!this.db) return [];

    try {
      let query = 'SELECT * FROM queue_items';
      let params: any[] = [];

      if (status) {
        query += ' WHERE status = ?';
        params.push(status);
      }

      query += ' ORDER BY priority ASC, created_at ASC';

      const rows = await this.db.getAllAsync<any>(query, params);
      return rows.map(this.rowToItem);
    } catch (error) {
      console.error('Failed to get queue items:', error);
      return [];
    }
  }

  /**
   * Get pending items count
   */
  async getPendingCount(): Promise<number> {
    if (!this.db) return 0;

    try {
      const result = await this.db.getFirstAsync<{ count: number }>(
        'SELECT COUNT(*) as count FROM queue_items WHERE status IN (?, ?)',
        [QueueItemStatus.PENDING, QueueItemStatus.RETRYING]
      );
      return result?.count ?? 0;
    } catch (error) {
      console.error('Failed to get pending count:', error);
      return 0;
    }
  }

  /**
   * Update queue item
   */
  private async updateItem(item: QueueItem): Promise<void> {
    if (!this.db) return;

    try {
      await this.db.runAsync(
        `UPDATE queue_items SET
          status = ?,
          retry_count = ?,
          updated_at = ?,
          error = ?,
          result = ?
         WHERE id = ?`,
        [
          item.status,
          item.retryCount,
          new Date().toISOString(),
          item.error ?? null,
          item.result ? JSON.stringify(item.result) : null,
          item.id,
        ]
      );
    } catch (error) {
      console.error('Failed to update queue item:', error);
    }
  }

  /**
   * Remove item from queue
   */
  async removeItem(itemId: string): Promise<void> {
    if (!this.db) return;

    try {
      await this.db.runAsync('DELETE FROM queue_items WHERE id = ?', [itemId]);
      this.emit('itemRemoved', itemId);
    } catch (error) {
      console.error('Failed to remove queue item:', error);
      throw error;
    }
  }

  /**
   * Clear completed items
   */
  async clearCompleted(): Promise<number> {
    if (!this.db) return 0;

    try {
      const result = await this.db.runAsync(
        'DELETE FROM queue_items WHERE status = ?',
        [QueueItemStatus.COMPLETED]
      );
      return result.changes ?? 0;
    } catch (error) {
      console.error('Failed to clear completed items:', error);
      return 0;
    }
  }

  /**
   * Clear all items
   */
  async clearAll(): Promise<void> {
    if (!this.db) return;

    try {
      await this.db.runAsync('DELETE FROM queue_items');
      this.emit('queueCleared');
    } catch (error) {
      console.error('Failed to clear queue:', error);
      throw error;
    }
  }

  /**
   * Process the queue
   */
  async processQueue(): Promise<void> {
    if (this.isProcessing) return;
    if (!networkService.isOnline()) {
      console.log('Cannot process queue: offline');
      return;
    }

    // Check if should sync on WiFi only
    if (this.config.syncOnWifiOnly && networkService.getQuality() !== NetworkQuality.EXCELLENT) {
      console.log('Skipping queue processing: WiFi only mode');
      return;
    }

    this.isProcessing = true;
    this.emit('processingStarted');

    try {
      const pendingItems = await this.getPendingItemsForProcessing();

      for (const item of pendingItems) {
        await this.processItem(item);
      }
    } catch (error) {
      console.error('Error processing queue:', error);
    } finally {
      this.isProcessing = false;
      this.emit('processingCompleted');
    }
  }

  /**
   * Get pending items for processing
   */
  private async getPendingItemsForProcessing(): Promise<QueueItem[]> {
    if (!this.db) return [];

    try {
      const rows = await this.db.getAllAsync<any>(
        `SELECT * FROM queue_items
         WHERE status IN (?, ?)
         ORDER BY priority ASC, created_at ASC
         LIMIT ?`,
        [QueueItemStatus.PENDING, QueueItemStatus.RETRYING, this.config.batchSize]
      );
      return rows.map(this.rowToItem);
    } catch (error) {
      console.error('Failed to get pending items:', error);
      return [];
    }
  }

  /**
   * Process a single queue item
   */
  private async processItem(item: QueueItem): Promise<void> {
    const processor = this.processors.get(item.type);
    if (!processor) {
      console.warn(`No processor registered for type: ${item.type}`);
      item.status = QueueItemStatus.FAILED;
      item.error = 'No processor registered';
      await this.updateItem(item);
      return;
    }

    item.status = QueueItemStatus.PROCESSING;
    await this.updateItem(item);
    this.emit('itemProcessing', item);

    try {
      const result = await processor(item);
      item.status = QueueItemStatus.COMPLETED;
      item.result = result;
      item.error = undefined;
      this.emit('itemCompleted', item);
    } catch (error) {
      console.error(`Failed to process queue item ${item.id}:`, error);
      item.retryCount++;
      item.error = error instanceof Error ? error.message : 'Unknown error';

      if (item.retryCount >= item.maxRetries) {
        item.status = QueueItemStatus.FAILED;
        this.emit('itemFailed', item);
      } else {
        item.status = QueueItemStatus.RETRYING;
        // Schedule retry
        setTimeout(() => this.processQueue(), this.config.retryDelayMs);
      }
    }

    await this.updateItem(item);
  }

  /**
   * Retry a failed item
   */
  async retryItem(itemId: string): Promise<void> {
    if (!this.db) return;

    try {
      await this.db.runAsync(
        'UPDATE queue_items SET status = ?, retry_count = 0, error = NULL WHERE id = ?',
        [QueueItemStatus.PENDING, itemId]
      );

      if (networkService.isOnline()) {
        this.processQueue();
      }
    } catch (error) {
      console.error('Failed to retry item:', error);
      throw error;
    }
  }

  /**
   * Convert database row to QueueItem
   */
  private rowToItem(row: any): QueueItem {
    return {
      id: row.id,
      type: row.type as QueueItemType,
      status: row.status as QueueItemStatus,
      priority: row.priority as QueueItemPriority,
      data: JSON.parse(row.data),
      retryCount: row.retry_count,
      maxRetries: row.max_retries,
      createdAt: row.created_at,
      updatedAt: row.updated_at,
      error: row.error ?? undefined,
      result: row.result ? JSON.parse(row.result) : undefined,
    };
  }

  /**
   * Update sync configuration
   */
  async updateConfig(config: Partial<SyncConfig>): Promise<void> {
    this.config = { ...this.config, ...config };
    await this.saveConfig();
    this.emit('configUpdated', this.config);
  }

  /**
   * Get current configuration
   */
  getConfig(): SyncConfig {
    return { ...this.config };
  }

  /**
   * Cleanup resources
   */
  async cleanup(): Promise<void> {
    if (this.unsubscribeNetwork) {
      this.unsubscribeNetwork();
      this.unsubscribeNetwork = null;
    }

    if (this.db) {
      await this.db.closeAsync();
      this.db = null;
    }

    this.removeAllListeners();
  }
}

export default new OfflineQueueService();
