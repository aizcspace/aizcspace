/**
 * 生成进度组件
 */

import { useLanguage } from '@/context/LanguageContext';
import {
  Loader2,
  CheckCircle2,
  AlertCircle,
  Clock,
  X,
  Film,
  Image,
  Wand2,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Progress } from '@/components/ui/progress';
import { Badge } from '@/components/ui/badge';
import { motion, AnimatePresence } from 'framer-motion';

type GenerationType = 'text-to-video' | 'image-to-video' | 'style-transfer';
type GenerationStatus = 'queued' | 'processing' | 'completed' | 'failed';

interface GenerationProgressProps {
  jobId: string;
  type: GenerationType;
  status: GenerationStatus;
  progress: number;
  prompt?: string;
  estimatedTime?: number;
  elapsedTime?: number;
  thumbnailUrl?: string;
  error?: string;
  onCancel?: () => void;
  onRetry?: () => void;
  onClose?: () => void;
}

const typeConfig: Record<GenerationType, { label: string; icon: React.ReactNode; color: string }> = {
  'text-to-video': {
    label: '文本生成视频',
    icon: <Wand2 className="w-5 h-5" />,
    color: 'bg-purple-500',
  },
  'image-to-video': {
    label: '图像生成视频',
    icon: <Image className="w-5 h-5" />,
    color: 'bg-blue-500',
  },
  'style-transfer': {
    label: '风格迁移',
    icon: <Film className="w-5 h-5" />,
    color: 'bg-orange-500',
  },
};

const statusConfig: Record<GenerationStatus, { label: string; icon: React.ReactNode; color: string }> = {
  queued: {
    label: '队列中',
    icon: <Clock className="w-5 h-5" />,
    color: 'text-gray-500',
  },
  processing: {
    label: '生成中',
    icon: <Loader2 className="w-5 h-5 animate-spin" />,
    color: 'text-blue-500',
  },
  completed: {
    label: '已完成',
    icon: <CheckCircle2 className="w-5 h-5" />,
    color: 'text-green-500',
  },
  failed: {
    label: '失败',
    icon: <AlertCircle className="w-5 h-5" />,
    color: 'text-red-500',
  },
};

export default function GenerationProgress({
  jobId,
  type,
  status,
  progress,
  prompt,
  estimatedTime,
  elapsedTime,
  thumbnailUrl,
  error,
  onCancel,
  onRetry,
  onClose,
}: GenerationProgressProps) {
  const { isZh } = useLanguage();
  const typeInfo = typeConfig[type];
  const statusInfo = statusConfig[status];

  const formatTime = (seconds: number) => {
    const mins = Math.floor(seconds / 60);
    const secs = Math.floor(seconds % 60);
    return `${mins}:${secs.toString().padStart(2, '0')}`;
  };

  return (
    <Card className="w-full max-w-md">
      <CardHeader className="pb-3">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <div className={`${typeInfo.color} p-2 rounded-lg text-white`}>
              {typeInfo.icon}
            </div>
            <div>
              <CardTitle className="text-base">
                {isZh ? typeInfo.label : type.replace(/-/g, ' ')}
              </CardTitle>
              <div className={`flex items-center gap-1 text-sm ${statusInfo.color}`}>
                {statusInfo.icon}
                <span>{isZh ? statusInfo.label : status}</span>
              </div>
            </div>
          </div>
          {onClose && (
            <Button variant="ghost" size="icon" onClick={onClose}>
              <X className="w-4 h-4" />
            </Button>
          )}
        </div>
      </CardHeader>

      <CardContent className="space-y-4">
        {/* Preview */}
        {thumbnailUrl && (
          <div className="relative aspect-video bg-muted rounded-lg overflow-hidden">
            <img
              src={thumbnailUrl}
              alt="Preview"
              className="w-full h-full object-cover"
            />
            {status === 'processing' && (
              <div className="absolute inset-0 bg-black/50 flex items-center justify-center">
                <Loader2 className="w-8 h-8 text-white animate-spin" />
              </div>
            )}
          </div>
        )}

        {/* Prompt */}
        {prompt && (
          <div className="text-sm">
            <span className="text-muted-foreground">{isZh ? '提示词:' : 'Prompt:'}</span>
            <p className="mt-1 line-clamp-2">{prompt}</p>
          </div>
        )}

        {/* Progress */}
        {status === 'processing' && (
          <div className="space-y-2">
            <Progress value={progress} className="h-2" />
            <div className="flex justify-between text-xs text-muted-foreground">
              <span>{Math.round(progress)}%</span>
              {estimatedTime && elapsedTime && (
                <span>
                  {formatTime(elapsedTime)} / {formatTime(estimatedTime)}
                </span>
              )}
            </div>
          </div>
        )}

        {/* Error */}
        {status === 'failed' && error && (
          <div className="p-3 bg-destructive/10 rounded-lg text-sm text-destructive">
            {error}
          </div>
        )}

        {/* Actions */}
        <div className="flex gap-2">
          {status === 'processing' && onCancel && (
            <Button variant="outline" className="flex-1" onClick={onCancel}>
              <X className="w-4 h-4 mr-2" />
              {isZh ? '取消' : 'Cancel'}
            </Button>
          )}
          {status === 'failed' && onRetry && (
            <Button className="flex-1" onClick={onRetry}>
              <Loader2 className="w-4 h-4 mr-2" />
              {isZh ? '重试' : 'Retry'}
            </Button>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
