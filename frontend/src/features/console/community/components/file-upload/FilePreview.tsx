/**
 * FilePreview - 文件预览组件
 * 支持图片预览、文件下载
 */

import React, { useState } from 'react';
import {
  X,
  Download,
  ZoomIn,
  File,
  Image,
  Film,
  Music,
  FileText,
  ExternalLink,
} from 'lucide-react';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import type { FileInfo } from '../../types';

interface FilePreviewProps {
  file: FileInfo;
  onRemove?: () => void;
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

export function FilePreview({ file, onRemove, className }: FilePreviewProps) {
  const [isPreviewOpen, setIsPreviewOpen] = useState(false);
  const Icon = getFileIcon(file.mime_type);
  const isImage = file.mime_type.startsWith('image/');
  const isVideo = file.mime_type.startsWith('video/');
  const isAudio = file.mime_type.startsWith('audio/');

  const handleDownload = () => {
    const link = document.createElement('a');
    link.href = file.url || `/api/files/${file.id}`;
    link.download = file.name;
    link.click();
  };

  const handlePreview = () => {
    if (isImage || isVideo) {
      setIsPreviewOpen(true);
    } else {
      handleDownload();
    }
  };

  return (
    <>
      <div
        className={cn(
          'group relative flex items-center gap-3 p-3 rounded-lg',
          'bg-slate-800 border border-white/5 hover:border-white/10',
          'transition-colors',
          className
        )}
      >
        {/* Thumbnail */}
        {isImage && file.has_preview_image ? (
          <div
            className="relative w-16 h-16 rounded overflow-hidden cursor-pointer"
            onClick={handlePreview}
          >
            <img
              src={file.mini_preview || `/api/files/${file.id}/preview`}
              alt={file.name}
              className="w-full h-full object-cover"
            />
            <div className="absolute inset-0 bg-black/50 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center">
              <ZoomIn className="w-5 h-5 text-white" />
            </div>
          </div>
        ) : (
          <div className="w-16 h-16 rounded bg-slate-700 flex items-center justify-center">
            <Icon className="w-8 h-8 text-gray-400" />
          </div>
        )}

        {/* Info */}
        <div className="flex-1 min-w-0">
          <p className="text-sm text-white truncate" title={file.name}>
            {file.name}
          </p>
          <p className="text-xs text-gray-500">{formatFileSize(file.size)}</p>
        </div>

        {/* Actions */}
        <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
          <Button
            variant="ghost"
            size="icon"
            className="h-8 w-8"
            onClick={handleDownload}
            title="下载"
          >
            <Download className="w-4 h-4" />
          </Button>
          {(isImage || isVideo) && (
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8"
              onClick={handlePreview}
              title="预览"
            >
              <ExternalLink className="w-4 h-4" />
            </Button>
          )}
          {onRemove && (
            <Button
              variant="ghost"
              size="icon"
              className="h-8 w-8 text-red-400 hover:text-red-300"
              onClick={onRemove}
              title="删除"
            >
              <X className="w-4 h-4" />
            </Button>
          )}
        </div>
      </div>

      {/* Preview Dialog */}
      <Dialog open={isPreviewOpen} onOpenChange={setIsPreviewOpen}>
        <DialogContent className="max-w-4xl max-h-[90vh] p-0 overflow-hidden">
          <DialogHeader className="p-4 border-b border-white/5">
            <DialogTitle className="flex items-center justify-between">
              <span className="truncate">{file.name}</span>
              <Button variant="ghost" size="sm" onClick={handleDownload}>
                <Download className="w-4 h-4 mr-1" />
                下载
              </Button>
            </DialogTitle>
          </DialogHeader>

          <div className="flex items-center justify-center p-4 bg-slate-950">
            {isImage && (
              <img
                src={`/api/files/${file.id}`}
                alt={file.name}
                className="max-w-full max-h-[70vh] object-contain"
              />
            )}
            {isVideo && (
              <video
                src={`/api/files/${file.id}`}
                controls
                className="max-w-full max-h-[70vh]"
              />
            )}
            {isAudio && (
              <audio
                src={`/api/files/${file.id}`}
                controls
                className="w-full"
              />
            )}
          </div>
        </DialogContent>
      </Dialog>
    </>
  );
}

interface FilePreviewListProps {
  files: FileInfo[];
  onRemove?: (fileId: string) => void;
  className?: string;
}

export function FilePreviewList({ files, onRemove, className }: FilePreviewListProps) {
  if (files.length === 0) return null;

  return (
    <div className={cn('space-y-2', className)}>
      {files.map((file) => (
        <FilePreview
          key={file.id}
          file={file}
          onRemove={onRemove ? () => onRemove(file.id) : undefined}
        />
      ))}
    </div>
  );
}

export default FilePreview;
