/**
 * 视频工作台 - 工具函数
 */

import type { VideoFormat, VideoResolution, VideoFile } from '../types';

// 格式化文件大小
export function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

// 格式化时长
export function formatDuration(seconds: number): string {
  const hours = Math.floor(seconds / 3600);
  const mins = Math.floor((seconds % 3600) / 60);
  const secs = Math.floor(seconds % 60);
  const ms = Math.floor((seconds % 1) * 100);

  if (hours > 0) {
    return `${hours}:${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
  }
  return `${mins}:${secs.toString().padStart(2, '0')}.${ms.toString().padStart(2, '0')}`;
}

// 格式化时间戳
export function formatTimestamp(timestamp: string | Date): string {
  const date = typeof timestamp === 'string' ? new Date(timestamp) : timestamp;
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  });
}

// 格式化日期 (简化版)
export function formatDate(timestamp: string | Date): string {
  const date = typeof timestamp === 'string' ? new Date(timestamp) : timestamp;
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  });
}

// 获取视频格式显示名称
export function getVideoFormatLabel(format: VideoFormat): string {
  const labels: Record<VideoFormat, string> = {
    mp4: 'MP4',
    mov: 'MOV',
    avi: 'AVI',
    mkv: 'MKV',
    webm: 'WebM',
    flv: 'FLV',
    wmv: 'WMV',
  };
  return labels[format] || format.toUpperCase();
}

// 获取分辨率显示名称
export function getResolutionLabel(resolution: VideoResolution): string {
  return resolution.label || `${resolution.width}x${resolution.height}`;
}

// 验证视频文件
export function validateVideoFile(
  file: File,
  options: {
    maxSize?: number;
    allowedFormats?: VideoFormat[];
  } = {}
): { valid: boolean; error?: string } {
  const { maxSize = 10 * 1024 * 1024 * 1024, allowedFormats = ['mp4', 'mov', 'avi', 'mkv', 'webm'] } = options;

  // 检查文件大小
  if (file.size > maxSize) {
    return {
      valid: false,
      error: `文件大小超过限制。最大支持 ${formatFileSize(maxSize)}`,
    };
  }

  // 检查文件类型
  const extension = file.name.split('.').pop()?.toLowerCase() as VideoFormat;
  if (!allowedFormats.includes(extension)) {
    return {
      valid: false,
      error: `不支持的文件格式。支持的格式: ${allowedFormats.join(', ')}`,
    };
  }

  return { valid: true };
}

// 生成视频缩略图
export async function generateVideoThumbnail(
  videoUrl: string,
  time: number = 0
): Promise<string> {
  return new Promise((resolve, reject) => {
    const video = document.createElement('video');
    const canvas = document.createElement('canvas');
    const ctx = canvas.getContext('2d');

    if (!ctx) {
      reject(new Error('Failed to get canvas context'));
      return;
    }

    video.crossOrigin = 'anonymous';
    video.src = videoUrl;
    video.currentTime = time;

    video.addEventListener('loadeddata', () => {
      canvas.width = video.videoWidth;
      canvas.height = video.videoHeight;
      ctx.drawImage(video, 0, 0, canvas.width, canvas.height);
      resolve(canvas.toDataURL('image/jpeg'));
    });

    video.addEventListener('error', () => {
      reject(new Error('Failed to load video'));
    });
  });
}

// 计算视频比特率
export function calculateBitrate(fileSize: number, duration: number): number {
  // 比特率 = 文件大小(位) / 时长(秒)
  return Math.round((fileSize * 8) / duration / 1000); // kbps
}

// 估算视频文件大小
export function estimateFileSize(
  duration: number,
  bitrate: number,
  audioBitrate: number = 128
): number {
  // 文件大小 = (视频比特率 + 音频比特率) * 时长 / 8
  return Math.round(((bitrate + audioBitrate) * duration) / 8);
}

// 生成唯一ID
export function generateId(): string {
  return Math.random().toString(36).substring(2, 15) + Math.random().toString(36).substring(2, 15);
}

// 防抖函数
export function debounce<T extends (...args: any[]) => void>(
  func: T,
  wait: number
): (...args: Parameters<T>) => void {
  let timeout: NodeJS.Timeout;
  return (...args: Parameters<T>) => {
    clearTimeout(timeout);
    timeout = setTimeout(() => func(...args), wait);
  };
}

// 节流函数
export function throttle<T extends (...args: any[]) => void>(
  func: T,
  limit: number
): (...args: Parameters<T>) => void {
  let inThrottle: boolean;
  return (...args: Parameters<T>) => {
    if (!inThrottle) {
      func(...args);
      inThrottle = true;
      setTimeout(() => (inThrottle = false), limit);
    }
  };
}

// 下载文件
export function downloadFile(url: string, filename: string): void {
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
}

// 复制到剪贴板
export async function copyToClipboard(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch (error) {
    console.error('Failed to copy:', error);
    return false;
  }
}

// 解析视频URL参数
export function parseVideoUrl(url: string): {
  platform: string;
  videoId: string;
} | null {
  // YouTube
  const youtubeMatch = url.match(/(?:youtube\.com\/watch\?v=|youtu\.be\/)([a-zA-Z0-9_-]+)/);
  if (youtubeMatch) {
    return { platform: 'youtube', videoId: youtubeMatch[1] };
  }

  // Vimeo
  const vimeoMatch = url.match(/vimeo\.com\/(\d+)/);
  if (vimeoMatch) {
    return { platform: 'vimeo', videoId: vimeoMatch[1] };
  }

  return null;
}

// 颜色转换
export function hexToRgba(hex: string, alpha: number = 1): string {
  const r = parseInt(hex.slice(1, 3), 16);
  const g = parseInt(hex.slice(3, 5), 16);
  const b = parseInt(hex.slice(5, 7), 16);
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

// 计算对比度
export function getContrastColor(hexColor: string): string {
  const r = parseInt(hexColor.slice(1, 3), 16);
  const g = parseInt(hexColor.slice(3, 5), 16);
  const b = parseInt(hexColor.slice(5, 7), 16);
  const brightness = (r * 299 + g * 587 + b * 114) / 1000;
  return brightness > 128 ? '#000000' : '#ffffff';
}

// 视频文件排序
export function sortVideoFiles(
  files: VideoFile[],
  sortBy: 'name' | 'date' | 'size' | 'duration',
  order: 'asc' | 'desc' = 'desc'
): VideoFile[] {
  return [...files].sort((a, b) => {
    let comparison = 0;

    switch (sortBy) {
      case 'name':
        comparison = a.name.localeCompare(b.name);
        break;
      case 'date':
        comparison = new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime();
        break;
      case 'size':
        comparison = a.size - b.size;
        break;
      case 'duration':
        comparison = a.duration - b.duration;
        break;
    }

    return order === 'asc' ? comparison : -comparison;
  });
}

// 过滤视频文件
export function filterVideoFiles(
  files: VideoFile[],
  filters: {
    search?: string;
    format?: VideoFormat;
    minDuration?: number;
    maxDuration?: number;
  }
): VideoFile[] {
  return files.filter((file) => {
    if (filters.search && !file.name.toLowerCase().includes(filters.search.toLowerCase())) {
      return false;
    }
    if (filters.format && file.format !== filters.format) {
      return false;
    }
    if (filters.minDuration !== undefined && file.duration < filters.minDuration) {
      return false;
    }
    if (filters.maxDuration !== undefined && file.duration > filters.maxDuration) {
      return false;
    }
    return true;
  });
}
