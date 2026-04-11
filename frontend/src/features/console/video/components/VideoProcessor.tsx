/**
 * 视频处理组件 - 转码、缩略图、水印
 */

import { useState, useCallback } from 'react';
import { useToast } from '@/hooks/use-toast';
import { useLanguage } from '@/context/LanguageContext';
import { Button } from '@/components/ui/button';
import { Progress } from '@/components/ui/progress';
import { Slider } from '@/components/ui/slider';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from '@/components/ui/tabs';
import {
  Settings,
  Image,
  Type,
  Play,
  Pause,
  Download,
  CheckCircle,
  Loader2,
  Film,
  Monitor,
  Smartphone,
  Tablet,
} from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';
import { cn } from '@/lib/utils';
import { videoProcessApi } from '../services/videoApi';
import type {
  VideoFile,
  TranscodeConfig,
  TranscodeJob,
  TranscodeQuality,
  WatermarkConfig,
  WatermarkPosition,
  VideoResolution,
} from '../types';

// 预设分辨率
const PRESET_RESOLUTIONS: { label: string; value: VideoResolution; icon: React.ReactNode }[] = [
  { label: '4K UHD', value: { width: 3840, height: 2160, label: '4K' }, icon: <Monitor className="w-4 h-4" /> },
  { label: '1080p FHD', value: { width: 1920, height: 1080, label: '1080p' }, icon: <Monitor className="w-4 h-4" /> },
  { label: '720p HD', value: { width: 1280, height: 720, label: '720p' }, icon: <Tablet className="w-4 h-4" /> },
  { label: '480p SD', value: { width: 854, height: 480, label: '480p' }, icon: <Smartphone className="w-4 h-4" /> },
  { label: '360p', value: { width: 640, height: 360, label: '360p' }, icon: <Smartphone className="w-4 h-4" /> },
];

// 预设质量
const QUALITY_PRESETS: { value: TranscodeQuality; label: string; bitrate: number }[] = [
  { value: 'low', label: '低质量', bitrate: 1000 },
  { value: 'medium', label: '中等质量', bitrate: 2500 },
  { value: 'high', label: '高质量', bitrate: 5000 },
  { value: 'ultra', label: '超高质量', bitrate: 8000 },
  { value: 'original', label: '原始质量', bitrate: 0 },
];

// 帧率选项
const FPS_OPTIONS = [24, 30, 60];

// 水印位置
const WATERMARK_POSITIONS: { value: WatermarkPosition; label: string }[] = [
  { value: 'top-left', label: '左上角' },
  { value: 'top-right', label: '右上角' },
  { value: 'bottom-left', label: '左下角' },
  { value: 'bottom-right', label: '右下角' },
  { value: 'center', label: '居中' },
  { value: 'top-center', label: '顶部居中' },
  { value: 'bottom-center', label: '底部居中' },
];

interface VideoProcessorProps {
  video: VideoFile;
  onProcessComplete?: (job: TranscodeJob) => void;
  className?: string;
}

export function VideoProcessor({ video, onProcessComplete, className }: VideoProcessorProps) {
  const { isZh } = useLanguage();
  const { toast } = useToast();
  const [activeTab, setActiveTab] = useState('transcode');
  const [isProcessing, setIsProcessing] = useState(false);
  const [progress, setProgress] = useState(0);

  // 转码配置
  const [transcodeConfig, setTranscodeConfig] = useState<TranscodeConfig>({
    resolution: PRESET_RESOLUTIONS[1].value,
    fps: 30,
    bitrate: 2500,
    codec: 'h264',
    format: 'mp4',
    quality: 'high',
  });

  // 水印配置
  const [watermarkConfig, setWatermarkConfig] = useState<WatermarkConfig>({
    enabled: true,
    text: '',
    position: 'bottom-right',
    opacity: 0.7,
    scale: 1,
    animation: 'none',
  });

  // 缩略图配置
  const [thumbnailTime, setThumbnailTime] = useState(0);
  const [thumbnailSize, setThumbnailSize] = useState({ width: 1920, height: 1080 });

  // 开始转码
  const handleTranscode = async () => {
    setIsProcessing(true);
    setProgress(0);

    try {
      const job = await videoProcessApi.createTranscode(video.id, transcodeConfig);

      // 轮询进度
      const pollProgress = async () => {
        const status = await videoProcessApi.getTranscodeStatus(job.id);
        setProgress(status.progress);

        if (status.status === 'completed') {
          setIsProcessing(false);
          toast({
            title: isZh ? '转码完成' : 'Transcoding Complete',
            description: isZh ? '视频转码已成功完成' : 'Video transcoding completed successfully',
          });
          onProcessComplete?.(status);
        } else if (status.status === 'failed') {
          setIsProcessing(false);
          toast({
            title: isZh ? '转码失败' : 'Transcoding Failed',
            description: status.error || 'Unknown error',
            variant: 'destructive',
          });
        } else {
          setTimeout(pollProgress, 1000);
        }
      };

      pollProgress();
    } catch (error) {
      setIsProcessing(false);
      toast({
        title: isZh ? '转码失败' : 'Transcoding Failed',
        description: error instanceof Error ? error.message : 'Unknown error',
        variant: 'destructive',
      });
    }
  };

  // 生成缩略图
  const handleGenerateThumbnail = async () => {
    try {
      const result = await videoProcessApi.generateThumbnail(
        video.id,
        thumbnailTime,
        thumbnailSize
      );
      toast({
        title: isZh ? '缩略图生成成功' : 'Thumbnail Generated',
        description: isZh ? '缩略图已生成' : 'Thumbnail has been generated',
      });
      return result.url;
    } catch (error) {
      toast({
        title: isZh ? '生成失败' : 'Generation Failed',
        description: error instanceof Error ? error.message : 'Unknown error',
        variant: 'destructive',
      });
    }
  };

  // 添加水印
  const handleAddWatermark = async () => {
    if (!watermarkConfig.text && !watermarkConfig.imageUrl) {
      toast({
        title: isZh ? '配置错误' : 'Configuration Error',
        description: isZh ? '请输入水印文字或选择水印图片' : 'Please enter watermark text or select image',
        variant: 'destructive',
      });
      return;
    }

    setIsProcessing(true);
    try {
      const result = await videoProcessApi.addWatermark(video.id, watermarkConfig);
      toast({
        title: isZh ? '水印添加成功' : 'Watermark Added',
        description: isZh ? '水印已添加到视频' : 'Watermark has been added to video',
      });
    } catch (error) {
      toast({
        title: isZh ? '添加失败' : 'Failed',
        description: error instanceof Error ? error.message : 'Unknown error',
        variant: 'destructive',
      });
    } finally {
      setIsProcessing(false);
    }
  };

  return (
    <div className={cn('space-y-6', className)}>
      <Tabs value={activeTab} onValueChange={setActiveTab}>
        <TabsList className="grid w-full grid-cols-3 bg-slate-800/50">
          <TabsTrigger value="transcode" className="data-[state=active]:bg-pink-500">
            <Settings className="w-4 h-4 mr-2" />
            {isZh ? '转码' : 'Transcode'}
          </TabsTrigger>
          <TabsTrigger value="thumbnail" className="data-[state=active]:bg-pink-500">
            <Image className="w-4 h-4 mr-2" />
            {isZh ? '缩略图' : 'Thumbnail'}
          </TabsTrigger>
          <TabsTrigger value="watermark" className="data-[state=active]:bg-pink-500">
            <Type className="w-4 h-4 mr-2" />
            {isZh ? '水印' : 'Watermark'}
          </TabsTrigger>
        </TabsList>

        {/* 转码配置 */}
        <TabsContent value="transcode" className="space-y-4">
          <div className="bg-slate-800/50 border border-white/10 rounded-xl p-6 space-y-6">
            {/* 分辨率选择 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '输出分辨率' : 'Output Resolution'}
              </label>
              <div className="grid grid-cols-5 gap-2">
                {PRESET_RESOLUTIONS.map((preset) => (
                  <button
                    key={preset.label}
                    onClick={() =>
                      setTranscodeConfig((prev) => ({ ...prev, resolution: preset.value }))
                    }
                    className={cn(
                      'p-3 rounded-lg border transition-all text-center',
                      transcodeConfig.resolution.label === preset.value.label
                        ? 'border-pink-500 bg-pink-500/20 text-white'
                        : 'border-white/10 hover:border-white/30 text-gray-400'
                    )}
                  >
                    <div className="flex justify-center mb-1">{preset.icon}</div>
                    <div className="text-xs">{preset.label}</div>
                  </button>
                ))}
              </div>
            </div>

            {/* 质量选择 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '输出质量' : 'Output Quality'}
              </label>
              <Select
                value={transcodeConfig.quality}
                onValueChange={(value: TranscodeQuality) =>
                  setTranscodeConfig((prev) => ({ ...prev, quality: value }))
                }
              >
                <SelectTrigger className="bg-slate-900 border-white/10">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {QUALITY_PRESETS.map((preset) => (
                    <SelectItem key={preset.value} value={preset.value}>
                      {preset.label} ({preset.bitrate} kbps)
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            {/* 帧率选择 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '帧率 (FPS)' : 'Frame Rate (FPS)'}
              </label>
              <div className="flex gap-2">
                {FPS_OPTIONS.map((fps) => (
                  <button
                    key={fps}
                    onClick={() => setTranscodeConfig((prev) => ({ ...prev, fps }))}
                    className={cn(
                      'px-4 py-2 rounded-lg border transition-all',
                      transcodeConfig.fps === fps
                        ? 'border-pink-500 bg-pink-500/20 text-white'
                        : 'border-white/10 hover:border-white/30 text-gray-400'
                    )}
                  >
                    {fps} FPS
                  </button>
                ))}
              </div>
            </div>

            {/* 格式选择 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '输出格式' : 'Output Format'}
              </label>
              <Select
                value={transcodeConfig.format}
                onValueChange={(value: any) =>
                  setTranscodeConfig((prev) => ({ ...prev, format: value }))
                }
              >
                <SelectTrigger className="bg-slate-900 border-white/10">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="mp4">MP4</SelectItem>
                  <SelectItem value="mov">MOV</SelectItem>
                  <SelectItem value="webm">WebM</SelectItem>
                  <SelectItem value="mkv">MKV</SelectItem>
                </SelectContent>
              </Select>
            </div>

            {/* 开始转码按钮 */}
            <Button
              onClick={handleTranscode}
              disabled={isProcessing}
              className="w-full bg-gradient-to-r from-pink-500 to-rose-500 hover:opacity-90"
            >
              {isProcessing ? (
                <>
                  <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                  {isZh ? '转码中...' : 'Transcoding...'} {progress}%
                </>
              ) : (
                <>
                  <Film className="w-4 h-4 mr-2" />
                  {isZh ? '开始转码' : 'Start Transcoding'}
                </>
              )}
            </Button>

            {isProcessing && <Progress value={progress} className="h-2" />}
          </div>
        </TabsContent>

        {/* 缩略图配置 */}
        <TabsContent value="thumbnail" className="space-y-4">
          <div className="bg-slate-800/50 border border-white/10 rounded-xl p-6 space-y-6">
            {/* 时间选择 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '截图时间点 (秒)' : 'Screenshot Time (seconds)'}
              </label>
              <div className="flex items-center gap-4">
                <Slider
                  value={[thumbnailTime]}
                  onValueChange={(value) => setThumbnailTime(value[0])}
                  max={video.duration}
                  step={1}
                  className="flex-1"
                />
                <Input
                  type="number"
                  value={thumbnailTime}
                  onChange={(e) => setThumbnailTime(Number(e.target.value))}
                  className="w-24 bg-slate-900 border-white/10"
                  min={0}
                  max={video.duration}
                />
              </div>
              <p className="text-xs text-gray-500">
                {isZh ? `视频总时长: ${formatDuration(video.duration)}` : `Total duration: ${formatDuration(video.duration)}`}
              </p>
            </div>

            {/* 尺寸选择 */}
            <div className="space-y-3">
              <label className="text-sm font-medium text-white">
                {isZh ? '缩略图尺寸' : 'Thumbnail Size'}
              </label>
              <div className="grid grid-cols-3 gap-2">
                {[
                  { label: '1920x1080', value: { width: 1920, height: 1080 } },
                  { label: '1280x720', value: { width: 1280, height: 720 } },
                  { label: '640x360', value: { width: 640, height: 360 } },
                ].map((size) => (
                  <button
                    key={size.label}
                    onClick={() => setThumbnailSize(size.value)}
                    className={cn(
                      'p-3 rounded-lg border transition-all text-center',
                      thumbnailSize.width === size.value.width
                        ? 'border-pink-500 bg-pink-500/20 text-white'
                        : 'border-white/10 hover:border-white/30 text-gray-400'
                    )}
                  >
                    {size.label}
                  </button>
                ))}
              </div>
            </div>

            {/* 预览区域 */}
            <div className="aspect-video bg-slate-900 rounded-lg flex items-center justify-center">
              <div className="text-center text-gray-500">
                <Image className="w-12 h-12 mx-auto mb-2" />
                <p>{isZh ? '缩略图预览' : 'Thumbnail Preview'}</p>
                <p className="text-sm">
                  {isZh ? `时间点: ${thumbnailTime}s` : `Time: ${thumbnailTime}s`}
                </p>
              </div>
            </div>

            {/* 生成按钮 */}
            <Button
              onClick={handleGenerateThumbnail}
              disabled={isProcessing}
              className="w-full bg-gradient-to-r from-pink-500 to-rose-500 hover:opacity-90"
            >
              <Image className="w-4 h-4 mr-2" />
              {isZh ? '生成缩略图' : 'Generate Thumbnail'}
            </Button>
          </div>
        </TabsContent>

        {/* 水印配置 */}
        <TabsContent value="watermark" className="space-y-4">
          <div className="bg-slate-800/50 border border-white/10 rounded-xl p-6 space-y-6">
            {/* 水印开关 */}
            <div className="flex items-center justify-between">
              <label className="text-sm font-medium text-white">
                {isZh ? '启用水印' : 'Enable Watermark'}
              </label>
              <button
                onClick={() =>
                  setWatermarkConfig((prev) => ({ ...prev, enabled: !prev.enabled }))
                }
                className={cn(
                  'w-12 h-6 rounded-full transition-colors relative',
                  watermarkConfig.enabled ? 'bg-pink-500' : 'bg-gray-600'
                )}
              >
                <span
                  className={cn(
                    'absolute top-1 w-4 h-4 rounded-full bg-white transition-all',
                    watermarkConfig.enabled ? 'left-7' : 'left-1'
                  )}
                />
              </button>
            </div>

            {watermarkConfig.enabled && (
              <>
                {/* 水印文字 */}
                <div className="space-y-3">
                  <label className="text-sm font-medium text-white">
                    {isZh ? '水印文字' : 'Watermark Text'}
                  </label>
                  <Input
                    value={watermarkConfig.text}
                    onChange={(e) =>
                      setWatermarkConfig((prev) => ({ ...prev, text: e.target.value }))
                    }
                    placeholder={isZh ? '输入水印文字...' : 'Enter watermark text...'}
                    className="bg-slate-900 border-white/10"
                  />
                </div>

                {/* 位置选择 */}
                <div className="space-y-3">
                  <label className="text-sm font-medium text-white">
                    {isZh ? '水印位置' : 'Watermark Position'}
                  </label>
                  <div className="grid grid-cols-4 gap-2">
                    {WATERMARK_POSITIONS.map((pos) => (
                      <button
                        key={pos.value}
                        onClick={() =>
                          setWatermarkConfig((prev) => ({ ...prev, position: pos.value }))
                        }
                        className={cn(
                          'p-2 rounded-lg border transition-all text-sm',
                          watermarkConfig.position === pos.value
                            ? 'border-pink-500 bg-pink-500/20 text-white'
                            : 'border-white/10 hover:border-white/30 text-gray-400'
                        )}
                      >
                        {pos.label}
                      </button>
                    ))}
                  </div>
                </div>

                {/* 透明度 */}
                <div className="space-y-3">
                  <label className="text-sm font-medium text-white">
                    {isZh ? '透明度' : 'Opacity'} ({Math.round(watermarkConfig.opacity * 100)}%)
                  </label>
                  <Slider
                    value={[watermarkConfig.opacity * 100]}
                    onValueChange={(value) =>
                      setWatermarkConfig((prev) => ({ ...prev, opacity: value[0] / 100 }))
                    }
                    max={100}
                    step={5}
                  />
                </div>

                {/* 大小 */}
                <div className="space-y-3">
                  <label className="text-sm font-medium text-white">
                    {isZh ? '大小' : 'Scale'} ({watermarkConfig.scale.toFixed(1)}x)
                  </label>
                  <Slider
                    value={[watermarkConfig.scale * 10]}
                    onValueChange={(value) =>
                      setWatermarkConfig((prev) => ({ ...prev, scale: value[0] / 10 }))
                    }
                    min={5}
                    max={30}
                    step={1}
                  />
                </div>

                {/* 添加水印按钮 */}
                <Button
                  onClick={handleAddWatermark}
                  disabled={isProcessing}
                  className="w-full bg-gradient-to-r from-pink-500 to-rose-500 hover:opacity-90"
                >
                  {isProcessing ? (
                    <>
                      <Loader2 className="w-4 h-4 mr-2 animate-spin" />
                      {isZh ? '处理中...' : 'Processing...'}
                    </>
                  ) : (
                    <>
                      <Type className="w-4 h-4 mr-2" />
                      {isZh ? '添加水印' : 'Add Watermark'}
                    </>
                  )}
                </Button>
              </>
            )}
          </div>
        </TabsContent>
      </Tabs>
    </div>
  );
}

// 格式化时长
function formatDuration(seconds: number): string {
  const mins = Math.floor(seconds / 60);
  const secs = seconds % 60;
  return `${mins}:${secs.toString().padStart(2, '0')}`;
}

export default VideoProcessor;
