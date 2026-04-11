/**
 * 视频工作台 - 工具函数测试
 */

import { describe, it, expect } from 'vitest';
import {
  formatFileSize,
  formatDuration,
  formatTimestamp,
  getVideoFormatLabel,
  getResolutionLabel,
  validateVideoFile,
  calculateBitrate,
  estimateFileSize,
  generateId,
  sortVideoFiles,
  filterVideoFiles,
} from '../utils';
import type { VideoFile, VideoFormat, VideoResolution } from '../types';

describe('Video Utils', () => {
  describe('formatFileSize', () => {
    it('should format bytes correctly', () => {
      expect(formatFileSize(0)).toBe('0 B');
      expect(formatFileSize(1024)).toBe('1 KB');
      expect(formatFileSize(1024 * 1024)).toBe('1 MB');
      expect(formatFileSize(1024 * 1024 * 1024)).toBe('1 GB');
    });

    it('should handle decimal values', () => {
      expect(formatFileSize(1536)).toBe('1.5 KB');
      expect(formatFileSize(2048)).toBe('2 KB');
    });
  });

  describe('formatDuration', () => {
    it('should format seconds correctly', () => {
      expect(formatDuration(0)).toBe('0:00.00');
      expect(formatDuration(60)).toBe('1:00.00');
      expect(formatDuration(90)).toBe('1:30.00');
      expect(formatDuration(3661)).toBe('1:01:01');
    });

    it('should handle milliseconds', () => {
      expect(formatDuration(1.5)).toBe('0:01.50');
      expect(formatDuration(0.99)).toBe('0:00.99');
    });
  });

  describe('formatTimestamp', () => {
    it('should format ISO string', () => {
      const date = new Date('2024-01-15T10:30:00');
      const formatted = formatTimestamp(date.toISOString());
      expect(formatted).toContain('2024');
      expect(formatted).toContain('01');
      expect(formatted).toContain('15');
    });

    it('should format Date object', () => {
      const date = new Date('2024-01-15T10:30:00');
      const formatted = formatTimestamp(date);
      expect(formatted).toContain('2024');
    });
  });

  describe('getVideoFormatLabel', () => {
    it('should return correct labels', () => {
      expect(getVideoFormatLabel('mp4')).toBe('MP4');
      expect(getVideoFormatLabel('mov')).toBe('MOV');
      expect(getVideoFormatLabel('avi')).toBe('AVI');
    });

    it('should handle unknown formats', () => {
      expect(getVideoFormatLabel('unknown' as VideoFormat)).toBe('UNKNOWN');
    });
  });

  describe('getResolutionLabel', () => {
    it('should return label if available', () => {
      const resolution: VideoResolution = { width: 1920, height: 1080, label: '1080p' };
      expect(getResolutionLabel(resolution)).toBe('1080p');
    });

    it('should return dimensions if no label', () => {
      const resolution: VideoResolution = { width: 1920, height: 1080, label: '' };
      expect(getResolutionLabel(resolution)).toBe('1920x1080');
    });
  });

  describe('validateVideoFile', () => {
    it('should validate valid file', () => {
      const file = new File([''], 'test.mp4', { type: 'video/mp4' });
      const result = validateVideoFile(file);
      expect(result.valid).toBe(true);
    });

    it('should reject large files', () => {
      // Mock a large file by overriding the size property
      const file = new File(['x'], 'test.mp4');
      Object.defineProperty(file, 'size', { value: 11 * 1024 * 1024 * 1024 }); // 11GB
      const result = validateVideoFile(file, { maxSize: 10 * 1024 * 1024 * 1024 });
      expect(result.valid).toBe(false);
      expect(result.error).toContain('超过限制');
    });

    it('should reject unsupported formats', () => {
      const file = new File([''], 'test.xyz', { type: 'video/xyz' });
      const result = validateVideoFile(file);
      expect(result.valid).toBe(false);
      expect(result.error).toContain('不支持');
    });
  });

  describe('calculateBitrate', () => {
    it('should calculate bitrate correctly', () => {
      // 10MB file, 10 seconds duration
      const bitrate = calculateBitrate(10 * 1024 * 1024, 10);
      expect(bitrate).toBe(8389); // Approximately 8.4 Mbps
    });

    it('should handle zero duration', () => {
      const bitrate = calculateBitrate(10 * 1024 * 1024, 0);
      expect(bitrate).toBe(Infinity);
    });
  });

  describe('estimateFileSize', () => {
    it('should estimate file size correctly', () => {
      // 60 seconds, 5000 kbps video + 128 kbps audio
      const size = estimateFileSize(60, 5000, 128);
      expect(size).toBe(38460); // Approximately 37.6 MB
    });
  });

  describe('generateId', () => {
    it('should generate unique IDs', () => {
      const id1 = generateId();
      const id2 = generateId();
      expect(id1).not.toBe(id2);
      expect(id1.length).toBeGreaterThan(10);
    });
  });

  describe('sortVideoFiles', () => {
    const mockFiles: VideoFile[] = [
      {
        id: '1',
        name: 'Video B',
        url: '',
        duration: 120,
        size: 100,
        format: 'mp4',
        resolution: { width: 1920, height: 1080, label: '1080p' },
        fps: 30,
        bitrate: 5000,
        createdAt: '2024-01-02',
        status: 'ready',
      },
      {
        id: '2',
        name: 'Video A',
        url: '',
        duration: 60,
        size: 200,
        format: 'mp4',
        resolution: { width: 1920, height: 1080, label: '1080p' },
        fps: 30,
        bitrate: 5000,
        createdAt: '2024-01-01',
        status: 'ready',
      },
    ];

    it('should sort by name', () => {
      const sorted = sortVideoFiles(mockFiles, 'name', 'asc');
      expect(sorted[0].name).toBe('Video A');
      expect(sorted[1].name).toBe('Video B');
    });

    it('should sort by date', () => {
      const sorted = sortVideoFiles(mockFiles, 'date', 'asc');
      expect(sorted[0].id).toBe('2');
      expect(sorted[1].id).toBe('1');
    });

    it('should sort by size', () => {
      const sorted = sortVideoFiles(mockFiles, 'size', 'asc');
      expect(sorted[0].size).toBe(100);
      expect(sorted[1].size).toBe(200);
    });

    it('should sort by duration', () => {
      const sorted = sortVideoFiles(mockFiles, 'duration', 'asc');
      expect(sorted[0].duration).toBe(60);
      expect(sorted[1].duration).toBe(120);
    });
  });

  describe('filterVideoFiles', () => {
    const mockFiles: VideoFile[] = [
      {
        id: '1',
        name: 'Test Video',
        url: '',
        duration: 120,
        size: 100,
        format: 'mp4',
        resolution: { width: 1920, height: 1080, label: '1080p' },
        fps: 30,
        bitrate: 5000,
        createdAt: '2024-01-01',
        status: 'ready',
      },
      {
        id: '2',
        name: 'Another Video',
        url: '',
        duration: 60,
        size: 200,
        format: 'mov',
        resolution: { width: 1920, height: 1080, label: '1080p' },
        fps: 30,
        bitrate: 5000,
        createdAt: '2024-01-02',
        status: 'ready',
      },
    ];

    it('should filter by search term', () => {
      const filtered = filterVideoFiles(mockFiles, { search: 'test' });
      expect(filtered.length).toBe(1);
      expect(filtered[0].name).toBe('Test Video');
    });

    it('should filter by format', () => {
      const filtered = filterVideoFiles(mockFiles, { format: 'mp4' });
      expect(filtered.length).toBe(1);
      expect(filtered[0].format).toBe('mp4');
    });

    it('should filter by duration range', () => {
      const filtered = filterVideoFiles(mockFiles, { minDuration: 90 });
      expect(filtered.length).toBe(1);
      expect(filtered[0].duration).toBe(120);
    });
  });
});
