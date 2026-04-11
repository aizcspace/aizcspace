/**
 * Cache Service
 * Manages data caching with TTL and LRU eviction
 */

import * as SQLite from 'expo-sqlite';
import { storage } from '@utils/storage';

// Cache entry
export interface CacheEntry<T = any> {
  key: string;
  data: T;
  createdAt: number;
  expiresAt: number;
  accessCount: number;
  lastAccessedAt: number;
  size: number;
}

// Cache configuration
export interface CacheConfig {
  maxSize: number;           // Maximum cache size in bytes
  defaultTTL: number;        // Default time-to-live in milliseconds
  maxEntries: number;        // Maximum number of entries
  cleanupInterval: number;   // Cleanup interval in milliseconds
}

// Default cache configuration
const DEFAULT_CACHE_CONFIG: CacheConfig = {
  maxSize: 50 * 1024 * 1024,  // 50 MB
  defaultTTL: 24 * 60 * 60 * 1000,  // 24 hours
  maxEntries: 1000,
  cleanupInterval: 5 * 60 * 1000,  // 5 minutes
};

// Cache statistics
export interface CacheStats {
  totalEntries: number;
  totalSize: number;
  hitCount: number;
  missCount: number;
  evictionCount: number;
}

/**
 * Cache Service
 * Provides persistent caching with automatic cleanup
 */
class CacheService {
  private db: SQLite.SQLiteDatabase | null = null;
  private config: CacheConfig = DEFAULT_CACHE_CONFIG;
  private stats: CacheStats = {
    totalEntries: 0,
    totalSize: 0,
    hitCount: 0,
    missCount: 0,
    evictionCount: 0,
  };
  private cleanupTimer: NodeJS.Timeout | null = null;
  private memoryCache: Map<string, CacheEntry> = new Map();
  private maxMemoryCacheSize = 50; // Max entries in memory

  /**
   * Initialize cache service
   */
  async initialize(config?: Partial<CacheConfig>): Promise<void> {
    try {
      this.config = { ...DEFAULT_CACHE_CONFIG, ...config };

      // Initialize SQLite database
      this.db = await SQLite.openDatabaseAsync('cache.db');
      await this.createTables();

      // Load stats
      await this.loadStats();

      // Start cleanup timer
      this.startCleanupTimer();

      console.log('Cache service initialized');
    } catch (error) {
      console.error('Failed to initialize cache service:', error);
      throw error;
    }
  }

  /**
   * Create database tables
   */
  private async createTables(): Promise<void> {
    if (!this.db) return;

    await this.db.execAsync(`
      CREATE TABLE IF NOT EXISTS cache_entries (
        key TEXT PRIMARY KEY,
        data TEXT NOT NULL,
        created_at INTEGER NOT NULL,
        expires_at INTEGER NOT NULL,
        access_count INTEGER DEFAULT 0,
        last_accessed_at INTEGER NOT NULL,
        size INTEGER NOT NULL
      );

      CREATE INDEX IF NOT EXISTS idx_cache_expires ON cache_entries(expires_at);
      CREATE INDEX IF NOT EXISTS idx_cache_accessed ON cache_entries(last_accessed_at);
    `);
  }

  /**
   * Load cache statistics
   */
  private async loadStats(): Promise<void> {
    if (!this.db) return;

    try {
      const count = await this.db.getFirstAsync<{ count: number }>(
        'SELECT COUNT(*) as count FROM cache_entries'
      );
      const size = await this.db.getFirstAsync<{ size: number }>(
        'SELECT COALESCE(SUM(size), 0) as size FROM cache_entries'
      );

      this.stats.totalEntries = count?.count ?? 0;
      this.stats.totalSize = size?.size ?? 0;
    } catch (error) {
      console.error('Failed to load cache stats:', error);
    }
  }

  /**
   * Save cache statistics
   */
  private async saveStats(): Promise<void> {
    try {
      await storage.setItem('cache_stats', this.stats);
    } catch (error) {
      console.error('Failed to save cache stats:', error);
    }
  }

  /**
   * Get item from cache
   */
  async get<T>(key: string): Promise<T | null> {
    // Check memory cache first
    const memoryEntry = this.memoryCache.get(key);
    if (memoryEntry && memoryEntry.expiresAt > Date.now()) {
      this.stats.hitCount++;
      memoryEntry.accessCount++;
      memoryEntry.lastAccessedAt = Date.now();
      return memoryEntry.data as T;
    }

    if (!this.db) {
      this.stats.missCount++;
      return null;
    }

    try {
      const row = await this.db.getFirstAsync<{
        data: string;
        expires_at: number;
        access_count: number;
      }>('SELECT data, expires_at, access_count FROM cache_entries WHERE key = ?', [key]);

      if (!row) {
        this.stats.missCount++;
        return null;
      }

      // Check if expired
      if (row.expires_at <= Date.now()) {
        await this.delete(key);
        this.stats.missCount++;
        return null;
      }

      // Update access stats
      await this.db.runAsync(
        'UPDATE cache_entries SET access_count = access_count + 1, last_accessed_at = ? WHERE key = ?',
        [Date.now(), key]
      );

      this.stats.hitCount++;
      const data = JSON.parse(row.data) as T;

      // Add to memory cache
      this.addToMemoryCache(key, {
        key,
        data,
        createdAt: 0,
        expiresAt: row.expires_at,
        accessCount: row.access_count + 1,
        lastAccessedAt: Date.now(),
        size: row.data.length,
      });

      return data;
    } catch (error) {
      console.error('Failed to get from cache:', error);
      this.stats.missCount++;
      return null;
    }
  }

  /**
   * Set item in cache
   */
  async set<T>(key: string, data: T, ttl?: number): Promise<void> {
    if (!this.db) return;

    try {
      const serialized = JSON.stringify(data);
      const size = serialized.length;
      const now = Date.now();
      const expiresAt = now + (ttl ?? this.config.defaultTTL);

      // Check if we need to evict entries
      await this.ensureSpace(size);

      await this.db.runAsync(
        `INSERT OR REPLACE INTO cache_entries
         (key, data, created_at, expires_at, access_count, last_accessed_at, size)
         VALUES (?, ?, ?, ?, 0, ?, ?)`,
        [key, serialized, now, expiresAt, now, size]
      );

      // Update stats
      this.stats.totalEntries++;
      this.stats.totalSize += size;

      // Add to memory cache
      this.addToMemoryCache(key, {
        key,
        data,
        createdAt: now,
        expiresAt,
        accessCount: 0,
        lastAccessedAt: now,
        size,
      });
    } catch (error) {
      console.error('Failed to set cache:', error);
      throw error;
    }
  }

  /**
   * Delete item from cache
   */
  async delete(key: string): Promise<void> {
    if (!this.db) return;

    try {
      const entry = await this.db.getFirstAsync<{ size: number }>(
        'SELECT size FROM cache_entries WHERE key = ?',
        [key]
      );

      if (entry) {
        await this.db.runAsync('DELETE FROM cache_entries WHERE key = ?', [key]);
        this.stats.totalEntries--;
        this.stats.totalSize -= entry.size;
      }

      // Remove from memory cache
      this.memoryCache.delete(key);
    } catch (error) {
      console.error('Failed to delete from cache:', error);
      throw error;
    }
  }

  /**
   * Check if key exists in cache
   */
  async has(key: string): Promise<boolean> {
    if (this.memoryCache.has(key)) {
      const entry = this.memoryCache.get(key);
      if (entry && entry.expiresAt > Date.now()) {
        return true;
      }
    }

    if (!this.db) return false;

    try {
      const row = await this.db.getFirstAsync<{ expires_at: number }>(
        'SELECT expires_at FROM cache_entries WHERE key = ?',
        [key]
      );

      if (!row) return false;
      if (row.expires_at <= Date.now()) {
        await this.delete(key);
        return false;
      }

      return true;
    } catch (error) {
      console.error('Failed to check cache:', error);
      return false;
    }
  }

  /**
   * Get cache entry with metadata
   */
  async getEntry<T>(key: string): Promise<CacheEntry<T> | null> {
    if (!this.db) return null;

    try {
      const row = await this.db.getFirstAsync<{
        data: string;
        created_at: number;
        expires_at: number;
        access_count: number;
        last_accessed_at: number;
        size: number;
      }>('SELECT * FROM cache_entries WHERE key = ?', [key]);

      if (!row || row.expires_at <= Date.now()) {
        if (row) await this.delete(key);
        return null;
      }

      return {
        key,
        data: JSON.parse(row.data) as T,
        createdAt: row.created_at,
        expiresAt: row.expires_at,
        accessCount: row.access_count,
        lastAccessedAt: row.last_accessed_at,
        size: row.size,
      };
    } catch (error) {
      console.error('Failed to get cache entry:', error);
      return null;
    }
  }

  /**
   * Clear all cache entries
   */
  async clear(): Promise<void> {
    if (!this.db) return;

    try {
      await this.db.runAsync('DELETE FROM cache_entries');
      this.memoryCache.clear();
      this.stats.totalEntries = 0;
      this.stats.totalSize = 0;
      await this.saveStats();
    } catch (error) {
      console.error('Failed to clear cache:', error);
      throw error;
    }
  }

  /**
   * Clear expired entries
   */
  async clearExpired(): Promise<number> {
    if (!this.db) return 0;

    try {
      const result = await this.db.runAsync(
        'DELETE FROM cache_entries WHERE expires_at <= ?',
        [Date.now()]
      );

      const deleted = result.changes ?? 0;
      if (deleted > 0) {
        await this.loadStats();
      }

      // Clear expired from memory cache
      const now = Date.now();
      for (const [key, entry] of this.memoryCache.entries()) {
        if (entry.expiresAt <= now) {
          this.memoryCache.delete(key);
        }
      }

      return deleted;
    } catch (error) {
      console.error('Failed to clear expired cache:', error);
      return 0;
    }
  }

  /**
   * Ensure there's enough space for new entry
   */
  private async ensureSpace(requiredSize: number): Promise<void> {
    if (!this.db) return;

    // Check if we need to evict
    while (
      this.stats.totalEntries >= this.config.maxEntries ||
      this.stats.totalSize + requiredSize > this.config.maxSize
    ) {
      // Find least recently used entry
      const lruEntry = await this.db.getFirstAsync<{ key: string; size: number }>(
        'SELECT key, size FROM cache_entries ORDER BY last_accessed_at ASC, access_count ASC LIMIT 1'
      );

      if (!lruEntry) break;

      await this.delete(lruEntry.key);
      this.stats.evictionCount++;
    }
  }

  /**
   * Add entry to memory cache
   */
  private addToMemoryCache(key: string, entry: CacheEntry): void {
    // If cache is full, remove least recently used
    if (this.memoryCache.size >= this.maxMemoryCacheSize) {
      let lruKey: string | null = null;
      let lruTime = Infinity;

      for (const [k, v] of this.memoryCache.entries()) {
        if (v.lastAccessedAt < lruTime) {
          lruTime = v.lastAccessedAt;
          lruKey = k;
        }
      }

      if (lruKey) {
        this.memoryCache.delete(lruKey);
      }
    }

    this.memoryCache.set(key, entry);
  }

  /**
   * Start cleanup timer
   */
  private startCleanupTimer(): void {
    this.cleanupTimer = setInterval(() => {
      this.clearExpired();
    }, this.config.cleanupInterval);
  }

  /**
   * Get cache statistics
   */
  getStats(): CacheStats {
    return { ...this.stats };
  }

  /**
   * Get cache configuration
   */
  getConfig(): CacheConfig {
    return { ...this.config };
  }

  /**
   * Update cache configuration
   */
  updateConfig(config: Partial<CacheConfig>): void {
    this.config = { ...this.config, ...config };
  }

  /**
   * Get all cache keys
   */
  async getAllKeys(): Promise<string[]> {
    if (!this.db) return [];

    try {
      const rows = await this.db.getAllAsync<{ key: string }>(
        'SELECT key FROM cache_entries WHERE expires_at > ?',
        [Date.now()]
      );
      return rows.map((r) => r.key);
    } catch (error) {
      console.error('Failed to get cache keys:', error);
      return [];
    }
  }

  /**
   * Get cache size
   */
  async getSize(): Promise<number> {
    return this.stats.totalSize;
  }

  /**
   * Cleanup resources
   */
  async cleanup(): Promise<void> {
    if (this.cleanupTimer) {
      clearInterval(this.cleanupTimer);
      this.cleanupTimer = null;
    }

    await this.saveStats();

    if (this.db) {
      await this.db.closeAsync();
      this.db = null;
    }

    this.memoryCache.clear();
  }
}

export default new CacheService();
