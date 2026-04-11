/**
 * FileUpload - 文件上传组件
 * 支持拖拽上传、多文件选择、上传进度显示
 */

import React, { useCallback, useRef, useState } from 'react';
import { Upload, X, File, Image, Film, Music, FileText } from 'lucide-react';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Progress } from '@/components/ui/progress';

export interface UploadFile {
  id: string;
  file: File;
  name: string;
  size: number;
  type: string;
  progress: number;
  status: 'pending' | 'uploading' | 'success' | 'error';
  error?: string;
  url?: string;
}

interface FileUploadProps {
  onFilesSelected: (files: UploadFile[]) => void;
  onFileRemove: (fileId: string) => void;
  files: UploadFile[];
  maxFiles?: number;
  maxSize?: number; // MB
  accept?: string;
  disabled?: boolean;
  className?: string;
}

const fileTypeIcons: Record<string, React.ComponentType<{ className?: string }>> = {
  image: Image,
  video: Film,
  audio: Music,
  text: FileText,
  default: File,
};

function getFileIcon(mimeType: string) {
  if (mimeType.startsWith('image/')) return fileTypeIcons.image;
  if (mimeType.startsWith('video/')) return fileTypeIcons.video;
  if (mimeType.startsWith('audio/')) return fileTypeIcons.audio;
  if (mimeType.startsWith('text/')) return fileTypeIcons.text;
  return fileTypeIcons.default;
}

function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(1))} ${sizes[i]}`;
}

export function FileUpload({
  onFilesSelected,
  onFileRemove,
  files,
  maxFiles = 10,
  maxSize = 100, // 100MB
  accept,
  disabled,
  className,
}: FileUploadProps) {
  const [isDragging, setIsDragging] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(true);
  }, []);

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
  }, []);

  const validateFile = (file: File): string | null => {
    if (file.size > maxSize * 1024 * 1024) {
      return `文件大小超过 ${maxSize}MB 限制`;
    }
    return null;
  };

  const processFiles = useCallback(
    (fileList: FileList | null) => {
      if (!fileList) return;

      const newFiles: UploadFile[] = [];
      const remainingSlots = maxFiles - files.length;

      Array.from(fileList).slice(0, remainingSlots).forEach((file) => {
        const error = validateFile(file);
        newFiles.push({
          id: `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`,
          file,
          name: file.name,
          size: file.size,
          type: file.type,
          progress: 0,
          status: error ? 'error' : 'pending',
          error: error || undefined,
        });
      });

      if (newFiles.length > 0) {
        onFilesSelected(newFiles);
      }
    },
    [files.length, maxFiles, maxSize, onFilesSelected]
  );

  const handleDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault();
      setIsDragging(false);
      if (disabled) return;
      processFiles(e.dataTransfer.files);
    },
    [disabled, processFiles]
  );

  const handleInputChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      processFiles(e.target.files);
      // Reset input so same file can be selected again
      e.target.value = '';
    },
    [processFiles]
  );

  const handleClick = () => {
    inputRef.current?.click();
  };

  const canAddMore = files.length < maxFiles;

  return (
    <div className={cn('space-y-3', className)}>
      {/* Drop Zone */}
      {canAddMore && (
        <div
          onClick={handleClick}
          onDragOver={handleDragOver}
          onDragLeave={handleDragLeave}
          onDrop={handleDrop}
          className={cn(
            'relative border-2 border-dashed rounded-lg p-6 text-center cursor-pointer transition-colors',
            isDragging
              ? 'border-primary bg-primary/5'
              : 'border-white/10 hover:border-white/20 hover:bg-white/5',
            disabled && 'opacity-50 cursor-not-allowed'
          )}
        >
          <input
            ref={inputRef}
            type="file"
            multiple
            accept={accept}
            onChange={handleInputChange}
            disabled={disabled}
            className="hidden"
          />
          <Upload className="w-8 h-8 mx-auto mb-2 text-gray-400" />
          <p className="text-sm text-gray-300">
            拖拽文件到此处，或 <span className="text-primary">点击选择</span>
          </p>
          <p className="text-xs text-gray-500 mt-1">
            支持图片、视频、文档等格式，单个文件最大 {maxSize}MB
          </p>
        </div>
      )}

      {/* File List */}
      {files.length > 0 && (
        <div className="space-y-2">
          {files.map((file) => {
            const Icon = getFileIcon(file.type);
            const isImage = file.type.startsWith('image/');

            return (
              <div
                key={file.id}
                className={cn(
                  'flex items-center gap-3 p-3 rounded-lg border',
                  file.status === 'error'
                    ? 'bg-red-500/10 border-red-500/20'
                    : 'bg-slate-800 border-white/5'
                )}
              >
                {/* Thumbnail or Icon */}
                {isImage && file.url ? (
                  <img
                    src={file.url}
                    alt={file.name}
                    className="w-10 h-10 rounded object-cover"
                  />
                ) : (
                  <div className="w-10 h-10 rounded bg-slate-700 flex items-center justify-center">
                    <Icon className="w-5 h-5 text-gray-400" />
                  </div>
                )}

                {/* File Info */}
                <div className="flex-1 min-w-0">
                  <p className="text-sm text-white truncate">{file.name}</p>
                  <p className="text-xs text-gray-500">
                    {formatFileSize(file.size)}
                    {file.status === 'error' && (
                      <span className="text-red-400 ml-2">{file.error}</span>
                    )}
                  </p>

                  {/* Progress Bar */}
                  {file.status === 'uploading' && (
                    <div className="mt-2">
                      <Progress value={file.progress} className="h-1" />
                      <p className="text-xs text-gray-500 mt-1">
                        {file.progress}%
                      </p>
                    </div>
                  )}
                </div>

                {/* Remove Button */}
                <Button
                  variant="ghost"
                  size="icon"
                  className="shrink-0"
                  onClick={() => onFileRemove(file.id)}
                >
                  <X className="w-4 h-4" />
                </Button>
              </div>
            );
          })}
        </div>
      )}

      {/* Max Files Warning */}
      {!canAddMore && (
        <p className="text-xs text-yellow-500 text-center">
          已达到最大文件数量限制 ({maxFiles})
        </p>
      )}
    </div>
  );
}

export default FileUpload;
