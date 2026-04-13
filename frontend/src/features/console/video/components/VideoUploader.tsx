/**
 * 视频上传组件 - 支持大文件分片上传
 */

import { useState, useCallback, useRef } from 'react';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Progress } from '@/components/ui/progress';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  UploadCloud,
  X,
  Pause,
  Play,
  FileVideo,
  CheckCircle,
  AlertCircle,
  Loader2,
  Image as ImageIcon,
} from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';
import { cn } from '@/lib/utils';
import { videoUploadApi } from '../services/videoApi';
import type { VideoFormat, UploadTask, VideoFile } from '../types';

// 支持的视频格式
const SUPPORTED_FORMATS: { type: VideoFormat; mime: string }[] = [
  { type: 'mp4', mime: 'video/mp4' },
  { type: 'mov', mime: 'video/quicktime' },
  { type: 'avi', mime: 'video/x-msvideo' },
  { type: 'mkv', mime: 'video/x-matroska' },
  { type: 'webm', mime: 'video/webm' },
  { type: 'flv', mime: 'video/x-flv' },
  { type: 'wmv', mime: 'video/x-ms-wmv' },
];

// 最大文件大小 (10GB)
const MAX_FILE_SIZE = 10 * 1024 * 1024 * 1024;
// 分片大小 (5MB)
const CHUNK_SIZE = 5 * 1024 * 1024;

interface VideoUploaderProps {
  onUploadComplete?: (video: VideoFile) => void;
  onUploadError?: (error: string) => void;
  allowMultiple?: boolean;
  className?: string;
}

export function VideoUploader({
  onUploadComplete,
  onUploadError,
  allowMultiple = true,
  className,
}: VideoUploaderProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [isDragging, setIsDragging] = useState(false);
  const [uploadTasks, setUploadTasks] = useState<UploadTask[]>([]);
  const [showUploadDialog, setShowUploadDialog] = useState(false);

  // 验证文件
  const validateFile = (file: File): { valid: boolean; error?: string } => {
    // 检查文件类型
    const isValidType = SUPPORTED_FORMATS.some(
      (format) => file.type === format.mime || file.name.toLowerCase().endsWith(`.${format.type}`)
    );
    if (!isValidType) {
      return {
        valid: false,
        error: isZh
          ? `不支持的文件格式。支持的格式: ${SUPPORTED_FORMATS.map((f) => f.type).join(', ')}`
          : `Unsupported file format. Supported: ${SUPPORTED_FORMATS.map((f) => f.type).join(', ')}`,
      };
    }

    // 检查文件大小
    if (file.size > MAX_FILE_SIZE) {
      return {
        valid: false,
        error: isZh
          ? `文件大小超过限制。最大支持 ${formatFileSize(MAX_FILE_SIZE)}`
          : `File size exceeds limit. Maximum ${formatFileSize(MAX_FILE_SIZE)}`,
      };
    }

    return { valid: true };
  };

  // 格式化文件大小
  const formatFileSize = (bytes: number): string => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  // 开始上传
  const startUpload = async (file: File) => {
    const validation = validateFile(file);
    if (!validation.valid) {
      toast({
        title: isZh ? '上传失败' : 'Upload Failed',
        description: validation.error,
        variant: 'destructive',
      });
      return;
    }

    const totalChunks = Math.ceil(file.size / CHUNK_SIZE);
    const task: UploadTask = {
      id: Math.random().toString(36).substr(2, 9),
      file,
      progress: 0,
      status: 'pending',
      chunkSize: CHUNK_SIZE,
      totalChunks,
      uploadedChunks: [],
      retryCount: 0,
    };

    setUploadTasks((prev) => [...prev, task]);
    setShowUploadDialog(true);

    try {
      // 初始化上传
      const initResponse = await videoUploadApi.initUpload(file, {
        name: file.name,
        size: file.size,
        type: file.type,
      });

      task.videoId = initResponse.videoId;
      task.status = 'uploading';
      updateTask(task);

      // 上传分片
      for (let i = 0; i < totalChunks; i++) {
        if ((task as any).status === 'paused') {
          await waitForResume(task);
        }

        const start = i * CHUNK_SIZE;
        const end = Math.min(start + CHUNK_SIZE, file.size);
        const chunk = file.slice(start, end);

        try {
          await videoUploadApi.uploadChunk(
            initResponse.uploadId,
            i,
            chunk,
            (chunkProgress) => {
              const totalProgress =
                ((i + chunkProgress / 100) / totalChunks) * 100;
              task.progress = Math.round(totalProgress);
              updateTask(task);
            }
          );
          task.uploadedChunks.push(i);
          updateTask(task);
        } catch (error) {
          // 重试逻辑
          if (task.retryCount < 3) {
            task.retryCount++;
            i--; // 重试当前分片
            continue;
          }
          throw error;
        }
      }

      // 完成上传
      const videoFile = await videoUploadApi.completeUpload(initResponse.uploadId);
      task.status = 'completed';
      task.progress = 100;
      updateTask(task);

      toast({
        title: isZh ? '上传完成' : 'Upload Complete',
        description: `${file.name} ${isZh ? '上传成功' : 'uploaded successfully'}`,
      });

      onUploadComplete?.(videoFile);
    } catch (error) {
      task.status = 'error';
      task.error = error instanceof Error ? error.message : 'Upload failed';
      updateTask(task);

      toast({
        title: isZh ? '上传失败' : 'Upload Failed',
        description: task.error,
        variant: 'destructive',
      });

      onUploadError?.(task.error);
    }
  };

  // 等待恢复
  const waitForResume = async (task: UploadTask): Promise<void> => {
    return new Promise((resolve) => {
      const check = () => {
        if (task.status !== 'paused') {
          resolve();
        } else {
          setTimeout(check, 100);
        }
      };
      check();
    });
  };

  // 更新任务状态
  const updateTask = (updatedTask: UploadTask) => {
    setUploadTasks((prev) =>
      prev.map((t) => (t.id === updatedTask.id ? updatedTask : t))
    );
  };

  // 暂停/恢复上传
  const togglePause = (taskId: string) => {
    setUploadTasks((prev) =>
      prev.map((t) =>
        t.id === taskId
          ? { ...t, status: t.status === 'paused' ? 'uploading' : 'paused' }
          : t
      )
    );
  };

  // 取消上传
  const cancelUpload = async (taskId: string) => {
    const task = uploadTasks.find((t) => t.id === taskId);
    if (task?.videoId) {
      await videoUploadApi.cancelUpload(task.videoId);
    }
    setUploadTasks((prev) => prev.filter((t) => t.id !== taskId));
  };

  // 删除完成的任务
  const removeTask = (taskId: string) => {
    setUploadTasks((prev) => prev.filter((t) => t.id !== taskId));
  };

  // 处理文件选择
  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (files) {
      Array.from(files).forEach((file) => startUpload(file));
    }
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  };

  // 拖拽处理
  const handleDragEnter = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(true);
  }, []);

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(false);
  }, []);

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
  }, []);

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragging(false);

    const files = e.dataTransfer.files;
    if (files) {
      Array.from(files).forEach((file) => {
        if (file.type.startsWith('video/')) {
          startUpload(file);
        }
      });
    }
  }, []);

  return (
    <div className={cn('space-y-4', className)}>
      {/* 上传区域 */}
      <div
        className={cn(
          'border-2 border-dashed rounded-2xl p-8 text-center transition-all duration-300 cursor-pointer',
          isDragging
            ? 'border-pink-500 bg-pink-500/10'
            : 'border-white/20 hover:border-white/40 hover:bg-white/5'
        )}
        onDragEnter={handleDragEnter}
        onDragLeave={handleDragLeave}
        onDragOver={handleDragOver}
        onDrop={handleDrop}
        onClick={() => fileInputRef.current?.click()}
      >
        <input
          ref={fileInputRef}
          type="file"
          accept="video/*"
          multiple={allowMultiple}
          onChange={handleFileSelect}
          className="hidden"
        />
        <motion.div
          initial={{ scale: 0.9, opacity: 0 }}
          animate={{ scale: 1, opacity: 1 }}
          className="space-y-4"
        >
          <div
            className={cn(
              'w-16 h-16 rounded-2xl mx-auto flex items-center justify-center transition-colors',
              isDragging ? 'bg-pink-500' : 'bg-white/10'
            )}
          >
            <UploadCloud
              className={cn(
                'w-8 h-8 transition-colors',
                isDragging ? 'text-white' : 'text-gray-400'
              )}
            />
          </div>
          <div>
            <p className="text-white font-medium">
              {isZh ? '点击或拖拽视频文件到这里上传' : 'Click or drag video files here'}
            </p>
            <p className="text-gray-500 text-sm mt-1">
              {isZh
                ? `支持格式: ${SUPPORTED_FORMATS.map((f) => f.type.toUpperCase()).join(', ')}`
                : `Supported: ${SUPPORTED_FORMATS.map((f) => f.type.toUpperCase()).join(', ')}`}
            </p>
            <p className="text-gray-500 text-sm">
              {isZh ? `最大文件大小: ${formatFileSize(MAX_FILE_SIZE)}` : `Max size: ${formatFileSize(MAX_FILE_SIZE)}`}
            </p>
          </div>
        </motion.div>
      </div>

      {/* 上传任务列表 */}
      <AnimatePresence>
        {uploadTasks.length > 0 && (
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -20 }}
            className="space-y-2"
          >
            {uploadTasks.map((task) => (
              <UploadTaskItem
                key={task.id}
                task={task}
                onPause={() => togglePause(task.id)}
                onCancel={() => cancelUpload(task.id)}
                onRemove={() => removeTask(task.id)}
                formatFileSize={formatFileSize}
              />
            ))}
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}

// 上传任务项组件
interface UploadTaskItemProps {
  task: UploadTask;
  onPause: () => void;
  onCancel: () => void;
  onRemove: () => void;
  formatFileSize: (bytes: number) => string;
}

function UploadTaskItem({
  task,
  onPause,
  onCancel,
  onRemove,
  formatFileSize,
}: UploadTaskItemProps) {
  const { isZh } = useLanguage();

  const getStatusIcon = () => {
    switch (task.status) {
      case 'completed':
        return <CheckCircle className="w-5 h-5 text-green-400" />;
      case 'error':
        return <AlertCircle className="w-5 h-5 text-red-400" />;
      case 'uploading':
        return <Loader2 className="w-5 h-5 text-pink-400 animate-spin" />;
      case 'paused':
        return <Pause className="w-5 h-5 text-yellow-400" />;
      default:
        return <FileVideo className="w-5 h-5 text-gray-400" />;
    }
  };

  const getStatusText = () => {
    switch (task.status) {
      case 'completed':
        return isZh ? '完成' : 'Completed';
      case 'error':
        return isZh ? '错误' : 'Error';
      case 'uploading':
        return `${task.progress}%`;
      case 'paused':
        return isZh ? '已暂停' : 'Paused';
      default:
        return isZh ? '等待中' : 'Pending';
    }
  };

  return (
    <div className="bg-slate-800/50 border border-white/10 rounded-xl p-4 space-y-3">
      <div className="flex items-center gap-3">
        {getStatusIcon()}
        <div className="flex-1 min-w-0">
          <p className="text-white font-medium truncate">{task.file.name}</p>
          <p className="text-gray-500 text-sm">
            {formatFileSize(task.file.size)} • {getStatusText()}
          </p>
        </div>
        <div className="flex items-center gap-1">
          {task.status === 'uploading' && (
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8 text-gray-400 hover:text-yellow-400"
              onClick={onPause}
            >
              <Pause className="w-4 h-4" />
            </Button>
          )}
          {task.status === 'paused' && (
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8 text-gray-400 hover:text-green-400"
              onClick={onPause}
            >
              <Play className="w-4 h-4" />
            </Button>
          )}
          {task.status !== 'completed' ? (
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8 text-gray-400 hover:text-red-400"
              onClick={onCancel}
            >
              <X className="w-4 h-4" />
            </Button>
          ) : (
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8 text-gray-400 hover:text-red-400"
              onClick={onRemove}
            >
              <X className="w-4 h-4" />
            </Button>
          )}
        </div>
      </div>
      {(task.status === 'uploading' || task.status === 'paused') && (
        <Progress value={task.progress} className="h-1" />
      )}
      {task.error && (
        <p className="text-red-400 text-sm">{task.error}</p>
      )}
    </div>
  );
}

// 视频文件选择器组件
interface VideoFileSelectorProps {
  onSelect: (file: File) => void;
  accept?: string;
  className?: string;
}

export function VideoFileSelector({
  onSelect,
  accept = 'video/*',
  className,
}: VideoFileSelectorProps) {
  const fileInputRef = useRef<HTMLInputElement>(null);
  const { isZh } = useLanguage();

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      onSelect(file);
    }
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  };

  return (
    <div className={className}>
      <input
        ref={fileInputRef}
        type="file"
        accept={accept}
        onChange={handleFileSelect}
        className="hidden"
      />
      <Button
        variant="outline"
        className="w-full border-white/10 bg-white/5 hover:bg-white/10 text-gray-300"
        onClick={() => fileInputRef.current?.click()}
      >
        <ImageIcon className="w-4 h-4 mr-2" />
        {isZh ? '选择文件' : 'Select File'}
      </Button>
    </div>
  );
}

export default VideoUploader;
